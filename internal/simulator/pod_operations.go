package simulator

import (
	"encoding/json"
	"fmt"
	"time"

	"kwok-simulator/internal/models"

	"github.com/google/uuid"
)

// PodOperations handles pod management operations
type PodOperations struct {
	yamlGenerator  *YAMLGenerator
	yamlSimplifier *YAMLSimplifier
	kubectlOps     *KubectlOperations
}

// NewPodOperations creates a new pod operations instance
func NewPodOperations(yamlGenerator *YAMLGenerator, yamlSimplifier *YAMLSimplifier, kubectlOps *KubectlOperations) *PodOperations {
	return &PodOperations{
		yamlGenerator:  yamlGenerator,
		yamlSimplifier: yamlSimplifier,
		kubectlOps:     kubectlOps,
	}
}

// CreatePod creates a new pod using kubectl apply
func (po *PodOperations) CreatePod(req *models.CreatePodRequest) (*models.Pod, error) {
	podID := uuid.New().String()
	now := time.Now()

	// Generate pod YAML
	var podYAML string
	if req.YAML != "" {
		// Simplify the uploaded YAML to extract only scheduling-relevant fields
		simplifiedYAML, err := po.yamlSimplifier.SimplifyPodYAML(req.YAML)
		if err != nil {
			return nil, fmt.Errorf("failed to simplify pod YAML: %v", err)
		}
		podYAML = simplifiedYAML
	} else {
		podYAML = po.yamlGenerator.GeneratePodYAML(req, podID)
	}

	// Ensure output directory exists
	err := po.kubectlOps.EnsureDirectoryExists("output/pod")
	if err != nil {
		fmt.Printf("Warning: failed to create output directory: %v\n", err)
	}

	// Save the generated pod YAML to a file in the current folder
	yamlFileName := fmt.Sprintf("output/pod/%s.yaml", req.Name)
	err = po.kubectlOps.SaveYAMLToFile(podYAML, yamlFileName)
	if err != nil {
		fmt.Printf("Warning: failed to write pod YAML to file '%s': %v\n", yamlFileName, err)
	} else {
		fmt.Printf("KWOK: Pod YAML saved to file '%s'\n", yamlFileName)
	}

	// Create pod using kubectl apply
	output, err := po.kubectlOps.ApplyYAML(podYAML)
	if err != nil {
		return nil, fmt.Errorf("failed to create pod with kubectl: %v, output: %s", err, output)
	}

	pod := &models.Pod{
		ID:          podID,
		Name:        req.Name,
		Namespace:   req.Namespace,
		Status:      "Pending",
		Phase:       "Pending",
		Ready:       false,
		Containers:  req.Containers,
		Labels:      req.Labels,
		Annotations: req.Annotations,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// fmt.Printf("KWOK: Created pod '%s' with ID '%s' in namespace '%s' using kubectl\n",
	// 	pod.Name, pod.ID, pod.Namespace)
	// fmt.Printf("kubectl output: %s\n", output)

	return pod, nil
}

// DeletePod deletes a pod using kubectl
func (po *PodOperations) DeletePod(podID string) error {
	// Since we're not storing pods locally, we'll assume podID is the pod name
	podName := podID

	// Delete pod using kubectl
	output, err := po.kubectlOps.DeleteResource("pod", podName, "default")
	if err != nil {
		return fmt.Errorf("failed to delete pod with kubectl: %v, output: %s", err, output)
	}

	// fmt.Printf("KWOK: Deleted pod '%s' using kubectl\n", podName)
	// fmt.Printf("kubectl output: %s\n", output)

	return nil
}

// GetPod retrieves a pod by ID
func (po *PodOperations) GetPod(podID string) (*models.Pod, error) {
	// Since we're not storing pods locally, we'll create a basic pod response
	// In a real implementation, you might want to query kubectl for pod information
	pod := &models.Pod{
		ID:          podID,
		Name:        podID, // Assuming podID is the name
		Namespace:   "default",
		Status:      "Pending",
		Phase:       "Pending",
		Ready:       false,
		Containers:  []models.Container{},
		Labels:      map[string]string{},
		Annotations: map[string]string{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return pod, nil
}

// ListPods returns all pods from kubectl using the current cluster context
// This function ONLY queries kubectl - it does NOT use any database or other sources
// clusterID parameter is ignored - we always use the current kubectl context
func (po *PodOperations) ListPods(clusterID, namespace string) ([]*models.Pod, error) {
	// Get current cluster context to ensure we're querying the right cluster
	currentContext, err := po.kubectlOps.GetCurrentContext()
	if err != nil {
		fmt.Printf("KWOK: Warning - failed to get current kubectl context: %v\n", err)
		return make([]*models.Pod, 0), nil
	}
	fmt.Printf("KWOK: Listing pods from current cluster context: %s\n", currentContext)

	// Get pods using kubectl - ONLY source, no database
	// Explicitly use the current context to ensure we only get resources from this cluster
	// Note: clusterID parameter is ignored - we use current kubectl context
	args := []string{"get", "pods", "-o", "json", "--context", currentContext}
	if namespace != "" {
		args = append(args, "-n", namespace)
	} else {
		args = append(args, "--all-namespaces")
	}

	output, err := po.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		// If kubectl returns an error, it might be because there are no pods
		// or kubectl is not available. Return empty list instead of error.
		fmt.Printf("KWOK: Warning - failed to get pods: %v, output: %s\n", err, output)
		return make([]*models.Pod, 0), nil
	}

	// Parse the JSON output
	var podList struct {
		Items []struct {
			Metadata struct {
				Name              string            `json:"name"`
				Namespace         string            `json:"namespace"`
				CreationTimestamp string            `json:"creationTimestamp"`
				Labels            map[string]string `json:"labels"`
				Annotations       map[string]string `json:"annotations"`
			} `json:"metadata"`
			Spec struct {
				Containers []struct {
					Name      string `json:"name"`
					Image     string `json:"image"`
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
				NodeName string `json:"nodeName"`
			} `json:"spec"`
			Status struct {
				Phase  string `json:"phase"`
				PodIP  string `json:"podIP"`
				HostIP string `json:"hostIP"`
				Conditions []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
				ContainerStatuses []struct {
					Name  string `json:"name"`
					Ready bool   `json:"ready"`
				} `json:"containerStatuses"`
			} `json:"status"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &podList); err != nil {
		return nil, fmt.Errorf("failed to parse pods JSON: %v", err)
	}

	// Convert to models.Pod
	pods := make([]*models.Pod, 0, len(podList.Items))
	for _, item := range podList.Items {
		// Parse creation timestamp
		createdAt := time.Now()
		if item.Metadata.CreationTimestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, item.Metadata.CreationTimestamp); err == nil {
				createdAt = parsed
			}
		}

		// Convert containers
		containers := make([]models.Container, 0, len(item.Spec.Containers))
		for _, c := range item.Spec.Containers {
			container := models.Container{
				Name:  c.Name,
				Image: c.Image,
				Resources: models.ContainerResources{
					Requests: models.ResourceList{
						CPU:    c.Resources.Requests.CPU,
						Memory: c.Resources.Requests.Memory,
					},
					Limits: models.ResourceList{
						CPU:    c.Resources.Limits.CPU,
						Memory: c.Resources.Limits.Memory,
					},
				},
			}
			containers = append(containers, container)
		}

		// Determine if pod is ready
		ready := false
		if len(item.Status.ContainerStatuses) > 0 {
			allReady := true
			for _, cs := range item.Status.ContainerStatuses {
				if !cs.Ready {
					allReady = false
					break
				}
			}
			ready = allReady && len(item.Status.ContainerStatuses) == len(item.Spec.Containers)
		}

		// Determine status
		status := item.Status.Phase
		if status == "" {
			status = "Unknown"
		}

		pod := &models.Pod{
			ID:          item.Metadata.Name, // Use name as ID
			Name:        item.Metadata.Name,
			Namespace:   item.Metadata.Namespace,
			NodeID:      item.Spec.NodeName,
			Status:      status,
			Phase:       item.Status.Phase,
			Ready:       ready,
			Containers:  containers,
			Labels:      item.Metadata.Labels,
			Annotations: item.Metadata.Annotations,
			CreatedAt:   createdAt,
			UpdatedAt:   createdAt,
		}

		pods = append(pods, pod)
	}

	return pods, nil
}

// SchedulePod schedules a pod to a specific node using kubectl
func (po *PodOperations) SchedulePod(req *models.SchedulePodRequest) (*models.Pod, error) {
	// Create node selector patch
	patch := fmt.Sprintf(`{"spec":{"nodeSelector":{"kubernetes.io/hostname":"%s"}}}`, req.NodeID)

	// Schedule the pod to the node using kubectl patch
	output, err := po.kubectlOps.PatchResource("pod", req.PodID, patch, "default")
	if err != nil {
		return nil, fmt.Errorf("failed to schedule pod with kubectl: %v, output: %s", err, output)
	}

	// Create a basic pod response
	pod := &models.Pod{
		ID:          req.PodID,
		Name:        req.PodID, // Assuming podID is the name
		Namespace:   "default",
		NodeID:      req.NodeID,
		Status:      "Running",
		Phase:       "Running",
		Ready:       true,
		Containers:  []models.Container{},
		Labels:      map[string]string{},
		Annotations: map[string]string{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// fmt.Printf("KWOK: Scheduled pod '%s' to node '%s' using kubectl\n", pod.Name, req.NodeID)
	// fmt.Printf("kubectl output: %s\n", output)

	return pod, nil
}

// UnscheduledPods returns all pods that are not scheduled to any node
func (po *PodOperations) UnscheduledPods(clusterID string) ([]*models.Pod, error) {
	// Since we're not storing pods locally, we'll return an empty list
	// In a real implementation, you might want to query kubectl for unscheduled pods
	pods := make([]*models.Pod, 0)
	return pods, nil
}
