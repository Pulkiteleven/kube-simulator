package simulator

import (
	"context"
	"encoding/json"
	"fmt"
	"kwok-simulator/internal/models"
	"kwok-simulator/pkg/db"
	"kwok-simulator/pkg/logger"
	victoriaMetrics "kwok-simulator/pkg/victoria-metrics"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
)

// SimulatorOperations handles simulation operations
type SimulatorOperations struct {
	vmClient       *victoriaMetrics.Client
	kubectlOps     *KubectlOperations
	yamlSimplifier *YAMLSimplifier
	nodePoolOps    *NodePoolOperations
	db             *gorm.DB
	scalingService *ScalingSimulationService
	// Simple cache for deployments by namespace
	deploymentCache map[string]string
	cacheMutex      sync.RWMutex
	// JSON file path for node prefix storage
	nodePrefixFile  string
	nodePrefixMutex sync.RWMutex
}

func NewSimulatorOperations() *SimulatorOperations {
	kubectlOps := NewKubectlOperations()
	yamlSimplifier := NewYAMLSimplifier()
	yamlGenerator := NewYAMLGenerator()
	daemonSetGen := NewDaemonSetGenerator(yamlSimplifier, kubectlOps)
	nodeOps := NewNodeOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen)
	scalingService := NewScalingSimulationService()
	nodePoolOps := NewNodePoolOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen, nodeOps)

	return &SimulatorOperations{
		vmClient:        victoriaMetrics.NewClient(),
		kubectlOps:      kubectlOps,
		yamlSimplifier:  yamlSimplifier,
		nodePoolOps:     nodePoolOps,
		scalingService:  scalingService,
		db:              db.DatabaseConnection(),
		deploymentCache: make(map[string]string),
		nodePrefixFile:  "node_prefixes.json",
	}
}

// StartSimulation starts a simulation with the given request
func (s *SimulatorOperations) StartSimulation(req models.StartSimulationRequest) (*ScalingSimulationResponse, error) {
	simulation, err := s.fetchStartSimulationFromDB(req.SimulationID)
	if err != nil {
		return nil, err
	}

	_, err = s.kubectlOps.ChangeContext(simulation.LocalClusterName)
	if err != nil {
		return nil, fmt.Errorf("failed to switch to cluster context: %v", err)
	}

	// Parse namespaces from JSON string
	var namespaces []string
	if err := json.Unmarshal([]byte(simulation.Namespaces), &namespaces); err != nil {
		return nil, fmt.Errorf("failed to parse namespaces from database: %v", err)
	}

	var namespaceWithDeployments map[string][]string
	if err := json.Unmarshal([]byte(simulation.NamespaceWithDeployments), &namespaceWithDeployments); err != nil {
		return nil, fmt.Errorf("failed to parse namespace with deployments from database: %v", err)
	}

	var nodePrefixes []string

	nodePrefixes, err = s.GetNodePrefixes(simulation.NodeTaint, simulation.StartTime, simulation.EndTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get node prefixes: %v", err)
	}


	// clear cluster
	err = s.ClearCluster(namespaces)
	if err != nil {
		// return nil,fmt.Errorf("failed to clear cluster: %v", err)
	}

	fmt.Println("Cleared cluster")

	time.Sleep(10 * time.Second)

	// replicate initial
	err = s.InitialReplication(simulation, namespaceWithDeployments, req.ResourceOverrides)
	if err != nil {
		return nil, fmt.Errorf("failed to replicate initial: %v", err)
	}

	fmt.Println("Replicated initial")

	// start Scaling
	scalingResponse, err := s.StartScaling(simulation, namespaces, nodePrefixes)
	if err != nil {
		return nil, fmt.Errorf("failed to start simulation: %v", err)
	}

	return scalingResponse, nil
}

func (s *SimulatorOperations) ClearCluster(namespaces []string) error {

	_, err := s.kubectlOps.ExecuteCommand("kubectl", "delete", "nodes", "--all")
	if err != nil {
		return fmt.Errorf("failed to delete nodes: %v", err)
	}

	for _, namespace := range namespaces {
		_, err := s.kubectlOps.ExecuteCommand("kubectl", "delete", "namespace", namespace)
		if err != nil {
			return fmt.Errorf("failed to delete namespace %s: %v", namespace, err)
		}
	}

	return nil
}

