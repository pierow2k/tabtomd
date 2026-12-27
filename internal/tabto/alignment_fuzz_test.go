package tabto_test

import (
	"strings"
	"testing"

	"github.com/pierow2k/tabtomd/internal/mdalign"
	"github.com/pierow2k/tabtomd/internal/tabto"
	"github.com/rivo/uniseg"
)

// FuzzMarkdownAlignment puts arbitrary cell content between two fixed columns.
// This also catches silent column splits when every row contains a pipe.
func FuzzMarkdownAlignment(f *testing.F) {
	for _, seed := range []string{
		"", " ", "|", "a|b", `a\|b`, `a\\|b`, `||\`, "---", "e\u0301", "👩‍💻",
		strings.Repeat("\u754c", 25), strings.Repeat("x", 51),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, cell string) {
		const maxBytes = 4096
		if len(cell) > maxBytes || strings.ContainsAny(cell, "\r\n\t") {
			t.Skip()
		}

		input := "key\t" + cell + "\tend\nrow\t" + cell + "\tval"

		markdown, err := tabto.Markdown(input)
		if err != nil {
			t.Fatal(err)
		}

		rows, err := mdalign.Align(strings.Split(markdown, "\n"))
		if err != nil {
			t.Fatalf("could not align %q: %v", markdown, err)
		}

		const minWidth, maxWidth = 3, 50

		escaped := escapePipes(strings.TrimSpace(cell))
		width := uniseg.StringWidth(escaped)
		padding := min(maxWidth, max(minWidth, width))
		value := escaped + strings.Repeat(" ", max(0, padding-width))

		want := "| key | " + value + " | end |\n| --- | " + strings.Repeat("-", padding) +
			" | --- |\n| row | " + value + " | val |"
		if got := strings.Join(rows, "\n"); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

// Each run of n backslashes before a pipe must become 2n+1 backslashes.
// Build the expectation from the original fields without using the renderer.
func escapePipes(cell string) string {
	parts := strings.Split(cell, "|")
	for index, part := range parts[:len(parts)-1] {
		slashes := len(part) - len(strings.TrimRight(part, `\`))
		parts[index] += strings.Repeat(`\`, slashes)
	}

	return strings.Join(parts, `\|`)
}
