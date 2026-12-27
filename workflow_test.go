package main_test

import (
	"strings"
	"testing"
)

// Issue summaries can contain quotes and multiple lines. Keep the expression
// in the environment and pass its value as one quoted shell argument.
func TestIssueSummaryWorkflow(t *testing.T) {
	t.Parallel()

	workflow := readFixture(t, ".github/workflows/summarize_issues.yml")

	const response = "${{ steps.inference.outputs.response }}"

	if strings.Count(workflow, response) != 1 || !strings.Contains(workflow, "RESPONSE: "+response) {
		t.Error("the summary expression should appear only in the RESPONSE environment variable")
	}

	if !strings.Contains(workflow, `gh issue comment "$ISSUE_NUMBER" --body "$RESPONSE"`) {
		t.Error("pass the summary as a single quoted argument to gh")
	}
}
