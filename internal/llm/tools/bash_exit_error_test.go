package tools

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAFailedCommandIsAnErrorResult(t *testing.T) {
	r, _ := bashRun(t, `echo out; false`)
	assert.True(t, r.IsError, "a command that exited 1 was returned as a normal answer: %q", r.Content)
}

func TestACommandThatSucceedsIsNotAnErrorResult(t *testing.T) {
	r, _ := bashRun(t, `echo fine`)
	assert.False(t, r.IsError)
}
