package judge

import (
	"errors"
	"testing"
)

func TestClassifyRunFailureMapsTimeout(t *testing.T) {
	got := ClassifyRunFailure(true, nil, "")
	if got != VerdictTLE {
		t.Fatalf("expected TLE, got %s", got)
	}
}

func TestClassifyRunFailureMapsMemoryKilled(t *testing.T) {
	got := ClassifyRunFailure(false, exitCodeError{code: 137}, "Killed")
	if got != VerdictMLE {
		t.Fatalf("expected MLE, got %s", got)
	}
}

func TestClassifyRunFailureMapsRuntimeError(t *testing.T) {
	got := ClassifyRunFailure(false, exitCodeError{code: 1}, "panic")
	if got != VerdictRE {
		t.Fatalf("expected RE, got %s", got)
	}
}

func TestClassifyRunFailureMapsInfrastructureError(t *testing.T) {
	got := ClassifyRunFailure(false, errors.New("docker: command not found"), "")
	if got != VerdictIE {
		t.Fatalf("expected IE, got %s", got)
	}
}

type exitCodeError struct {
	code int
}

func (e exitCodeError) Error() string {
	return "exit status"
}

func (e exitCodeError) ExitCode() int {
	return e.code
}
