//go:build windows

package embedding

import (
	"log"
	"sync"
	"syscall"
	"unsafe"
)

type dxgiGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// DXGI_ADAPTER_DESC1 matches the Windows SDK layout on 64-bit and 32-bit targets.
type dxgiAdapterDesc1 struct {
	Description           [128]uint16
	VendorId              uint32
	DeviceId              uint32
	SubSysId              uint32
	Revision              uint32
	DedicatedVideoMemory  uintptr
	DedicatedSystemMemory uintptr
	SharedSystemMemory    uintptr
	AdapterLuid           [2]uint32
	Flags                 uint32
	_pad                  uint32
}

// GPUAdapterInfo describes a detected Windows DXGI adapter.
type GPUAdapterInfo struct {
	Index             int
	Name              string
	DedicatedVRAMMB   int
	SharedSystemMemMB int
	IsSoftware        bool
}

const (
	dxgiErrorNotFound      = 0x887A0002
	dxgiAdapterFlagSoft    = 0x2
	dxgiVtblRelease        = 2
	dxgiVtblEnumAdapters1  = 12
	dxgiVtblAdapterGetDesc = 10
)

var (
	iidIDXGIFactory1 = dxgiGUID{
		Data1: 0x770aae78,
		Data2: 0xf26f,
		Data3: 0x4dba,
		Data4: [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87},
	}

	dxgiDetectOnce   sync.Once
	bestDirectMLInfo GPUAdapterInfo
	hasDXGIAdapter   bool
)

func comVtblFunc(obj uintptr, methodIndex uintptr) uintptr {
	// Derive unsafe.Pointer from &obj so go vet's unsafeptr check accepts
	// dereferencing Windows COM interface pointers returned by syscall.
	vtblPtr := *(*unsafe.Pointer)(*(*unsafe.Pointer)(unsafe.Pointer(&obj)))
	return *(*uintptr)(unsafe.Add(vtblPtr, methodIndex*unsafe.Sizeof(uintptr(0))))
}

// EnumerateDXGIAdapters queries dxgi.dll directly (zero subprocesses, <1ms) to
// list hardware GPU adapters in the exact index order used by DirectML.
func EnumerateDXGIAdapters() ([]GPUAdapterInfo, error) {
	dxgiDLL := syscall.NewLazyDLL("dxgi.dll")
	createFactory1 := dxgiDLL.NewProc("CreateDXGIFactory1")
	if err := createFactory1.Find(); err != nil {
		return nil, err
	}

	var factory uintptr
	hr, _, _ := createFactory1.Call(
		uintptr(unsafe.Pointer(&iidIDXGIFactory1)),
		uintptr(unsafe.Pointer(&factory)),
	)
	if int32(hr) < 0 || factory == 0 {
		return nil, syscall.Errno(hr)
	}
	defer syscall.SyscallN(comVtblFunc(factory, dxgiVtblRelease), factory)

	enumAdapters1 := comVtblFunc(factory, dxgiVtblEnumAdapters1)
	var adapters []GPUAdapterInfo

	for idx := uint32(0); idx < 16; idx++ {
		var adapter uintptr
		hr, _, _ := syscall.SyscallN(enumAdapters1, factory, uintptr(idx), uintptr(unsafe.Pointer(&adapter)))
		if uint32(hr) == dxgiErrorNotFound {
			break
		}
		if int32(hr) < 0 || adapter == 0 {
			break
		}

		var desc dxgiAdapterDesc1
		getDesc1 := comVtblFunc(adapter, dxgiVtblAdapterGetDesc)
		hrDesc, _, _ := syscall.SyscallN(getDesc1, adapter, uintptr(unsafe.Pointer(&desc)))
		syscall.SyscallN(comVtblFunc(adapter, dxgiVtblRelease), adapter)
		if int32(hrDesc) < 0 {
			continue
		}

		adapters = append(adapters, GPUAdapterInfo{
			Index:             int(idx),
			Name:              syscall.UTF16ToString(desc.Description[:]),
			DedicatedVRAMMB:   int(desc.DedicatedVideoMemory / (1024 * 1024)),
			SharedSystemMemMB: int(desc.SharedSystemMemory / (1024 * 1024)),
			IsSoftware:        (desc.Flags & dxgiAdapterFlagSoft) != 0,
		})
	}

	return adapters, nil
}

// DetectBestDirectMLAdapter returns the DXGI adapter with the largest dedicated
// VRAM (skipping software renderers), ensuring dual-GPU laptops pick the discrete
// NVIDIA/AMD GPU instead of an integrated GPU at index 0.
func DetectBestDirectMLAdapter() (GPUAdapterInfo, bool) {
	dxgiDetectOnce.Do(func() {
		adapters, err := EnumerateDXGIAdapters()
		if err != nil || len(adapters) == 0 {
			return
		}

		bestIdx := -1
		for i, a := range adapters {
			if a.IsSoftware {
				continue
			}
			if bestIdx == -1 || a.DedicatedVRAMMB > adapters[bestIdx].DedicatedVRAMMB {
				bestIdx = i
			}
		}

		if bestIdx >= 0 {
			bestDirectMLInfo = adapters[bestIdx]
			hasDXGIAdapter = true
			log.Printf("DXGI: Selected DirectML adapter #%d: %s (%d MB dedicated VRAM)",
				bestDirectMLInfo.Index, bestDirectMLInfo.Name, bestDirectMLInfo.DedicatedVRAMMB)
		}
	})
	return bestDirectMLInfo, hasDXGIAdapter
}

// DetectBestDirectMLDeviceID returns the optimal DirectML adapter index (defaults to 0).
func DetectBestDirectMLDeviceID() int {
	if info, ok := DetectBestDirectMLAdapter(); ok {
		return info.Index
	}
	return 0
}
