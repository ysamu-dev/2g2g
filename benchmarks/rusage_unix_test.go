//go:build !windows

package benchmarks

import (
	"os/exec"
	"testing"
)

func TestRunAndMeasureRSS_Unix_FullCoverage(t *testing.T) {
	if got := extractUnixRSS(nil, "linux"); got != 0 {
		t.Errorf("expected 0 for nil ProcessState, got %d", got)
	}

	cmd := exec.Command("sh", "-c", "echo ok")
	rss, err := runAndMeasureRSS(cmd)
	if err != nil || rss <= 0 {
		t.Fatalf("expected positive RSS, got (%d, %v)", rss, err)
	}

	if gotLinux := extractUnixRSS(cmd.ProcessState, "linux"); gotLinux <= 0 {
		t.Errorf("expected positive Linux RSS, got %d", gotLinux)
	}
	if gotDarwin := extractUnixRSS(cmd.ProcessState, "darwin"); gotDarwin <= 0 {
		t.Errorf("expected positive Darwin RSS, got %d", gotDarwin)
	}
}
