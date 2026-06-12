package main

import (
	"log"
	"syscall"
	"time"
	"unsafe"

	"ac-telemetry/definition"
)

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
	tick := time.NewTicker(time.Millisecond)
	lastPhysics := new(definition.Physics)
	lastStaticInfo := new(definition.StaticInfo)
	lastGraphics := new(definition.Graphics)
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
				log.Printf("physics: %#v", physics)
			}
		}
		if graphics.PacketId != lastGraphics.PacketId {
			lastGraphics = graphics
			if graphics.PacketId%60 == 0 {
				log.Printf("graphics: %#v", graphics)
				log.Println("CurrentTime:", graphics.ICurrentTime)
				log.Println("DistanceTraveled:", graphics.DistanceTraveled, "/", staticInfo.TrackSplineLength)
				log.Println("PlayerCarCoordinates:", graphics.PlayerCarCoordinates())
			}
		}
		if staticInfo.CarModelString() != lastStaticInfo.CarModelString() {
			lastStaticInfo = staticInfo
			log.Printf("static: %#v", staticInfo)
			log.Println("CarModelString:", staticInfo.CarModelString())
		}
	}
}
