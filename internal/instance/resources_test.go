package instance

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lxc/incus/v7/shared/api"
)

func TestResourceUsage(t *testing.T) {
	root := map[string]map[string]string{"root": {"type": "disk", "path": "/", "pool": "local"}}

	// Virtual machines get default limits, containers and untyped requests don't.
	cpu, memory, disk, err := ResourceUsage(map[string]string{}, root, api.InstanceTypeVM)
	require.NoError(t, err)
	require.Equal(t, int64(1), cpu)
	require.Equal(t, int64(1024*1024*1024), memory)
	require.Equal(t, int64(10*1024*1024*1024), disk)

	cpu, memory, disk, err = ResourceUsage(map[string]string{}, root, api.InstanceTypeAny)
	require.NoError(t, err)
	require.Zero(t, cpu+memory+disk)

	// Pinned CPUs are counted.
	cpu, memory, _, err = ResourceUsage(map[string]string{"limits.cpu": "0-3,8", "limits.memory": "2GiB"}, root, api.InstanceTypeContainer)
	require.NoError(t, err)
	require.Equal(t, int64(5), cpu)
	require.Equal(t, int64(2*1024*1024*1024), memory)
}
