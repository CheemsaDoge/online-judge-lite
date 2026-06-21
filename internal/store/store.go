package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"online-judge-lite/internal/model"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db *pgxpool.Pool
}

type CreateProblemParams struct {
	Title         string
	Slug          string
	Description   string
	TimeLimitMS   int
	MemoryLimitKB int
}

type AddTestCaseParams struct {
	ProblemID      string
	Input          string
	ExpectedOutput string
	IsSample       bool
}

type CreateSubmissionParams struct {
	ProblemID  string
	Language   string
	SourceCode string
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() {
	s.db.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.Ping(ctx)
}

func (s *Store) CreateProblem(ctx context.Context, params CreateProblemParams) (model.Problem, error) {
	problem := model.Problem{}
	id := uuid.NewString()
	err := s.db.QueryRow(ctx, `
		INSERT INTO problems (id, title, slug, description, time_limit_ms, memory_limit_kb)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, title, slug, description, time_limit_ms, memory_limit_kb, created_at
	`, id, params.Title, params.Slug, params.Description, params.TimeLimitMS, params.MemoryLimitKB).Scan(
		&problem.ID,
		&problem.Title,
		&problem.Slug,
		&problem.Description,
		&problem.TimeLimitMS,
		&problem.MemoryLimitKB,
		&problem.CreatedAt,
	)
	if err != nil {
		return model.Problem{}, err
	}
	return problem, nil
}

func (s *Store) AddTestCase(ctx context.Context, params AddTestCaseParams) (model.TestCase, error) {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.TestCase{}, err
	}
	defer tx.Rollback(ctx)

	caseIndex := 0
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(case_index), 0) + 1
		FROM test_cases
		WHERE problem_id = $1
	`, params.ProblemID).Scan(&caseIndex); err != nil {
		return model.TestCase{}, err
	}

	testCase := model.TestCase{}
	id := uuid.NewString()
	err = tx.QueryRow(ctx, `
		INSERT INTO test_cases (id, problem_id, case_index, input, expected_output, is_sample)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, problem_id::text, case_index, input, expected_output, is_sample, created_at
	`, id, params.ProblemID, caseIndex, params.Input, params.ExpectedOutput, params.IsSample).Scan(
		&testCase.ID,
		&testCase.ProblemID,
		&testCase.CaseIndex,
		&testCase.Input,
		&testCase.ExpectedOutput,
		&testCase.IsSample,
		&testCase.CreatedAt,
	)
	if err != nil {
		return model.TestCase{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.TestCase{}, err
	}
	return testCase, nil
}

func (s *Store) ListProblems(ctx context.Context) ([]model.Problem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id::text, title, slug, description, time_limit_ms, memory_limit_kb, created_at
		FROM problems
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	problems := make([]model.Problem, 0)
	for rows.Next() {
		problem := model.Problem{}
		if err := rows.Scan(&problem.ID, &problem.Title, &problem.Slug, &problem.Description, &problem.TimeLimitMS, &problem.MemoryLimitKB, &problem.CreatedAt); err != nil {
			return nil, err
		}
		problems = append(problems, problem)
	}
	return problems, rows.Err()
}

func (s *Store) GetProblem(ctx context.Context, id string) (model.Problem, error) {
	problem := model.Problem{}
	err := s.db.QueryRow(ctx, `
		SELECT id::text, title, slug, description, time_limit_ms, memory_limit_kb, created_at
		FROM problems
		WHERE id = $1
	`, id).Scan(&problem.ID, &problem.Title, &problem.Slug, &problem.Description, &problem.TimeLimitMS, &problem.MemoryLimitKB, &problem.CreatedAt)
	if err != nil {
		return model.Problem{}, mapNotFound(err)
	}
	return problem, nil
}

func (s *Store) GetProblemCases(ctx context.Context, problemID string) ([]model.TestCase, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id::text, problem_id::text, case_index, input, expected_output, is_sample, created_at
		FROM test_cases
		WHERE problem_id = $1
		ORDER BY case_index ASC
	`, problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cases := make([]model.TestCase, 0)
	for rows.Next() {
		testCase := model.TestCase{}
		if err := rows.Scan(&testCase.ID, &testCase.ProblemID, &testCase.CaseIndex, &testCase.Input, &testCase.ExpectedOutput, &testCase.IsSample, &testCase.CreatedAt); err != nil {
			return nil, err
		}
		cases = append(cases, testCase)
	}
	return cases, rows.Err()
}

