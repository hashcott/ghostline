package rpc

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultGroups_AdminOnly(t *testing.T) {
	require.Equal(t, []string{"admin"}, DefaultGroups) // wheel holds only root on macOS
}
