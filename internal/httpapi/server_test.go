package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"online-judge-lite/internal/ai"
	"online-judge-lite/internal/model"
	"online-judge-lite/internal/store"
)

func TestCreateSubmissionEnqueuesJudgeTask(t *testing.T) {
	fakeStore := &fakeProblemStore{
		submission: model.Submission{
			ID:        "sub-1",
			ProblemID: "problem-1",
			Language:  "cpp17",
			Verdict:   model.VerdictPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
	fakeQueue := &fakeQueue{}
	server := New(Options{
		Store:      fakeStore,
		Queue:      fakeQueue,
		AIProvider: ai.MockProvider{},
		AdminToken: "secret",
	})

	body := bytes.NewBufferString(`{"problem_id":"problem-1","language":"cpp17","source_code":"int main(){return 0;}"}`)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/submissions", body)

	server.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status 202, got %d body=%s", response.Code, response.Body.String())
	}
	if fakeQueue.enqueuedID != "sub-1" {
		t.Fatalf("expected submission sub-1 to be enqueued, got %q", fakeQueue.enqueuedID)
	}
}

func TestAdminEndpointRequiresToken(t *testing.T) {
	server := New(Options{
		Store:      &fakeProblemStore{},
		Queue:      &fakeQueue{},
		AIProvider: ai.MockProvider{},
		AdminToken: "secret",
	})

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/admin/problems", bytes.NewBufferString(`{}`))

	server.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", response.Code)
	}
}

func TestExplainRejectsAcceptedSubmission(t *testing.T) {
	fakeStore := &fakeProblemStore{
		detail: model.SubmissionDetail{
			Submission: model.Submission{
				ID:        "sub-1",
				ProblemID: "problem-1",
				Verdict:   model.VerdictAC,
			},
		},
	}
	server := New(Options{
		Store:      fakeStore,
		Queue:      &fakeQueue{},
		AIProvider: ai.MockProvider{},
		AdminToken: "secret",
	})

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/submissions/sub-1/explain", nil)

	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d body=%s", response.Code, response.Body.String())
	}
}

type fakeProblemStore struct {
	problem    model.Problem
	cases      []model.TestCase
	submission model.Submission
	detail     model.SubmissionDetail
}

func (f *fakeProblemStore) Ping(context.Context) error {
	return nil
}

func (f *fakeProblemStore) CreateProblem(context.Context, store.CreateProblemParams) (model.Problem, error) {
	return f.problem, nil
}

func (f *fakeProblemStore) AddTestCase(context.Context, store.AddTestCaseParams) (model.TestCase, error) {
	return model.TestCase{}, nil
}

func (f *fakeProblemStore) ListProblems(context.Context) ([]model.Problem, error) {
	return []model.Problem{f.problem}, nil
}

func (f *fakeProblemStore) GetProblem(context.Context, string) (model.Problem, error) {
	return f.problem, nil
}

func (f *fakeProblemStore) GetProblemCases(context.Context, string) ([]model.TestCase, error) {
	return f.cases, nil
}

func (f *fakeProblemStore) CreateSubmission(context.Context, store.CreateSubmissionParams) (model.Submission, error) {
	return f.submission, nil
}

func (f *fakeProblemStore) GetSubmissionDetail(context.Context, string) (model.SubmissionDetail, error) {
	return f.detail, nil
}

type fakeQueue struct {
	enqueuedID string
}

func (f *fakeQueue) Ping(context.Context) error {
	return nil
}

func (f *fakeQueue) EnqueueSubmission(_ context.Context, submissionID string) error {
	f.enqueuedID = submissionID
	return nil
}

func decodeBody[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return value
}
