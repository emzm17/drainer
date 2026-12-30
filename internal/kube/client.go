package kube

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

func NewKubernetesClient() (*kubernetes.Clientset, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("unable to get in-cluster config: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("unable to create clientset: %w", err)
	}

	return clientset, nil
}

func NewMetricsClient() (*metricsclient.Clientset, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("unable to get in-cluster config: %w", err)
	}
	clientset, err := metricsclient.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("unable to create clientset: %w", err)
	}

	return clientset, nil
}
