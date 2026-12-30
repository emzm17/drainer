package metrics

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

type NodeUsage struct {
	Name           string
	CPUUsage       float64
	MemoryUsage    float64
	CPUCapacity    float64
	MemoryCapacity float64
}

// This function is for collecting the metrics of the nodes and returning the NodeUsage struct
// NodeUsage struct contains the name of the node, the CPU usage, the memory usage, the CPU capacity, and the memory capacity.
func Collect(ctx context.Context, kubeclient *kubernetes.Clientset, metricsclient *metricsclient.Clientset, labelSelector string) ([]NodeUsage, error) {
	// Only nodes matching labelSelector are collected.
	listOpts := metav1.ListOptions{LabelSelector: labelSelector}

	nodeMetrics, err := metricsclient.MetricsV1beta1().NodeMetricses().List(ctx, listOpts)
	if err != nil {
		return nil, fmt.Errorf("Failed to get list nodes with metrics: %w", err)
	}

	node, err := kubeclient.CoreV1().Nodes().List(ctx, listOpts)
	if err != nil {
		return nil, fmt.Errorf("Failed to get list nodes: %w", err)
	}

	capacityMap := make(map[string]corev1.ResourceList)

	for _, node := range node.Items {
		capacityMap[node.Name] = node.Status.Allocatable
	}

	var results []NodeUsage

	for _, metrics := range nodeMetrics.Items {
		capacity, exists := capacityMap[metrics.Name]
		if !exists {
			continue
		}

		cpuCapacity := capacity.Cpu().MilliValue()
		memoryCapacity := capacity.Memory().Value()

		if cpuCapacity <= 0 || memoryCapacity <= 0 {
			continue
		}

		results = append(results, NodeUsage{
			Name:     metrics.Name,
			CPUUsage: float64(metrics.Usage.Cpu().MilliValue()) / float64(cpuCapacity) * 100,

			MemoryUsage: float64(metrics.Usage.Memory().Value()) /
				float64(memoryCapacity) * 100,

			CPUCapacity:    float64(cpuCapacity),
			MemoryCapacity: float64(memoryCapacity),
		})
	}
	return results, nil
}
