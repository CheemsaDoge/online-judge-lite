package judge

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"online-judge-lite/internal/config"
	"online-judge-lite/internal/model"
)

const outputLimit = 4096

type Result struct {
	Verdict       model.Verdict
	CompileOutput string
	MaxTimeMS     int
	Cases         []model.SubmissionCaseResult
}

type Executor interface {
	Judge(ctx context.Context, problem model.Problem, submission model.Submission, cases []model.TestCase) (Result, error)
}

type DockerExecutor struct {
	image          string
	volumesFrom    string
	tempRoot       string
	compileTimeout time.Duration
}

func NewDockerExecutor(cfg config.JudgeConfig) DockerExecutor {
	return DockerExecutor{
		image:          cfg.DockerImage,
		volumesFrom:    cfg.DockerVolumesFrom,
		tempRoot:       cfg.RunnerTempRoot,
		compileTimeout: cfg.CompileTimeout,
	}
}

func (e DockerExecutor) Judge(ctx context.Context, problem model.Problem, submission model.Submission, cases []model.TestCase) (Result, error) {
	language, err := LanguageByName(submission.Language)
	if err != nil {
		return Result{Verdict: model.VerdictIE, CompileOutput: err.Error()}, nil
	}
	if len(cases) == 0 {
		return Result{Verdict: model.VerdictIE, CompileOutput: "problem has no test cases"}, nil
	}

	workDir, err := os.MkdirTemp(e.tempRoot, "oj-submission-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(workDir)

	if err := os.WriteFile(filepath.Join(workDir, language.SourceFile), []byte(submission.SourceCode), 0600); err != nil {
		return Result{}, err
	}

	compileOutput, err := e.runDocker(ctx, workDir, problem.MemoryLimitKB, e.compileTimeout, language.CompileCommand)
	if err != nil {
		if isInfrastructureError(err) {
			return Result{Verdict: model.VerdictIE, CompileOutput: truncateText(compileOutput+"\n"+err.Error(), outputLimit)}, nil
		}
		return Result{Verdict: model.VerdictCE, CompileOutput: truncateText(compileOutput, outputLimit)}, nil
	}

	results := make([]model.SubmissionCaseResult, 0, len(cases))
	finalVerdict := model.VerdictAC
	maxTimeMS := 0
	for _, testCase := range cases {
		if err := os.WriteFile(filepath.Join(workDir, "input.txt"), []byte(testCase.Input), 0600); err != nil {
			return Result{}, err
		}

		start := time.Now()
		caseTimeout := time.Duration(problem.TimeLimitMS)*time.Millisecond + 250*time.Millisecond
		output, err := e.runDocker(ctx, workDir, problem.MemoryLimitKB, caseTimeout, language.RunCommand)
		elapsedMS := int(time.Since(start).Milliseconds())
		if elapsedMS > maxTimeMS {
			maxTimeMS = elapsedMS
		}

		verdict := model.VerdictAC
		stdout := output
		stderr := ""
		if err != nil {
			timedOut := errors.Is(err, context.DeadlineExceeded)
			verdict = ClassifyRunFailure(timedOut, err, output)
			stderr = output
		} else if !CompareOutput(output, testCase.ExpectedOutput) {
			verdict = model.VerdictWA
		}

		results = append(results, model.SubmissionCaseResult{
			TestCaseID: testCase.ID,
			CaseIndex:  testCase.CaseIndex,
			Verdict:    verdict,
			TimeMS:     elapsedMS,
			Stdout:     truncateText(stdout, outputLimit),
			Stderr:     truncateText(stderr, outputLimit),
		})
		if verdict != model.VerdictAC && finalVerdict == model.VerdictAC {
			finalVerdict = verdict
			break
		}
	}

	return Result{
		Verdict:       finalVerdict,
		CompileOutput: truncateText(compileOutput, outputLimit),
		MaxTimeMS:     maxTimeMS,
		Cases:         results,
	}, nil
}

func (e DockerExecutor) runDocker(ctx context.Context, workDir string, memoryLimitKB int, timeout time.Duration, command string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	containerName := "ojlite-" + uuid.NewString()
	cmd := exec.CommandContext(runCtx, "docker", e.dockerArgs(containerName, workDir, memoryLimitKB, command)...)
	output, err := cmd.CombinedOutput()
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		_, _ = exec.CommandContext(context.Background(), "docker", "rm", "-f", containerName).CombinedOutput()
		return string(output), context.DeadlineExceeded
	}
	return string(output), err
}

func (e DockerExecutor) dockerArgs(containerName, workDir string, memoryLimitKB int, command string) []string {
	memory := strconv.Itoa(memoryLimitKB) + "k"
	args := []string{
		"run",
		"--rm",
		"--name", containerName,
		"--network", "none",
		"--cpus", "1.0",
		"--memory", memory,
		"--memory-swap", memory,
		"--pids-limit", "64",
		"--read-only",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=64m",
	}
	if e.volumesFrom != "" {
		args = append(args, "--volumes-from", e.volumesFrom, "-w", workDir)
	} else {
		args = append(args, "-v", fmt.Sprintf("%s:/work", workDir), "-w", "/work")
	}
	args = append(args,
		e.image,
		"sh", "-lc", command,
	)
	return args
}

func isInfrastructureError(err error) bool {
	if errors.Is(err, exec.ErrNotFound) {
		return true
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "executable file not found") ||
		strings.Contains(lower, "command not found") ||
		strings.Contains(lower, "cannot find the file")
}

func truncateText(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "..."
}
