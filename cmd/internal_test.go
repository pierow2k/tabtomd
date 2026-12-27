package cmd

import (
	"errors"
	"strings"
	"testing"

	"github.com/pierow2k/tabtomd/internal/mdalign"
)

// TSV validation normally catches mismatched columns before alignment.
// Exercise the output boundary directly with malformed Markdown.
func TestHandleOutputAlignmentFailure(t *testing.T) {
	t.Parallel()

	err := handleOutput("| A | B |\n| --- | --- |\n| only one cell |")
	if !errors.Is(err, mdalign.ErrAlignmentFailed) {
		t.Fatalf("expected wrapped alignment error, got %v", err)
	}

	if !strings.Contains(err.Error(), "row 3") {
		t.Errorf("expected diagnostic to identify the malformed row, got %v", err)
	}
}
