package kube

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	v1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
)

// CordonNode marks a node as unschedulable.
func CordonNode(ctx context.Context, clientset *kubernetes.Clientset, nodeName string) error {
	patch := []byte(`{"spec":{"unschedulable":true}}`)
	_, err := clientset.CoreV1().Nodes().Patch(ctx, nodeName, types.MergePatchType, patch, metav1.PatchOptions{})
	if err != nil {
		return fmt.Errorf("failed to cordon node %s: %w", nodeName, err)
	}
	return nil
}

// DrainNode drains a node by cordoning it, evicting all pods, and waiting for them to terminate.
func DrainNode(ctx context.Context, clientset *kubernetes.Clientset, nodeName string, timeout time.Duration) error {
	slog.Info("Starting node drain", "node", nodeName)

	// Step 1: Cordon node
	slog.Info("Cordoning node", "node", nodeName)

	if err := CordonNode(ctx, clientset, nodeName); err != nil {
		slog.Error("Failed to cordon node",
			"node", nodeName,
			"error", err,
		)
		return fmt.Errorf("failed to cordon node %s: %w", nodeName, err)
	}

	slog.Info("Node cordoned successfully", "node", nodeName)

	// Step 2: List pods running on the node
	slog.Info("Listing pods on node", "node", nodeName)

	podList, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("spec.nodeName=%s", nodeName),
	})

	if err != nil {
		slog.Error("Failed to list pods",
			"node", nodeName,
			"error", err,
		)
		return fmt.Errorf("failed to list pods on node %s: %w", nodeName, err)
	}

	slog.Info("Pods discovered",
		"node", nodeName,
		"total_pods", len(podList.Items),
	)

	// Step 3: Evict eligible pods
	evictedCount := 0
	skippedCount := 0

	for _, pod := range podList.Items {

		podName := pod.Namespace + "/" + pod.Name

		if !shouldEvict(pod) {
			skippedCount++

			slog.Info("Skipping pod",
				"pod", podName,
				"reason", "not eligible for eviction",
			)
			continue
		}

		slog.Info("Evicting pod", "pod", podName)

		eviction := &policyv1.Eviction{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pod.Name,
				Namespace: pod.Namespace,
			},
		}

		if err := clientset.PolicyV1().
			Evictions(pod.Namespace).
			Evict(ctx, eviction); err != nil {

			slog.Error("Pod eviction failed",
				"pod", podName,
				"error", err,
			)

			return fmt.Errorf("failed to evict pod %s: %w", podName, err)
		}

		evictedCount++

		slog.Info("Pod eviction request accepted",
			"pod", podName,
		)
	}

	slog.Info("Pod eviction requests completed",
		"node", nodeName,
		"eviction_requests", evictedCount,
		"skipped_pods", skippedCount,
	)

	// Step 4: Wait for pods to disappear
	slog.Info("Waiting for pods to terminate",
		"node", nodeName,
		"timeout", timeout.String(),
	)

	if err := waitForPodsToDrain(ctx, clientset, nodeName, timeout); err != nil {
		slog.Error("Failed waiting for pods to terminate",
			"node", nodeName,
			"error", err,
		)
		return fmt.Errorf("failed waiting for pods on node %s: %w", nodeName, err)
	}

	slog.Info("Node drained successfully",
		"node", nodeName,
	)

	return nil
}

func waitForPodsToDrain(
	ctx context.Context, clientset *kubernetes.Clientset, nodeName string, timeout time.Duration,
) error {

	deadline := time.Now().Add(timeout)

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	slog.Info("Waiting for pods to drain",
		"node", nodeName,
		"timeout", timeout,
	)

	for {
		// Check context cancellation
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("context cancelled while waiting for node %s: %w", nodeName, err)
		}

		// Check timeout
		if time.Until(deadline) <= 0 {
			return fmt.Errorf("timed out waiting for pods to drain from node %s", nodeName)
		}

		// List pods assigned to the node
		podList, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{
			FieldSelector: fmt.Sprintf("spec.nodeName=%s", nodeName),
		})
		if err != nil {
			slog.Error("Failed to list pods",
				"node", nodeName,
				"error", err,
			)
			return fmt.Errorf("failed to list pods on node %s: %w", nodeName, err)
		}

		remaining := 0

		for _, pod := range podList.Items {
			// Skip DaemonSet-managed pods
			isDaemonSet := false

			for _, owner := range pod.OwnerReferences {
				if owner.Kind == "DaemonSet" {
					isDaemonSet = true
					break
				}
			}

			if isDaemonSet {
				slog.Info("Ignoring DaemonSet pod",
					"pod", pod.Name,
					"namespace", pod.Namespace,
				)
				continue
			}

			// Count only remaining workload pods
			remaining++
		}

		slog.Info("Checking remaining pods",
			"node", nodeName,
			"remaining", remaining,
		)

		// All pods have been removed
		if remaining == 0 {
			slog.Info("All pods successfully drained",
				"node", nodeName,
			)
			return nil
		}

		// Wait before checking again
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled while draining node %s: %w", nodeName, ctx.Err())

		case <-time.After(time.Until(deadline)):
			return fmt.Errorf("timed out waiting for %d pods to drain from node %s", remaining, nodeName)

		case <-ticker.C:
		}
	}
}

// isEvicted checks if a pod is evicted by checking the pod's deletion timestamp.
func shouldEvict(pod v1.Pod) bool {
	// Skip pods that are already terminating.
	if pod.DeletionTimestamp != nil {
		return false
	}

	// Skip mirror pods created by static pod manifests.
	if _, exists := pod.Annotations[v1.MirrorPodAnnotationKey]; exists {
		return false
	}

	// Skip DaemonSet-managed pods.
	for _, owner := range pod.OwnerReferences {
		if owner.Kind == "DaemonSet" {
			return false
		}
	}

	// Skip completed pods.
	if pod.Status.Phase == v1.PodSucceeded ||
		pod.Status.Phase == v1.PodFailed {
		return false
	}

	return true
}
