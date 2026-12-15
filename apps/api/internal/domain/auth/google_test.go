package auth

import (
	"errors"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("sin entropía")
}

func TestGenerateState_Success(t *testing.T) {
	state, err := generateState()
	require.NoError(t, err)
	require.Regexp(t, regexp.MustCompile(`^[0-9a-f]{32}$`), state)

	other, err := generateState()
	require.NoError(t, err)
	require.NotEqual(t, state, other)
}

func TestGenerateState_Error(t *testing.T) {
	state, err := generateStateFrom(failingReader{})
	require.Error(t, err)
	require.Empty(t, state)
}
