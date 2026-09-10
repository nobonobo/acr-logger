package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"github.com/marben/irpc"
	telemetry "github.com/nobonobo/ac-telemetry"
	"github.com/nobonobo/diy-controller/service"
	"github.com/nobonobo/q16"
	"go.bug.st/serial"
)

const TimeStamp = "20060102_150405.999"

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procOpenFileMappingW = kernel32.NewProc("OpenFileMappingW")
	userDir              string
)

func init() {
	conf, err := os.UserConfigDir()
	if err != nil {
		log.Fatal("failed to get user cache dir", "error", err)
	}
	userDir = filepath.Join(conf, "acr-logger")
	if err := os.MkdirAll(userDir, 0755); err != nil {
		log.Fatal("failed to create user directory", "error", err)
	}
}

func boolToUintptr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// OpenFileMappingW のラッパー関数
// 戻り値のハンドルが INVALID_HANDLE_VALUE の場合はエラー
func OpenFileMappingW(
	dwDesiredAccess uint32,
	bInheritHandle bool,
	lpName string,
) (syscall.Handle, error) {
	var name16 *uint16
	var err error

	if lpName != "" {
		name16, err = syscall.UTF16PtrFromString(lpName)
		if err != nil {
			return 0, err
		}
	}

	r1, _, err := procOpenFileMappingW.Call(
		uintptr(dwDesiredAccess),
		uintptr(boolToUintptr(bInheritHandle)),
		uintptr(unsafe.Pointer(name16)),
	)

	if r1 == 0 {
		if err == syscall.Errno(0) {
			err = syscall.GetLastError()
		}
		return 0, err
	}

	return syscall.Handle(r1), nil
}

func getByteSlice(addr uintptr, byteSize int) []byte {
	if byteSize <= 0 {
		return nil
	}
	// Go 1.17+ で導入された便利関数
	return unsafe.Slice((*byte)(unsafe.Pointer(addr)), byteSize)
}

func getPhysics() (*telemetry.Physics, error) {
	handle, err := OpenFileMappingW(syscall.FILE_MAP_READ, false, "Local\\acpmf_physics")
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(handle)
	addr, err := syscall.MapViewOfFile(handle, syscall.FILE_MAP_READ, 0, 0, 0)
	if err != nil {
		log.Fatal("Map failed:", err)
	}
	defer syscall.UnmapViewOfFile(addr)
	var dst telemetry.Physics
	*(*telemetry.Physics)(unsafe.Pointer(&dst)) = *(*telemetry.Physics)(unsafe.Pointer(addr))
	return &dst, nil
}

func getGraphics() (*telemetry.Graphics, error) {
	handle, err := OpenFileMappingW(syscall.FILE_MAP_READ, false, "Local\\acpmf_graphics")
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(handle)
	addr, err := syscall.MapViewOfFile(handle, syscall.FILE_MAP_READ, 0, 0, 0)
	if err != nil {
		log.Fatal("Map failed:", err)
	}
	defer syscall.UnmapViewOfFile(addr)
	var dst telemetry.Graphics
	*(*telemetry.Graphics)(unsafe.Pointer(&dst)) = *(*telemetry.Graphics)(unsafe.Pointer(addr))
	return &dst, nil
}

func getStaticInfo() (*telemetry.StaticInfo, error) {
	handle, err := OpenFileMappingW(syscall.FILE_MAP_READ, false, "Local\\acpmf_static")
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(handle)
	addr, err := syscall.MapViewOfFile(handle, syscall.FILE_MAP_READ, 0, 0, 0)
	if err != nil {
		log.Fatal("Map failed:", err)
	}
	defer syscall.UnmapViewOfFile(addr)
	var dst telemetry.StaticInfo
	*(*telemetry.StaticInfo)(unsafe.Pointer(&dst)) = *(*telemetry.StaticInfo)(unsafe.Pointer(addr))
	return &dst, nil
}

type FFB struct {
	svc     *service.ServiceIrpcClient
	active  bool
	params  [4]service.Vibration
	started [4]bool
}

func NewFFB(svc *service.ServiceIrpcClient) *FFB {
	params := [4]service.Vibration{
		{Gain: 0, EffectType: 4, Duration: 0, Frequency: 30 * q16.Scale},
		{Gain: 0, EffectType: 4, Duration: 0, Frequency: 40 * q16.Scale},
		{Gain: 0, EffectType: 4, Duration: 0, Frequency: 50 * q16.Scale},
		{Gain: 0, EffectType: 4, Duration: 0, Frequency: 60 * q16.Scale},
	}
	return &FFB{svc: svc, params: params}
}
func (f *FFB) Activate() {
	for i := 0; i < 1; i++ {
		if !f.started[i] {
			if err := f.svc.StartVibration(i); err == nil {
				f.started[i] = true
			} else {
				log.Printf("failed to start vibration %d: %v", i, err)
			}
		}
	}
	f.active = true
}

