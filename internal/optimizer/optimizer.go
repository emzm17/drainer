package optimizer

import (
	"github.com/emzm17/drainer/internal/calculations"
	"github.com/emzm17/drainer/internal/metrics"
)

func cloneNodes(nodes []calculations.DestinationNode) []calculations.DestinationNode {
	result := make([]calculations.DestinationNode, len(nodes))

	for i, node := range nodes {
		result[i] = node
		result[i].Pods = nil
	}
	return result
}

func SelectNodeToDrain(
	candidates []metrics.NodeUsage,
	destinationNodes []calculations.DestinationNode,
	podByNode map[string][]calculations.PodRequest,
) []string {
	var selected []string
	var selectedPods []calculations.PodRequest

	for _, candidate := range candidates {
		trailPods := append(
			append([]calculations.PodRequest{}, selectedPods...), podByNode[candidate.Name]...,
		)
		trailNodes := cloneNodes(destinationNodes)

		_, canFit := calculations.FirstFitDecreasing(
			trailPods, trailNodes,
		)

		if canFit {
			selected = append(selected, candidate.Name)
			selectedPods = trailPods
		}

	}
	return selected
}
