package tasks

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hibiken/asynq"

	"online-judge-lite/internal/judge"
	"online-judge-lite/internal/model"
)

func TestProcessJudgeSubmissionRunsAndPersistsResult(t *testing.T) {
	store := &fakeJudgeStore{
		detail: model.SubmissionDetail{
			Submission: model.Submission{
				ID:        "sub-1",
				ProblemID: "problem-1",
				Language:  "cpp17",
				Verdict:   model.VerdictPending,
			},
		},
		problem: model.Problem{ID: "problem-1", TimeLimitMS: 1000, MemoryLimitKB: 262144},
		cases: []model.TestCase{
			{ID: "case-1", ProblemID: "problem-1", CaseIndex: 1, Input: "1 2\n", ExpectedOutput: "3\n"},
		},
	}
	executor := fakeExecutor{
		result: judge.Result{
			Verdict:   model.VerdictAC,
			MaxTimeMS: 12,
			Cases: []model.SubmissionCaseResult{
				{TestCaseID: "case-1", CaseIndex: 1, Verdict: model.VerdictAC, TimeMS: 12},
			},
		},
	}
	handler := NewJudgeHandler(store, executor)
	task := newJudgeTask(t, "sub-1")

	if err := handler.ProcessJudgeSubmission(context.Background(), task); err != nil {
		t.Fatalf("ProcessJudgeSubmission returned error: %v", err)
	}
	if !store.markedRunning {
		t.Fatal("expected submission to be marked running")
	}
	if store.finishedVerdict != model.VerdictAC {
		t.Fatalf("expected final verdict AC, got %s", store.finishedVerdict)
	}
	if len(store.finishedCases) != 1 || store.finishedCases[0].TestCaseID != "case-1" {
		t.Fatalf("unexpected persisted cases: %#v", store.finishedCases)
	}
}

func TestProcessJudgeSubmissionSkipsFinalSubmission(t *testing.T) {
	store := &fakeJudgeStore{
		detail: model.SubmissionDetail{
			Submission: model.Submission{ID: "sub-1", Verdict: model.VerdictAC},
		},
	}
	handler := NewJudgeHandler(store, fakeExecutor{})

	if err := handler.ProcessJudgeSubmission(context.Background(), newJudgeTask(t, "sub-1")); err != nil {
		t.Fatalf("ProcessJudgeSubmission returned error: %v", err)
	}
	if store.markedRunning {
		t.Fatal("expected final submission not to be re-judged")
	}
}

func newJudgeTask(t *testing.T, submissionID string) *asynq.Task {
	t.Helper()
	payload, err := json.Marshal(JudgeSubmissionPayload{SubmissionID: submissionID})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return asynq.NewTask(TypeJudgeSubmission, payload)
}

type fakeJudgeStore struct {
	detail          model.SubmissionDetail
	problem         model.Problem
	cases           []model.TestCase
	markedRunning   bool
	finishedVerdict model.Verdict
	finishedCases   []model.SubmissionCaseResult
}

func (f *fakeJudgeStore) MarkSubmissionRunning(context.Context, string) error {
	f.markedRunning = true
	return nil
}

func (f *fakeJudgeStore) GetSubmissionDetail(context.Context, string) (model.SubmissionDetail, error) {
	return f.detail, nil
}

func (f *fakeJudgeStore) GetProblem(context.Context, string) (model.Problem, error) {
	return f.problem, nil
}

func (f *fakeJudgeStore) GetProblemCases(context.Context, string) ([]model.TestCase, error) {
	return f.cases, nil
}

func (f *fakeJudgeStore) FinishSubmission(_ context.Context, _ string, verdict model.Verdict, _ string, _ int, cases []model.SubmissionCaseResult) error {
	f.finishedVerdict = verdict
	f.finishedCases = cases
	return nil
}

type fakeExecutor struct {
	result judge.Result
	err    error
}

func (f fakeExecutor) Judge(context.Context, model.Problem, model.Submission, []model.TestCase) (judge.Result, error) {
	return f.result, f.err
}
