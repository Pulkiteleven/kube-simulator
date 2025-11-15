package simulator

import (
	"fmt"
	"strings"
	"time"

	"kwok-simulator/internal/models"

	"github.com/google/uuid"
)

// ClusterOperations handles cluster management operations
type ClusterOperations struct {
	kwokctlPath string
	kubectlOps  *KubectlOperations
}

// NewClusterOperations creates a new cluster operations instance
func NewClusterOperations(kwokctlPath string, kubectlOps *KubectlOperations) *ClusterOperations {
	return &ClusterOperations{
		kwokctlPath: kwokctlPath,
		kubectlOps:  kubectlOps,
	}
}

// CreateCluster creates a new cluster using kwokctl
func (co *ClusterOperations) CreateCluster(req *models.CreateClusterRequest) (*models.Cluster, error) {
	// Create cluster using kwokctl
	output, err := co.kubectlOps.ExecuteCommand(co.kwokctlPath, "create", "cluster", "--name", req.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to create cluster with kwokctl: %v, output: %s", err, output)
	}

	clusterID := uuid.New().String()
	now := time.Now()

	cluster := &models.Cluster{
		ID:          clusterID,
		Name:        req.Name,
		Status:      "Running",
		CreatedAt:   now,
		UpdatedAt:   now,
		Labels:      req.Labels,
		Annotations: req.Annotations,
	}

	
	return cluster, nil
}

// DeleteCluster deletes a cluster using kwokctl
func (co *ClusterOperations) DeleteCluster(clusterID string) error {
	// For now, we'll need the cluster name to delete it
	// In a real implementation, you might want to store cluster names or get them from kwokctl
	// For this simplified version, we'll assume the clusterID is the cluster name
	clusterName := clusterID

	// Delete cluster using kwokctl
	output, err := co.kubectlOps.ExecuteCommand(co.kwokctlPath, "delete", "cluster", "--name", clusterName)
	if err != nil {
		return fmt.Errorf("failed to delete cluster with kwokctl: %v, output: %s", err, output)
	}

	fmt.Printf("KWOK: Deleted cluster '%s' using kwokctl\n", clusterName)
	fmt.Printf("kwokctl output: %s\n", output)

	return nil
}

// GetCluster retrieves a cluster by ID
func (co *ClusterOperations) GetCluster(clusterID string) (*models.Cluster, error) {
	// Since we're not storing clusters locally, we'll create a basic cluster response
	// In a real implementation, you might want to query kwokctl for cluster information
	cluster := &models.Cluster{
		ID:          clusterID,
		Name:        clusterID, // Assuming clusterID is the name
		Status:      "Running",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Labels:      map[string]string{},
		Annotations: map[string]string{},
	}

	return cluster, nil
}

// ListClusters returns all clusters using kwokctl get clusters
func (co *ClusterOperations) ListClusters() ([]*models.Cluster, error) {
	// Get clusters using kwokctl get clusters command
	output, err := co.kubectlOps.ExecuteCommand(co.kwokctlPath, "get", "clusters")
	if err != nil {
		return nil, fmt.Errorf("failed to list clusters with kwokctl: %v, output: %s", err, output)
	}

	// Parse the output to extract cluster names
	// kwokctl get clusters typically returns a table format
	lines := strings.Split(strings.TrimSpace(output), "\n")
	clusters := make([]*models.Cluster, 0)

	// Skip header line and process each cluster
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue // Skip header or empty lines
		}

		// Extract cluster name from the line (assuming it's the first column)
		fields := strings.Fields(line)
		if len(fields) > 0 {
			clusterName := fields[0]
			cluster := &models.Cluster{
				ID:          clusterName,
				Name:        clusterName,
				Status:      "Running", // kwokctl clusters are typically running
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				Labels:      map[string]string{},
				Annotations: map[string]string{},
			}
			clusters = append(clusters, cluster)
		}
	}

	fmt.Printf("KWOK: Listed %d clusters using kwokctl\n", len(clusters))
	return clusters, nil
}

// GetCurrentCluster returns the currently active cluster context
func (co *ClusterOperations) GetCurrentCluster() (*models.Cluster, error) {
	currentContext, err := co.kubectlOps.GetCurrentContext()
	if err != nil {
		return nil, fmt.Errorf("failed to get current cluster context: %v", err)
	}

	// Remove "kwok-" prefix if present
	clusterName := strings.TrimPrefix(currentContext, "kwok-")

	cluster := &models.Cluster{
		ID:          clusterName,
		Name:        clusterName,
		Status:      "Running",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Labels:      map[string]string{},
		Annotations: map[string]string{},
	}

	return cluster, nil
}

// SwitchCluster switches to a different cluster context
func (co *ClusterOperations) SwitchCluster(clusterName string) error {
	// Ensure context name has "kwok-" prefix
	contextName := clusterName
	if !strings.HasPrefix(contextName, "kwok-") {
		contextName = "kwok-" + clusterName
	}

	output, err := co.kubectlOps.ChangeContext(contextName)
	if err != nil {
		return fmt.Errorf("failed to switch to cluster context '%s': %v, output: %s", contextName, err, output)
	}

	fmt.Printf("KWOK: Switched to cluster context '%s'\n", contextName)
	return nil
}
