package cmd_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pierow2k/tabtomd/cmd"
)

const hasUnixPermissions = runtime.GOOS != "windows"

func TestFileOutput(t *testing.T) {
	t.Parallel()

	process := command(t, "-i", "input.tsv", "-o", "table.md")
	writeFile(t, filepath.Join(process.Dir, "input.tsv"), "ID\tX\n1\t2")

	var stderr bytes.Buffer

	process.Stderr = &stderr

	stdout, err := process.Output()
	if err != nil {
		t.Fatalf("conversion failed: %v, stderr %s", err, &stderr)
	}

	if len(stdout) != 0 || !strings.Contains(stderr.String(), "successfully written to table.md") {
		t.Errorf("unexpected stdout %q or stderr %q", stdout, stderr.String())
	}

	path := filepath.Join(process.Dir, "table.md")

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	const want = "| ID  | X   |\n| --- | --- |\n| 1   | 2   |"

	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if hasUnixPermissions && info.Mode().Perm()&0o077 != 0 {
		t.Errorf("new file is accessible to other users: %v", info.Mode())
	}
}

func TestWriteMDPreservesPermissionsOnOverwrite(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "existing.md")
	writeFile(t, path, "a much longer previous table")

	if hasUnixPermissions {
		if err := os.Chmod(path, 0o640); err != nil { //nolint:gosec // Verify an existing group read bit survives.
			t.Fatal(err)
		}
	}

	if err := cmd.WriteMD(path, "short"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil || string(got) != "short" {
		t.Errorf("expected truncated file, got %q, error %v", got, err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if hasUnixPermissions && info.Mode().Perm() != 0o640 {
		t.Errorf("overwrite changed permissions to %v", info.Mode())
	}
}

func TestOutputDirectoryMissing(t *testing.T) {
	t.Parallel()

	process := command(t, "-i", "input.tsv", "-o", "missing/table.md")
	writeFile(t, filepath.Join(process.Dir, "input.tsv"), "ID\tX\n1\t2")
	requireFailure(t, process, "failed to write to file")

	path := filepath.Join(process.Dir, "missing", "table.md")
	if err := cmd.WriteMD(path, "data"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected wrapped missing path error, got %v", err)
	}
}

func TestStdoutCompactTable(t *testing.T) {
	t.Parallel()

	process := command(t, "-q", "-n", "-i", "data.tsv")
	writeFile(t, filepath.Join(process.Dir, "data.tsv"), "ID\tNote\n1\t\n\n2\tA|B\n")

	got, err := process.CombinedOutput()
	if err != nil {
		t.Fatalf("compact conversion: %v: %s", err, got)
	}

	const want = "| ID | Note |\n| --- | --- |\n| 1 |  |\n|  |  |\n| 2 | A\\|B |\n"

	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStdoutWriteFailure(t *testing.T) {
	t.Parallel()

	process := command(t, "-q", "-i", "data.tsv")
	path := filepath.Join(process.Dir, "data.tsv")
	writeFile(t, path, "ID\tNote")

	readOnly, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close() //nolint:errcheck // Read-only fixture.

	process.Stdout = readOnly
	requireFailure(t, process, "failed to write Markdown to stdout")
}
