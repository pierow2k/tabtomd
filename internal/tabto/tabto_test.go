// Package tabto_test provides black-box tests and testable examples for
// the public API of the tabto package.
//
//nolint:funlen, goconst
package tabto_test

import (
	"errors"
	"testing"

	"github.com/pierow2k/tabtomd/internal/tabto"
)

func TestMarkdown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want string
	}{
		{
			name: "normal table",
			text: "Name\tAge\tCity\nAlice\t30\tNew York\nBob\t25\tLos Angeles",
			want: `| Name | Age | City |
| --- | --- | --- |
| Alice | 30 | New York |
| Bob | 25 | Los Angeles |`,
		},
		{
			name: "empty input",
			text: "",
			want: "",
		},
		{
			name: "special characters",
			text: "Name|Pipe\tAge\tCity\nAlice|test\t30\tNew York\nBob\\back\t25\tLos Angeles",
			want: `| Name\|Pipe | Age | City |
| --- | --- | --- |
| Alice\|test | 30 | New York |
| Bob\back | 25 | Los Angeles |`,
		},
		{
			name: "single row",
			text: "Header1\tHeader2\tHeader3",
			want: "| Header1 | Header2 | Header3 |\n| --- | --- | --- |",
		},
		{
			name: "empty first and last fields with CRLF",
			text: "\tName\t\r\n\tAlice\t\r\n",
			want: "|  | Name |  |\n| --- | --- | --- |\n|  | Alice |  |",
		},
		{
			name: "whitespace only",
			text: " \r\n\t\r\n",
			want: "",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result, err := tabto.Markdown(testCase.text)
			if err != nil {
				t.Fatal(err)
			}

			if result != testCase.want {
				t.Errorf("Markdown() = %q, want %q", result, testCase.want)
			}
		})
	}
}

func TestHTML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		text    string
		want    string
		wantErr bool
	}{
		{
			name:    "normal table",
			text:    "Name\tAge\tCity\nAlice\t30\tNew York\nBob\t25\tLos Angeles",
			wantErr: false,
			want: `<table class="go-pretty-table">
  <thead>
  <tr>
    <th>Name</th>
    <th>Age</th>
    <th>City</th>
  </tr>
  </thead>
  <tbody>
  <tr>
    <td>Alice</td>
    <td>30</td>
    <td>New York</td>
  </tr>
  <tr>
    <td>Bob</td>
    <td>25</td>
    <td>Los Angeles</td>
  </tr>
  </tbody>
</table>
`,
		},
		{
			name:    "empty input",
			text:    "",
			wantErr: false,
			want:    "",
		},
		{
			name:    "special characters",
			text:    "Name|Pipe\tAge\tCity\nAlice|test\t30\tNew York\nBob\\back\t25\tLos Angeles",
			wantErr: false,
			want: `<table class="go-pretty-table">
  <thead>
  <tr>
    <th>Name|Pipe</th>
    <th>Age</th>
    <th>City</th>
  </tr>
  </thead>
  <tbody>
  <tr>
    <td>Alice|test</td>
    <td>30</td>
    <td>New York</td>
  </tr>
  <tr>
    <td>Bob\back</td>
    <td>25</td>
    <td>Los Angeles</td>
  </tr>
  </tbody>
</table>
`, // Should escape the pipe
		},
		{
			name:    "single row",
			text:    "Header1\tHeader2\tHeader3",
			wantErr: false,
			want: `<table class="go-pretty-table">
  <thead>
  <tr>
    <th>Header1</th>
    <th>Header2</th>
    <th>Header3</th>
  </tr>
  </thead>
</table>
`,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := tabto.HTML(testCase.text)
			if gotErr != nil {
				if !testCase.wantErr {
					t.Errorf("HTML() failed: %v", gotErr)
				}

				return
			}

			if testCase.wantErr {
				t.Fatal("HTML() succeeded unexpectedly")
			}

			if !testCase.wantErr && got != testCase.want {
				t.Errorf(
					"HTML() result does not contain expected text:\ngot:\n'%s'\nexpected:\n'%s'",
					got,
					testCase.want)
			}
		})
	}
}

func TestMarkdownBackslashesBeforePipes(t *testing.T) {
	t.Parallel()

	got, err := tabto.Markdown("A\\|B\tC\nD\\\\|E\tF")
	if err != nil {
		t.Fatal(err)
	}

	want := `| A\\\|B | C |
| --- | --- |
| D\\\\\|E | F |`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderersRejectInconsistentColumns(t *testing.T) {
	t.Parallel()

	for name, render := range map[string]func(string) (string, error){
		"Markdown": tabto.Markdown,
		"HTML":     tabto.HTML,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := render("Name\tID\nAlice\t1\nBob")
			if !errors.Is(err, tabto.ErrInconsistentColumnCount) || got != "" {
				t.Errorf("expected a column count error and no partial table, got %q, %v", got, err)
			}
		})
	}
}
