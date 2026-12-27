package main_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	inputTSV      = "input.tsv"
	outputMD      = "output.md"
	clipboardFile = "clipboard.txt"
	sampleTSV     = "Name\tID\nA|B\t1\n"
	aligned       = "| Name | ID  |\n| ---- | --- |\n| A\\|B | 1   |"
	compact       = "| Name | ID |\n| --- | --- |\n| A\\|B | 1 |"
)

func writeFixture(t *testing.T, path, data string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFixture(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// Give each process a private working directory and clipboard. The clipboard
// library invokes pbpaste/pbcopy on macOS and xclip on Linux.
func cliCommand(t *testing.T, binary, dir string, args ...string) *exec.Cmd {
	t.Helper()

	command := exec.CommandContext(t.Context(), binary, args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "PATH="+dir)

	return command
}

func installClipboard(t *testing.T, dir string) {
	t.Helper()

	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("clipboard stubs require macOS or Linux")
	}

	const script = `#!/bin/sh
case "$0:$1" in
  *pbpaste:*|*xclip:-out) /bin/cat clipboard.txt ;;
  *pbcopy:*|*xclip:-in) /bin/cat > clipboard.txt ;;
  *) exit 1 ;;
esac
`

	for _, name := range []string{"pbpaste", "pbcopy", "xclip"} {
		path := filepath.Join(dir, name)
		writeFixture(t, path, script)

		if err := os.Chmod(path, 0o700); err != nil { //nolint:gosec // Private executable clipboard stub.
			t.Fatal(err)
		}
	}

	writeFixture(t, filepath.Join(dir, clipboardFile), sampleTSV)
}

func TestCLI(t *testing.T) {
	t.Parallel()

	binary := filepath.Join(t.TempDir(), "tabtomd")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building CLI: %v\n%s", err, out)
	}

	t.Run("documented examples", func(t *testing.T) {
		t.Parallel()
		testExamples(t, binary)
	})
	t.Run("conversions", func(t *testing.T) {
		t.Parallel()
		testConversions(t, binary)
	})
	t.Run("failed stdout", func(t *testing.T) {
		t.Parallel()
		testFailedStdout(t, binary)
	})
	t.Run("invalid arguments", func(t *testing.T) {
		t.Parallel()
		testInvalidArguments(t, binary)
	})
}

func testConversions(t *testing.T, binary string) {
	t.Helper()

	tests := []struct {
		name              string
		args              []string
		input, want, dest string
	}{
		{"aligned", []string{"-i", inputTSV}, sampleTSV, aligned + "\n", ""},
		{"compact", []string{"-i", inputTSV, "-n"}, sampleTSV, compact + "\n", ""},
		{"file", []string{"--input", inputTSV, "--output", outputMD, "-q"}, sampleTSV, aligned, outputMD},
		{
			"pipes in every row",
			[]string{"-i", inputTSV},
			"A|B\tID\nC|D\t1",
			"| A\\|B | ID  |\n| ---- | --- |\n| C\\|D | 1   |\n", "",
		},
		{
			"wide values and mixed display widths",
			[]string{"-i", inputTSV},
			"City\tNote\n\u6771\u4eac\t" + strings.Repeat("x", 70),
			"| City | Note" + strings.Repeat(" ", 46) + " |\n" +
				"| ---- | " + strings.Repeat("-", 50) + " |\n" +
				"| \u6771\u4eac | " + strings.Repeat("x", 70) + " |\n", "",
		},
		{"clipboard input", nil, "", aligned + "\n", ""},
		{"clipboard output", []string{"-i", inputTSV, "--paste", "--quiet"}, sampleTSV, aligned, clipboardFile},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if testCase.input == "" || testCase.dest == clipboardFile {
				installClipboard(t, dir)
			}

			writeFixture(t, filepath.Join(dir, inputTSV), testCase.input)

			out, err := cliCommand(t, binary, dir, testCase.args...).CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}

			got := string(out)
			if testCase.dest != "" {
				if got != "" {
					t.Errorf("unexpected output in quiet mode: %q", got)
				}

				got = readFixture(t, filepath.Join(dir, testCase.dest))
			}

			if got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func testInvalidArguments(t *testing.T, binary string) {
	t.Helper()

	dir := t.TempDir()
	installClipboard(t, dir)
	writeFixture(t, filepath.Join(dir, inputTSV), sampleTSV)
	dest := filepath.Join(dir, outputMD)
	writeFixture(t, dest, "keep")

	for _, args := range [][]string{
		{inputTSV, "-o", outputMD},
		{"file", inputTSV, "-o", outputMD},
		{"-i", inputTSV, "extra", "-o", outputMD},
		{"-i", inputTSV, "-o", outputMD, "-p"},
	} {
		command := cliCommand(t, binary, dir, args...)

		out, err := command.CombinedOutput()
		if err == nil || command.ProcessState == nil || command.ProcessState.ExitCode() != 1 {
			t.Errorf("expected exit 1 for %v, got %v: %s", args, err, out)
		}

		if got := readFixture(t, dest); got != "keep" {
			t.Fatalf("invalid arguments %v overwrote output: %q", args, got)
		}
	}
}

func testFailedStdout(t *testing.T, binary string) {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, inputTSV)
	writeFixture(t, path, sampleTSV)

	readOnly, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close() //nolint:errcheck // Read-only test fixture.

	var stderr bytes.Buffer

	command := cliCommand(t, binary, dir, "-i", inputTSV, "--quiet")
	command.Stdout = readOnly
	command.Stderr = &stderr

	if err := command.Run(); err == nil || command.ProcessState == nil || command.ProcessState.ExitCode() != 1 {
		t.Fatalf("expected exit 1 for failed stdout, got %v: %s", err, stderr.String())
	}

	if !strings.Contains(stderr.String(), "failed to write Markdown to stdout") {
		t.Errorf("unexpected diagnostic: %s", stderr.String())
	}
}

// The examples use simple whitespace-separated arguments. Run them directly,
// without passing documentation through a shell.
func testExamples(t *testing.T, binary string) {
	t.Helper()

	for _, path := range []string{
		"README.md", "doc/tabtomd.1.md", "site/content/docs/file_examples.md",
		"site/content/docs/paste_examples.md", "site/content/docs/help_examples.md",
	} {
		dir := t.TempDir()
		installClipboard(t, dir)

		for _, name := range []string{"tsv_file.txt", "characters.tsv"} {
			writeFixture(t, filepath.Join(dir, name), sampleTSV)
		}

		count := 0

		for line := range strings.Lines(readFixture(t, path)) {
			line = strings.TrimSpace(line)
			if line == "tabtomd [flags]" {
				continue
			}

			fields := strings.Fields(strings.TrimPrefix(line, "$ "))
			if len(fields) == 0 || fields[0] != "tabtomd" {
				continue
			}

			count++

			if out, err := cliCommand(t, binary, dir, fields[1:]...).CombinedOutput(); err != nil {
				t.Errorf("%s: %s failed: %v\n%s", path, line, err, out)
			}
		}

		if count == 0 {
			t.Errorf("no CLI examples found in %s", path)
		}
	}
}