func (s *SimulatorOperations) InitialReplication(simulationStart *db.SimulationStart, namespaceWithDeployments map[string][]string, resourceConfigs map[string]models.ResourceConfig) error {
	// Query nodes matching the prefix
	result, err := s.QueryNodes(simulationStart.NodeTaint, simulationStart.StartTime, simulationStart.StartTime)
	if err != nil {
		return fmt.Errorf("failed to query nodes: %v", err)
	}

	err = s.ProcessAllNodes(result, simulationStart.StartTime, simulationStart.StartTime, simulationStart.LocalNodePool, namespaceWithDeployments, resourceConfigs)
	if err != nil {
		return fmt.Errorf("failed to process nodes: %v", err)
	}

	return nil
}

func (s *SimulatorOperations) StartScaling(simulationStart *db.SimulationStart, namespaces []string, nodePrefixes []string) (*ScalingSimulationResponse, error) {
	response, err := s.scalingService.StartScalingSimulation(simulationStart, namespaces, nodePrefixes)
	if err != nil {
		return nil, fmt.Errorf("failed to start scaling: %v", err)
	}
	fmt.Println("response: ", response)
	return response, nil
}

func (s *SimulatorOperations) GetNodePrefixes(taint string, startTime string, endTime string) ([]string, error) {
	// Construct the PromQL query to get nodes by taint
	query := fmt.Sprintf(`group(kube_node_spec_taint{key="dedicated", value="%s", effect="NoSchedule"}) by (node)`, taint)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Query Victoria Metrics
	result, err := s.vmClient.Query(ctx, query, startTime, endTime, "1m")
	if err != nil {
		return nil, fmt.Errorf("failed to query Victoria Metrics: %w", err)
	}

	if result.Status != "success" {
		return nil, fmt.Errorf("victoria Metrics query failed: %s", result.Status)
	}

	// Extract unique node prefixes from the result
	prefixSet := make(map[string]bool)
	for _, resultItem := range result.Data.Result {
		nodeName, exists := resultItem.Metric["node"]
		if !exists || nodeName == "" {
			continue
		}

		// Extract node prefix by removing the last segment (after last dash)
		// Example: gke-k8s-supply-prd-a-np-supl-xsupl-su-71312f43-2fkv
		// -> gke-k8s-supply-prd-a-np-supl-xsupl-su-71312f43
		parts := strings.Split(nodeName, "-")
		if len(parts) > 1 {
			// Remove the last part (usually the instance identifier)
			nodePrefix := strings.Join(parts[:len(parts)-1], "-")
			prefixSet[nodePrefix] = true
		} else {
			// If no dashes, use the full node name as prefix
			prefixSet[nodeName] = true
		}
	}

	// Convert set to slice
	nodePrefixes := make([]string, 0, len(prefixSet))
	for prefix := range prefixSet {
		nodePrefixes = append(nodePrefixes, prefix)
	}

	return nodePrefixes, nil
}

// QueryNodes queries Victoria Metrics for nodes matching the given prefix
func (s *SimulatorOperations) QueryNodes(nodePrefix string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`sum by (node)(kube_node_spec_taint{key="dedicated", value="%s", effect="NoSchedule"})`, nodePrefix)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return s.vmClient.Query(ctx, query, startTime, endTime, "1m")
}

