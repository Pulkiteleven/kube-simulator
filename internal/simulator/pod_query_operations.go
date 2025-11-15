package simulator

import (
	"context"
	"fmt"
	"time"

	victoriaMetrics "kwok-simulator/pkg/victoria-metrics"
)

// PodQueryOperations handles pod-specific query operations
type PodQueryOperations struct {
	vmClient *victoriaMetrics.Client
}

// NewPodQueryOperations creates a new pod query operations instance
func NewPodQueryOperations() *PodQueryOperations {
	return &PodQueryOperations{
		vmClient: victoriaMetrics.NewClient(),
	}
}

// PodInfo represents information about a pod
type PodInfo struct {
	NodeName      string
	Namespace     string
	PodName       string
	CreatedByKind string
	CreatedByName string
}

// QueryPodsInNode queries Victoria Metrics for pods in a specific node
func (pq *PodQueryOperations) QueryPodsInNode(nodeName string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`(kube_pod_info{node=~"%s"})`, nodeName)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return pq.vmClient.Query(ctx, query, startTime, endTime, "1m")
}

// ExtractPodInfo extracts pod information from query result
func (pq *PodQueryOperations) ExtractPodInfo(queryResult *victoriaMetrics.QueryResult) []PodInfo {
	var pods []PodInfo

	for _, pod := range queryResult.Data.Result {
		podInfo := PodInfo{
			NodeName:      pod.Metric["node"],
			Namespace:     pod.Metric["namespace"],
			PodName:       pod.Metric["pod"],
			CreatedByKind: pod.Metric["created_by_kind"],
			CreatedByName: pod.Metric["created_by_name"],
		}
		pods = append(pods, podInfo)
	}

	return pods
}

// FilterNonDaemonSetPods filters out DaemonSet pods from the list
func (pq *PodQueryOperations) FilterNonDaemonSetPods(pods []PodInfo) []PodInfo {
	var filteredPods []PodInfo

	for _, pod := range pods {
		if pod.CreatedByKind != "DaemonSet" {
			filteredPods = append(filteredPods, pod)
		}
	}

	return filteredPods
}

// GetUniqueNamespaces extracts unique namespaces from pod list
func (pq *PodQueryOperations) GetUniqueNamespaces(pods []PodInfo) []string {
	namespaceMap := make(map[string]bool)
	var namespaces []string

	for _, pod := range pods {
		if !namespaceMap[pod.Namespace] {
			namespaceMap[pod.Namespace] = true
			namespaces = append(namespaces, pod.Namespace)
		}
	}

	return namespaces
}

// ProcessPodsInNode processes all pods in a node and returns filtered pod information
func (pq *PodQueryOperations) ProcessPodsInNode(nodeName string, startTime, endTime string) ([]PodInfo, error) {
	// Query pods in the node
	result, err := pq.QueryPodsInNode(nodeName, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query pods in node %s: %v", nodeName, err)
	}

	// Extract pod information
	pods := pq.ExtractPodInfo(result)

	// Filter out DaemonSet pods
	filteredPods := pq.FilterNonDaemonSetPods(pods)

	return filteredPods, nil
}

// GetPodMetrics queries for pod-specific metrics
func (pq *PodQueryOperations) GetPodMetrics(podName, namespace string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`kube_pod_status_phase{pod="%s", namespace="%s"}`, podName, namespace)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return pq.vmClient.Query(ctx, query, startTime, endTime, "1m")
}

// GetPodResourceUsage queries for pod resource usage metrics
func (pq *PodQueryOperations) GetPodResourceUsage(podName, namespace string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`kube_pod_container_resource_requests{pod="%s", namespace="%s"}`, podName, namespace)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return pq.vmClient.Query(ctx, query, startTime, endTime, "1m")
}
