package model

import "time"

type Verdict string

const (
	VerdictPending Verdict = "PENDING"
	VerdictRunning Verdict = "RUNNING"
	VerdictAC      Verdict = "AC"
	VerdictWA      Verdict = "WA"
	VerdictTLE     Verdict = "TLE"
	VerdictMLE     Verdict = "MLE"
	VerdictCE      Verdict = "CE"
	VerdictRE      Verdict = "RE"
	VerdictIE      Verdict = "IE"
)

func (v Verdict) IsFinal() bool {
	switch v {
	case VerdictAC, VerdictWA, VerdictTLE, VerdictMLE, VerdictCE, VerdictRE, VerdictIE:
		return true
	default:
		return false
	}
}

type Problem struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Slug          string    `json:"slug"`
	Description   string    `json:"description"`
	TimeLimitMS   int       `json:"time_limit_ms"`
	MemoryLimitKB int       `json:"memory_limit_kb"`
	CreatedAt     time.Time `json:"created_at"`
}

type TestCase struct {
	ID             string    `json:"id"`
	ProblemID      string    `json:"problem_id"`
	CaseIndex      int       `json:"case_index"`
	Input          string    `json:"input,omitempty"`
	ExpectedOutput string    `json:"expected_output,omitempty"`
	IsSample       bool      `json:"is_sample"`
	CreatedAt      time.Time `json:"created_at"`
}

type Submission struct {
	ID            string    `json:"id"`
	ProblemID     string    `json:"problem_id"`
	Language      string    `json:"language"`
	SourceCode    string    `json:"source_code,omitempty"`
	Verdict       Verdict   `json:"verdict"`
	CompileOutput string    `json:"compile_output,omitempty"`
	MaxTimeMS     int       `json:"max_time_ms"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type SubmissionCaseResult struct {
	SubmissionID string    `json:"submission_id,omitempty"`
	TestCaseID   string    `json:"test_case_id"`
	CaseIndex    int       `json:"case_index"`
	Verdict      Verdict   `json:"verdict"`
	TimeMS       int       `json:"time_ms"`
	Stdout       string    `json:"stdout,omitempty"`
	Stderr       string    `json:"stderr,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
}

type SubmissionDetail struct {
	Submission Submission             `json:"submission"`
	Cases      []SubmissionCaseResult `json:"cases"`
}