func (s *Store) CreateSubmission(ctx context.Context, params CreateSubmissionParams) (model.Submission, error) {
	submission := model.Submission{}
	id := uuid.NewString()
	err := s.db.QueryRow(ctx, `
		INSERT INTO submissions (id, problem_id, language, source_code, verdict)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id::text, problem_id::text, language, source_code, verdict, compile_output, max_time_ms, created_at, updated_at
	`, id, params.ProblemID, params.Language, params.SourceCode, model.VerdictPending).Scan(
		&submission.ID,
		&submission.ProblemID,
		&submission.Language,
		&submission.SourceCode,
		&submission.Verdict,
		&submission.CompileOutput,
		&submission.MaxTimeMS,
		&submission.CreatedAt,
		&submission.UpdatedAt,
	)
	if err != nil {
		return model.Submission{}, err
	}
	return submission, nil
}

func (s *Store) MarkSubmissionRunning(ctx context.Context, submissionID string) error {
	commandTag, err := s.db.Exec(ctx, `
		UPDATE submissions
		SET verdict = $2, updated_at = now()
		WHERE id = $1
	`, submissionID, model.VerdictRunning)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) FinishSubmission(ctx context.Context, submissionID string, verdict model.Verdict, compileOutput string, maxTimeMS int, cases []model.SubmissionCaseResult) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM submission_cases WHERE submission_id = $1`, submissionID); err != nil {
		return err
	}
	for _, result := range cases {
		if strings.TrimSpace(result.TestCaseID) == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO submission_cases (submission_id, test_case_id, case_index, verdict, time_ms, stdout, stderr)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, submissionID, result.TestCaseID, result.CaseIndex, result.Verdict, result.TimeMS, result.Stdout, result.Stderr); err != nil {
			return err
		}
	}

	commandTag, err := tx.Exec(ctx, `
		UPDATE submissions
		SET verdict = $2, compile_output = $3, max_time_ms = $4, updated_at = now()
		WHERE id = $1
	`, submissionID, verdict, compileOutput, maxTimeMS)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (s *Store) GetSubmissionDetail(ctx context.Context, submissionID string) (model.SubmissionDetail, error) {
	submission := model.Submission{}
	err := s.db.QueryRow(ctx, `
		SELECT id::text, problem_id::text, language, source_code, verdict, compile_output, max_time_ms, created_at, updated_at
		FROM submissions
		WHERE id = $1
	`, submissionID).Scan(
		&submission.ID,
		&submission.ProblemID,
		&submission.Language,
		&submission.SourceCode,
		&submission.Verdict,
		&submission.CompileOutput,
		&submission.MaxTimeMS,
		&submission.CreatedAt,
		&submission.UpdatedAt,
	)
	if err != nil {
		return model.SubmissionDetail{}, mapNotFound(err)
	}

	rows, err := s.db.Query(ctx, `
		SELECT submission_id::text, test_case_id::text, case_index, verdict, time_ms, stdout, stderr, created_at
		FROM submission_cases
		WHERE submission_id = $1
		ORDER BY case_index ASC
	`, submissionID)
	if err != nil {
		return model.SubmissionDetail{}, err
	}
	defer rows.Close()

	results := make([]model.SubmissionCaseResult, 0)
	for rows.Next() {
		result := model.SubmissionCaseResult{}
		if err := rows.Scan(&result.SubmissionID, &result.TestCaseID, &result.CaseIndex, &result.Verdict, &result.TimeMS, &result.Stdout, &result.Stderr, &result.CreatedAt); err != nil {
			return model.SubmissionDetail{}, err
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return model.SubmissionDetail{}, err
	}
	return model.SubmissionDetail{Submission: submission, Cases: results}, nil
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func ConflictSlugError(slug string) error {
	return fmt.Errorf("problem slug %q already exists", slug)
}
