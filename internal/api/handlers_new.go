package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"kwok-simulator/internal/models"
	"kwok-simulator/internal/simulator"
	"kwok-simulator/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handlers contains all the HTTP handlers
type Handlers struct {
	nodePoolOps   *simulator.NodePoolOperations
	clusterOps    *simulator.ClusterOperations
	deploymentOps *simulator.DeploymentOperations
	podOps        *simulator.PodOperations
}

// NewHandlers creates a new handlers instance
func NewHandlers(nodePoolOps *simulator.NodePoolOperations) *Handlers {
	// Initialize cluster operations
	kubectlOps := simulator.NewKubectlOperations()
	clusterOps := simulator.NewClusterOperations("kwokctl", kubectlOps)

	// Initialize deployment and pod operations
	yamlGenerator := simulator.NewYAMLGenerator()
	yamlSimplifier := simulator.NewYAMLSimplifier()
	deploymentOps := simulator.NewDeploymentOperations(yamlGenerator, yamlSimplifier, kubectlOps)
	podOps := simulator.NewPodOperations(yamlGenerator, yamlSimplifier, kubectlOps)

	return &Handlers{
		nodePoolOps:   nodePoolOps,
		clusterOps:    clusterOps,
		deploymentOps: deploymentOps,
		podOps:        podOps,
	}
}

// HealthCheck handles health check requests
func (h *Handlers) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "KWOK Simulator is healthy",
		Data: map[string]interface{}{
			"status":    "healthy",
			"timestamp": time.Now(),
		},
	})
}

// CreateNodePoolFromForm handles node pool creation with form data and file uploads
func (h *Handlers) CreateNodePoolFromForm(c *gin.Context) {
	// Parse form data
	name := c.PostForm("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Node pool name is required",
		})
		return
	}

	minNodeCountStr := c.PostForm("minNodeCount")
	maxNodeCountStr := c.PostForm("maxNodeCount")

	minNodeCount := 0
	maxNodeCount := 10

	if minNodeCountStr != "" {
		if val, err := strconv.Atoi(minNodeCountStr); err == nil {
			minNodeCount = val
		}
	}

	if maxNodeCountStr != "" {
		if val, err := strconv.Atoi(maxNodeCountStr); err == nil {
			maxNodeCount = val
		}
	}

	// Handle node YAML file upload
	nodeYAML := ""
	if nodeYAMLFile, err := c.FormFile("nodeTemplate"); err == nil {
		file, err := nodeYAMLFile.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Failed to open node template file: " + err.Error(),
			})
			return
		}
		defer file.Close()

		content, err := io.ReadAll(file)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Failed to read node template file: " + err.Error(),
			})
			return
		}
		nodeYAML = string(content)
	} else {
		// Try to get node YAML from form field
		nodeYAML = c.PostForm("nodeYaml")
	}

	if nodeYAML == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Node template is required (either as file upload or form field)",
		})
		return
	}

	// Create node pool request
	// Create an empty dummy map for key "labels" with some dummy values
	labels := map[string]string{
		"env":    "dev",
		"region": "us-west1",
	}

	req := &models.CreateNodePoolRequest{
		Name:         name,
		NodeYAML:     nodeYAML,
		MinNodeCount: minNodeCount,
		MaxNodeCount: maxNodeCount,
		Labels:       labels,
	}

	// Create node pool using NodePoolOperations
	nodePool, err := h.nodePoolOps.CreateNodePool(req)
	if err != nil {
		logger.Error("Failed to create node pool from form", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Node pool created successfully from form data",
		Data:    nodePool,
	})
}

// CreateNodePool handles node pool creation requests
func (h *Handlers) CreateNodePool(c *gin.Context) {
	var req models.CreateNodePoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// NodeYAML must be provided in the request
	if req.NodeYAML == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Node YAML is required",
		})
		return
	}

	// Create node pool using NodePoolOperations
	nodePool, err := h.nodePoolOps.CreateNodePool(&req)
	if err != nil {
		logger.Error("Failed to create node pool", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Node pool created successfully",
		zap.String("name", nodePool.Name))

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Node pool created successfully",
		Data:    nodePool,
	})
}

// ListNodePools handles listing all node pools
func (h *Handlers) ListNodePools(c *gin.Context) {
	nodePools, err := h.nodePoolOps.ListNodePools()
	if err != nil {
		logger.Error("Failed to list node pools", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Node pools retrieved successfully",
		Data:    nodePools,
	})
}

