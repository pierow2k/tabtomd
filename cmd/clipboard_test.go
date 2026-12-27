package cmd_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// command restricts PATH to the working directory. Keep the read and write
// files separate so a missing input or unwritable destination fails reliably.
func stubClipboard(t *testing.T, dir string) {
	t.Helper()

	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("clipboard command stubs require macOS or Linux")
	}

	const script = `#!/bin/sh
case "$0:$1" in
  *pbpaste:*|*xclip:-out) /bin/cat clipboard.in ;;
  *pbcopy:*|*xclip:-in) /bin/cat > clipboard.out ;;
  *) exit 1 ;;
esac
`

	for _, name := range []string{"pbpaste", "pbcopy", "xclip"} {
		path := filepath.Join(dir, name)
		writeFile(t, path, script)

		if err := os.Chmod(path, 0o700); err != nil { //nolint:gosec // Executable only by the test user.
			t.Fatal(err)
		}
	}
}

func TestClipboardRoundTrip(t *testing.T) {
	t.Parallel()

	process := command(t, "--paste")
	stubClipboard(t, process.Dir)
	writeFile(t, filepath.Join(process.Dir, "clipboard.in"), "ID\tNote\n1\tA|B\n")

	status, err := process.CombinedOutput()
	if err != nil || !strings.Contains(string(status), "copied to clipboard") {
		t.Fatalf("clipboard conversion: %v, output %q", err, status)
	}

	got, err := os.ReadFile(filepath.Join(process.Dir, "clipboard.out"))
	if err != nil {
		t.Fatal(err)
	}

	const want = "| ID  | Note |\n| --- | ---- |\n| 1   | A\\|B |"

	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestClipboardReadFailure(t *testing.T) {
	t.Parallel()

	process := command(t, "--paste")
	stubClipboard(t, process.Dir)
	dest := filepath.Join(process.Dir, "clipboard.out")
	writeFile(t, dest, "keep")

	requireFailure(t, process, "failed to read from clipboard")

	got, err := os.ReadFile(dest)
	if err != nil || string(got) != "keep" {
		t.Errorf("clipboard changed after read failure: %q, error %v", got, err)
	}
}

func TestClipboardWriteFailure(t *testing.T) {
	t.Parallel()

	process := command(t, "--paste", "--quiet")
	stubClipboard(t, process.Dir)
	writeFile(t, filepath.Join(process.Dir, "clipboard.in"), "ID\tNote")

	if err := os.Mkdir(filepath.Join(process.Dir, "clipboard.out"), 0o700); err != nil {
		t.Fatal(err)
	}

	requireFailure(t, process, "failed to write Markdown to clipboard")
}
