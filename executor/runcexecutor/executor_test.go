//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/moby/buildkit/solver/pb"
	"github.com/moby/buildkit/util/network"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "root")
	require.NoError(t, os.MkdirAll(root, 0o711))

	w := &runcExecutor{
		root:             root,
		networkProviders: map[pb.NetMode]network.Provider{},
		running:          make(map[string]chan error),
	}

	for _, id := range []string{"../escape", "..", "a/b", "/escape"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
	}

	_, err := os.Stat(filepath.Join(root, "..", "escape"))
	require.True(t, os.IsNotExist(err), "container bundle must not be created outside of the executor root")
	require.Empty(t, w.running)
}