// GetNodePool handles getting a specific node pool
func (h *Handlers) GetNodePool(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Node pool ID is required",
		})
		return
	}

	nodePool, err := h.nodePoolOps.GetNodePool(id)
	if err != nil {
		logger.Error("Failed to get node pool", zap.Error(err), zap.String("id", id))
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Node pool retrieved successfully",
		Data:    nodePool,
	})
}

// DeleteNodePool handles deleting a node pool
func (h *Handlers) DeleteNodePool(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Node pool ID is required",
		})
		return
	}

	err := h.nodePoolOps.DeleteNodePool(id)
	if err != nil {
		logger.Error("Failed to delete node pool", zap.Error(err), zap.String("id", id))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Node pool deleted successfully",
	})
}

// CreateNodeInPool handles creating a node within a specific node pool
func (h *Handlers) CreateNodeInPool(c *gin.Context) {
	logger.Info("CreateNodeInPool handler called", zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path))

	nodePoolID := c.Param("id")
	if nodePoolID == "" {
		logger.Error("Node pool ID is missing")
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Node pool ID is required",
		})
		return
	}

	logger.Info("Creating node in pool", zap.String("nodePoolID", nodePoolID))

	var req models.CreateNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind JSON request", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Request parsed successfully",
		zap.String("nodeName", req.Name),
		zap.Bool("hasYAML", req.YAML != ""),
		zap.Int("yamlLength", len(req.YAML)))

	// Create node using the node pool's configuration
	node, err := h.nodePoolOps.CreateNodeInPool(nodePoolID, &req)
	if err != nil {
		logger.Error("Failed to create node in pool", zap.String("nodePoolID", nodePoolID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Node created successfully", zap.String("nodeName", node.Name), zap.String("nodeID", node.ID))
	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Node created successfully in node pool",
		Data:    node,
	})
}

// Placeholder handlers for other endpoints
func (h *Handlers) CreateNode(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, models.APIResponse{
		Success: false,
		Error:   "Not implemented - use node pool endpoints",
	})
}

func (h *Handlers) CreateNodeFromYAML(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, models.APIResponse{
		Success: false,
		Error:   "Not implemented - use node pool endpoints",
	})
}

func (h *Handlers) ListNodes(c *gin.Context) {
	// Get current cluster context
	currentCluster, err := h.clusterOps.GetCurrentCluster()
	if err != nil {
		logger.Warn("Failed to get current cluster, listing nodes anyway", zap.Error(err))
	}

	// Get nodes from the current cluster using kubectl
	kubectlOps := simulator.NewKubectlOperations()
	yamlSimplifier := simulator.NewYAMLSimplifier()
	yamlGenerator := simulator.NewYAMLGenerator()
	daemonSetGen := simulator.NewDaemonSetGenerator(yamlSimplifier, kubectlOps)
	nodeOps := simulator.NewNodeOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen)

	nodes, err := nodeOps.ListNodes()
	if err != nil {
		logger.Error("Failed to list nodes", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	responseData := map[string]interface{}{
		"nodes":   nodes,
		"cluster": currentCluster,
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Nodes retrieved successfully",
		Data:    responseData,
	})
}

func (h *Handlers) GetNode(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, models.APIResponse{
		Success: false,
		Error:   "Not implemented - use node pool endpoints",
	})
}

func (h *Handlers) DeleteNode(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, models.APIResponse{
		Success: false,
		Error:   "Not implemented - use node pool endpoints",
	})
}

// CreatePod handles pod creation requests
func (h *Handlers) CreatePod(c *gin.Context) {
	var req models.CreatePodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Create pod using PodOperations
	pod, err := h.podOps.CreatePod(&req)
	if err != nil {
		logger.Error("Failed to create pod", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Pod created successfully", zap.String("name", pod.Name))
	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Pod created successfully",
		Data:    pod,
	})
}

// ListPods handles listing all pods
// This endpoint ONLY queries kubectl using the current cluster context - no database
// Note: clusterID query parameter is ignored - we always use the current kubectl context
func (h *Handlers) ListPods(c *gin.Context) {
	clusterID := c.Query("clusterId") // Ignored - we use current kubectl context
	namespace := c.Query("namespace")
	logger.Info("Listing pods from current cluster (kubectl only)", zap.String("namespace", namespace), zap.String("ignoredClusterID", clusterID))

	pods, err := h.podOps.ListPods(clusterID, namespace)
	if err != nil {
		logger.Error("Failed to list pods", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Pods retrieved successfully", zap.Int("count", len(pods)))

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Pods retrieved successfully",
		Data:    pods,
	})
}

