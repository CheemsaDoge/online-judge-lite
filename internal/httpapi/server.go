package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"online-judge-lite/internal/ai"
	"online-judge-lite/internal/model"
	"online-judge-lite/internal/store"
)

type ProblemStore interface {
	Ping(ctx context.Context) error
	CreateProblem(ctx context.Context, params store.CreateProblemParams) (model.Problem, error)
	AddTestCase(ctx context.Context, params store.AddTestCaseParams) (model.TestCase, error)
	ListProblems(ctx context.Context) ([]model.Problem, error)
	GetProblem(ctx context.Context, id string) (model.Problem, error)
	GetProblemCases(ctx context.Context, problemID string) ([]model.TestCase, error)
	CreateSubmission(ctx context.Context, params store.CreateSubmissionParams) (model.Submission, error)
	GetSubmissionDetail(ctx context.Context, submissionID string) (model.SubmissionDetail, error)
}

type SubmissionQueue interface {
	Ping(ctx context.Context) error
	EnqueueSubmission(ctx context.Context, submissionID string) error
}

type Options struct {
	Store      ProblemStore
	Queue      SubmissionQueue
	AIProvider ai.Provider
	AdminToken string
}

type Server struct {
	store      ProblemStore
	queue      SubmissionQueue
	aiProvider ai.Provider
	adminToken string
}

func New(options Options) http.Handler {
	server := &Server{
		store:      options.Store,
		queue:      options.Queue,
		aiProvider: options.AIProvider,
		adminToken: options.AdminToken,
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-Admin-Token"},
	}))

	r.Get("/healthz", server.healthz)
	r.Get("/readyz", server.readyz)

	r.Route("/api", func(r chi.Router) {
		r.Get("/problems", server.listProblems)
		r.Get("/problems/{id}", server.getProblem)
		r.Post("/submissions", server.createSubmission)
		r.Get("/submissions/{id}", server.getSubmission)
		r.Post("/submissions/{id}/explain", server.explainSubmission)

		r.Group(func(r chi.Router) {
			r.Use(server.requireAdmin)
			r.Post("/admin/problems", server.createProblem)
			r.Post("/admin/problems/{id}/cases", server.addTestCase)
		})
	})

	return r
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"postgres": err.Error()})
		return
	}
	if err := s.queue.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"redis": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Admin-Token")
		if token == "" {
			token = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		}
		if s.adminToken == "" || token != s.adminToken {
			writeError(w, http.StatusUnauthorized, "invalid admin token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func problemID(r *http.Request) string {
	return chi.URLParam(r, "id")
}

func submissionID(r *http.Request) string {
	return chi.URLParam(r, "id")
}

func badRequest(w http.ResponseWriter, message string) {
	writeError(w, http.StatusBadRequest, message)
}

func required(value string) bool {
	return strings.TrimSpace(value) != ""
}

func validLanguage(language string) bool {
	return language == "cpp17"
}

func validationErr(message string) error {
	return errors.New(message)
}
