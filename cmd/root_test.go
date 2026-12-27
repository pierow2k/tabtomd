package cmd_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pierow2k/tabtomd/cmd"
)

// Run Execute in a fresh copy of the instrumented test binary. Each invocation
// has independent Cobra flags and can exit without terminating the test suite.
func TestMain(m *testing.M) {
	if os.Getenv("TABTOMD_TEST_EXECUTE") == "1" {
		cmd.Execute()

		return
	}

	os.Exit(m.Run())
}

func command(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()

	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	process := exec.CommandContext(t.Context(), binary, args...)
	process.Dir = t.TempDir()
	process.Env = append(os.Environ(), "TABTOMD_TEST_EXECUTE=1", "PATH="+process.Dir)

	return process
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func requireFailure(t *testing.T, process *exec.Cmd, diagnostic string) {
	t.Helper()

	var (
		stdout, stderr bytes.Buffer
		exitErr        *exec.ExitError
	)

	if process.Stdout == nil {
		process.Stdout = &stdout
	}

	process.Stderr = &stderr

	err := process.Run()
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit 1, got %v (stderr %q)", err, stderr.String())
	}

	if stdout.Len() != 0 || !strings.Contains(stderr.String(), diagnostic) {
		t.Errorf("expected only a diagnostic containing %q, got stdout %q, stderr %q",
			diagnostic, stdout.String(), stderr.String())
	}
}

func TestFileInputFailures(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, input, diagnostic string
	}{
		{"missing", "", "failed to read file"},
		{"too few fields", "A\tB\n1", "row 2 (expected 2 columns, got 1)"},
		{"too many fields after blank line", "A\tB\n\n1\t2\t3", "row 3 (expected 2 columns, got 3)"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			process := command(t, "-q", "-i", "source.tsv", "-o", "result.md")
			if testCase.input != "" {
				writeFile(t, filepath.Join(process.Dir, "source.tsv"), testCase.input)
			}

			output := filepath.Join(process.Dir, "result.md")
			writeFile(t, output, "keep")

			requireFailure(t, process, testCase.diagnostic)

			got, err := os.ReadFile(output)
			if err != nil || string(got) != "keep" {
				t.Errorf("expected unchanged output, got %q, error %v", got, err)
			}
		})
	}
}

func TestConflictingOutputsBeforeRead(t *testing.T) {
	t.Parallel()

	process := command(t, "-i", "missing.tsv", "--output", "result.md", "--paste")
	requireFailure(t, process, "cannot use --output and --paste together")
}
