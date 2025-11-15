package simulator

import (
	"encoding/json"
	"fmt"
	"time"

	"kwok-simulator/internal/models"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

// DeploymentOperations handles deployment management operations
type DeploymentOperations struct {
	yamlGenerator  *YAMLGenerator
	yamlSimplifier *YAMLSimplifier
	kubectlOps     *KubectlOperations
}

// NewDeploymentOperations creates a new deployment operations instance
func NewDeploymentOperations(yamlGenerator *YAMLGenerator, yamlSimplifier *YAMLSimplifier, kubectlOps *KubectlOperations) *DeploymentOperations {
	return &DeploymentOperations{
		yamlGenerator:  yamlGenerator,
		yamlSimplifier: yamlSimplifier,
		kubectlOps:     kubectlOps,
	}
}

// CreateDeployment creates a new deployment using kubectl apply
func (do *DeploymentOperations) CreateDeployment(req *models.CreateDeploymentRequest) (*models.Deployment, error) {
	deploymentID := uuid.New().String()
	now := time.Now()

	// Generate deployment YAML
	var deploymentYAML string
	if req.YAML != "" {
		// Extract values from YAML if not provided
		var deploymentName, appName, podName string
		var replicas int32

		// Parse YAML to extract metadata
		var yamlData map[string]interface{}
		if err := yaml.Unmarshal([]byte(req.YAML), &yamlData); err == nil {
			// Extract deployment name
			if req.Name == "" {
				if metadata, ok := yamlData["metadata"].(map[string]interface{}); ok {
					if name, ok := metadata["name"].(string); ok {
						deploymentName = name
					}
				}
			} else {
				deploymentName = req.Name
			}

			// Extract replicas
			if req.Replicas == 0 {
				if spec, ok := yamlData["spec"].(map[string]interface{}); ok {
					if replicasVal, ok := spec["replicas"].(int); ok {
						replicas = int32(replicasVal)
					}
				}
			} else {
				replicas = req.Replicas
			}

			// Extract app name from labels or use deployment name
			if req.AppName == "" {
				if metadata, ok := yamlData["metadata"].(map[string]interface{}); ok {
					if labels, ok := metadata["labels"].(map[string]interface{}); ok {
						if app, ok := labels["app"].(string); ok {
							appName = app
						}
					}
				}
				if appName == "" {
					appName = deploymentName
				}
			} else {
				appName = req.AppName
			}

			// Extract pod name from template or generate
			if req.PodName == "" {
				if spec, ok := yamlData["spec"].(map[string]interface{}); ok {
					if template, ok := spec["template"].(map[string]interface{}); ok {
						if templateMeta, ok := template["metadata"].(map[string]interface{}); ok {
							if name, ok := templateMeta["name"].(string); ok {
								podName = name
							}
						}
					}
				}
				if podName == "" {
					podName = fmt.Sprintf("%s-pod", deploymentName)
				}
			} else {
				podName = req.PodName
			}
		} else {
			// If YAML parsing fails, use provided values or defaults
			deploymentName = req.Name
			if deploymentName == "" {
				deploymentName = "deployment"
			}
			appName = req.AppName
			if appName == "" {
				appName = deploymentName
			}
			podName = req.PodName
			if podName == "" {
				podName = fmt.Sprintf("%s-pod", deploymentName)
			}
			replicas = req.Replicas
			if replicas == 0 {
				replicas = 1
			}
		}

		// Simplify the uploaded YAML to extract only scheduling-relevant fields
		simplifiedYAML, err := do.yamlSimplifier.SimplifyDeploymentYAML(req.YAML, deploymentName, appName, podName, replicas)
		if err != nil {
			return nil, fmt.Errorf("failed to simplify deployment YAML: %v", err)
		}
		deploymentYAML = simplifiedYAML
	} else {
		deploymentYAML = do.yamlGenerator.GenerateDeploymentYAML(req, deploymentID)
	}

	// Ensure output directory exists
	err := do.kubectlOps.EnsureDirectoryExists("output/deployment")
	if err != nil {
		fmt.Printf("Warning: failed to create output directory: %v\n", err)
	}

	// Save the generated deployment YAML to a file
	yamlFileName := fmt.Sprintf("output/deployment/%s.yaml", req.Name)
	err = do.kubectlOps.SaveYAMLToFile(deploymentYAML, yamlFileName)
	if err != nil {
		fmt.Printf("Warning: failed to write deployment YAML to file '%s': %v\n", yamlFileName, err)
	}

	// Create deployment using kubectl apply
	output, err := do.kubectlOps.ApplyYAML(deploymentYAML)
	if err != nil {
		return nil, fmt.Errorf("failed to create deployment with kubectl: %v, output: %s", err, output)
	}

	// Extract final values for response
	var finalName, finalNamespace string
	var finalReplicas int32

	if req.YAML != "" {
		// Parse YAML to get final values
		var yamlData map[string]interface{}
		if err := yaml.Unmarshal([]byte(req.YAML), &yamlData); err == nil {
			if metadata, ok := yamlData["metadata"].(map[string]interface{}); ok {
				if name, ok := metadata["name"].(string); ok {
					finalName = name
				}
				if ns, ok := metadata["namespace"].(string); ok {
					finalNamespace = ns
				}
			}
			if spec, ok := yamlData["spec"].(map[string]interface{}); ok {
				if replicasVal, ok := spec["replicas"].(int); ok {
					finalReplicas = int32(replicasVal)
				}
			}
		}
		// Fallback to provided values
		if finalName == "" {
			finalName = req.Name
		}
		if finalNamespace == "" {
			finalNamespace = req.Namespace
			if finalNamespace == "" {
				finalNamespace = "default"
			}
		}
		if finalReplicas == 0 {
			finalReplicas = req.Replicas
		}
	} else {
		finalName = req.Name
		finalNamespace = req.Namespace
		finalReplicas = req.Replicas
	}

	deployment := &models.Deployment{
		ID:            deploymentID,
		Name:          finalName,
		Namespace:     finalNamespace,
		Replicas:      finalReplicas,
		ReadyReplicas: 0,
		Status:        "Creating",
		Labels:        req.Labels,
		Annotations:   req.Annotations,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	return deployment, nil
}

// DeleteDeployment deletes a deployment using kubectl
func (do *DeploymentOperations) DeleteDeployment(deploymentID, namespace string) error {
	// Since we're not storing deployments locally, we'll assume deploymentID is the deployment name
	deploymentName := deploymentID

	// Delete deployment using kubectl
	output, err := do.kubectlOps.DeleteResource("deployment", deploymentName, namespace)
	if err != nil {
		return fmt.Errorf("failed to delete deployment with kubectl: %v, output: %s", err, output)
	}

	return nil
}

// GetDeployment retrieves a deployment by ID
func (do *DeploymentOperations) GetDeployment(deploymentID, namespace string) (*models.Deployment, error) {
	// Since we're not storing deployments locally, we'll create a basic deployment response
	// In a real implementation, you might want to query kubectl for deployment information
	deployment := &models.Deployment{
		ID:            deploymentID,
		Name:          deploymentID, // Assuming deploymentID is the name
		Namespace:     namespace,
		Replicas:      0,
		ReadyReplicas: 0,
		Status:        "Unknown",
		Labels:        map[string]string{},
		Annotations:   map[string]string{},
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	return deployment, nil
}

// ListDeployments returns all deployments from kubectl using the current cluster context
// This function ONLY queries kubectl - it does NOT use any database or other sources
func (do *DeploymentOperations) ListDeployments(namespace string) ([]*models.Deployment, error) {
	// Get current cluster context to ensure we're querying the right cluster
	currentContext, err := do.kubectlOps.GetCurrentContext()
	if err != nil {
		fmt.Printf("KWOK: Warning - failed to get current kubectl context: %v\n", err)
		return make([]*models.Deployment, 0), nil
	}
	fmt.Printf("KWOK: Listing deployments from current cluster context: %s\n", currentContext)

	// Get deployments using kubectl - ONLY source, no database
	// Explicitly use the current context to ensure we only get resources from this cluster
	args := []string{"get", "deployments", "-o", "json", "--context", currentContext}
	if namespace != "" {
		args = append(args, "-n", namespace)
	} else {
		args = append(args, "--all-namespaces")
	}

	output, err := do.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		// If kubectl returns an error, it might be because there are no deployments
		// or kubectl is not available. Return empty list instead of error.
		fmt.Printf("KWOK: Warning - failed to get deployments: %v, output: %s\n", err, output)
		return make([]*models.Deployment, 0), nil
	}

	// Parse the JSON output
	var deploymentList struct {
		Items []struct {
			Metadata struct {
				Name              string            `json:"name"`
				Namespace         string            `json:"namespace"`
				CreationTimestamp string            `json:"creationTimestamp"`
				Labels            map[string]string `json:"labels"`
				Annotations       map[string]string `json:"annotations"`
			} `json:"metadata"`
			Spec struct {
				Replicas int32 `json:"replicas"`
			} `json:"spec"`
			Status struct {
				ReadyReplicas int32 `json:"readyReplicas"`
				Replicas      int32 `json:"replicas"`
			} `json:"status"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &deploymentList); err != nil {
		return nil, fmt.Errorf("failed to parse deployments JSON: %v", err)
	}

	// Convert to models.Deployment
	deployments := make([]*models.Deployment, 0, len(deploymentList.Items))
	for _, item := range deploymentList.Items {
		// Parse creation timestamp
		createdAt := time.Now()
		if item.Metadata.CreationTimestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, item.Metadata.CreationTimestamp); err == nil {
				createdAt = parsed
			}
		}

		// Determine status
		status := "Ready"
		if item.Status.ReadyReplicas < item.Spec.Replicas {
			status = "NotReady"
		}
		if item.Status.ReadyReplicas == 0 && item.Spec.Replicas > 0 {
			status = "Creating"
		}

		deployment := &models.Deployment{
			ID:            item.Metadata.Name, // Use name as ID
			Name:          item.Metadata.Name,
			Namespace:     item.Metadata.Namespace,
			Replicas:      item.Spec.Replicas,
			ReadyReplicas: item.Status.ReadyReplicas,
			Status:        status,
			Labels:        item.Metadata.Labels,
			Annotations:   item.Metadata.Annotations,
			CreatedAt:     createdAt,
			UpdatedAt:     createdAt,
		}

		deployments = append(deployments, deployment)
	}

	return deployments, nil
}
