package tabto_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/pierow2k/tabtomd/internal/tabto"
)

// FuzzRenderers checks both formats against the input's tab and line counts.
func FuzzRenderers(f *testing.F) {
	for _, seed := range []string{
		"", " \n\t\n", "a\tb\nc", "a\nb\tc", "\tName\t\r\n\tA\t\r\n",
		"X\tY\n\nA\tB", "X\tY\n\t\t\nA\tB", "<tr>\t&\n0\t</td>", "\xff\t|",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		// A wide header followed by many blank lines expands into a rectangle.
		const maxBytes, maxDelimiters = 4096, 128
		if len(input) > maxBytes || strings.Count(input, "\n")+strings.Count(input, "\t") > maxDelimiters {
			t.Skip()
		}

		rows, cols, valid := tableShape(input)
		markdown, mdErr := tabto.Markdown(input)
		html, htmlErr := tabto.HTML(input)

		if !valid {
			checkRejected(t, markdown, mdErr)
			checkRejected(t, html, htmlErr)

			return
		}

		if mdErr != nil || htmlErr != nil {
			t.Fatalf("valid table rejected: Markdown %v, HTML %v", mdErr, htmlErr)
		}

		checkDimensions(t, rows, cols, markdown, html)
	})
}

func checkRejected(t *testing.T, output string, err error) {
	t.Helper()

	if !errors.Is(err, tabto.ErrInconsistentColumnCount) || output != "" {
		t.Fatalf("expected a column count error without partial output, got %q (%v)", output, err)
	}
}

func checkDimensions(t *testing.T, rows, cols int, markdown, html string) {
	t.Helper()

	if rows == 0 {
		if markdown != "" || html != "" {
			t.Fatalf("blank input produced %q and %q", markdown, html)
		}

		return
	}

	// Markdown adds one separator line and has no final newline.
	if strings.Count(markdown, "\n") != rows || strings.HasSuffix(markdown, "\n") {
		t.Fatalf("wrong Markdown shape for %d rows: %q", rows, markdown)
	}

	if strings.Count(html, "</tr>") != rows || strings.Count(html, "</th>") != cols ||
		strings.Count(html, "</td>") != (rows-1)*cols {
		t.Fatalf("wrong HTML shape for %d rows and %d columns: %q", rows, cols, html)
	}
}

// tableShape counts delimiters without splitting fields or using the TSV parser.
// Ignore exterior whitespace lines. Interior blank lines are padded, but tabs
// inside them still specify an explicit number of fields.
func tableShape(input string) (int, int, bool) {
	lines := strings.Split(input, "\n")
	first, last := -1, -1

	for index, line := range lines {
		if strings.TrimSpace(line) != "" {
			if first == -1 {
				first = index
			}

			last = index
		}
	}

	if first == -1 {
		return 0, 0, true
	}

	cols := strings.Count(lines[first], "\t") + 1

	for _, line := range lines[first : last+1] {
		if !strings.Contains(line, "\t") && strings.TrimSpace(line) == "" {
			continue
		}

		if strings.Count(line, "\t")+1 != cols {
			return 0, 0, false
		}
	}

	return last - first + 1, cols, true
}