// GetPod handles getting a specific pod
func (h *Handlers) GetPod(c *gin.Context) {
	podID := c.Param("id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Pod ID is required",
		})
		return
	}

	pod, err := h.podOps.GetPod(podID)
	if err != nil {
		logger.Error("Failed to get pod", zap.Error(err), zap.String("id", podID))
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Pod retrieved successfully",
		Data:    pod,
	})
}

// DeletePod handles deleting a pod
func (h *Handlers) DeletePod(c *gin.Context) {
	podID := c.Param("id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Pod ID is required",
		})
		return
	}

	err := h.podOps.DeletePod(podID)
	if err != nil {
		logger.Error("Failed to delete pod", zap.Error(err), zap.String("id", podID))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Pod deleted successfully",
	})
}

// CreateDeployment handles deployment creation requests
func (h *Handlers) CreateDeployment(c *gin.Context) {
	var req models.CreateDeploymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Validate: if YAML is not provided, then Name, Namespace, Replicas, and Containers are required
	if req.YAML == "" {
		if req.Name == "" {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Name is required when YAML is not provided",
			})
			return
		}
		if req.Namespace == "" {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Namespace is required when YAML is not provided",
			})
			return
		}
		if req.Replicas == 0 {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Replicas is required when YAML is not provided",
			})
			return
		}
		if len(req.Containers) == 0 {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Containers are required when YAML is not provided",
			})
			return
		}
	}

	// Create deployment using DeploymentOperations
	deployment, err := h.deploymentOps.CreateDeployment(&req)
	if err != nil {
		logger.Error("Failed to create deployment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Deployment created successfully", zap.String("name", deployment.Name))
	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Deployment created successfully",
		Data:    deployment,
	})
}

// ListDeployments handles listing all deployments
// This endpoint ONLY queries kubectl using the current cluster context - no database
func (h *Handlers) ListDeployments(c *gin.Context) {
	namespace := c.Query("namespace")
	logger.Info("Listing deployments from current cluster (kubectl only)", zap.String("namespace", namespace))

	deployments, err := h.deploymentOps.ListDeployments(namespace)
	if err != nil {
		logger.Error("Failed to list deployments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Deployments retrieved successfully", zap.Int("count", len(deployments)))
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Deployments retrieved successfully",
		Data:    deployments,
	})
}

// GetDeployment handles getting a specific deployment
func (h *Handlers) GetDeployment(c *gin.Context) {
	deploymentID := c.Param("id")
	namespace := c.Query("namespace")
	if namespace == "" {
		namespace = "default"
	}

	if deploymentID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Deployment ID is required",
		})
		return
	}

	deployment, err := h.deploymentOps.GetDeployment(deploymentID, namespace)
	if err != nil {
		logger.Error("Failed to get deployment", zap.Error(err), zap.String("id", deploymentID))
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Deployment retrieved successfully",
		Data:    deployment,
	})
}

// DeleteDeployment handles deleting a deployment
func (h *Handlers) DeleteDeployment(c *gin.Context) {
	deploymentID := c.Param("id")
	namespace := c.Query("namespace")
	if namespace == "" {
		namespace = "default"
	}

	if deploymentID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Deployment ID is required",
		})
		return
	}

	err := h.deploymentOps.DeleteDeployment(deploymentID, namespace)
	if err != nil {
		logger.Error("Failed to delete deployment", zap.Error(err), zap.String("id", deploymentID))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Deployment deleted successfully",
	})
}

func (h *Handlers) ScaleDeployment(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, models.APIResponse{
		Success: false,
		Error:   "Not implemented",
	})
}

func (h *Handlers) SchedulePod(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, models.APIResponse{
		Success: false,
		Error:   "Not implemented",
	})
}

