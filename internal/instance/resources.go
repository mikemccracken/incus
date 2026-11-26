package instance

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lxc/incus/v7/internal/server/instance/drivers/qemudefault"
	"github.com/lxc/incus/v7/internal/server/storage/drivers/storagedefault"
	"github.com/lxc/incus/v7/shared/api"
	"github.com/lxc/incus/v7/shared/resources"
	"github.com/lxc/incus/v7/shared/units"
	"github.com/lxc/incus/v7/shared/validate"
)

// CPUUsage returns an instance's expected CPU usage.
func CPUUsage(instConfig map[string]string, instType api.InstanceType) (int64, error) {
	limitsCPU := instConfig["limits.cpu"]
	if limitsCPU == "" {
		if instType == api.InstanceTypeVM {
			// Apply VM CPU cores defaults if not specified.
			return qemudefault.CPUCores, nil
		}

		return 0, nil
	}

	// Check if using shared CPU limits.
	cpuUsage, err := strconv.ParseInt(limitsCPU, 10, 64)
	if err != nil && instType == api.InstanceTypeVM && strings.Contains(limitsCPU, "=") {
		// Or compute the total from an explicit CPU topology.
		sockets, cores, threads, err := validate.ParseCPUTopology(limitsCPU)
		if err != nil {
			return -1, fmt.Errorf("Failed parsing instance resources limits.cpu: %w", err)
		}

		return int64(sockets * cores * threads), nil
	} else if err != nil {
		// Or get count of pinned CPUs.
		pinnedCPUs, err := resources.ParseCpuset(limitsCPU)
		if err != nil {
			return -1, fmt.Errorf("Failed parsing instance resources limits.cpu: %w", err)
		}

		return int64(len(pinnedCPUs)), nil
	}

	return cpuUsage, nil
}

// ResourceUsage returns an instance's expected CPU, memory and disk usage.
func ResourceUsage(instConfig map[string]string, instDevices map[string]map[string]string, instType api.InstanceType) (int64, int64, int64, error) {
	var err error

	limitsMemory := instConfig["limits.memory"]
	memoryUsage := int64(0)
	diskUsage := int64(0)

	cpuUsage, err := CPUUsage(instConfig, instType)
	if err != nil {
		return -1, -1, -1, err
	}

	// Parse limits.memory.
	memoryLimitStr := limitsMemory

	// Apply VM memory limit defaults if not specified.
	if instType == api.InstanceTypeVM && memoryLimitStr == "" {
		memoryLimitStr = qemudefault.MemSize
	}

	if memoryLimitStr != "" {
		memoryLimit, err := units.ParseByteSizeString(memoryLimitStr)
		if err != nil {
			return -1, -1, -1, fmt.Errorf("Failed parsing instance resources limits.memory: %w", err)
		}

		memoryUsage = int64(memoryLimit)
	}

	// Parse root disk size.
	_, rootDiskConfig, err := GetRootDiskDevice(instDevices)
	if err == nil {
		rootDiskSizeStr := rootDiskConfig["size"]

		// Apply VM root disk size defaults if not specified.
		if instType == api.InstanceTypeVM && rootDiskSizeStr == "" {
			rootDiskSizeStr = storagedefault.BlockSize
		}

		if rootDiskSizeStr != "" {
			rootDiskSize, err := units.ParseByteSizeString(rootDiskSizeStr)
			if err != nil {
				return -1, -1, -1, fmt.Errorf("Failed parsing instance resources root disk size: %w", err)
			}

			diskUsage = int64(rootDiskSize)
		}
	}

	return cpuUsage, memoryUsage, diskUsage, nil
}
