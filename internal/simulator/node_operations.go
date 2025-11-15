package simulator

import (
	"encoding/json"
	"fmt"
	"time"

	"kwok-simulator/internal/models"

	"github.com/google/uuid"
)

// NodeOperations handles node management operations
type NodeOperations struct {
	yamlGenerator  *YAMLGenerator
	yamlSimplifier *YAMLSimplifier
	kubectlOps     *KubectlOperations
	daemonSetGen   *DaemonSetGenerator
}

// NewNodeOperations creates a new node operations instance
func NewNodeOperations(yamlGenerator *YAMLGenerator, yamlSimplifier *YAMLSimplifier, kubectlOps *KubectlOperations, daemonSetGen *DaemonSetGenerator) *NodeOperations {
	return &NodeOperations{
		yamlGenerator:  yamlGenerator,
		yamlSimplifier: yamlSimplifier,
		kubectlOps:     kubectlOps,
		daemonSetGen:   daemonSetGen,
	}
}

// CreateNode creates a new node using kubectl apply
func (no *NodeOperations) CreateNode(req *models.CreateNodeRequest, nodeName string) (*models.Node, error) {
	nodeID := uuid.New().String()
	now := time.Now()

	// Ensure nodeName is set
	if nodeName == "" {
		if req.Name != "" {
			nodeName = req.Name
		} else {
			nodeName = fmt.Sprintf("node-%s", nodeID[:8])
		}
	}

	// Generate node YAML
	var nodeYAML string
	var err error

	fmt.Printf("KWOK: CreateNode called with nodeName='%s', req.Name='%s', req.YAML length=%d\n", 
		nodeName, req.Name, len(req.YAML))

	if req.YAML != "" {
		// Simplify the uploaded YAML to extract only scheduling-relevant fields
		fmt.Printf("KWOK: Simplifying provided YAML for node '%s'\n", nodeName)
		simplifiedYAML, err := no.yamlSimplifier.SimplifyNodeYAML(req.YAML, nodeName)
		if err != nil {
			fmt.Printf("KWOK: ERROR simplifying YAML: %v\n", err)
			return nil, fmt.Errorf("failed to simplify node YAML: %v", err)
		}
		nodeYAML = simplifiedYAML
		fmt.Printf("KWOK: Using simplified node YAML for node '%s', length: %d\n", nodeName, len(nodeYAML))
	} else {
		// If no YAML provided, use the nodeName for generation
		if req.Name == "" {
			req.Name = nodeName
		}
		fmt.Printf("KWOK: Generating node YAML for node '%s'\n", nodeName)
		nodeYAML = no.yamlGenerator.GenerateNodeYAML(req, nodeID)
		fmt.Printf("KWOK: Generated node YAML for node '%s', length: %d\n", nodeName, len(nodeYAML))
	}

	// Log the full YAML being applied
	fmt.Printf("KWOK: Full node YAML to be applied:\n%s\n", nodeYAML)

	// Create node using kubectl apply
	output, err := no.kubectlOps.ApplyYAML(nodeYAML)
	if err != nil {
		return nil, fmt.Errorf("failed to create node with kubectl: %v, output: %s", err, output)
	}
	fmt.Printf("KWOK: Successfully created node '%s' via kubectl, output: %s\n", nodeName, output)

	// Set default capacity if not provided
	capacity := req.Capacity
	if capacity.CPU == "" {
		capacity.CPU = "4"
	}
	if capacity.Memory == "" {
		capacity.Memory = "8Gi"
	}

	allocatable := req.Allocatable
	if allocatable.CPU == "" {
		allocatable.CPU = capacity.CPU
	}
	if allocatable.Memory == "" {
		allocatable.Memory = capacity.Memory
	}

	node := &models.Node{
		ID:            nodeID,
		Name:          nodeName, // Use the actual nodeName that was used in YAML
		Status:        "Ready",
		Ready:         true,
		Unschedulable: req.Unschedulable,
		Capacity:      capacity,
		Allocatable:   allocatable,
		Labels:        req.Labels,
		Taints:        req.Taints,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// Generate daemon set pods for this node
	// no.daemonSetGen.GenerateDaemonSetYAML(node.Name)

	

	return node, nil
}

// DeleteNode deletes a node using kubectl
func (no *NodeOperations) DeleteNode(nodeID string) error {
	// Since we're not storing nodes locally, we'll assume nodeID is the node name
	nodeName := nodeID

	// Delete node using kubectl
	output, err := no.kubectlOps.DeleteResource("node", nodeName)
	if err != nil {
		return fmt.Errorf("failed to delete node with kubectl: %v, output: %s", err, output)
	}

	// fmt.Printf("KWOK: Deleted node '%s' using kubectl\n", nodeName)
	// fmt.Printf("kubectl output: %s\n", output)

	return nil
}

// GetNode retrieves a node by ID
func (no *NodeOperations) GetNode(nodeID string) (*models.Node, error) {
	// Since we're not storing nodes locally, we'll create a basic node response
	// In a real implementation, you might want to query kubectl for node information
	node := &models.Node{
		ID:            nodeID,
		Name:          nodeID, // Assuming nodeID is the name
		Status:        "Ready",
		Ready:         true,
		Unschedulable: false,
		Capacity:      models.ResourceList{CPU: "4", Memory: "8Gi"},
		Allocatable:   models.ResourceList{CPU: "4", Memory: "8Gi"},
		Labels:        map[string]string{},
		Taints:        []models.Taint{},
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	return node, nil
}

// ListNodes returns all nodes from the current cluster using kubectl
func (no *NodeOperations) ListNodes() ([]*models.Node, error) {
	// Get nodes using kubectl
	args := []string{"get", "nodes", "-o", "json"}
	output, err := no.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes from kubectl: %v, output: %s", err, output)
	}

	// Parse the JSON output
	var nodeList struct {
		Items []struct {
			Metadata struct {
				Name              string            `json:"name"`
				CreationTimestamp string            `json:"creationTimestamp"`
				Labels            map[string]string `json:"labels"`
			} `json:"metadata"`
			Status struct {
				Conditions []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
				Allocatable struct {
					CPU    string `json:"cpu"`
					Memory string `json:"memory"`
					Pods   string `json:"pods"`
				} `json:"allocatable"`
				Capacity struct {
					CPU    string `json:"cpu"`
					Memory string `json:"memory"`
					Pods   string `json:"pods"`
				} `json:"capacity"`
				NodeInfo struct {
					KubeletVersion string `json:"kubeletVersion"`
				} `json:"nodeInfo"`
			} `json:"status"`
			Spec struct {
				Unschedulable bool `json:"unschedulable"`
			} `json:"spec"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &nodeList); err != nil {
		return nil, fmt.Errorf("failed to parse nodes JSON: %v", err)
	}

	// Convert to models.Node
	nodes := make([]*models.Node, 0, len(nodeList.Items))
	for _, item := range nodeList.Items {
		// Determine if node is ready
		ready := false
		for _, condition := range item.Status.Conditions {
			if condition.Type == "Ready" && condition.Status == "True" {
				ready = true
				break
			}
		}

		// Parse capacity and allocatable
		capacity := models.ResourceList{
			CPU:    item.Status.Capacity.CPU,
			Memory: item.Status.Capacity.Memory,
		}
		allocatable := models.ResourceList{
			CPU:    item.Status.Allocatable.CPU,
			Memory: item.Status.Allocatable.Memory,
		}

		// Parse creation timestamp
		createdAt := time.Now()
		if item.Metadata.CreationTimestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, item.Metadata.CreationTimestamp); err == nil {
				createdAt = parsed
			}
		}

		node := &models.Node{
			ID:            item.Metadata.Name, // Use name as ID for kubectl nodes
			Name:          item.Metadata.Name,
			Status:        "Ready",
			Ready:         ready,
			Unschedulable: item.Spec.Unschedulable,
			Capacity:      capacity,
			Allocatable:   allocatable,
			Labels:        item.Metadata.Labels,
			Taints:        []models.Taint{}, // Taints would need to be parsed from spec.taints
			CreatedAt:     createdAt,
			UpdatedAt:     createdAt,
		}

		if !ready {
			node.Status = "NotReady"
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}
