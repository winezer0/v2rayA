package testutil

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// BuildFakeCore compiles the portable core and hook fixture used by process
// lifecycle tests. The fixture is a native executable so tests exercise the
// same exec path on Windows, macOS, and Linux.
func BuildFakeCore(t testing.TB) string {
	t.Helper()

	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not locate the fake core test helper")
	}
	moduleRoot := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	binary := filepath.Join(t.TempDir(), "v2raya-fake-core")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	cmd := exec.Command("go", "build", "-o", binary, "./internal/testdata/fakecore")
	cmd.Dir = moduleRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fake core: %v\n%s", err, output)
	}
	return binary
}
