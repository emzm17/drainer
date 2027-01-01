package optimizer

import (
	"fmt"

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

		fmt.Printf("\nCandidate: %s\n", candidate.Name)
		fmt.Printf("Pods to migrate: %+v\n", trailPods)
		fmt.Printf("Destination nodes: %+v\n", trailNodes)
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

// BuildDestinationNodes converts non-candidate nodes into DestinationNodes with available capacity.
func BuildDestinationNodes(
	allNodes []metrics.NodeUsage,
	candidates []metrics.NodeUsage,
) []calculations.DestinationNode {
	candidateSet := make(map[string]struct{}, len(candidates))
	for _, c := range candidates {
		candidateSet[c.Name] = struct{}{}
		fmt.Printf("candidate node that is already to be drain: %s", c.Name)
	}

	var destinations []calculations.DestinationNode
	for _, node := range allNodes {
		fmt.Printf("all nodes scanning before, decicde %s", node.Name)
		if _, isCandidate := candidateSet[node.Name]; isCandidate {
			continue
		}

		availCPU := node.CPUCapacity * (1 - node.CPUUsage/100)
		availMem := node.MemoryCapacity * (1 - node.MemoryUsage/100)

		if availCPU < 0 {
			availCPU = 0
		}
		if availMem < 0 {
			availMem = 0
		}

		destinations = append(destinations, calculations.DestinationNode{
			Name:            node.Name,
			AvailableCPU:    availCPU,
			AvailableMemory: availMem,
			Pods:            []string{},
		})
	}

	return destinations
}
