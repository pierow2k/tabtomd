// Package mdalign provides utilities for aligning Markdown tables.
// It takes an existing, potentially unaligned, Markdown table and
// formats it for better readability by adjusting column widths.
package mdalign

import (
	"errors"
	"fmt"
	"strings"

	"github.com/rivo/uniseg"
)

const (
	minColumnWidth = 3

	// MaxColumnWidth limits padding and separator length. Wider cells
	// are written in full without widening every other row.
	MaxColumnWidth = 50
)

// ErrAlignmentFailed is returned when rows in the input Markdown
// table have varying numbers of columns.
var ErrAlignmentFailed = errors.New("alignment failed")

// isSeparatorRow checks if a given line from a Markdown table is the
// header separator (e.g., "|---|---|").
func isSeparatorRow(row string) bool {
	// Trim leading/trailing whitespace and pipe characters.
	trimmed := strings.Trim(row, " \t|")
	if trimmed == "" {
		return false
	}
	// If, after removing hyphens, colons, and whitespace, nothing remains,
	// the row is a separator. This correctly handles alignment indicators
	// like ":---", "---:", and ":---:".
	return strings.Trim(trimmed, "-:| \t") == ""
}

// parseRow splits a single Markdown table row into its cells, with
// whitespace trimmed from each cell. It returns nil for a header
// separator or a line without pipes.
func parseRow(row string, afterHeader bool) []string {
	if afterHeader && isSeparatorRow(row) {
		return nil
	}

	// Only unescaped pipes delimit cells. Skip an escaped byte so that
	// pairs of backslashes cancel, keeping the original escapes in the cell.
	var cells []string

	start := -1

	for pos := 0; pos < len(row); pos++ {
		switch row[pos] {
		case '\\':
			pos++
		case '|':
			if start >= 0 {
				cells = append(cells, strings.TrimSpace(row[start:pos]))
			}

			start = pos + 1
		}
	}

	return cells
}

// updateColumnWidths measures the Markdown source in terminal display columns.
func updateColumnWidths(columnWidths []int, cells []string) {
	for i, cell := range cells {
		width := uniseg.StringWidth(cell)
		columnWidths[i] = min(MaxColumnWidth, max(minColumnWidth, columnWidths[i], width))
	}
}

// parseMarkdownTable parses rows of a Markdown table into a 2D slice of
// cells, while calculating the maximum width of each column. It ignores
// header separator rows during parsing.
// It returns the parsed table data, column widths, and an error if the
// rows have inconsistent column counts.
func parseMarkdownTable(rows []string) ([][]string, []int, error) {
	var (
		columnWidths   []int
		tableData      = make([][]string, 0, len(rows))
		separatorIndex = -1
	)

	for rowIndex, row := range rows {
		cells := parseRow(row, rowIndex == separatorIndex)
		if cells == nil {
			// Not a data row: either the header separator or a line that
			// doesn't look like a table row.
			continue
		}

		// The first valid data row (the header) defines the column layout;
		// every subsequent row must match it.
		if len(tableData) == 0 {
			columnWidths = make([]int, len(cells))
			separatorIndex = rowIndex + 1
		} else if len(cells) != len(columnWidths) {
			return nil, nil, fmt.Errorf("%w: row %d has inconsistent column count",
				ErrAlignmentFailed, rowIndex+1)
		}

		updateColumnWidths(columnWidths, cells)
		tableData = append(tableData, cells)
	}

	return tableData, columnWidths, nil
}

// formatRow formats a single table row with proper padding based on the
// provided column widths. Each cell is left-aligned and padded with spaces
// to match its corresponding column width.
func formatRow(cells []string, columnWidths []int) string {
	formattedCells := make([]string, len(cells))
	for i, cell := range cells {
		padding := max(0, columnWidths[i]-uniseg.StringWidth(cell))
		formattedCells[i] = cell + strings.Repeat(" ", padding)
	}

	return "| " + strings.Join(formattedCells, " | ") + " |"
}

// buildHeaderSeparator creates a Markdown header separator row using
// hyphens, sized according to the calculated column widths.
func buildHeaderSeparator(columnWidths []int) string {
	separatorCells := make([]string, len(columnWidths))

	for index, width := range columnWidths {
		separatorWidth := max(width, minColumnWidth)
		separatorCells[index] = strings.Repeat("-", separatorWidth)
	}

	return "| " + strings.Join(separatorCells, " | ") + " |"
}

// Align formats a Markdown table for uniform column alignment. It accepts
// a slice of strings, where each string is a row of the table, and returns
// a new slice with each column padded for readability.
// It returns an error if the table has an inconsistent column count.
func Align(rows []string) ([]string, error) {
	table, columnWidths, err := parseMarkdownTable(rows)
	if err != nil {
		return nil, err
	}

	if len(table) == 0 {
		return rows, nil
	}

	result := make([]string, 0, len(table)+1)
	result = append(result, formatRow(table[0], columnWidths))

	result = append(result, buildHeaderSeparator(columnWidths))
	for _, row := range table[1:] {
		result = append(result, formatRow(row, columnWidths))
	}

	return result, nil
}