// GetUnscheduledPods returns all pending pods that need scheduling
func (h *Handlers) GetUnscheduledPods(c *gin.Context) {
	// Get pending pods using kubectl
	kubectlOps := simulator.NewKubectlOperations()
	args := []string{"get", "pods", "--all-namespaces", "--field-selector", "status.phase=Pending", "-o", "json"}
	output, err := kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		// If kubectl returns an error, it might be because there are no pending pods
		// or kubectl is not available. Return empty list instead of error.
		logger.Info("No pending pods found or kubectl error", zap.Error(err))
		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Message: "No pending pods found",
			Data:    []models.Pod{},
		})
		return
	}

	// Parse the JSON output
	var podList struct {
		Items []models.Pod `json:"items"`
	}
	if err := json.Unmarshal([]byte(output), &podList); err != nil {
		logger.Error("Failed to parse pods JSON", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Pending pods retrieved successfully",
		Data:    podList.Items,
	})
}

// SchedulePendingPods triggers the event scheduler to schedule pending pods
func (h *Handlers) SchedulePendingPods(c *gin.Context) {
	nodePoolID := c.Query("nodePoolId")
	if nodePoolID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "nodePoolId query parameter is required",
		})
		return
	}

	// Trigger event-driven scaling for node pools
	err := h.nodePoolOps.ScaleUpNodePool(nodePoolID)
	if err != nil {
		logger.Error("Failed to schedule pending pods", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Pending pods scheduling triggered successfully",
	})
}

// CreateCluster handles cluster creation requests
func (h *Handlers) CreateCluster(c *gin.Context) {
	var req models.CreateClusterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind cluster creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
		return
	}

	// Validate required fields
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Cluster name is required",
		})
		return
	}

	// Create cluster using cluster operations
	cluster, err := h.clusterOps.CreateCluster(&req)
	if err != nil {
		logger.Error("Failed to create cluster", zap.String("name", req.Name), zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to create cluster",
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Cluster created successfully", zap.String("name", cluster.Name), zap.String("id", cluster.ID))
	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Cluster created successfully",
		Data:    cluster,
	})
}

// ListClusters handles cluster listing requests
func (h *Handlers) ListClusters(c *gin.Context) {
	// Get clusters using cluster operations
	clusters, err := h.clusterOps.ListClusters()
	if err != nil {
		logger.Error("Failed to list clusters", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to list clusters",
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Clusters listed successfully", zap.Int("count", len(clusters)))
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Clusters retrieved successfully",
		Data:    clusters,
	})
}

// GetCluster handles getting a specific cluster by ID
func (h *Handlers) GetCluster(c *gin.Context) {
	clusterID := c.Param("id")
	if clusterID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Cluster ID is required",
		})
		return
	}

	// Get cluster using cluster operations
	cluster, err := h.clusterOps.GetCluster(clusterID)
	if err != nil {
		logger.Error("Failed to get cluster", zap.String("id", clusterID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to get cluster",
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Cluster retrieved successfully", zap.String("id", cluster.ID))
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Cluster retrieved successfully",
		Data:    cluster,
	})
}

// DeleteCluster handles cluster deletion requests
func (h *Handlers) DeleteCluster(c *gin.Context) {
	clusterID := c.Param("id")
	if clusterID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Cluster ID is required",
		})
		return
	}

	// Delete cluster using cluster operations
	err := h.clusterOps.DeleteCluster(clusterID)
	if err != nil {
		logger.Error("Failed to delete cluster", zap.String("id", clusterID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to delete cluster",
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Cluster deleted successfully", zap.String("id", clusterID))
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Cluster deleted successfully",
	})
}

// GetCurrentCluster handles getting the currently active cluster
func (h *Handlers) GetCurrentCluster(c *gin.Context) {
	cluster, err := h.clusterOps.GetCurrentCluster()
	if err != nil {
		logger.Error("Failed to get current cluster", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to get current cluster",
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Current cluster retrieved successfully", zap.String("name", cluster.Name))
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Current cluster retrieved successfully",
		Data:    cluster,
	})
}

