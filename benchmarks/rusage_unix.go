//go:build !windows

package benchmarks

import (
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

func runAndMeasureRSS(cmd *exec.Cmd) (int64, error) {
	err := cmd.Run()
	return extractUnixRSS(cmd.ProcessState, runtime.GOOS), err
}

func extractUnixRSS(ps *os.ProcessState, goos string) int64 {
	if ps == nil {
		return 0
	}
	rusage, ok := ps.SysUsage().(*syscall.Rusage)
	if !ok || rusage == nil {
		return 0
	}
	rss := int64(rusage.Maxrss)
	if goos == "linux" {
		rss *= 1024
	}
	return rss
}