func (f *FFB) Deactivate() {
	if f.active {
		if err := f.svc.StopAll(); err != nil {
			log.Printf("failed to stop all vibration: %v", err)
		}
		for i := 0; i < 1; i++ {
			if f.started[i] {
				if err := f.svc.StopVibration(i); err == nil {
					f.started[i] = false
				} else {
					log.Printf("failed to start vibration %d: %v", i, err)
				}
			}
		}
	}
	f.active = false
}

func (f *FFB) Update() error {
	if !f.active {
		return nil
	}
	for i := 0; i < 1; i++ {
		if err := f.svc.SetVibration(i, &f.params[i]); err != nil {
			log.Printf("failed to set vibration %d: %v", i, err)
		}
	}
	return nil
}

func (f *FFB) SetVibration(index int, freq, gain float32) error {
	if index < 0 || index >= 4 {
		return fmt.Errorf("invalid index: %d", index)
	}
	if gain < 0 || gain > 1 {
		return fmt.Errorf("invalid gain: %f", gain)
	}
	param := f.params[index]
	param.Frequency = int32(freq * float32(q16.Scale))
	param.Gain = int32(gain * float32(q16.Scale))
	f.params[index] = param
	return nil
}

type State struct {
	ffb              *FFB
	file             *os.File
	recorded         int
	staticInfo       *telemetry.StaticInfo
	graphics         *telemetry.Graphics
	physics          *telemetry.Physics
	startTraveled    float32
	distanceTraveled float32
	trackLength      float32
	activeTime       time.Time
	lastGraphicsTime time.Time
}

func NewState(ffb *FFB) *State {
	return &State{ffb: ffb}
}

func (s *State) Start() error {
	if s.staticInfo == nil {
		return fmt.Errorf("invalid static info")
	}
	trackDir := s.Dir(s.staticInfo)
	if trackDir == "" {
		return fmt.Errorf("invalid static info")
	}
	if err := os.MkdirAll(trackDir, 0755); err != nil {
		return err
	}
	fpath := filepath.Join(trackDir, "current.jsonl")
	fp, err := os.Create(fpath)
	if err != nil {
		return err
	}
	s.file = fp
	log.Println("Recording Start ==================================")
	//b, _ := json.MarshalIndent(s.staticInfo, "", "  ")
	//log.Printf("staticInfo: %s", string(b))
	log.Println("CarModelString:", s.staticInfo.CarModelString())
	if s.ffb != nil {
		s.ffb.Activate()
	}
	return nil
}

func (s *State) Stop() error {
	if s.file == nil {
		return nil
	}
	log.Println("Recording Stop ===================================")
	lastOutput := s.file.Name()
	s.file.Close()
	next := filepath.Join(filepath.Dir(lastOutput), fmt.Sprintf("telemetry-%s.jsonl", time.Now().Format(TimeStamp)))
	if err := os.Rename(lastOutput, next); err != nil {
		return fmt.Errorf("failed to rename output file: %w", err)
	}
	s.file = nil
	s.staticInfo = nil
	s.graphics = nil
	s.physics = nil
	s.trackLength = 0
	s.startTraveled = 0
	s.distanceTraveled = 0
	s.activeTime = time.Time{}
	if s.ffb != nil {
		s.ffb.Deactivate()
	}
	return nil
}

func (s *State) IsActive() bool {
	return time.Since(s.activeTime) > 1*time.Second
}

func (s *State) IsStopped() bool {
	return time.Since(s.activeTime) > 5*time.Second
}

func (s *State) Dir(staticInfo *telemetry.StaticInfo) string {
	carModel := staticInfo.CarModelString()
	length := staticInfo.TrackSplineLength
	if length == 0 || carModel == "" {
		return ""
	}
	return filepath.Join(userDir, fmt.Sprintf("%f", length), carModel)
}

