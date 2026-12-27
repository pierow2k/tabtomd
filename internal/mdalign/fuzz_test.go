package mdalign_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/pierow2k/tabtomd/internal/mdalign"
)

// Align must leave its input untouched and reach a fixed point in one pass.
func FuzzAlign(f *testing.F) {
	for _, seed := range []string{
		"", "plain text", "|x|y|\n|---|---|\n|x|", "|h|\n|---|\n|---|",
		"|a\\|b|c|\n|---|---|\n|e\u0301|\u754c|", "||x||\n|a|b|c|", "|\\\\|\\|x|",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		const maxBytes = 4096
		if len(input) > maxBytes {
			t.Skip()
		}

		rows := strings.Split(input, "\n")
		before := slices.Clone(rows)

		got, err := mdalign.Align(rows)
		if !slices.Equal(rows, before) {
			t.Fatal("alignment modified the input")
		}

		if err != nil {
			if !errors.Is(err, mdalign.ErrAlignmentFailed) || got != nil {
				t.Fatalf("unexpected failure: %q, %v", got, err)
			}

			return
		}

		again, err := mdalign.Align(got)
		if err != nil || !slices.Equal(again, got) {
			t.Fatalf("second alignment changed %q to %q, error %v", got, again, err)
		}
	})
}
