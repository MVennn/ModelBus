package winproc

import (
	"bytes"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMergeEnvOverridesAndKeepsInherited(t *testing.T) {
	got := mergeEnv([]string{"KEEP=1", "WB2A_NO_BROWSER="}, map[string]string{"WB2A_NO_BROWSER": "1"})
	want := []string{"KEEP=1", "WB2A_NO_BROWSER=1"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("mergeEnv = %q, want %q", got, want)
	}
}

func TestMergeEnvWindowsNamesAreCaseInsensitive(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows environment names are case-insensitive")
	}
	got := mergeEnv([]string{"Path=C:\\old"}, map[string]string{"PATH": "C:\\new"})
	if strings.Join(got, "\n") != "PATH=C:\\new" {
		t.Fatalf("mergeEnv = %q, want only the case-insensitive override", got)
	}
}

func TestStartAppliesEnvOverridesAndKeepsInherited(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("uses cmd.exe to print environment values")
	}
	t.Setenv("ZGATE_WINPROC_KEEP", "kept")
	t.Setenv("ZGATE_WINPROC_CHANGE", "parent")
	var stdout, stderr bytes.Buffer
	p, err := Start(os.Getenv("ComSpec"), []string{"/d", "/c", "echo %ZGATE_WINPROC_KEEP%:%ZGATE_WINPROC_CHANGE%"}, t.TempDir(), map[string]string{"ZGATE_WINPROC_CHANGE": "child"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	select {
	case <-p.Done():
	case <-time.After(5 * time.Second):
		_ = p.Kill()
		p.Release()
		t.Fatal("child did not exit")
	}
	waitErr := p.Err()
	p.Release()
	if waitErr != nil {
		t.Fatalf("child failed: %v (stderr=%q)", waitErr, stderr.String())
	}
	if got, want := strings.TrimSpace(stdout.String()), "kept:child"; got != want {
		t.Fatalf("child environment output = %q, want %q", got, want)
	}
}
