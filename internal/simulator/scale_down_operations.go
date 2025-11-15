package simulator

import (
	"encoding/json"
	"fmt"

	"kwok-simulator/internal/models"
)

// ============================================================================
// Scale-Down Operations
// ============================================================================

// ScaleDownNodePool scales down the node pool by removing empty nodes
func (npp *NodePoolOperations) ScaleDownNodePool(eventsInInterval []models.DownscalingEvent) error {
	for _, event := range eventsInInterval {
		err := npp.deleteEmptyNode(event.NodeName, event.NodePrefix)
		if err != nil {
			return fmt.Errorf("failed to delete node %s: %v", event.NodeName, err)
		}
	}
	return nil
}

// deleteEmptyNode deletes a node using kubectl
func (npp *NodePoolOperations) deleteEmptyNode(nodeName string, nodePrefix string) error {
	// Use simulation time instead of current wall-clock time
	destructionTime := npp.getCurrentSimulationTime()
	var nodeToDelete string

	// First check if the specific node exists
	exists, err := npp.kubectlOps.CheckNodeExists(nodeName)
	if err != nil {
		return fmt.Errorf("failed to check if node %s exists: %v", nodeName, err)
	}

	if exists {
		nodeToDelete = nodeName
	} else {
		// If the specific node doesn't exist, get all nodes and delete any one
		allNodes, err := npp.getAllNodes()
		if err != nil {
			return fmt.Errorf("failed to get all nodes: %v", err)
		}

		if len(allNodes) == 0 {
			return nil
		}

		// Delete the first available node
		nodeToDelete = allNodes[0]
	}

	// Track node destruction before deleting (if callback is set)
	if npp.onNodeDestroyed != nil {
		fmt.Printf("KWOK: Tracking node destruction: %s at %v\n", nodeToDelete, destructionTime)
		npp.onNodeDestroyed(nodeToDelete, destructionTime)
	}

	// Delete the node
	err = npp.nodeOps.DeleteNode(nodeToDelete)
	if err != nil {
		return fmt.Errorf("failed to delete node %s: %v", nodeToDelete, err)
	}
	return nil
}

// ============================================================================
// Helper Methods for Scale-Down Operations
// ============================================================================

// getAllNodes returns all node names using kubectl
func (npp *NodePoolOperations) getAllNodes() ([]string, error) {
	// Use kubectl to get all nodes
	args := []string{"get", "nodes", "-o", "json"}
	output, err := npp.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get all nodes: %v", err)
	}

	// Parse the JSON output
	var nodeList struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &nodeList); err != nil {
		return nil, fmt.Errorf("failed to parse node list JSON: %v", err)
	}

	var nodes []string
	for _, node := range nodeList.Items {
		nodes = append(nodes, node.Metadata.Name)
	}

	return nodes, nil
}
