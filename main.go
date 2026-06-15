package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"ac-telemetry/definition"
)

const TimeStamp = "20060102_150405.999"

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procOpenFileMappingW = kernel32.NewProc("OpenFileMappingW")
)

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

func getPhysics() (*definition.Physics, error) {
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
	var dst definition.Physics
	*(*definition.Physics)(unsafe.Pointer(&dst)) = *(*definition.Physics)(unsafe.Pointer(addr))
	return &dst, nil
}

func getGraphics() (*definition.Graphics, error) {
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
	var dst definition.Graphics
	*(*definition.Graphics)(unsafe.Pointer(&dst)) = *(*definition.Graphics)(unsafe.Pointer(addr))
	return &dst, nil
}

func getStaticInfo() (*definition.StaticInfo, error) {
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
	var dst definition.StaticInfo
	*(*definition.StaticInfo)(unsafe.Pointer(&dst)) = *(*definition.StaticInfo)(unsafe.Pointer(addr))
	return &dst, nil
}

func main() {
	conf, err := os.UserConfigDir()
	if err != nil {
		log.Fatal("failed to get user cache dir", "error", err)
	}
	userDir := filepath.Join(conf, "ac-telemetry")
	if err := os.MkdirAll(userDir, 0755); err != nil {
		log.Fatal("failed to create user directory", "error", err)
	}
	tick := time.NewTicker(time.Millisecond)
	lastPhysics := new(definition.Physics)
	lastStaticInfo := new(definition.StaticInfo)
	lastGraphics := new(definition.Graphics)
	lastOutput := ""
	var lastOutputFile *os.File
	waitStop := 0
	for range tick.C {
		physics, err := getPhysics()
		if err != nil {
			log.Print(err)
			time.Sleep(3 * time.Second)
			continue
		}
		graphics, err := getGraphics()
		if err != nil {
			log.Print(err)
			time.Sleep(3 * time.Second)
			continue
		}
		staticInfo, err := getStaticInfo()
		if err != nil {
			log.Print(err)
			time.Sleep(3 * time.Second)
			continue
		}
		if physics.PacketId != lastPhysics.PacketId {
			lastPhysics = physics
			if physics.PacketId%1000 == 0 {
				b, _ := json.Marshal(physics)
				log.Printf("physics: %s", string(b))
			}
			if physics.PacketId > 0 {
				if lastOutputFile == nil && staticInfo.TrackSplineLength > 0 {
					trackDir := filepath.Join(userDir, fmt.Sprintf("%f", staticInfo.TrackSplineLength), staticInfo.CarModelString())
					if err := os.MkdirAll(trackDir, 0755); err != nil {
						log.Fatalln("failed to create track directory:", err)
					}
					lastOutput = filepath.Join(trackDir, "current.json")
					fp, err := os.Create(lastOutput)
					if err != nil {
						log.Fatalln("failed to create output file:", err)
					}
					lastOutputFile = fp
					waitStop = 0
				}
			}
		}
		if graphics.PacketId != lastGraphics.PacketId {
			lastGraphics = graphics
			if graphics.PacketId%60 == 0 {
				b, _ := json.Marshal(graphics)
				log.Printf("graphics: %s", string(b))
				log.Println("DistanceTraveled:", graphics.DistanceTraveled, "/", staticInfo.TrackSplineLength)
				log.Println("PlayerCarCoordinates:", graphics.PlayerCarCoordinates())
			}
			b, err := json.Marshal(&definition.Telemetry{
				Physics:    physics,
				Graphics:   graphics,
				StaticInfo: staticInfo,
			})
			if err != nil {
				log.Fatal("json marshal failed:", err)
			}
			if lastOutputFile != nil {
				fmt.Fprintln(lastOutputFile, string(b))
			}
		} else {
			if waitStop < 100 {
				waitStop++
			} else {
				if lastOutputFile != nil {
					info, err := lastOutputFile.Stat()
					if err != nil {
						log.Fatalln("failed to stat output file:", err)
					}
					empty := info.Size() == 0
					lastOutputFile.Close()
					if empty {
						os.Remove(lastOutput)
					} else {
						next := filepath.Join(filepath.Dir(lastOutput), fmt.Sprintf("telemetry-%s.json", time.Now().Format(TimeStamp)))
						if err := os.Rename(lastOutput, next); err != nil {
							log.Fatalln("failed to rename output file:", err)
						}
					}
				}
				lastOutputFile = nil
				lastOutput = ""
			}
		}
		if staticInfo.CarModelString() != lastStaticInfo.CarModelString() {
			lastStaticInfo = staticInfo
			b, _ := json.Marshal(staticInfo)
			log.Printf("staticInfo: %s", string(b))
			log.Println("CarModelString:", staticInfo.CarModelString())
		}
	}
}
