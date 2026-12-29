package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/emzm17/drainer/internal/calculations"
	"github.com/emzm17/drainer/internal/metrics"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

type NodePool struct {
	Name     string
	CPUMilli int64
	MemBytes int64
}

func main() {
	// start := time.Now()
	logger := log.New(os.Stdout, "[drainer]", log.LstdFlags|log.Lmsgprefix)

	clientset, err := newKubernetesClient()
	if err != nil {
		logger.Fatalf("Failed to create kubernetes client: %v", err)
	}

	metricsset, err := newMetricsClient()
	if err != nil {
		logger.Fatalf("Failed to create kubernetes metrics client: %v", err)
	}

	// nodes, err := listAllNodeForApps(clientset)
	// if err != nil {
	// 	logger.Fatalf("Failed to get application nodepools: %v", err)
	// }

	// nodesListWithMetrics, err := GetNodePoolTop()
	// if err != nil {
	// 	logger.Fatalf("Failed to get list nodepool with metrics %v", err)
	// }

	// var newNodeslist []NodePool

	// for _, node := range nodesListWithMetrics {
	// 	found := slices.ContainsFunc(nodes.Items, func(n v1.Node) bool {
	// 		return n.Name == node.Name
	// 	})
	// 	if found {
	// 		newNodeslist = append(newNodeslist, NodePool{
	// 			Name:     node.Name,
	// 			CPUMilli: node.CPUMilli,
	// 			MemBytes: node.MemBytes,
	// 		})
	// 	}
	// }
	// slices.Sort

	cpuHistory := calculations.NewMovingAverage(30)
	memoryHistory := calculations.NewMovingAverage(30)

	nodes, err := metrics.Collect(context.Background(), clientset, metricsset)
	if err != nil {
		logger.Fatalf("Failed to collect current node metrics: %v", err)
	}

	// Add CPU and memory samples
	for _, node := range nodes {
		cpuHistory.Add(node.Name, node.CPUUsage)
		memoryHistory.Add(node.Name, node.MemoryUsage)
	}

	// Calculate moving averages
	for i := range nodes {
		nodes[i].CPUUsage = cpuHistory.Average(nodes[i].Name)
		nodes[i].MemoryUsage = memoryHistory.Average(nodes[i].Name)
	}

	candidates := calculations.Threshold(nodes, 30, 40)

	fmt.Println("Underutilized nodes:", candidates)

}

func newKubernetesClient() (*kubernetes.Clientset, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("unable to get in-cluster config: %w", err)
	}
	Clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("unable to create clientset: %w", err)
	}

	return Clientset, nil
}

func newMetricsClient() (*metricsclient.Clientset, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("unable to get in-cluster config: %w", err)
	}
	Clientset, err := metricsclient.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("unable to create clientset: %w", err)
	}

	return Clientset, nil
}

func listAllNodeForApps(clientset *kubernetes.Clientset) (*v1.NodeList, error) {
	nodes, err := clientset.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{
		LabelSelector: "kubernetes.azure.com/application=apparm",
	})
	if err != nil {
		return nil, fmt.Errorf("Failed to list nodepool with this labels: %w", err)
	}
	return nodes, nil
}

func GetNodePoolTop() ([]NodePool, error) {
	metricsClient, err := newMetricsClient()
	if err != nil {
		return nil, fmt.Errorf("Failed to get application Nodepool: %w", err)
	}
	metrics, err := metricsClient.MetricsV1beta1().NodeMetricses().List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("Failed to get metrics of Nodepool: %w", err)
	}

	var nodepool []NodePool
	for _, node := range metrics.Items {
		nodepool = append(nodepool, NodePool{
			Name:     node.Name,
			CPUMilli: node.Usage.Cpu().MilliValue(),
			MemBytes: node.Usage.Memory().Value(),
		})
	}

	slices.SortFunc(nodepool, func(a, b NodePool) int {
		return cmp.Or(
			cmp.Compare(a.CPUMilli, b.CPUMilli), // lowest CPU first
			cmp.Compare(a.MemBytes, b.MemBytes), // then lowest memory
		)
	})

	return nodepool, err

}
