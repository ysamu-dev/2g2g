//go:build windows

package benchmarks

import (
	"errors"
	"math"
	"os/exec"
	"syscall"
	"testing"
)

func TestRunAndMeasureRSS_Windows_FullCoverage(t *testing.T) {
	// 1. Cas nominal réel : commande valide -> RSS > 0
	rss, err := runAndMeasureRSS(exec.Command("cmd", "/c", "echo", "ok"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rss <= 0 {
		t.Errorf("expected positive RSS, got %d", rss)
	}

	// 2. Cas erreur cmd.Start() : binaire inexistant
	if _, err := runAndMeasureRSS(exec.Command("non-existent-binary-2g2g")); err == nil {
		t.Error("expected error when Start() fails")
	}

	// 3. Cas erreur openProcessFn != nil
	origOpen := openProcessFn
	openProcessFn = func(da uint32, ih bool, pid uint32) (syscall.Handle, error) {
		return 0, errors.New("access denied")
	}
	rss, err = runAndMeasureRSS(exec.Command("cmd", "/c", "echo", "ok"))
	openProcessFn = origOpen
	if err != nil || rss != 0 {
		t.Errorf("expected (0, nil) on OpenProcess error, got (%d, %v)", rss, err)
	}

	// 4. Cas erreur getProcMemFn == 0
	origMem := getProcMemFn
	getProcMemFn = func(h syscall.Handle, mem *processMemoryCounters) uintptr {
		return 0
	}
	rss, err = runAndMeasureRSS(exec.Command("cmd", "/c", "echo", "ok"))
	getProcMemFn = origMem
	if err != nil || rss != 0 {
		t.Errorf("expected (0, nil) when GetProcessMemoryInfo returns 0, got (%d, %v)", rss, err)
	}

	// 5. Cas saturation PeakWorkingSetSize > math.MaxInt64
	origMem = getProcMemFn
	getProcMemFn = func(h syscall.Handle, mem *processMemoryCounters) uintptr {
		mem.PeakWorkingSetSize = ^uintptr(0)
		return 1
	}
	rss, err = runAndMeasureRSS(exec.Command("cmd", "/c", "echo", "ok"))
	getProcMemFn = origMem
	if err != nil || rss != math.MaxInt64 {
		t.Errorf("expected MaxInt64 on overflow, got (%d, %v)", rss, err)
	}
}
