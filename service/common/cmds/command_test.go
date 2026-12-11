package cmds

import (
	"io"
	"os"
	"testing"
)

func TestExecCommandWithInput(t *testing.T) {
	output := t.TempDir() + string(os.PathSeparator) + "stdin"
	t.Setenv("V2RAYA_TEST_STDIN_OUTPUT", output)
	err := ExecCommandWithInput(os.Args[0], []string{"-test.run=^TestExecCommandWithInputHelper$"}, "payload\n")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "payload\n" {
		t.Fatalf("stdin payload = %q, want payload with its newline", got)
	}
}

func TestExecCommandWithInputHelper(t *testing.T) {
	output := os.Getenv("V2RAYA_TEST_STDIN_OUTPUT")
	if output == "" {
		return
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, input, 0600); err != nil {
		t.Fatal(err)
	}
}
