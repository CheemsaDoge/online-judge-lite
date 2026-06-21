package ai

import (
	"context"
	"strings"
	"testing"

	"online-judge-lite/internal/model"
)

func TestMockProviderExplainsCompileError(t *testing.T) {
	provider := MockProvider{}

	explanation, err := provider.Explain(context.Background(), ExplanationRequest{
		Submission: model.Submission{
			Verdict:       model.VerdictCE,
			CompileOutput: "main.cpp: error: expected ';'",
		},
	})
	if err != nil {
		t.Fatalf("Explain returned error: %v", err)
	}
	if !strings.Contains(explanation.Summary, "编译错误") {
		t.Fatalf("expected compile-error summary, got %q", explanation.Summary)
	}
	if len(explanation.Suggestions) == 0 {
		t.Fatal("expected actionable suggestions")
	}
}

func TestMockProviderExplainsWrongAnswerWithEvidence(t *testing.T) {
	provider := MockProvider{}

	explanation, err := provider.Explain(context.Background(), ExplanationRequest{
		Submission: model.Submission{Verdict: model.VerdictWA},
		Cases: []model.SubmissionCaseResult{
			{CaseIndex: 2, Verdict: model.VerdictWA, Stdout: "5\n", Stderr: ""},
		},
	})
	if err != nil {
		t.Fatalf("Explain returned error: %v", err)
	}
	if !strings.Contains(explanation.Summary, "答案错误") {
		t.Fatalf("expected wrong-answer summary, got %q", explanation.Summary)
	}
	if len(explanation.Evidence) == 0 || !strings.Contains(explanation.Evidence[0], "#2") {
		t.Fatalf("expected failing case evidence, got %#v", explanation.Evidence)
	}
}
