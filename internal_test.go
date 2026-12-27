package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Run the actual entry point once in this process so go test can measure it.
// The other CLI tests launch independent binaries with their own flag state.
func TestMainFileConversion(t *testing.T) { //nolint:paralleltest // Replaces os.Args.
	dir := t.TempDir()
	input := filepath.Join(dir, "source data.tsv")
	output := filepath.Join(dir, "converted table.md")

	if err := os.WriteFile(input, []byte("Key\tValue\r\nA\t42\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	args := os.Args

	t.Cleanup(func() { os.Args = args })

	os.Args = []string{"tabtomd", "--input", input, "--output", output}

	main()

	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	const want = "| Key | Value |\n| --- | ----- |\n| A   | 42    |"

	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
