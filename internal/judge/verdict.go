package judge

import (
	"strings"

	"online-judge-lite/internal/model"
)

const (
	VerdictPending = model.VerdictPending
	VerdictRunning = model.VerdictRunning
	VerdictAC      = model.VerdictAC
	VerdictWA      = model.VerdictWA
	VerdictTLE     = model.VerdictTLE
	VerdictMLE     = model.VerdictMLE
	VerdictCE      = model.VerdictCE
	VerdictRE      = model.VerdictRE
	VerdictIE      = model.VerdictIE
)

type exitCoder interface {
	ExitCode() int
}

func ClassifyRunFailure(timedOut bool, err error, stderr string) model.Verdict {
	if timedOut {
		return model.VerdictTLE
	}
	if err == nil {
		return model.VerdictAC
	}
	lowerStderr := strings.ToLower(stderr)
	if exitErr, ok := err.(exitCoder); ok {
		if exitErr.ExitCode() == 137 || exitErr.ExitCode() == 143 || strings.Contains(lowerStderr, "killed") {
			return model.VerdictMLE
		}
		return model.VerdictRE
	}
	if strings.Contains(strings.ToLower(err.Error()), "executable file not found") ||
		strings.Contains(strings.ToLower(err.Error()), "command not found") ||
		strings.Contains(strings.ToLower(err.Error()), "cannot find") {
		return model.VerdictIE
	}
	return model.VerdictIE
}
