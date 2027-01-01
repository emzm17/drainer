package kube

import (
	"context"
	"fmt"

	"github.com/emzm17/drainer/internal/calculations"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// CollectPodsByNode lists all active, evictable pods and groups their resource requests by node name.
func CollectPodsByNode(ctx context.Context, clientset *kubernetes.Clientset) (
	map[string][]calculations.PodRequest, error) {
	pods, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	podByNode := make(map[string][]calculations.PodRequest)

	for _, pod := range pods.Items {
		if pod.Spec.NodeName == "" || !shouldEvict(pod) {
			continue
		}

		cpuMilli, memBytes := podRequests(pod)

		podByNode[pod.Spec.NodeName] = append(podByNode[pod.Spec.NodeName], calculations.PodRequest{
			Name:   fmt.Sprintf("%s/%s", pod.Namespace, pod.Name),
			CPU:    cpuMilli,
			Memory: memBytes,
		})
	}

	return podByNode, nil
}

// podRequests sums the CPU (in millicores) and memory (in bytes) requests
// of all containers in the pod.
func podRequests(pod v1.Pod) (cpuMilli float64, memBytes float64) {
	for _, c := range pod.Spec.Containers {
		cpuMilli += float64(c.Resources.Requests.Cpu().MilliValue())
		memBytes += float64(c.Resources.Requests.Memory().Value())
	}
	return cpuMilli, memBytes
}
