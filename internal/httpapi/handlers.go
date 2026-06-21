package httpapi

import (
	"net/http"
	"strings"

	"online-judge-lite/internal/ai"
	"online-judge-lite/internal/model"
	"online-judge-lite/internal/store"
)

type createProblemRequest struct {
	Title         string `json:"title"`
	Slug          string `json:"slug"`
	Description   string `json:"description"`
	TimeLimitMS   int    `json:"time_limit_ms"`
	MemoryLimitKB int    `json:"memory_limit_kb"`
}

type addTestCaseRequest struct {
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
	IsSample       bool   `json:"is_sample"`
}

type createSubmissionRequest struct {
	ProblemID  string `json:"problem_id"`
	Language   string `json:"language"`
	SourceCode string `json:"source_code"`
}

func (s *Server) createProblem(w http.ResponseWriter, r *http.Request) {
	request := createProblemRequest{}
	if err := decodeJSON(r, &request); err != nil {
		badRequest(w, "invalid json: "+err.Error())
		return
	}
	if request.TimeLimitMS == 0 {
		request.TimeLimitMS = 1000
	}
	if request.MemoryLimitKB == 0 {
		request.MemoryLimitKB = 262144
	}
	if !required(request.Title) || !required(request.Slug) || !required(request.Description) {
		badRequest(w, "title, slug and description are required")
		return
	}
	if request.TimeLimitMS <= 0 || request.MemoryLimitKB <= 0 {
		badRequest(w, "time_limit_ms and memory_limit_kb must be positive")
		return
	}

	problem, err := s.store.CreateProblem(r.Context(), store.CreateProblemParams{
		Title:         strings.TrimSpace(request.Title),
		Slug:          strings.TrimSpace(request.Slug),
		Description:   request.Description,
		TimeLimitMS:   request.TimeLimitMS,
		MemoryLimitKB: request.MemoryLimitKB,
	})
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, problem)
}

func (s *Server) addTestCase(w http.ResponseWriter, r *http.Request) {
	request := addTestCaseRequest{}
	if err := decodeJSON(r, &request); err != nil {
		badRequest(w, "invalid json: "+err.Error())
		return
	}
	if request.ExpectedOutput == "" {
		badRequest(w, "expected_output is required")
		return
	}

	testCase, err := s.store.AddTestCase(r.Context(), store.AddTestCaseParams{
		ProblemID:      problemID(r),
		Input:          request.Input,
		ExpectedOutput: request.ExpectedOutput,
		IsSample:       request.IsSample,
	})
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, testCase)
}

func (s *Server) listProblems(w http.ResponseWriter, r *http.Request) {
	problems, err := s.store.ListProblems(r.Context())
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"problems": problems})
}

func (s *Server) getProblem(w http.ResponseWriter, r *http.Request) {
	problem, err := s.store.GetProblem(r.Context(), problemID(r))
	if err != nil {
		mapError(w, err)
		return
	}
	cases, err := s.store.GetProblemCases(r.Context(), problem.ID)
	if err != nil {
		mapError(w, err)
		return
	}
	samples := make([]model.TestCase, 0)
	for _, testCase := range cases {
		if testCase.IsSample {
			samples = append(samples, model.TestCase{
				ID:             testCase.ID,
				ProblemID:      testCase.ProblemID,
				CaseIndex:      testCase.CaseIndex,
				Input:          testCase.Input,
				ExpectedOutput: testCase.ExpectedOutput,
				IsSample:       true,
				CreatedAt:      testCase.CreatedAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"problem": problem, "samples": samples})
}

func (s *Server) createSubmission(w http.ResponseWriter, r *http.Request) {
	request := createSubmissionRequest{}
	if err := decodeJSON(r, &request); err != nil {
		badRequest(w, "invalid json: "+err.Error())
		return
	}
	if !required(request.ProblemID) || !required(request.Language) || !required(request.SourceCode) {
		badRequest(w, "problem_id, language and source_code are required")
		return
	}
	if !validLanguage(request.Language) {
		badRequest(w, "unsupported language; v1 supports cpp17")
		return
	}
	if len(request.SourceCode) > 128*1024 {
		badRequest(w, "source_code must be at most 128 KiB")
		return
	}

	submission, err := s.store.CreateSubmission(r.Context(), store.CreateSubmissionParams{
		ProblemID:  request.ProblemID,
		Language:   request.Language,
		SourceCode: request.SourceCode,
	})
	if err != nil {
		mapError(w, err)
		return
	}
	if err := s.queue.EnqueueSubmission(r.Context(), submission.ID); err != nil {
		writeError(w, http.StatusServiceUnavailable, "submission saved but failed to enqueue judge task: "+err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, submission)
}

func (s *Server) getSubmission(w http.ResponseWriter, r *http.Request) {
	detail, err := s.store.GetSubmissionDetail(r.Context(), submissionID(r))
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) explainSubmission(w http.ResponseWriter, r *http.Request) {
	detail, err := s.store.GetSubmissionDetail(r.Context(), submissionID(r))
	if err != nil {
		mapError(w, err)
		return
	}
	if !detail.Submission.Verdict.IsFinal() || detail.Submission.Verdict == model.VerdictAC {
		badRequest(w, "only failed final submissions can be explained")
		return
	}
	problem, err := s.store.GetProblem(r.Context(), detail.Submission.ProblemID)
	if err != nil {
		mapError(w, err)
		return
	}

	explanation, err := s.aiProvider.Explain(r.Context(), ai.ExplanationRequest{
		Problem:    &problem,
		Submission: detail.Submission,
		Cases:      detail.Cases,
	})
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, explanation)
}
