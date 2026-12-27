// Package mdalign_test provides black-box tests and runnable examples for
// the public API of the mdalign package.
//
//nolint:goconst
package mdalign_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pierow2k/tabtomd/internal/mdalign"
)

// TestAlign tests the Align function with various input scenarios.
//
//nolint:funlen,gosmopolitan
func TestAlign(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		rows    []string
		want    []string
		wantErr bool
	}{
		{
			name: "standard table alignment",
			rows: []string{
				"| Name | Age |",
				"|---|---|",
				"| Alice | 25 |",
				"| Bob | 300 |",
			},
			want: []string{
				"| Name  | Age |",
				"| ----- | --- |",
				"| Alice | 25  |",
				"| Bob   | 300 |",
			},
			wantErr: false,
		},
		{
			name: "separator-like rows in the table body",
			rows: []string{
				"| Name | Score |",
				"|---|---|",
				"| - | - |",
				"| A | 1 |",
				"| --- | :---: |",
			},
			want: []string{
				"| Name | Score |",
				"| ---- | ----- |",
				"| -    | -     |",
				"| A    | 1     |",
				"| ---  | :---: |",
			},
			wantErr: false,
		},
		{
			name:    "inconsistent column count",
			rows:    []string{"| h1 | h2 |", "|---|---|", "| d1 |"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty input",
			rows:    []string{},
			want:    []string{},
			wantErr: false,
		},
		{
			name: "table with only header",
			rows: []string{"| Header1 | Header2 |"},
			want: []string{
				"| Header1 | Header2 |",
				"| ------- | ------- |",
			},
			wantErr: false,
		},
		{
			name: "mixed display widths and short cells",
			rows: []string{"| City | X |", "|---|---|", "| 東京 | b |", "| e\u0301 | 👩‍💻 |", "| Rome | 1 |"},
			want: []string{
				"| City | X   |",
				"| ---- | --- |",
				"| 東京 | b   |",
				"| e\u0301    | 👩‍💻  |",
				"| Rome | 1   |",
			},
		},
		{
			name: "only unescaped pipes split cells",
			rows: []string{`|A\|B|Age|`, "|---|---|", `|C\|D|1|`, `|E\\|2|`, `|F\\\|G|3|`},
			want: []string{
				`| A\|B   | Age |`,
				`| ------ | --- |`,
				`| C\|D   | 1   |`,
				`| E\\    | 2   |`,
				`| F\\\|G | 3   |`,
			},
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, err := mdalign.Align(testTable.rows)
			if (err != nil) != testTable.wantErr {
				t.Errorf("Align() error = %v, wantErr %v", err, testTable.wantErr)

				return
			}

			if !reflect.DeepEqual(got, testTable.want) {
				t.Errorf("Align() = %v, want %v", got, testTable.want)
			}
		})
	}
}

func TestAlignLimitsPaddingWithoutTruncating(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", 5000)
	rows := []string{"| ID | Description |", "| --- | --- |", "| 1 | " + long + " |", "| 2 | y |"}
	want := []string{
		"| ID  | Description" + strings.Repeat(" ", 39) + " |",
		"| --- | " + strings.Repeat("-", 50) + " |",
		"| 1   | " + long + " |",
		"| 2   | y" + strings.Repeat(" ", 49) + " |",
	}

	got, err := mdalign.Align(rows)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Error("expected 50 columns of padding with the long cell preserved in full")
	}
}

func TestAlignPreservesEscapesAndPaddingOnRepeat(t *testing.T) {
	t.Parallel()

	// A wide character counts as two display columns. Check each side of
	// the padding limit, including a cell whose content extends past it.
	for _, width := range []int{49, 50, 51} {
		value := strings.Repeat("x", width-2) + "\u754c"
		rows := []string{"", "|Key|ID|", "|---|---|", "|" + value + "||", `|a\|b|1|`}
		padded := min(width, 50)
		want := []string{
			"| Key" + strings.Repeat(" ", padded-3) + " | ID  |",
			"| " + strings.Repeat("-", padded) + " | --- |",
			"| " + value + " |     |",
			`| a\|b` + strings.Repeat(" ", padded-4) + " | 1   |",
		}

		for pass := range 2 {
			got, err := mdalign.Align(rows)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, want) {
				t.Errorf("width %d, pass %d: got %q, want %q", width, pass+1, got, want)
			}

			rows = got
		}
	}
}
