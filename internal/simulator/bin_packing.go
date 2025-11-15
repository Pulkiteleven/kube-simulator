package simulator

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
// Bin-Packing Algorithm for Optimal Node Provisioning
// ============================================================================

// PodResourceRequirements represents a pod's resource requirements
type PodResourceRequirements struct {
	Name      string
	Namespace string
	CPUMillis int64 // CPU in millicores
	MemoryMB  int64 // Memory in MB
}

// NodeCapacity represents a node's available capacity
type NodeCapacity struct {
	CPUMillis int64 // CPU in millicores
	MemoryMB  int64 // Memory in MB
}

// NodeBin represents a node bin for packing pods
type NodeBin struct {
	Index           int
	RemainingCPU    int64
	RemainingMemory int64
	AssignedPods    []string
}

// BinPackingResult contains the result of the bin-packing calculation
type BinPackingResult struct {
	RequiredNodes int
	Bins          []NodeBin
	TotalPods     int
	UnpackedPods  []string // Pods that couldn't fit
}

// GetPendingPodsResourceRequirements fetches all pending pods and their resource requirements
func (ew *EventWatcher) GetPendingPodsResourceRequirements() ([]PodResourceRequirements, error) {
	fmt.Printf("KWOK: Fetching pending pods and their resource requirements\n")

	// Get all pending pods using kubectl
	args := []string{"get", "pods", "--all-namespaces", "--field-selector", "status.phase=Pending", "-o", "json"}
	output, err := ew.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending pods: %v", err)
	}

	// Parse the JSON output
	var podList struct {
		Items []struct {
			Metadata struct {
				Name            string `json:"name"`
				Namespace       string `json:"namespace"`
				OwnerReferences []struct {
					Kind string `json:"kind"`
					Name string `json:"name"`
				} `json:"ownerReferences"`
				Labels map[string]string `json:"labels"`
			} `json:"metadata"`
			Spec struct {
				Containers []struct {
					Name      string `json:"name"`
					Resources struct {
						Requests struct {
							CPU    string `json:"cpu"`
							Memory string `json:"memory"`
						} `json:"requests"`
						Limits struct {
							CPU    string `json:"cpu"`
							Memory string `json:"memory"`
						} `json:"limits"`
					} `json:"resources"`
				} `json:"containers"`
			} `json:"spec"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &podList); err != nil {
		return nil, fmt.Errorf("failed to parse pods JSON: %v", err)
	}

	var podRequirements []PodResourceRequirements

	for _, pod := range podList.Items {
		// Create unique pod identifier
		podKey := fmt.Sprintf("%s/%s", pod.Metadata.Namespace, pod.Metadata.Name)

		// Check if this pod has already been processed (thread-safe access)
		ew.mu.RLock()
		_, alreadyProcessed := ew.processedPods[podKey]
		ew.mu.RUnlock()

		if alreadyProcessed {
			fmt.Printf("KWOK: Skipping already processed pod: %s\n", podKey)
			continue
		}

		// Mark pod as processed (thread-safe access)
		ew.mu.Lock()
		ew.processedPods[podKey] = time.Now()
		ew.mu.Unlock()

		// Filter out system pods and DaemonSets
		if !ew.shouldTriggerNodeCreation(pod.Metadata.Name, pod.Metadata.Namespace,
			pod.Metadata.OwnerReferences, pod.Metadata.Labels) {
			continue
		}

		// Calculate total resource requirements for all containers in the pod
		var totalCPU int64
		var totalMemory int64

		for _, container := range pod.Spec.Containers {
			// Use requests if available, otherwise use limits
			cpuStr := container.Resources.Requests.CPU
			memStr := container.Resources.Requests.Memory

			if cpuStr == "" {
				cpuStr = container.Resources.Limits.CPU
			}
			if memStr == "" {
				memStr = container.Resources.Limits.Memory
			}

			// Parse CPU (convert to millicores)
			cpuMillis, err := parseCPU(cpuStr)
			if err != nil {
				fmt.Printf("Warning: Failed to parse CPU for pod %s/%s container %s: %v, defaulting to 100m\n",
					pod.Metadata.Namespace, pod.Metadata.Name, container.Name, err)
				cpuMillis = 100 // Default to 100m if parsing fails
			}

			// Parse Memory (convert to MB)
			memoryMB, err := parseMemory(memStr)
			if err != nil {
				fmt.Printf("Warning: Failed to parse memory for pod %s/%s container %s: %v, defaulting to 128Mi\n",
					pod.Metadata.Namespace, pod.Metadata.Name, container.Name, err)
				memoryMB = 128 // Default to 128MB if parsing fails
			}

			totalCPU += cpuMillis
			totalMemory += memoryMB
		}

		// Add default resources if no resources specified
		if totalCPU == 0 {
			totalCPU = 100 // Default 100m
		}
		if totalMemory == 0 {
			totalMemory = 128 // Default 128Mi
		}

		podRequirements = append(podRequirements, PodResourceRequirements{
			Name:      pod.Metadata.Name,
			Namespace: pod.Metadata.Namespace,
			CPUMillis: totalCPU,
			MemoryMB:  totalMemory,
		})

		fmt.Printf("KWOK: Pending pod %s/%s requires CPU: %dm, Memory: %dMi\n",
			pod.Metadata.Namespace, pod.Metadata.Name, totalCPU, totalMemory)
	}

	fmt.Printf("KWOK: Found %d pending pods requiring scheduling\n", len(podRequirements))
	return podRequirements, nil
}

// GetNodeCapacity extracts node capacity from the node template
func (npo *NodePoolOperations) GetNodeCapacity(nodePoolID string) (NodeCapacity, error) {
	fmt.Printf("KWOK: Getting node capacity for node pool: %s\n", nodePoolID)

	// Get the node pool configuration which contains the node template
	nodePool, err := npo.GetNodePool(nodePoolID)
	if err != nil {
		return NodeCapacity{}, fmt.Errorf("failed to get node pool: %v", err)
	}

	// Parse the YAML to extract capacity
	var nodeSpec struct {
		Status struct {
			Capacity struct {
				CPU    string `json:"cpu"`
				Memory string `json:"memory"`
			} `json:"capacity"`
			Allocatable struct {
				CPU    string `json:"cpu"`
				Memory string `json:"memory"`
			} `json:"allocatable"`
		} `json:"status"`
	}

	// Convert YAML to JSON for easier parsing
	jsonBytes, err := npo.yamlSimplifier.ConvertYAMLToJSON([]byte(nodePool.NodeYAML))
	if err != nil {
		return NodeCapacity{}, fmt.Errorf("failed to convert YAML to JSON: %v", err)
	}

	if err := json.Unmarshal(jsonBytes, &nodeSpec); err != nil {
		return NodeCapacity{}, fmt.Errorf("failed to parse node spec: %v", err)
	}

	// Use allocatable resources (more realistic than capacity)
	cpuStr := nodeSpec.Status.Allocatable.CPU
	memStr := nodeSpec.Status.Allocatable.Memory

	if cpuStr == "" {
		cpuStr = nodeSpec.Status.Capacity.CPU
	}
	if memStr == "" {
		memStr = nodeSpec.Status.Capacity.Memory
	}

	cpuMillis, err := parseCPU(cpuStr)
	if err != nil {
		return NodeCapacity{}, fmt.Errorf("failed to parse node CPU: %v", err)
	}

	memoryMB, err := parseMemory(memStr)
	if err != nil {
		return NodeCapacity{}, fmt.Errorf("failed to parse node memory: %v", err)
	}

	// Reserve 10% for system pods and overhead
	cpuMillis = int64(float64(cpuMillis) * 0.9)
	memoryMB = int64(float64(memoryMB) * 0.9)

	capacity := NodeCapacity{
		CPUMillis: cpuMillis,
		MemoryMB:  memoryMB,
	}

	fmt.Printf("KWOK: Node capacity - CPU: %dm, Memory: %dMi (after 10%% system reservation)\n",
		capacity.CPUMillis, capacity.MemoryMB)

	return capacity, nil
}

// CalculateRequiredNodes uses bin-packing algorithm to determine minimum nodes needed
func CalculateRequiredNodes(pods []PodResourceRequirements, nodeCapacity NodeCapacity) BinPackingResult {
	fmt.Printf("KWOK: Calculating minimum nodes required using First Fit Decreasing algorithm\n")
	fmt.Printf("KWOK: Node capacity - CPU: %dm, Memory: %dMi\n", nodeCapacity.CPUMillis, nodeCapacity.MemoryMB)
	fmt.Printf("KWOK: Total pods to pack: %d\n", len(pods))

	if len(pods) == 0 {
		return BinPackingResult{
			RequiredNodes: 0,
			Bins:          []NodeBin{},
			TotalPods:     0,
			UnpackedPods:  []string{},
		}
	}

	// Sort pods by resource requirements in descending order (First Fit Decreasing heuristic)
	// This typically gives better packing than random order
	sortedPods := make([]PodResourceRequirements, len(pods))
	copy(sortedPods, pods)

	sort.Slice(sortedPods, func(i, j int) bool {
		// Sort by total resource score (weighted sum of CPU and memory)
		scoreI := float64(sortedPods[i].CPUMillis)/float64(nodeCapacity.CPUMillis) +
			float64(sortedPods[i].MemoryMB)/float64(nodeCapacity.MemoryMB)
		scoreJ := float64(sortedPods[j].CPUMillis)/float64(nodeCapacity.CPUMillis) +
			float64(sortedPods[j].MemoryMB)/float64(nodeCapacity.MemoryMB)
		return scoreI > scoreJ
	})

	var bins []NodeBin
	var unpackedPods []string

	// Try to fit each pod into existing bins, create new bin if needed
	for _, pod := range sortedPods {
		podID := fmt.Sprintf("%s/%s", pod.Namespace, pod.Name)
		placed := false

		// Try to fit into existing bins (First Fit)
		for i := range bins {
			if bins[i].RemainingCPU >= pod.CPUMillis && bins[i].RemainingMemory >= pod.MemoryMB {
				// Pod fits in this bin
				bins[i].RemainingCPU -= pod.CPUMillis
				bins[i].RemainingMemory -= pod.MemoryMB
				bins[i].AssignedPods = append(bins[i].AssignedPods, podID)
				placed = true
				fmt.Printf("KWOK: Packed pod %s (CPU:%dm, Mem:%dMi) into node %d\n",
					podID, pod.CPUMillis, pod.MemoryMB, bins[i].Index)
				break
			}
		}

		// If pod doesn't fit in any existing bin, create a new bin
		if !placed {
			// Check if pod can fit in a single node
			if pod.CPUMillis > nodeCapacity.CPUMillis || pod.MemoryMB > nodeCapacity.MemoryMB {
				fmt.Printf("KWOK: WARNING - Pod %s (CPU:%dm, Mem:%dMi) exceeds node capacity, cannot be scheduled!\n",
					podID, pod.CPUMillis, pod.MemoryMB)
				unpackedPods = append(unpackedPods, podID)
				continue
			}

			newBin := NodeBin{
				Index:           len(bins),
				RemainingCPU:    nodeCapacity.CPUMillis - pod.CPUMillis,
				RemainingMemory: nodeCapacity.MemoryMB - pod.MemoryMB,
				AssignedPods:    []string{podID},
			}
			bins = append(bins, newBin)
			
		}
	}

	result := BinPackingResult{
		RequiredNodes: len(bins),
		Bins:          bins,
		TotalPods:     len(pods),
		UnpackedPods:  unpackedPods,
	}

	fmt.Printf("KWOK: Bin-packing complete - Required nodes: %d, Packed pods: %d, Unpacked: %d\n",
		result.RequiredNodes, result.TotalPods-len(result.UnpackedPods), len(result.UnpackedPods))

	// Print summary of each bin
	for _, bin := range bins {
		utilCPU := float64(nodeCapacity.CPUMillis-bin.RemainingCPU) / float64(nodeCapacity.CPUMillis) * 100
		utilMem := float64(nodeCapacity.MemoryMB-bin.RemainingMemory) / float64(nodeCapacity.MemoryMB) * 100
		fmt.Printf("KWOK: Node %d - Pods: %d, CPU utilization: %.1f%%, Memory utilization: %.1f%%\n",
			bin.Index, len(bin.AssignedPods), utilCPU, utilMem)
	}

	return result
}

// parseCPU parses Kubernetes CPU format to millicores
func parseCPU(cpu string) (int64, error) {
	if cpu == "" {
		return 0, nil
	}

	cpu = strings.TrimSpace(cpu)

	// Handle millicores (e.g., "100m", "500m")
	if strings.HasSuffix(cpu, "m") {
		cpu = strings.TrimSuffix(cpu, "m")
		return strconv.ParseInt(cpu, 10, 64)
	}

	// Handle cores (e.g., "1", "2", "0.5")
	cores, err := strconv.ParseFloat(cpu, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid CPU format: %s", cpu)
	}

	return int64(cores * 1000), nil
}

// parseMemory parses Kubernetes memory format to MB
func parseMemory(mem string) (int64, error) {
	if mem == "" {
		return 0, nil
	}

	mem = strings.TrimSpace(mem)

	// Common suffixes: Ki, Mi, Gi, Ti (binary) and k, M, G, T (decimal)
	var multiplier int64
	var numStr string

	switch {
	case strings.HasSuffix(mem, "Ti"):
		multiplier = 1024 * 1024 // Ti to Mi
		numStr = strings.TrimSuffix(mem, "Ti")
	case strings.HasSuffix(mem, "Gi"):
		multiplier = 1024 // Gi to Mi
		numStr = strings.TrimSuffix(mem, "Gi")
	case strings.HasSuffix(mem, "Mi"):
		multiplier = 1
		numStr = strings.TrimSuffix(mem, "Mi")
	case strings.HasSuffix(mem, "Ki"):
		multiplier = 1
		numStr = strings.TrimSuffix(mem, "Ki")
		// Convert Ki to Mi (divide by 1024)
		num, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid memory format: %s", mem)
		}
		return int64(num / 1024), nil
	case strings.HasSuffix(mem, "T"):
		multiplier = 1000 * 1000 // T to M (decimal)
		numStr = strings.TrimSuffix(mem, "T")
	case strings.HasSuffix(mem, "G"):
		multiplier = 1000 // G to M (decimal)
		numStr = strings.TrimSuffix(mem, "G")
	case strings.HasSuffix(mem, "M"):
		multiplier = 1
		numStr = strings.TrimSuffix(mem, "M")
	case strings.HasSuffix(mem, "k"):
		multiplier = 1
		numStr = strings.TrimSuffix(mem, "k")
		// Convert k to M (divide by 1000)
		num, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid memory format: %s", mem)
		}
		return int64(num / 1000), nil
	default:
		// Assume bytes if no suffix
		num, err := strconv.ParseInt(mem, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid memory format: %s", mem)
		}
		return num / (1024 * 1024), nil // Convert bytes to Mi
	}

	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid memory format: %s", mem)
	}

	return int64(num * float64(multiplier)), nil
}