func (s *SimulatorOperations) ProcessAllNodes(queryResult *victoriaMetrics.QueryResult, startTime, endTime string, localNodePool string, namespaceWithDeployments map[string][]string, resourceConfigs map[string]models.ResourceConfig) error {
	allNodes := queryResult.Data.Result

	// logger.Info("Starting to process nodes",
	// 	zap.Int("totalNodes", totalNodes),
	// 	zap.String("nodePoolID", nodePoolID))

	for _, node := range allNodes {
		nodeName := node.Metric["node"]
		// Log every 10th node or use debug level to avoid excessive logging

		// Create node in pool
		nodePoolRequest := models.CreateNodeRequest{
			Name: nodeName,
		}

		// Create node in the specified node pool
		_, err := s.nodePoolOps.CreateNodeInPool(localNodePool, &nodePoolRequest)
		if err != nil {
			logger.Warn("Failed to create node in pool",
				zap.String("nodeName", nodeName),
				zap.String("nodePoolID", localNodePool),
				zap.Error(err))
			// Continue processing other nodes even if one fails
		}
		// Removed verbose "Created node in pool" log for every node

		// Process pods and collect namespaces
		err = s.ProcessNodePods(nodeName, startTime, endTime, namespaceWithDeployments, resourceConfigs)
		if err != nil {
			logger.Warn("Failed to process pods in node",
				zap.String("nodeName", nodeName),
				zap.Error(err))
			// Continue with other nodes instead of failing completely
			continue
		}
	}

	return nil
}

func (s *SimulatorOperations) ProcessNodePods(nodeName string, startTime, endTime string, namespaceWithDeployments map[string][]string, resourceConfigs map[string]models.ResourceConfig) error {
	// Query pods in the node
	result, err := s.QueryPodsInNode(nodeName, startTime, endTime)
	if err != nil {
		return fmt.Errorf("failed to query pods in node %s: %v", nodeName, err)
	}

	// Collect unique namespaces and pod names per namespace
	namespaceSet := make(map[string]bool)
	namespacePods := make(map[string][]string) // namespace -> []podNames

	// First pass: collect namespaces and pod names
	for _, pod := range result.Data.Result {
		createdByKind := pod.Metric["created_by_kind"]

		// Skip DaemonSet pods
		if createdByKind == "DaemonSet" {
			continue
		}

		namespace := pod.Metric["namespace"]
		if namespace == "" {
			continue
		}

		namespaceSet[namespace] = true

		// Get pod name and extract deployment name
		podName := pod.Metric["pod"]
		// If the pod name matches the pattern "<deployment>-<hash>-<suffix>", strip the last two parts
		// Example: prd-price-aggregator-go-ranking-primary-7c6f96c755-wbn76 -> prd-price-aggregator-go-ranking-primary
		podNameParts := strings.Split(podName, "-")
		if len(podNameParts) > 2 {
			// Remove the last two parts (hash and suffix)
			podName = strings.Join(podNameParts[:len(podNameParts)-2], "-")
		}
		namespacePods[namespace] = append(namespacePods[namespace], podName)
	}

	// Second pass: process each namespace only once (not per pod)
	for namespace, podNames := range namespacePods {

		// Process each pod name in this namespace
		for _, podName := range podNames {
			// Parse and save individual deployments
			if err := s.ParseAndSaveDeployments(namespace, podName, startTime, endTime, namespaceWithDeployments[namespace], resourceConfigs); err != nil {
				logger.Warn("Failed to parse and save deployments",
					zap.String("namespace", namespace),
					zap.String("podName", podName),
					zap.String("nodeName", nodeName),
					zap.Error(err))
				// Continue with other pods instead of failing completely
			}
		}

		// Reduced to debug level to avoid excessive logging when processing many namespaces
		logger.Debug("Processed deployments in namespace",
			zap.String("namespace", namespace),
			zap.String("nodeName", nodeName),
			zap.Int("podCount", len(podNames)))
	}

	return nil
}

// QueryPodsInNode queries Victoria Metrics for pods in a specific node
func (s *SimulatorOperations) QueryPodsInNode(nodeName string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`(kube_pod_info{node=~"%s"})`, nodeName)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return s.vmClient.Query(ctx, query, startTime, endTime, "1m")
}

