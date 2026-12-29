package calculations

import "github.com/emzm17/drainer/internal/metrics"

func Threshold(
	nodes []metrics.NodeUsage,
	cpuThreshold float64,
	memoryThreshold float64,
) []metrics.NodeUsage {
	var candidates []metrics.NodeUsage

	for _, node := range nodes {
		if node.CPUUsage < cpuThreshold && node.MemoryUsage < memoryThreshold {
			candidates = append(candidates, node)
		}
	}
	return candidates
}
