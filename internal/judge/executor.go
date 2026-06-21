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
	tempRoot       string
	compileTimeout time.Duration
}

func NewDockerExecutor(cfg config.JudgeConfig) DockerExecutor {
	return DockerExecutor{
		image:          cfg.DockerImage,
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

	compileOutput, err := e.compile(ctx, workDir, language, problem.MemoryLimitKB)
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
		output, err := e.runCompiled(ctx, workDir, language, problem.MemoryLimitKB, caseTimeout)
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

func (e DockerExecutor) compile(ctx context.Context, workDir string, language Language, memoryLimitKB int) (string, error) {
	containerID, output, err := e.createContainer(ctx, memoryLimitKB, language.CompileCommand)
	if err != nil {
		return output, err
	}
	defer e.removeContainer(containerID)

	if output, err := e.copyToContainer(ctx, filepath.Join(workDir, language.SourceFile), containerID+":/work/"+language.SourceFile); err != nil {
		return output, err
	}
	output, err = e.startContainer(ctx, containerID, e.compileTimeout)
	if err != nil {
		return output, err
	}
	if copyOutput, err := e.copyFromContainer(ctx, containerID+":/work/main", filepath.Join(workDir, "main")); err != nil {
		return output + copyOutput, err
	}
	return output, nil
}

func (e DockerExecutor) runCompiled(ctx context.Context, workDir string, language Language, memoryLimitKB int, timeout time.Duration) (string, error) {
	containerID, output, err := e.createContainer(ctx, memoryLimitKB, language.RunCommand)
	if err != nil {
		return output, err
	}
	defer e.removeContainer(containerID)

	if output, err := e.copyToContainer(ctx, filepath.Join(workDir, "main"), containerID+":/work/main"); err != nil {
		return output, err
	}
	if output, err := e.copyToContainer(ctx, filepath.Join(workDir, "input.txt"), containerID+":/work/input.txt"); err != nil {
		return output, err
	}
	return e.startContainer(ctx, containerID, timeout)
}

func (e DockerExecutor) createContainer(ctx context.Context, memoryLimitKB int, command string) (string, string, error) {
	output, err := commandOutput(ctx, "docker", e.createArgs(memoryLimitKB, command)...)
	if err != nil {
		return "", output, err
	}
	return strings.TrimSpace(output), output, nil
}

func (e DockerExecutor) copyToContainer(ctx context.Context, source, destination string) (string, error) {
	return commandOutput(ctx, "docker", "cp", source, destination)
}

func (e DockerExecutor) copyFromContainer(ctx context.Context, source, destination string) (string, error) {
	return commandOutput(ctx, "docker", "cp", source, destination)
}

func (e DockerExecutor) startContainer(ctx context.Context, containerID string, timeout time.Duration) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	output, err := commandOutput(runCtx, "docker", "start", "-a", containerID)
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		e.removeContainer(containerID)
		return output, context.DeadlineExceeded
	}
	return output, err
}

func (e DockerExecutor) removeContainer(containerID string) {
	if strings.TrimSpace(containerID) == "" {
		return
	}
	_, _ = commandOutput(context.Background(), "docker", "rm", "-f", containerID)
}

func (e DockerExecutor) createArgs(memoryLimitKB int, command string) []string {
	memory := strconv.Itoa(memoryLimitKB) + "k"
	return []string{
		"create",
		"--network", "none",
		"--cpus", "1.0",
		"--memory", memory,
		"--memory-swap", memory,
		"--pids-limit", "64",
		"--read-only",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=64m",
		"--tmpfs", "/work:rw,exec,nosuid,size=128m",
		"-w", "/work",
		e.image,
		"sh", "-lc", command,
	}
}

func commandOutput(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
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
