package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDebugConstants(t *testing.T) {
	Debug = true
	assert.True(t, BodyLimit > 1024)
	assert.True(t, LimitMax > 1)
	assert.True(t, RateLimit() >= 1)
}

func TestReleaseConstants(t *testing.T) {
	Debug = false
	assert.True(t, BodyLimit > 1024)
	assert.True(t, LimitMax > 1)
	assert.True(t, RateLimit() >= 1)
}
