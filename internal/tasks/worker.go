package tasks

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"

	"online-judge-lite/internal/judge"
	"online-judge-lite/internal/model"
)

type JudgeStore interface {
	MarkSubmissionRunning(ctx context.Context, submissionID string) error
	GetSubmissionDetail(ctx context.Context, submissionID string) (model.SubmissionDetail, error)
	GetProblem(ctx context.Context, id string) (model.Problem, error)
	GetProblemCases(ctx context.Context, problemID string) ([]model.TestCase, error)
	FinishSubmission(ctx context.Context, submissionID string, verdict model.Verdict, compileOutput string, maxTimeMS int, cases []model.SubmissionCaseResult) error
}

type JudgeHandler struct {
	store    JudgeStore
	executor judge.Executor
}

func NewJudgeHandler(store JudgeStore, executor judge.Executor) *JudgeHandler {
	return &JudgeHandler{store: store, executor: executor}
}

func (h *JudgeHandler) Register(mux *asynq.ServeMux) {
	mux.HandleFunc(TypeJudgeSubmission, h.ProcessJudgeSubmission)
}

func (h *JudgeHandler) ProcessJudgeSubmission(ctx context.Context, task *asynq.Task) error {
	payload := JudgeSubmissionPayload{}
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("decode judge payload: %w", err)
	}
	if payload.SubmissionID == "" {
		return fmt.Errorf("judge payload missing submission_id")
	}

	detail, err := h.store.GetSubmissionDetail(ctx, payload.SubmissionID)
	if err != nil {
		return fmt.Errorf("load submission: %w", err)
	}
	if detail.Submission.Verdict.IsFinal() {
		return nil
	}
	if err := h.store.MarkSubmissionRunning(ctx, payload.SubmissionID); err != nil {
		return fmt.Errorf("mark submission running: %w", err)
	}

	problem, err := h.store.GetProblem(ctx, detail.Submission.ProblemID)
	if err != nil {
		return fmt.Errorf("load problem: %w", err)
	}
	cases, err := h.store.GetProblemCases(ctx, problem.ID)
	if err != nil {
		return fmt.Errorf("load test cases: %w", err)
	}

	result, err := h.executor.Judge(ctx, problem, detail.Submission, cases)
	if err != nil {
		result = judge.Result{
			Verdict:       model.VerdictIE,
			CompileOutput: err.Error(),
		}
	}
	if err := h.store.FinishSubmission(ctx, payload.SubmissionID, result.Verdict, result.CompileOutput, result.MaxTimeMS, result.Cases); err != nil {
		return fmt.Errorf("finish submission: %w", err)
	}
	return nil
}
