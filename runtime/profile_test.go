package runtime

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartProfilesWithoutEnvIsNoOp(t *testing.T) {
	clearProfileEnv(t)
	dir := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	StartProfiles()
	StopProfiles()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("no-profile run created files: %v", entries)
	}
}

func TestStartProfilesWritesCPUAndHeap(t *testing.T) {
	clearProfileEnv(t)
	dir := filepath.Join(t.TempDir(), "profiles", "nested")
	cpuPath := filepath.Join(dir, "cpu.pprof")
	heapPath := filepath.Join(dir, "heap.pprof")
	t.Setenv("FLAG_CPU_PROFILE", cpuPath)
	t.Setenv("FLAG_MEM_PROFILE", heapPath)

	StartProfiles()
	defer StopProfiles()
	sum := 0
	for i := 0; i < 2_000_000; i++ {
		sum += i
	}
	_ = sum
	StopProfiles()

	for _, path := range []string{cpuPath, heapPath} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if len(data) < 2 || data[0] != 0x1f || data[1] != 0x8b {
			t.Fatalf("%s is not gzip-encoded: %x", path, data[:min(2, len(data))])
		}
	}
	StopProfiles()
}

func clearProfileEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"FLAG_CPU_PROFILE",
		"FLAG_MEM_PROFILE",
		"FLAG_ALLOC_PROFILE",
		"FLAG_BLOCK_PROFILE",
		"FLAG_MUTEX_PROFILE",
		"FLAG_TRACE",
		"FLAG_PROFILE_HTTP",
		"FLAG_BLOCK_RATE",
		"FLAG_MUTEX_FRACTION",
	} {
		t.Setenv(name, "")
	}
}
