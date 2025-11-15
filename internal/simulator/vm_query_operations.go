package simulator

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"kwok-simulator/internal/constants"
	"kwok-simulator/internal/models"
	"kwok-simulator/pkg/db"
	"kwok-simulator/pkg/logger"
	victoriaMetrics "kwok-simulator/pkg/victoria-metrics"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
)

// VMQueryOperations handles Victoria Metrics query operations
type VMQueryOperations struct {
	vmClient       *victoriaMetrics.Client
	kubectlOps     *KubectlOperations
	yamlSimplifier *YAMLSimplifier
	nodePoolOps    *NodePoolOperations
	db             *gorm.DB
	// Simple cache for deployments by namespace
	deploymentCache map[string]string
	cacheMutex      sync.RWMutex
	// JSON file path for node prefix storage
	nodePrefixFile  string
	nodePrefixMutex sync.RWMutex
}

// NewVMQueryOperations creates a new VM query operations instance
func NewVMQueryOperations() *VMQueryOperations {
	kubectlOps := NewKubectlOperations()
	yamlSimplifier := NewYAMLSimplifier()
	yamlGenerator := NewYAMLGenerator()
	daemonSetGen := NewDaemonSetGenerator(yamlSimplifier, kubectlOps)
	nodeOps := NewNodeOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen)
	nodePoolOps := NewNodePoolOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen, nodeOps)

	return &VMQueryOperations{
		vmClient:        victoriaMetrics.NewClient(),
		kubectlOps:      kubectlOps,
		yamlSimplifier:  yamlSimplifier,
		nodePoolOps:     nodePoolOps,
		db:              db.DatabaseConnection(),
		deploymentCache: make(map[string]string),
		nodePrefixFile:  "node_prefixes.json",
	}
}

// QueryNodes queries Victoria Metrics for nodes matching the given prefix
func (vq *VMQueryOperations) QueryNodes(nodePrefix string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`sum by (node)(kube_node_spec_taint{key="dedicated", value="%s", effect="NoSchedule"})`, nodePrefix)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return vq.vmClient.Query(ctx, query, startTime, endTime, "1m")
}

// QueryPodsInNode queries Victoria Metrics for pods in a specific node
func (vq *VMQueryOperations) QueryPodsInNode(nodeName string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`(kube_pod_info{node=~"%s"})`, nodeName)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return vq.vmClient.Query(ctx, query, startTime, endTime, "1m")
}

// Query replicas-count at start time
func (vq *VMQueryOperations) GetReplicasCountAtStartTime(deploymentName string, startTime, endTime string) (*victoriaMetrics.QueryResult, error) {
	query := fmt.Sprintf(`sum(kube_deployment_spec_replicas{deployment=~"%s"})`, deploymentName)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return vq.vmClient.Query(ctx, query, startTime, endTime, "1m")
}

// getArgoCDConfig retrieves ArgoCD API URL and token based on cluster name
func getArgoCDConfig(cluster string) (string, string, error) {
	// Convert cluster name to uppercase to match environment variable pattern
	clusterUpper := strings.ToUpper(cluster)

	// Construct environment variable names
	apiEnvVar := fmt.Sprintf("GCP_PRD_%s_ARGOCD_API", clusterUpper)
	tokenEnvVar := fmt.Sprintf("GCP_PRD_%s_ARGOCD_TOKEN", clusterUpper)

	apiURL := os.Getenv(apiEnvVar)
	if apiURL == "" {
		return "", "", fmt.Errorf("environment variable %s is not set", apiEnvVar)
	}

	authToken := os.Getenv(tokenEnvVar)
	if authToken == "" {
		return "", "", fmt.Errorf("environment variable %s is not set", tokenEnvVar)
	}

	return apiURL, authToken, nil
}

// fetchDeploymentFromArgoCD fetches a single deployment from ArgoCD API
func (vq *VMQueryOperations) fetchDeploymentFromArgoCD(argoCDAPI, authToken, namespace, resourceName string) ([]byte, error) {
	// Construct the ArgoCD API endpoint URL
	// Format: {argocd_api}/applications/{app-name}/resource?namespace={namespace}&group=apps&kind=Deployment&version=v1&resourceName={resourceName}
	// Application name is typically the namespace name
	appName := namespace
	url := fmt.Sprintf("%s/applications/%s/resource?namespace=%s&group=apps&kind=Deployment&version=v1&resourceName=%s",
		argoCDAPI, appName, namespace, resourceName)

	// Create HTTP client with timeout and TLS configuration
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false, // ArgoCD APIs should have valid certificates
		},
	}

	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}

	// Create HTTP request with context
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set authorization header
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", authToken))

	// Execute the request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check HTTP status code - 404 means deployment doesn't exist, which is acceptable
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // Return nil to indicate not found (will be skipped)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ArgoCD API returned status %d: %s", resp.StatusCode, string(body))
	}

	// ArgoCD API returns the resource in a manifest field as a JSON string
	var responseData map[string]interface{}
	if err := json.Unmarshal(body, &responseData); err != nil {
		return nil, fmt.Errorf("failed to parse ArgoCD API response: %w", err)
	}

	// Check if response has a manifest field (JSON string)
	if manifestStr, ok := responseData["manifest"].(string); ok {
		// The manifest field contains a JSON string, so we return it directly as bytes
		// The caller will unmarshal it as JSON
		return []byte(manifestStr), nil
	}

	// If no manifest field, assume the entire response is the deployment
	// Convert back to JSON bytes for consistency
	jsonBytes, err := json.Marshal(responseData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal response data: %w", err)
	}

	return jsonBytes, nil
}

