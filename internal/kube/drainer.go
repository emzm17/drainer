package kube

import (
	"context"
	"fmt"
	"time"

	v1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
)

// CordonNode marks a node as unschedulable.
func CordonNode(ctx context.Context, clientset *kubernetes.Clientset, nodeName string) error {
	patch := []byte(`{"spec":{"unschedulable":true"}}`)
	_, err := clientset.CoreV1().Nodes().Patch(ctx, nodeName, types.MergePatchType, patch, metav1.PatchOptions{})
	if err != nil {
		return fmt.Errorf("failed to cordon node %s: %w", nodeName, err)
	}
	return nil
}

// DrainNode drains a node by cordoning it, evicting all pods, and waiting for them to terminate.
func DrainNode(ctx context.Context, clientset *kubernetes.Clientset, nodeName string, timeout time.Duration) error {
	if err := CordonNode(ctx, clientset, nodeName); err != nil {
		return fmt.Errorf("failed to cordon node %s: %w", nodeName, err)
	}

	podList, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("spec.nodeName=%s", nodeName),
	})
	if err != nil {
		return fmt.Errorf("failed to list pods on node %s: %w", nodeName, err)
	}

	for _, pod := range podList.Items {
		if !isEvicted(pod) {
			continue
		}
		eviction := &policyv1.Eviction{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pod.Name,
				Namespace: pod.Namespace,
			},
		}
		if err := clientset.PolicyV1().Evictions(pod.Namespace).Evict(ctx, eviction); err != nil {
			return fmt.Errorf("failed to evict pod %s/%s: %w", pod.Namespace, pod.Name, err)
		}
	}

	return waitForPodsGone(ctx, clientset, nodeName, timeout)
}

func waitForPodsGone(ctx context.Context, clientset *kubernetes.Clientset, nodeName string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		podList, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{
			FieldSelector: fmt.Sprintf("spec.nodeName=%s", nodeName),
		})
		if err != nil {
			return fmt.Errorf("failed to list pods on node %s: %w", nodeName, err)
		}

		remaining := 0
		for _, pod := range podList.Items {
			if !isEvicted(pod) {
				remaining++
			}
		}
		if remaining == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for %d pods to drain from node %s", remaining, nodeName)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// isEvicted checks if a pod is evicted by checking the pod's deletion timestamp.
func isEvicted(pod v1.Pod) bool {
	return !pod.DeletionTimestamp.IsZero()
}

func isEvictable(pod v1.Pod) bool {
	// Skip finished pods
	if pod.Status.Phase == v1.PodSucceeded || pod.Status.Phase == v1.PodFailed {
		return false
	}
	// Skip static/mirror pods
	if _, isMirror := pod.Annotations[v1.MirrorPodAnnotationKey]; isMirror {
		return false
	}
	// Skip DaemonSet pods
	for _, owner := range pod.OwnerReferences {
		if owner.Kind == "DaemonSet" {
			return false
		}
	}
	return true
}