func (s *SimulatorOperations) ParseAndSaveDeployments(namespace, podName1, startTime, endTime string, deployments []string, resourceConfigs map[string]models.ResourceConfig) error {

	// Process each deployment in the items
	for _, item := range deployments {
		// item is already a YAML string, convert it to bytes directly
		itemYAML := []byte(item)

		// Extract deployment name from the YAML
		deploymentName, err := s.extractDeploymentName(itemYAML)
		if err != nil {
			logger.Warn("Failed to extract deployment name",
				zap.String("namespace", namespace),
				zap.Error(err))
			continue // Skip this deployment if we can't extract the name
		}
		replicas := int32(0)

		appName := deploymentName
		podName := fmt.Sprintf("%s-pod", deploymentName)

		// Create namespace if it doesn't exist
		if err := s.CreateNamespaceIfNotExists(namespace); err != nil {
			logger.Warn("Failed to create namespace",
				zap.String("namespace", namespace),
				zap.String("deploymentName", deploymentName),
				zap.Error(err))
			continue // Continue with next deployment if namespace creation fails
		}

		if podName1 == deploymentName {
			// get current replicas of this deployment in given namespace using kubectl
			// Get current replicas of the deployment using kubectl
			replicas, err = s.kubectlOps.GetDeploymentReplicas(deploymentName, namespace)
			if err != nil {
				logger.Warn("Failed to get current replicas",
					zap.String("deployment", deploymentName),
					zap.String("namespace", namespace),
					zap.Error(err))
			}
			replicas += 1
		}

		// get resource of current deployments
		var resourceConfigPtr *models.ResourceConfig
		if oneResource, exists := resourceConfigs[deploymentName]; exists {
			resourceConfigPtr = &oneResource
		}

		// Simplify the deployment YAML
		simplifiedYAML, err := s.yamlSimplifier.SimplifyFullDeploymentYAML(item, deploymentName, appName, podName, namespace, replicas, resourceConfigPtr)
		if err != nil {
			logger.Warn("Failed to simplify deployment",
				zap.String("deployment", deploymentName),
				zap.String("namespace", namespace),
				zap.Error(err))
			continue // Continue with next deployment if simplification fails
		}

		// Apply the simplified deployment using kubectl
		output, err := s.kubectlOps.ApplyYAML(simplifiedYAML)
		if err != nil {
			logger.Warn("Failed to apply simplified deployment",
				zap.String("deployment", deploymentName),
				zap.String("namespace", namespace),
				zap.String("output", output),
				zap.Error(err))
			continue
		}
		// Removed verbose deployment application log to reduce logging overhead
	}

	return nil
}

// extractDeploymentName extracts the deployment name from YAML bytes
func (s *SimulatorOperations) extractDeploymentName(yamlData []byte) (string, error) {
	var deployment map[string]interface{}
	if err := yaml.Unmarshal(yamlData, &deployment); err != nil {
		return "", err
	}

	// Navigate to metadata.name
	if metadata, ok := deployment["metadata"].(map[string]interface{}); ok {
		if name, ok := metadata["name"].(string); ok {
			return name, nil
		}
	}

	return "", fmt.Errorf("deployment name not found in metadata")
}

func (s *SimulatorOperations) CreateNamespaceIfNotExists(namespace string) error {
	// First check if namespace exists
	_, err := s.kubectlOps.ExecuteCommand("kubectl", "get", "namespace", namespace)
	if err == nil {
		// Namespace exists, no need to create
		logger.Debug("Namespace already exists", zap.String("namespace", namespace))
		return nil
	}

	// Namespace doesn't exist, create it
	logger.Info("Creating namespace", zap.String("namespace", namespace))
	createOutput, err := s.kubectlOps.ExecuteCommand("kubectl", "create", "namespace", namespace)
	if err != nil {
		return fmt.Errorf("failed to create namespace %s: %v, output: %s", namespace, err, createOutput)
	}

	logger.Info("Created namespace",
		zap.String("namespace", namespace),
		zap.String("output", createOutput))
	return nil
}

func (s *SimulatorOperations) fetchStartSimulationFromDB(simulationID string) (*db.SimulationStart, error) {
	var simulation db.SimulationStart
	if err := s.db.Where("simulation_id = ?", simulationID).First(&simulation).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("simulation with ID %s not found", simulationID)
		}
		return nil, fmt.Errorf("failed to fetch simulation: %v", err)
	}
	return &simulation, nil
}