// fetchDeploymentsFromAPI fetches deployments from ArgoCD API
// Fetches both {namespace} and {namespace}-primary deployments, skipping if one doesn't exist
func (vq *VMQueryOperations) fetchDeploymentsFromAPI(namespace, cluster string) (string, error) {
	// Get ArgoCD API URL and token based on cluster
	argoCDAPI, authToken, err := getArgoCDConfig(cluster)
	if err != nil {
		return "", fmt.Errorf("failed to get ArgoCD configuration: %w", err)
	}

	// Fetch both deployments: {namespace} and {namespace}-primary
	var deployments []map[string]interface{}

	// Fetch primary deployment (namespace-primary)
	primaryResourceName := fmt.Sprintf("%s-primary", namespace)
	primaryBody, err := vq.fetchDeploymentFromArgoCD(argoCDAPI, authToken, namespace, primaryResourceName)
	if err != nil {
		return "", fmt.Errorf("failed to fetch primary deployment %s: %w", primaryResourceName, err)
	}
	if primaryBody != nil {
		var primaryDeployment map[string]interface{}
		if err := json.Unmarshal(primaryBody, &primaryDeployment); err != nil {
			return "", fmt.Errorf("failed to unmarshal primary deployment JSON: %w", err)
		}
		deployments = append(deployments, primaryDeployment)
		logger.Debug("Fetched primary deployment", zap.String("namespace", namespace), zap.String("resourceName", primaryResourceName))
	} else {
		logger.Debug("Primary deployment not found, skipping", zap.String("namespace", namespace), zap.String("resourceName", primaryResourceName))
	}

	// Fetch regular deployment (namespace)
	regularBody, err := vq.fetchDeploymentFromArgoCD(argoCDAPI, authToken, namespace, namespace)
	if err != nil {
		return "", fmt.Errorf("failed to fetch regular deployment %s: %w", namespace, err)
	}
	if regularBody != nil {
		var regularDeployment map[string]interface{}
		if err := json.Unmarshal(regularBody, &regularDeployment); err != nil {
			return "", fmt.Errorf("failed to unmarshal regular deployment JSON: %w", err)
		}
		deployments = append(deployments, regularDeployment)
		logger.Debug("Fetched regular deployment", zap.String("namespace", namespace), zap.String("resourceName", namespace))
	} else {
		logger.Debug("Regular deployment not found, skipping", zap.String("namespace", namespace))
	}

	// If no deployments were found, return an error
	if len(deployments) == 0 {
		return "", fmt.Errorf("no deployments found for namespace %s (neither %s nor %s-primary exist)", namespace, namespace, namespace)
	}

	// Create a Kubernetes List structure to combine deployments
	// Using the same structure as the original Kubernetes API response
	k8sList := map[string]interface{}{
		"apiVersion": "v1",
		"kind":       "List",
		"items":      deployments,
		"metadata": map[string]interface{}{
			"resourceVersion": "",
		},
	}

	// Convert to YAML format
	yamlOutput, err := vq.convertMapToYAML(k8sList)
	if err != nil {
		return "", fmt.Errorf("failed to convert to YAML: %w", err)
	}

	return yamlOutput, nil
}

// convertMapToYAML converts a map structure to YAML format
func (vq *VMQueryOperations) convertMapToYAML(data map[string]interface{}) (string, error) {
	yamlData, err := yaml.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("failed to marshal to YAML: %w", err)
	}

	return string(yamlData), nil
}

// QueryNodesByTaint queries Victoria Metrics to get node names by taint
func (vq *VMQueryOperations) QueryNodesByTaint(taint models.NodeTaint) ([]string, error) {
	// Construct the PromQL query
	query := fmt.Sprintf(`group(kube_node_spec_taint{key="%s", value="%s", effect="%s"}) by (node)`,
		taint.Key, taint.Value, taint.Effect)

	// Use current time for the query
	currentTime := time.Now()
	startTime := currentTime.Format(time.RFC3339)
	endTime := currentTime.Format(time.RFC3339)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Use vmClient to query Victoria Metrics
	result, err := vq.vmClient.Query(ctx, query, startTime, endTime, "1m")
	if err != nil {
		return nil, fmt.Errorf("failed to query Victoria Metrics: %w", err)
	}

	if result.Status != "success" {
		return nil, fmt.Errorf("victoria Metrics query failed: %s", result.Status)
	}

	// Extract node names from the result
	var nodeNames []string
	for _, resultItem := range result.Data.Result {
		if nodeName, exists := resultItem.Metric["node"]; exists && nodeName != "" {
			nodeNames = append(nodeNames, nodeName)
		}
	}

	logger.Info("QueryNodesByTaint completed",
		zap.String("query", query),
		zap.Int("nodeCount", len(nodeNames)))

	return nodeNames, nil
}