// SwitchCluster handles switching to a different cluster
func (h *Handlers) SwitchCluster(c *gin.Context) {
	var req struct {
		ClusterName string `json:"clusterName" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	err := h.clusterOps.SwitchCluster(req.ClusterName)
	if err != nil {
		logger.Error("Failed to switch cluster", zap.String("clusterName", req.ClusterName), zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to switch cluster",
			Error:   err.Error(),
		})
		return
	}

	logger.Info("Cluster switched successfully", zap.String("clusterName", req.ClusterName))
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: fmt.Sprintf("Switched to cluster '%s' successfully", req.ClusterName),
	})
}

// Helper methods - removed as they're now handled by NodePoolOperations

// kubectl delete namespace prd-price-aggregator-go-feed
// kubectl delete namespace prd-price-aggregator-go-pdp
// kubectl delete namespace prd-price-aggregator-go-ranking
// kubectl delete namespace prd-price-aggregator-go-widget
// kubectl delete node --all

// Helper methods - removed as they're now handled by NodePoolOperations

// SimplifyDaemonSetYAML handles DaemonSet YAML simplification with form data (kept for backward compatibility)
func (h *Handlers) SimplifyDaemonSetYAML(c *gin.Context) {
	// Parse form data
	clusterName := c.PostForm("clusterName")
	if clusterName == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Cluster name is required",
		})
		return
	}

	// Switch to the specified cluster context
	kubectlOps := simulator.NewKubectlOperations()
	_, err := kubectlOps.ChangeContext(clusterName)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Failed to switch to cluster context: " + err.Error(),
		})
		return
	}

	// Get the form data for multiple YAML files
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Failed to parse multipart form: " + err.Error(),
		})
		return
	}
	defer form.RemoveAll()

	// Get YAML files from form
	yamlFiles := form.File["yamlFiles"]
	if len(yamlFiles) == 0 {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "At least one YAML file is required",
		})
		return
	}

	// Initialize YAML simplifier
	yamlSimplifier := simulator.NewYAMLSimplifier()

	var simplifiedResults []map[string]interface{}

	// Process each YAML file
	for i, file := range yamlFiles {
		// Open the file
		fileHandle, err := file.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   fmt.Sprintf("Failed to open file %s: %v", file.Filename, err),
			})
			return
		}

		// Read file content
		content, err := io.ReadAll(fileHandle)
		fileHandle.Close()
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   fmt.Sprintf("Failed to read file %s: %v", file.Filename, err),
			})
			return
		}

		// Simplify the DaemonSet YAML
		simplifiedYAML, err := yamlSimplifier.SimplifyDaemonSetYAML(string(content))
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   fmt.Sprintf("Failed to simplify DaemonSet YAML in file %s: %v", file.Filename, err),
			})
			return
		}

		// Apply the simplified DaemonSet to the cluster
		applyOutput, err := kubectlOps.ApplyYAML(simplifiedYAML)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   fmt.Sprintf("Failed to apply simplified DaemonSet YAML from file %s: %v", file.Filename, err),
			})
			return
		}

		// Save the simplified YAML to output directory
		// outputDir := "output/daemonsets"
		// err = kubectlOps.EnsureDirectoryExists(outputDir)
		// if err != nil {
		// 	logger.Warn("Failed to create output directory", zap.String("dir", outputDir), zap.Error(err))
		// }

		// // Generate output filename (remove .yaml extension and add -simplified)
		// baseFilename := strings.TrimSuffix(file.Filename, ".yaml")
		// if !strings.HasSuffix(baseFilename, ".yaml") {
		// 	baseFilename = file.Filename
		// }
		// outputFilename := fmt.Sprintf("%s/%s-simplified.yaml", outputDir, baseFilename)

		// err = kubectlOps.SaveYAMLToFile(simplifiedYAML, outputFilename)
		// if err != nil {
		// 	logger.Warn("Failed to save simplified YAML to file",
		// 		zap.String("filename", outputFilename),
		// 		zap.Error(err))
		// } else {
		// 	logger.Info("Saved simplified DaemonSet YAML to file", zap.String("filename", outputFilename))
		// }

		// Store the result
		result := map[string]interface{}{
			"filename":       file.Filename,
			"simplifiedYAML": simplifiedYAML,
			"originalSize":   len(content),
			"simplifiedSize": len(simplifiedYAML),
			"applyOutput":    applyOutput,
			// "outputFile":     outputFilename,
		}
		simplifiedResults = append(simplifiedResults, result)

		logger.Info("Simplified and applied DaemonSet YAML",
			zap.String("filename", file.Filename),
			zap.Int("originalSize", len(content)),
			zap.Int("simplifiedSize", len(simplifiedYAML)),
			// zap.String("applyOutput", apcplyOutput),
			zap.Int("fileIndex", i+1),
			zap.Int("totalFiles", len(yamlFiles)),
		)
	}

	// Return success response
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: fmt.Sprintf("Successfully simplified and applied %d DaemonSet YAML files to cluster '%s'", len(yamlFiles), clusterName),
		Data: map[string]interface{}{
			"clusterName":       clusterName,
			"processedFiles":    len(yamlFiles),
			"simplifiedResults": simplifiedResults,
		},
	})
}
