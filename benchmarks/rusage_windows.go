//go:build windows

package benchmarks

import (
	"math"
	"os/exec"
	"syscall"
	"unsafe"
)

type processMemoryCounters struct {
	cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

var (
	modpsapi                 = syscall.NewLazyDLL("psapi.dll")
	procGetProcessMemoryInfo = modpsapi.NewProc("GetProcessMemoryInfo")

	openProcessFn = syscall.OpenProcess
	getProcMemFn  = func(h syscall.Handle, mem *processMemoryCounters) uintptr {
		r1, _, _ := procGetProcessMemoryInfo.Call(
			uintptr(h),
			uintptr(unsafe.Pointer(mem)), // #nosec G103 -- Win32 GetProcessMemoryInfo expects a pointer to PROCESS_MEMORY_COUNTERS
			uintptr(mem.cb),
		)
		return r1
	}
)

func runAndMeasureRSS(cmd *exec.Cmd) (int64, error) {
	if err := cmd.Start(); err != nil {
		return 0, err
	}

	var h syscall.Handle
	var openErr error
	pid := cmd.Process.Pid
	if pid > 0 && pid <= math.MaxUint32 {
		const processQueryLimitedInformation = 0x1000
		h, openErr = openProcessFn(processQueryLimitedInformation, false, uint32(pid))
		if openErr == nil {
			defer func() { _ = syscall.CloseHandle(h) }()
		}
	}

	waitErr := cmd.Wait()
	if openErr != nil || h == 0 {
		return 0, waitErr
	}

	var mem processMemoryCounters
	mem.cb = uint32(unsafe.Sizeof(mem))
	if getProcMemFn(h, &mem) == 0 {
		return 0, waitErr
	}
	if mem.PeakWorkingSetSize > math.MaxInt64 {
		return math.MaxInt64, waitErr
	}
	return int64(mem.PeakWorkingSetSize), waitErr
}
