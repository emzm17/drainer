package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/emzm17/drainer/internal/calculations"
	"github.com/emzm17/drainer/internal/kube"
	"github.com/emzm17/drainer/internal/metrics"
	"github.com/emzm17/drainer/internal/optimizer"
)

// nodeLabelSelector limits the drainer to the application nodepool.
const nodeLabelSelector = "kubernetes.azure.com/application=apparm"

func main() {
	logger := log.New(os.Stdout, "[drainer]", log.LstdFlags|log.Lmsgprefix)

	clientset, err := kube.NewKubernetesClient()
	if err != nil {
		logger.Fatalf("Failed to create kubernetes client: %v", err)
	}

	metricsset, err := kube.NewMetricsClient()
	if err != nil {
		logger.Fatalf("Failed to create kubernetes metrics client: %v", err)
	}

	cpuHistory := calculations.NewMovingAverage(30)
	memoryHistory := calculations.NewMovingAverage(30)

	nodes, err := metrics.Collect(context.Background(), clientset, metricsset, nodeLabelSelector)
	if err != nil {
		logger.Fatalf("Failed to collect current node metrics: %v", err)
	}

	for _, node := range nodes {
		cpuHistory.Add(node.Name, node.CPUUsage)
		memoryHistory.Add(node.Name, node.MemoryUsage)
	}

	for i := range nodes {
		nodes[i].CPUUsage = cpuHistory.Average(nodes[i].Name)
		nodes[i].MemoryUsage = memoryHistory.Average(nodes[i].Name)
	}

	candidates := calculations.Threshold(nodes, 30, 40)
	fmt.Println("Underutilized nodes:", candidates)

	if len(candidates) == 0 {
		logger.Println("No underutilized nodes found")
		return
	}

	podByNode, err := kube.CollectPodsByNode(context.Background(), clientset)
	if err != nil {
		logger.Fatalf("Failed to collect pods by node: %v", err)
	}

	destinations := optimizer.BuildDestinationNodes(nodes, candidates)
	nodesToDrain := optimizer.SelectNodeToDrain(candidates, destinations, podByNode)

	logger.Printf("Selected nodes to drain: %v", nodesToDrain)
	dryRun := true // set to false when ready to actually cordon & drain
	for _, nodeName := range nodesToDrain {
		if dryRun {
			logger.Printf("[DRY RUN] Would cordon and drain node: %s", nodeName)
			continue
		}
		logger.Printf("Draining node: %s", nodeName)
		if err := kube.DrainNode(context.Background(), clientset, nodeName, 5*time.Minute); err != nil {
			logger.Printf("Failed to drain node %s: %v", nodeName, err)
			continue
		}
		logger.Printf("Successfully drained node: %s", nodeName)
	}
}