func (s *State) Update() error {
	modified := false
	record := telemetry.Telemetry{}
	staticInfo, err := getStaticInfo()
	if err != nil {
		s.Stop()
		return err
	}
	courceChange := false
	if staticInfo != nil {
		valid := staticInfo.TrackSplineLength > 0 && len(staticInfo.CarModelString()) > 0
		if valid {
			if s.staticInfo == nil {
				log.Println("Initializing Course")
				courceChange = true
			} else if s.staticInfo.TrackSplineLength != staticInfo.TrackSplineLength {
				log.Printf("Course Change Detected - TrackSplineLength: %f -> %f", s.staticInfo.TrackSplineLength, staticInfo.TrackSplineLength)
				courceChange = true
			} else if s.staticInfo.CarModelString() != staticInfo.CarModelString() {
				log.Printf("Course Change Detected - CarModelString: %s -> %s", s.staticInfo.CarModelString(), staticInfo.CarModelString())
				courceChange = true
			}
			if courceChange {
				if err := s.Stop(); err != nil {
					log.Println(err)
				}
				s.staticInfo = staticInfo
				log.Print(s.staticInfo)
			}
		}
	}
	if s.staticInfo == nil {
		return nil
	}
	graphics, err := getGraphics()
	if err != nil {
		s.Stop()
		return err
	}
	if s.graphics == nil {
		s.graphics = graphics
	}
	if s.graphics.PacketId != graphics.PacketId {
		record.Graphics = graphics
		s.graphics = graphics
		if s.startTraveled == 0 {
			s.startTraveled = graphics.DistanceTraveled
		}
		restart := s.distanceTraveled > s.startTraveled+100
		restart = restart && graphics.DistanceTraveled < s.startTraveled+100
		if restart {
			log.Println("Restart Detected")
			if err := s.Stop(); err != nil {
				log.Println(err)
			}
			s.startTraveled = graphics.DistanceTraveled
			return nil
		}
		s.distanceTraveled = graphics.DistanceTraveled
		if s.lastGraphicsTime.IsZero() || time.Since(s.lastGraphicsTime) > 3*time.Second {
			s.lastGraphicsTime = time.Now()
			//b, _ := json.MarshalIndent(graphics, "", "  ")
			//log.Printf("graphics: %s", string(b))
			log.Println("DistanceTraveled:", graphics.DistanceTraveled, "/", s.staticInfo.TrackSplineLength)
			log.Println("PlayerCarCoordinates:", graphics.PlayerCarCoordinates())
			if s.physics != nil {
				log.Printf("physics: %.1f %.1f %.1f %.1f %d %.1f %d, slip:%v",
					s.physics.Gas, s.physics.Brake, s.physics.Clutch, s.physics.SteerAngle, s.physics.Gear,
					s.physics.SpeedKmh, s.physics.Rpms, s.physics.SlipRatio)
			}
		}
		modified = true
	}
	physics, err := getPhysics()
	if err != nil {
		s.Stop()
		return err
	}
	if s.physics == nil {
		s.physics = physics
	}
	active := s.physics.PacketId != physics.PacketId
	if active {
		if physics.CurrentMaxRpm > 0 {
			record.Physics = physics
			s.physics = physics
			modified = true
		}
		slip := float32(math.Abs(float64(physics.SlipRatio[0] / 40)))
		slip += float32(math.Abs(float64(physics.SlipRatio[1] / 40)))
		slip += float32(math.Abs(float64(physics.SlipRatio[2] / 120)))
		slip += float32(math.Abs(float64(physics.SlipRatio[3] / 120)))
		if slip > 0.03 {
			slip = 0.03
		}
		freq := float32(10 + physics.SpeedKmh*0.5)
		if freq > 50 {
			freq = 50
		}
		slip = slip * freq / 50
		if s.ffb != nil {
			s.ffb.SetVibration(0, freq, slip)
		}
	}
	if s.file == nil && modified {
		if err := s.Start(); err != nil {
			return err
		}
		record.StaticInfo = s.staticInfo
		modified = true
	}
	if modified {
		if s.file != nil {
			b, err := json.Marshal(&record)
			if err != nil {
				return err
			}
			fmt.Fprintln(s.file, string(b))
		}
	}
	if modified || active {
		s.activeTime = time.Now()
	}
	if s.IsStopped() {
		if err := s.Stop(); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	conn, err := serial.Open("COM3", &serial.Mode{
		BaudRate: 115200 * 8,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	ep := irpc.NewEndpoint(conn)
	svc, err := service.NewServiceIrpcClient(ep)
	if err != nil {
		log.Fatal(err)
	}
	ffb := NewFFB(svc)
	go func() {
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		for range tick.C {
			if err := ffb.Update(); err != nil {
				log.Print(err)
			}
		}
	}()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	state := NewState(ffb)
	for range tick.C {
		if err := state.Update(); err != nil {
			log.Print(err)
			time.Sleep(3 * time.Second)
			continue
		}
	}
}
