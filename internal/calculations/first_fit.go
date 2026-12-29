package calculations

import "sort"

type PodRequest struct {
	Name   string
	CPU    float64
	Memory float64
}

type DestinationNode struct {
	Name            string
	AvailableCPU    float64
	AvailableMemory float64
	Pods            []string
}

func FirstFitDecreasing(pods []PodRequest, nodes []DestinationNode) ([]DestinationNode, bool) {

	// sort pods from largest CPU request to smallest.
	sort.Slice(pods, func(i, j int) bool {
		return pods[i].CPU > pods[j].CPU
	})

	for _, pod := range pods {
		placed := false

		for i := range nodes {
			if nodes[i].AvailableCPU >= pod.CPU && nodes[i].AvailableMemory >= pod.Memory {
				nodes[i].AvailableCPU -= pod.CPU
				nodes[i].AvailableMemory -= pod.Memory

				nodes[i].Pods = append(nodes[i].Pods, pod.Name)

				placed = true
				break
			}
		}
		if !placed {
			return nodes, false
		}

	}
	return nodes, true
}
