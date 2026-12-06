package containerdexecutor

import (
	"context"
	"testing"

	"github.com/containerd/containerd"
	"github.com/moby/buildkit/executor"
	gatewayapi "github.com/moby/buildkit/frontend/gateway/pb"
	"github.com/moby/buildkit/solver/pb"
	"github.com/moby/buildkit/util/network"
	"github.com/stretchr/testify/require"
)

func TestContainerdUnknownExitStatus(t *testing.T) {
	// There are assumptions in the containerd executor that the UnknownExitStatus
	// used in errdefs.ExitError matches the variable in the containerd package.
	if containerd.UnknownExitStatus != gatewayapi.UnknownExitStatus {
		t.Fatalf("containerd.UnknownExitStatus != errdefs.UnknownExitStatus")
	}
}

func TestContainerdRunInvalidContainerID(t *testing.T) {
	w := &containerdExecutor{
		root:             t.TempDir(),
		networkProviders: map[pb.NetMode]network.Provider{},
		running:          make(map[string]*containerState),
	}

	for _, id := range []string{"../escape", "..", "a/b", "a\\b"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
	}
	require.Empty(t, w.running)
}