// FetchNodeDetails fetches node details from Kubernetes API and converts to YAML
func (vq *VMQueryOperations) FetchNodeDetails(nodeName string) (string, error) {
	apiURL := os.Getenv(constants.K8SAPIURLEnvVar)
	if apiURL == "" {
		return "", fmt.Errorf("K8S_API_URL environment variable is not set")
	}

	authToken := os.Getenv(constants.K8SAuthorizationEnvVar)
	if authToken == "" {
		return "", fmt.Errorf("K8S_AUTHORIZATION_TOKEN environment variable is not set")
	}

	// Construct the API endpoint URL
	url := fmt.Sprintf("%s/api/v1/nodes/%s", apiURL, nodeName)

	// Create HTTP client with timeout and TLS configuration
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // Skip TLS certificate verification for internal API
		},
	}

	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}

	// Create HTTP request with context
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set authorization header
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", authToken))

	// Execute the request
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// Check HTTP status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("kubernetes API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Convert JSON response to YAML format
	yamlOutput, err := vq.convertJSONToYAML(body)
	if err != nil {
		return "", fmt.Errorf("failed to convert JSON to YAML: %w", err)
	}

	logger.Info("FetchNodeDetails completed", zap.String("nodeName", nodeName))
	return yamlOutput, nil
}

// convertJSONToYAML converts Kubernetes API JSON response to YAML format
func (vq *VMQueryOperations) convertJSONToYAML(jsonData []byte) (string, error) {
	// Parse JSON into a generic map structure
	var jsonDataMap map[string]interface{}
	if err := json.Unmarshal(jsonData, &jsonDataMap); err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	// Convert to YAML
	yamlData, err := yaml.Marshal(jsonDataMap)
	if err != nil {
		return "", fmt.Errorf("failed to marshal to YAML: %w", err)
	}

	return string(yamlData), nil
}

// GetDeploymentsInNamespace gets deployments in a specific namespace using ArgoCD API with simple caching
func (vq *VMQueryOperations) GetDeploymentsInNamespace(namespace, cluster string) (string, error) {
	// Create cache key that includes cluster to avoid collisions
	cacheKey := fmt.Sprintf("%s:%s", cluster, namespace)

	// Check cache first
	vq.cacheMutex.RLock()
	if cachedData, exists := vq.deploymentCache[cacheKey]; exists {
		vq.cacheMutex.RUnlock()
		logger.Debug("Using cached deployments",
			zap.String("namespace", namespace),
			zap.String("cluster", cluster))
		return cachedData, nil
	}
	vq.cacheMutex.RUnlock()

	// Get deployments from ArgoCD API
	deployments, err := vq.fetchDeploymentsFromAPI(namespace, cluster)
	if err != nil {
		return "", fmt.Errorf("failed to fetch deployments from API: %w", err)
	}

	// Cache the result
	vq.cacheMutex.Lock()
	vq.deploymentCache[cacheKey] = deployments
	vq.cacheMutex.Unlock()
	logger.Debug("Cached deployments",
		zap.String("namespace", namespace),
		zap.String("cluster", cluster))

	return deployments, nil
}

// KubernetesList represents the structure of kubectl get deployments output
type KubernetesList struct {
	APIVersion string      `yaml:"apiVersion"`
	Kind       string      `yaml:"kind"`
	Items      []yaml.Node `yaml:"items"`
	Metadata   struct {
		ResourceVersion string `yaml:"resourceVersion"`
	} `yaml:"metadata"`
}

// ParseAndSaveDeployments parses the YAML output and saves individual deployments
func (vq *VMQueryOperations) ParseAndSaveDeployments(yamlOutput, namespace, podName1, startTime, endTime string) error {

	// Parse the YAML using proper YAML parsing
	var k8sList KubernetesList
	if err := yaml.Unmarshal([]byte(yamlOutput), &k8sList); err != nil {
		return fmt.Errorf("failed to parse YAML: %v", err)
	}

	// Process each deployment in the items
	for i, item := range k8sList.Items {
		// Convert the item back to YAML bytes
		itemYAML, err := yaml.Marshal(item)
		if err != nil {
			return fmt.Errorf("failed to marshal deployment %d: %v", i, err)
		}

		// Extract deployment name from the YAML
		deploymentName, err := vq.extractDeploymentName(itemYAML)
		if err != nil {
			logger.Warn("Failed to extract deployment name",
				zap.Int("index", i),
				zap.String("namespace", namespace),
				zap.Error(err))
			deploymentName = fmt.Sprintf("deployment-%d", i)
		}

		// Create simplified version using YAML simplifier
		// Extract app name and pod name from the deployment for simplification
		appName := deploymentName                        // Use deployment name as app name
		podName := fmt.Sprintf("%s-pod", deploymentName) // Generate pod name
		replicas := int32(0)                             // Default replicas, could be extracted from YAML if needed

		// Create namespace if it doesn't exist
		if err := vq.CreateNamespaceIfNotExists(namespace); err != nil {
			logger.Warn("Failed to create namespace",
				zap.String("namespace", namespace),
				zap.String("deploymentName", deploymentName),
				zap.Error(err))
			continue // Continue with next deployment if namespace creation fails
		}

		if podName1 == deploymentName {
			// get current replicas of this deployment in given namespace using kubectl
			// Get current replicas of the deployment using kubectl
			replicas, err = vq.kubectlOps.GetDeploymentReplicas(deploymentName, namespace)
			if err != nil {
				logger.Warn("Failed to get current replicas",
					zap.String("deployment", deploymentName),
					zap.String("namespace", namespace),
					zap.Error(err))
			}
			replicas += 1
		}

		// Simplify the deployment YAML
		simplifiedYAML, err := vq.yamlSimplifier.SimplifyFullDeploymentYAML(string(itemYAML), deploymentName, appName, podName, namespace, replicas, nil)
		if err != nil {
			logger.Warn("Failed to simplify deployment",
				zap.String("deployment", deploymentName),
				zap.String("namespace", namespace),
				zap.Error(err))
			continue // Continue with next deployment if simplification fails
		}

		// Apply the simplified deployment using kubectl
		output, err := vq.kubectlOps.ApplyYAML(simplifiedYAML)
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
func (vq *VMQueryOperations) ParseAndSaveDeploymentsForCreations(yamlOutput, namespace, podName1, startTime, endTime string) (error, []string) {

	// Parse the YAML using proper YAML parsing
	var k8sList KubernetesList
	if err := yaml.Unmarshal([]byte(yamlOutput), &k8sList); err != nil {
		return fmt.Errorf("failed to parse YAML: %v", err), nil
	}
	var deploymentYamls []string

	// Process each deployment in the items
	for i, item := range k8sList.Items {
		// Convert the item back to YAML bytes
		itemYAML, err := yaml.Marshal(item)
		if err != nil {
			return fmt.Errorf("failed to marshal deployment %d: %v", i, err), nil
		}

		// Extract deployment name from the YAML
		deploymentName, err := vq.extractDeploymentName(itemYAML)
		if err != nil {
			logger.Warn("Failed to extract deployment name",
				zap.Int("index", i),
				zap.String("namespace", namespace),
				zap.Error(err))
			deploymentName = fmt.Sprintf("deployment-%d", i)
		}

		// Create simplified version using YAML simplifier
		// Extract app name and pod name from the deployment for simplification
		// appName := deploymentName                        // Use deployment name as app name
		// podName := fmt.Sprintf("%s-pod", deploymentName) // Generate pod name
		replicas := int32(0) // Default replicas, could be extracted from YAML if needed

		if podName1 == deploymentName {
			// get current replicas of this deployment in given namespace using kubectl
			// Get current replicas of the deployment using kubectl
			replicas, err = vq.kubectlOps.GetDeploymentReplicas(deploymentName, namespace)
			if err != nil {
				logger.Warn("Failed to get current replicas",
					zap.String("deployment", deploymentName),
					zap.String("namespace", namespace),
					zap.Error(err))
			}
			replicas += 1
		}

		// Simplify the deployment YAML
		// simplifiedYAML, err := vq.yamlSimplifier.SimplifyFullDeploymentYAML(string(itemYAML), deploymentName, appName, podName, namespace, replicas)
		// if err != nil {
		// 	logger.Warn("Failed to simplify deployment",
		// 		zap.String("deployment", deploymentName),
		// 		zap.String("namespace", namespace),
		// 		zap.Error(err))
		// 	continue // Continue with next deployment if simplification fails
		// }
		deploymentYamls = append(deploymentYamls, string(itemYAML))

	}

	return nil, deploymentYamls
}

// extractDeploymentName extracts the deployment name from YAML bytes
func (vq *VMQueryOperations) extractDeploymentName(yamlData []byte) (string, error) {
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

// CreateNamespaceIfNotExists creates a namespace using kubectl if it doesn't exist
func (vq *VMQueryOperations) CreateNamespaceIfNotExists(namespace string) error {
	// First check if namespace exists
	_, err := vq.kubectlOps.ExecuteCommand("kubectl", "get", "namespace", namespace)
	if err == nil {
		// Namespace exists, no need to create
		logger.Debug("Namespace already exists", zap.String("namespace", namespace))
		return nil
	}

	// Namespace doesn't exist, create it
	logger.Info("Creating namespace", zap.String("namespace", namespace))
	createOutput, err := vq.kubectlOps.ExecuteCommand("kubectl", "create", "namespace", namespace)
	if err != nil {
		return fmt.Errorf("failed to create namespace %s: %v, output: %s", namespace, err, createOutput)
	}

	logger.Info("Created namespace",
		zap.String("namespace", namespace),
		zap.String("output", createOutput))
	return nil
}

// ProcessNodePods processes pods in a node and gets deployments for non-DaemonSet pods
// Returns unique namespaces found in the pods
// Optimized: Processes namespaces once instead of per-pod to reduce redundant API calls
func (vq *VMQueryOperations) ProcessNodePods(nodeName string, startTime, endTime string, cluster string) ([]string, error) {
	// Query pods in the node
	result, err := vq.QueryPodsInNode(nodeName, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query pods in node %s: %v", nodeName, err)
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
		// Get deployments in the namespace (only once per namespace)
		deployments, err := vq.GetDeploymentsInNamespace(namespace, cluster)
		if err != nil {
			logger.Warn("Failed to get deployments in namespace",
				zap.String("namespace", namespace),
				zap.String("nodeName", nodeName),
				zap.Error(err))
			// Continue with other namespaces instead of failing completely
			continue
		}

		// Process each pod name in this namespace
		for _, podName := range podNames {
			// Parse and save individual deployments
			if err := vq.ParseAndSaveDeployments(deployments, namespace, podName, startTime, endTime); err != nil {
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

	// Convert set to slice
	namespaces := make([]string, 0, len(namespaceSet))
	for ns := range namespaceSet {
		namespaces = append(namespaces, ns)
	}

	return namespaces, nil
}

// process node pods for creation
func (vq *VMQueryOperations) ProcessNodePodsForCreations(nodeName string, startTime, endTime string, cluster string) ([]string, map[string][]string, error) {
	// Query pods in the node
	result, err := vq.QueryPodsInNode(nodeName, startTime, endTime)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query pods in node %s: %v", nodeName, err)
	}

	// Collect unique namespaces and pod names per namespace
	namespaceSet := make(map[string]bool)
	namespacePods := make(map[string][]string) // namespace -> []podNames
	namespaceDeployments := make(map[string][]string)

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
		// Get deployments in the namespace (only once per namespace)
		deployments, err := vq.GetDeploymentsInNamespace(namespace, cluster)
		if err != nil {
			logger.Warn("Failed to get deployments in namespace",
				zap.String("namespace", namespace),
				zap.String("nodeName", nodeName),
				zap.Error(err))
			// Continue with other namespaces instead of failing completely
			continue
		}

		// Process each pod name in this namespace
		for _, podName := range podNames {
			// Parse and save individual deployments
			err, deploymentYamls := vq.ParseAndSaveDeploymentsForCreations(deployments, namespace, podName, startTime, endTime)
			if err != nil {
				logger.Warn("Failed to parse and save deployments",
					zap.String("namespace", namespace),
					zap.String("podName", podName),
					zap.String("nodeName", nodeName),
					zap.Error(err))
				// Continue with other pods instead of failing completely
			}
			namespaceDeployments[namespace] = deploymentYamls
		}

		// Reduced to debug level to avoid excessive logging when processing many namespaces
		logger.Debug("Processed deployments in namespace",
			zap.String("namespace", namespace),
			zap.String("nodeName", nodeName),
			zap.Int("podCount", len(podNames)))
	}

	// Convert set to slice
	namespaces := make([]string, 0, len(namespaceSet))
	for ns := range namespaceSet {
		namespaces = append(namespaces, ns)
	}

	return namespaces, namespaceDeployments, nil
}

// ProcessAllNodes processes all nodes from the query result and returns unique namespaces
// Optimized: Added logging improvements and better error handling
func (vq *VMQueryOperations) ProcessAllNodes(queryResult *victoriaMetrics.QueryResult, startTime, endTime string, nodePoolID string, cluster string) ([]string, error) {
	allNodes := queryResult.Data.Result
	namespaceSet := make(map[string]bool)
	totalNodes := len(allNodes)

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
		_, err := vq.nodePoolOps.CreateNodeInPool(nodePoolID, &nodePoolRequest)
		if err != nil {
			logger.Warn("Failed to create node in pool",
				zap.String("nodeName", nodeName),
				zap.String("nodePoolID", nodePoolID),
				zap.Error(err))
			// Continue processing other nodes even if one fails
		}
		// Removed verbose "Created node in pool" log for every node

		// Process pods and collect namespaces
		nodeNamespaces, err := vq.ProcessNodePods(nodeName, startTime, endTime, cluster)
		if err != nil {
			logger.Warn("Failed to process pods in node",
				zap.String("nodeName", nodeName),
				zap.Error(err))
			// Continue with other nodes instead of failing completely
			continue
		}

		// Merge namespaces from this node into the overall set
		for _, ns := range nodeNamespaces {
			namespaceSet[ns] = true
		}
	}

	// Print all collected nodePrefixes at the end
	vq.PrintNodePrefixes()

	// Convert set to slice
	namespaces := make([]string, 0, len(namespaceSet))
	for ns := range namespaceSet {
		namespaces = append(namespaces, ns)
	}

	logger.Info("Completed processing nodes",
		zap.Int("totalNodes", totalNodes),
		zap.Int("uniqueNamespaces", len(namespaces)))

	return namespaces, nil
}
func (vq *VMQueryOperations) ProcessAllNodesForCreations(queryResult *victoriaMetrics.QueryResult, startTime, endTime string, nodePoolID string, cluster string) ([]string, map[string][]string, error) {
	allNodes := queryResult.Data.Result
	namespaceSet := make(map[string]bool)
	totalNodes := len(allNodes)
	namespaceWithDeployments := make(map[string][]string)

	// logger.Info("Starting to process nodes",
	// 	zap.Int("totalNodes", totalNodes),
	// 	zap.String("nodePoolID", nodePoolID))

	for _, node := range allNodes {
		nodeName := node.Metric["node"]

		// Process pods and collect namespaces
		nodeNamespaces, namespaceDeployments, err := vq.ProcessNodePodsForCreations(nodeName, startTime, endTime, cluster)
		if err != nil {
			logger.Warn("Failed to process pods in node",
				zap.String("nodeName", nodeName),
				zap.Error(err))
			// Continue with other nodes instead of failing completely
			continue
		}

		for namespace, deployments := range namespaceDeployments {
			if namespaceWithDeployments[namespace] == nil {
				namespaceWithDeployments[namespace] = deployments
			}
		}

		// Merge namespaces from this node into the overall set
		for _, ns := range nodeNamespaces {
			namespaceSet[ns] = true
		}
	}

	// Convert set to slice
	namespaces := make([]string, 0, len(namespaceSet))
	for ns := range namespaceSet {
		namespaces = append(namespaces, ns)
	}

	logger.Info("Completed processing nodes",
		zap.Int("totalNodes", totalNodes),
		zap.Int("uniqueNamespaces", len(namespaces)))

	return namespaces, namespaceWithDeployments, nil
}

// ExecuteBeginSimulation executes the complete begin simulation workflow
func (vq *VMQueryOperations) ExecuteBeginSimulation(nodePrefix string, startTime, endTime string, nodePoolID string, clusterName string, cluster string) (*victoriaMetrics.QueryResult, error) {
	// Generate random simulation ID
	simulationID := uuid.New().String()
	id := uuid.New().String()
	now := time.Now()

	// Query nodes matching the prefix
	result, err := vq.QueryNodes(nodePrefix, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query nodes: %v", err)
	}

	// Process all nodes and their pods, collecting namespaces
	namespaces, err := vq.ProcessAllNodes(result, startTime, endTime, nodePoolID, cluster)
	if err != nil {
		return nil, fmt.Errorf("failed to process nodes: %v", err)
	}

	// Marshal namespaces to JSON
	namespacesJSON, err := json.Marshal(namespaces)
	if err != nil {
		logger.Error("Failed to marshal namespaces", zap.Error(err))
		return nil, fmt.Errorf("failed to marshal namespaces: %v", err)
	}

	// Create simulation record in database
	dbSimulation := &db.Simulation{
		ID:           id,
		SimulationID: simulationID,
		Namespaces:   string(namespacesJSON),
		StartTime:    startTime,
		NodePoolID:   nodePoolID,
		NodePrefix:   nodePrefix,
		ClusterName:  clusterName,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := vq.db.Create(dbSimulation).Error; err != nil {
		logger.Error("Failed to create simulation record in database", zap.Error(err))
		return nil, fmt.Errorf("failed to save simulation to database: %v", err)
	}

	logger.Info("Simulation record created successfully",
		zap.String("simulationId", simulationID),
		zap.String("nodePrefix", nodePrefix),
		zap.String("nodePoolId", nodePoolID),
		zap.String("clusterName", clusterName),
		zap.Strings("namespaces", namespaces))

	return result, nil
}

// ExecuteCreateSimulation executes the complete begin simulation workflow
func (vq *VMQueryOperations) ExecuteCreateSimulation(nodeTaint string, startTime, endTime string, localNodePool string, localClusterName string, cluster string) (*victoriaMetrics.QueryResult, error) {
	// Generate random simulation ID
	simulationID := uuid.New().String()
	id := uuid.New().String()
	now := time.Now()

	// Query nodes matching the prefix
	result, err := vq.QueryNodes(nodeTaint, startTime, startTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query nodes: %v", err)
	}

	// Process all nodes and their pods, collecting namespaces
	namespaces, namespaceWithDeployments, err := vq.ProcessAllNodesForCreations(result, startTime, startTime, localNodePool, cluster)
	if err != nil {
		return nil, fmt.Errorf("failed to process nodes: %v", err)
	}

	// Marshal namespaces to JSON
	namespacesJSON, err := json.Marshal(namespaces)
	if err != nil {
		logger.Error("Failed to marshal namespaces", zap.Error(err))
		return nil, fmt.Errorf("failed to marshal namespaces: %v", err)
	}

	namespaceWithDeploymentsJSON, err := json.Marshal(namespaceWithDeployments)
	if err != nil {
		logger.Error("Failed to marshal namespace with deployments", zap.Error(err))
		return nil, fmt.Errorf("failed to marshal namespace with deployments: %v", err)
	}

	// Create simulation record in database
	dbSimulation := &db.SimulationStart{
		ID:                       id,
		SimulationID:             simulationID,
		Namespaces:               string(namespacesJSON),
		StartTime:                startTime,
		EndTime:                  endTime,
		LocalNodePool:            localNodePool,
		LocalClusterName:         localClusterName,
		NodeTaint:                nodeTaint,
		Cluster:                  cluster,
		NamespaceWithDeployments: string(namespaceWithDeploymentsJSON),
		CreatedAt:                now,
		UpdatedAt:                now,
	}

	if err := vq.db.Create(dbSimulation).Error; err != nil {
		logger.Error("Failed to create simulation record in database", zap.Error(err))
		return nil, fmt.Errorf("failed to save simulation to database: %v", err)
	}

	logger.Info("Simulation record created successfully")

	return result, nil
}

// SimulationWithDeployments represents a simulation with deployment resource information
type SimulationWithDeployments struct {
	ID                  string                           `json:"id"`
	SimulationID        string                           `json:"simulationId"`
	Namespaces          []string                         `json:"namespaces"`
	StartTime           string                           `json:"startTime"`
	EndTime             string                           `json:"endTime"`
	LocalNodePool       string                           `json:"localNodePool"`
	LocalClusterName    string                           `json:"localClusterName"`
	Cluster             string                           `json:"cluster"`
	NodeTaint           string                           `json:"nodeTaint"`
	NodePrefixes        []string                         `json:"nodePrefixes"`
	DeploymentResources map[string]models.ResourceConfig `json:"deploymentResources"` // deployment name -> resource config
	CreatedAt           time.Time                        `json:"createdAt"`
	UpdatedAt           time.Time                        `json:"updatedAt"`
}

// extractResourcesFromDeploymentJSON extracts resource limits and requests from deployment JSON
func (vq *VMQueryOperations) extractResourcesFromDeploymentJSON(deploymentJSON []byte) (*models.ResourceConfig, error) {
	var deployment struct {
		Spec struct {
			Template struct {
				Spec struct {
					Containers []struct {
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
			} `json:"template"`
		} `json:"spec"`
	}

	if err := json.Unmarshal(deploymentJSON, &deployment); err != nil {
		return nil, fmt.Errorf("failed to parse deployment JSON: %w", err)
	}

	// Aggregate resources from all containers
	// For now, we'll use the first container's resources
	// In a multi-container scenario, you might want to sum them up
	var totalCPURequest, totalMemoryRequest, totalCPULimit, totalMemoryLimit string

	if len(deployment.Spec.Template.Spec.Containers) > 0 {
		// Use first container's resources (most common case)
		container := deployment.Spec.Template.Spec.Containers[0]
		totalCPURequest = container.Resources.Requests.CPU
		totalMemoryRequest = container.Resources.Requests.Memory
		totalCPULimit = container.Resources.Limits.CPU
		totalMemoryLimit = container.Resources.Limits.Memory
	}

	// Return resource config (for now, using first container's resources)
	// In a multi-container scenario, you might want to aggregate differently
	resourceConfig := &models.ResourceConfig{
		Requests: models.ResourceRequirements{
			CPU:    totalCPURequest,
			Memory: totalMemoryRequest,
		},
		Limits: models.ResourceRequirements{
			CPU:    totalCPULimit,
			Memory: totalMemoryLimit,
		},
	}

	return resourceConfig, nil
}

// extractResourcesFromDeploymentYAML extracts resource limits and requests from deployment YAML
func (vq *VMQueryOperations) extractResourcesFromDeploymentYAML(deploymentYAML string) (*models.ResourceConfig, error) {
	// Convert YAML to JSON first for easier parsing
	jsonBytes, err := vq.yamlSimplifier.ConvertYAMLToJSON([]byte(deploymentYAML))
	if err != nil {
		return nil, fmt.Errorf("failed to convert YAML to JSON: %w", err)
	}

	// Use the existing JSON extraction method
	return vq.extractResourcesFromDeploymentJSON(jsonBytes)
}

// getDeploymentResources fetches deployment resources from ArgoCD API
func (vq *VMQueryOperations) getDeploymentResources(namespace, deploymentName, cluster string) (*models.ResourceConfig, error) {
	// Get ArgoCD API URL and token based on cluster
	argoCDAPI, authToken, err := getArgoCDConfig(cluster)
	if err != nil {
		return nil, fmt.Errorf("failed to get ArgoCD configuration: %w", err)
	}

	// Fetch deployment from ArgoCD
	deploymentJSON, err := vq.fetchDeploymentFromArgoCD(argoCDAPI, authToken, namespace, deploymentName)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch deployment from ArgoCD: %w", err)
	}

	if deploymentJSON == nil {
		// Deployment not found, return empty resources
		return &models.ResourceConfig{
			Requests: models.ResourceRequirements{},
			Limits:   models.ResourceRequirements{},
		}, nil
	}

	// Extract resources from deployment JSON
	return vq.extractResourcesFromDeploymentJSON(deploymentJSON)
}

// ListSimulations retrieves all simulations from the database with deployment resource information
func (vq *VMQueryOperations) ListSimulations() ([]*SimulationWithDeployments, error) {
	var simulations []*db.SimulationStart

	// Query all simulations ordered by CreatedAt descending (newest first)
	if err := vq.db.Order("created_at DESC").Find(&simulations).Error; err != nil {
		logger.Error("Failed to retrieve simulations from database", zap.Error(err))
		return nil, fmt.Errorf("failed to retrieve simulations: %v", err)
	}

	// Convert to SimulationWithDeployments format
	result := make([]*SimulationWithDeployments, 0, len(simulations))

	for _, sim := range simulations {
		// Parse namespaces
		var namespaces []string
		if err := json.Unmarshal([]byte(sim.Namespaces), &namespaces); err != nil {
			logger.Warn("Failed to parse namespaces", zap.String("simulationId", sim.SimulationID), zap.Error(err))
			namespaces = []string{}
		}


		// Parse namespaceWithDeployments
		var namespaceWithDeployments map[string][]string
		if err := json.Unmarshal([]byte(sim.NamespaceWithDeployments), &namespaceWithDeployments); err != nil {
			logger.Warn("Failed to parse namespaceWithDeployments", zap.String("simulationId", sim.SimulationID), zap.Error(err))
			namespaceWithDeployments = make(map[string][]string)
		}

		// Extract deployment resources directly from stored YAML
		deploymentResources := make(map[string]models.ResourceConfig)
		for namespace, deployments := range namespaceWithDeployments {
			for _, deploymentYAML := range deployments {
				// Extract deployment name from YAML
				deploymentName, err := vq.extractDeploymentName([]byte(deploymentYAML))
				if err != nil {
					logger.Warn("Failed to extract deployment name from YAML",
						zap.String("namespace", namespace),
						zap.String("simulationId", sim.SimulationID),
						zap.Error(err))
					continue
				}

				// Extract resources directly from the YAML string
				resourceConfig, err := vq.extractResourcesFromDeploymentYAML(deploymentYAML)
				if err != nil {
					logger.Warn("Failed to extract resources from deployment YAML",
						zap.String("namespace", namespace),
						zap.String("deployment", deploymentName),
						zap.String("simulationId", sim.SimulationID),
						zap.Error(err))
					// Continue with empty resources if extraction fails
					resourceConfig = &models.ResourceConfig{
						Requests: models.ResourceRequirements{},
						Limits:   models.ResourceRequirements{},
					}
				}
				deploymentResources[deploymentName] = *resourceConfig
			}
		}

		result = append(result, &SimulationWithDeployments{
			ID:                  sim.ID,
			SimulationID:        sim.SimulationID,
			Namespaces:          namespaces,
			StartTime:           sim.StartTime,
			EndTime:             sim.EndTime,
			LocalNodePool:       sim.LocalNodePool,
			LocalClusterName:    sim.LocalClusterName,
			Cluster:             sim.Cluster,
			NodeTaint:           sim.NodeTaint,
			DeploymentResources: deploymentResources,
			CreatedAt:           sim.CreatedAt,
			UpdatedAt:           sim.UpdatedAt,
		})
	}

	logger.Info("Retrieved simulations from database", zap.Int("count", len(result)))
	return result, nil
}

// loadNodePrefixesFromFile loads node prefixes from JSON file
func (vq *VMQueryOperations) loadNodePrefixesFromFile() (map[string]bool, error) {
	prefixes := make(map[string]bool)

	// Check if file exists
	if _, err := os.Stat(vq.nodePrefixFile); os.IsNotExist(err) {
		// File doesn't exist, return empty map
		return prefixes, nil
	}

	// Read file content
	data, err := os.ReadFile(vq.nodePrefixFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read node prefix file: %v", err)
	}

	// Unmarshal JSON
	var prefixList []string
	if err := json.Unmarshal(data, &prefixList); err != nil {
		return nil, fmt.Errorf("failed to unmarshal node prefixes: %v", err)
	}

	// Convert slice to map
	for _, prefix := range prefixList {
		prefixes[prefix] = true
	}

	return prefixes, nil
}

// saveNodePrefixesToFile saves node prefixes to JSON file
func (vq *VMQueryOperations) saveNodePrefixesToFile(prefixes map[string]bool) error {
	// Convert map to slice
	prefixList := make([]string, 0, len(prefixes))
	for prefix := range prefixes {
		prefixList = append(prefixList, prefix)
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(prefixList, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node prefixes: %v", err)
	}

	// Write to file
	if err := os.WriteFile(vq.nodePrefixFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write node prefix file: %v", err)
	}

	return nil
}

// ClearDeploymentCache clears the deployment cache
func (vq *VMQueryOperations) ClearDeploymentCache() {
	vq.cacheMutex.Lock()
	defer vq.cacheMutex.Unlock()

	vq.deploymentCache = make(map[string]string)
	logger.Info("Deployment cache cleared")
}

// GetNodePrefixes returns all stored nodePrefix values as a slice
func (vq *VMQueryOperations) GetNodePrefixes() ([]string, error) {
	vq.nodePrefixMutex.RLock()
	defer vq.nodePrefixMutex.RUnlock()

	// Load prefixes from file
	prefixes, err := vq.loadNodePrefixesFromFile()
	if err != nil {
		return nil, fmt.Errorf("failed to load prefixes: %v", err)
	}

	// Convert map to slice
	prefixList := make([]string, 0, len(prefixes))
	for prefix := range prefixes {
		prefixList = append(prefixList, prefix)
	}

	return prefixList, nil
}

// HasNodePrefix checks if a nodePrefix already exists in the JSON file
func (vq *VMQueryOperations) HasNodePrefix(nodePrefix string) (bool, error) {
	vq.nodePrefixMutex.RLock()
	defer vq.nodePrefixMutex.RUnlock()

	// Load prefixes from file
	prefixes, err := vq.loadNodePrefixesFromFile()
	if err != nil {
		return false, fmt.Errorf("failed to load prefixes: %v", err)
	}

	_, exists := prefixes[nodePrefix]
	return exists, nil
}

// ClearNodePrefixes clears all stored nodePrefix values from JSON file
func (vq *VMQueryOperations) ClearNodePrefixes() error {
	vq.nodePrefixMutex.Lock()
	defer vq.nodePrefixMutex.Unlock()

	// Save empty map to file
	if err := vq.saveNodePrefixesToFile(make(map[string]bool)); err != nil {
		return fmt.Errorf("failed to clear prefixes: %v", err)
	}

	logger.Info("NodePrefix collection cleared")
	return nil
}

// GetNodePrefixCount returns the number of unique nodePrefix values stored
func (vq *VMQueryOperations) GetNodePrefixCount() (int, error) {
	vq.nodePrefixMutex.RLock()
	defer vq.nodePrefixMutex.RUnlock()

	// Load prefixes from file
	prefixes, err := vq.loadNodePrefixesFromFile()
	if err != nil {
		return 0, fmt.Errorf("failed to load prefixes: %v", err)
	}

	return len(prefixes), nil
}

// PrintNodePrefixes prints all stored nodePrefix values for debugging/logging
func (vq *VMQueryOperations) PrintNodePrefixes() {
	prefixes, err := vq.GetNodePrefixes()
	if err != nil {
		logger.Error("Error loading nodePrefixes", zap.Error(err))
		return
	}
	logger.Info("Stored nodePrefixes",
		zap.Int("count", len(prefixes)),
		zap.Strings("prefixes", prefixes))
}
