package simulator

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"kwok-simulator/internal/models"
	"kwok-simulator/pkg/db"
	"kwok-simulator/pkg/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// EventWatcher handles Kubernetes event watching for real-time scaling
type EventWatcher struct {
	kubectlOps *KubectlOperations
	nodeOps    *NodeOperations
	stopCh     chan struct{}
	mu         sync.RWMutex
	running    bool

	// Throttling mechanisms
	lastNodeCreation  time.Time
	cooldownPeriod    time.Duration
	maxNodesPerMinute int
	nodeCreationCount int
	resetTime         time.Time

	// Pod deduplication - track pods that have already triggered node creation
	processedPods map[string]time.Time
}

// NodeLifecycleCallback defines callbacks for node lifecycle tracking
type NodeLifecycleCallback func(nodeName string, timestamp time.Time, nodePoolID string)

// NodePoolOperations handles node pool management operations
type NodePoolOperations struct {
	yamlGenerator  *YAMLGenerator
	yamlSimplifier *YAMLSimplifier
	kubectlOps     *KubectlOperations
	daemonSetGen   *DaemonSetGenerator
	nodeOps        *NodeOperations
	eventWatcher   *EventWatcher
	db             *gorm.DB

	// Node lifecycle tracking callbacks
	onNodeCreated   NodeLifecycleCallback
	onNodeDestroyed func(nodeName string, timestamp time.Time)
	nodePoolID      string       // Store node pool ID for tracking
	currentSimTime  time.Time    // Current simulation time (updated during simulation intervals)
	simTimeMutex    sync.RWMutex // Mutex for thread-safe access to simulation time
}

// NewNodePoolOperations creates a new node pool operations instance
func NewNodePoolOperations(yamlGenerator *YAMLGenerator, yamlSimplifier *YAMLSimplifier, kubectlOps *KubectlOperations, daemonSetGen *DaemonSetGenerator, nodeOps *NodeOperations) *NodePoolOperations {
	eventWatcher := &EventWatcher{
		kubectlOps: kubectlOps,
		nodeOps:    nodeOps,
		stopCh:     make(chan struct{}),
		running:    false,
		// Initialize throttling to prevent excessive node creation
		cooldownPeriod:    0 * time.Second, // 30 second cooldown between node creations
		maxNodesPerMinute: 0,               // Limit to 3 nodes per minute
		resetTime:         time.Now(),
		processedPods:     make(map[string]time.Time),
	}

	return &NodePoolOperations{
		yamlGenerator:   yamlGenerator,
		yamlSimplifier:  yamlSimplifier,
		kubectlOps:      kubectlOps,
		daemonSetGen:    daemonSetGen,
		nodeOps:         nodeOps,
		eventWatcher:    eventWatcher,
		db:              db.DatabaseConnection(),
		onNodeCreated:   nil,
		onNodeDestroyed: nil,
		nodePoolID:      "",
		currentSimTime:  time.Time{},
	}
}

// SetCurrentSimulationTime sets the current simulation time for accurate tracking
func (npo *NodePoolOperations) SetCurrentSimulationTime(simTime time.Time) {
	npo.simTimeMutex.Lock()
	defer npo.simTimeMutex.Unlock()
	npo.currentSimTime = simTime
}

// getCurrentSimulationTime gets the current simulation time, falling back to time.Now() if not set
func (npo *NodePoolOperations) getCurrentSimulationTime() time.Time {
	npo.simTimeMutex.RLock()
	defer npo.simTimeMutex.RUnlock()
	if npo.currentSimTime.IsZero() {
		// Fallback to current time if simulation time not set (for non-simulation contexts)
		return time.Now()
	}
	return npo.currentSimTime
}

// SetNodeLifecycleCallbacks sets callbacks for tracking node creation and destruction
func (npo *NodePoolOperations) SetNodeLifecycleCallbacks(onCreated NodeLifecycleCallback, onDestroyed func(nodeName string, timestamp time.Time), nodePoolID string) {
	npo.onNodeCreated = onCreated
	npo.onNodeDestroyed = onDestroyed
	npo.nodePoolID = nodePoolID
}

// CreateNodePool creates a new node pool
func (npo *NodePoolOperations) CreateNodePool(req *models.CreateNodePoolRequest) (*models.NodePool, error) {
	nodePoolID := uuid.New().String()
	now := time.Now()

	// Check if node pool with same name already exists
	var existingNodePool db.NodePool
	if err := npo.db.Where("name = ?", req.Name).First(&existingNodePool).Error; err == nil {
		return nil, fmt.Errorf("node pool with name '%s' already exists", req.Name)
	}

	// Create node pool configuration
	nodePoolConfig := &models.NodePool{
		ID:           nodePoolID,
		Name:         req.Name,
		NodeYAML:     req.NodeYAML,
		MinNodeCount: req.MinNodeCount,
		MaxNodeCount: req.MaxNodeCount,
		CurrentNodes: 0,
		Labels:       req.Labels,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	// Convert to database model
	dbNodePool := &db.NodePool{
		ID:           nodePoolConfig.ID,
		Name:         nodePoolConfig.Name,
		NodeYAML:     nodePoolConfig.NodeYAML,
		MinNodeCount: nodePoolConfig.MinNodeCount,
		MaxNodeCount: nodePoolConfig.MaxNodeCount,
		CurrentNodes: nodePoolConfig.CurrentNodes,
		CreatedAt:    nodePoolConfig.CreatedAt,
		UpdatedAt:    nodePoolConfig.UpdatedAt,
	}

	// Convert Labels to JSON
	if len(nodePoolConfig.Labels) > 0 {
		labelsJSON, err := json.Marshal(nodePoolConfig.Labels)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal labels: %w", err)
		}
		dbNodePool.Labels = string(labelsJSON)
	}

	// Save to database
	if err := npo.db.Create(dbNodePool).Error; err != nil {
		logger.Error("Failed to create node pool in database", zap.Error(err))
		return nil, fmt.Errorf("failed to create node pool: %w", err)
	}

	// Database is the only source of truth - no file operations needed

	// logger.Info("Node pool created successfully", zap.String("id", nodePoolConfig.ID), zap.String("name", nodePoolConfig.Name))
	// fmt.Printf("KWOK: Created node pool '%s' with ID '%s'\n", nodePoolConfig.Name, nodePoolConfig.ID)

	return nodePoolConfig, nil
}

// GetNodePool retrieves a node pool by ID from database
func (npo *NodePoolOperations) GetNodePool(nodePoolID string) (*models.NodePool, error) {
	var dbNodePool db.NodePool
	// Try to find by ID first, then by name if not found
	if err := npo.db.Where("id = ?", nodePoolID).First(&dbNodePool).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Fallback to searching by name
			if err := npo.db.Where("name = ?", nodePoolID).First(&dbNodePool).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return nil, fmt.Errorf("node pool with id or name '%s' not found", nodePoolID)
				}
				return nil, fmt.Errorf("failed to get node pool: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to get node pool: %w", err)
		}
	}

	logger.Info("Retrieved node pool from database", 
		zap.String("id", dbNodePool.ID),
		zap.String("name", dbNodePool.Name),
		zap.Int("nodeYAMLLength", len(dbNodePool.NodeYAML)))

	return npo.convertDBToModel(&dbNodePool)
}

// ListNodePools returns all node pools from database
func (npo *NodePoolOperations) ListNodePools() ([]*models.NodePool, error) {
	var dbNodePools []db.NodePool
	if err := npo.db.Find(&dbNodePools).Error; err != nil {
		return nil, fmt.Errorf("failed to list node pools: %w", err)
	}

	nodePools := make([]*models.NodePool, len(dbNodePools))
	for i, dbNodePool := range dbNodePools {
		model, err := npo.convertDBToModel(&dbNodePool)
		if err != nil {
			return nil, fmt.Errorf("failed to convert node pool %d: %w", i, err)
		}
		nodePools[i] = model
	}

	return nodePools, nil
}

// DeleteNodePool deletes a node pool and all its resources
func (npo *NodePoolOperations) DeleteNodePool(nodePoolID string) error {
	// First find the node pool by ID
	nodePool, err := npo.GetNodePool(nodePoolID)
	if err != nil {
		return err
	}

	// Delete from database
	if err := npo.db.Delete(&db.NodePool{}, "id = ?", nodePoolID).Error; err != nil {
		logger.Error("Failed to delete node pool from database", zap.Error(err))
		return fmt.Errorf("failed to delete node pool: %w", err)
	}

	// Database is the only source of truth - no file operations needed

	logger.Info("Node pool deleted successfully", zap.String("id", nodePoolID), zap.String("name", nodePool.Name))
	fmt.Printf("KWOK: Deleted node pool '%s' with ID '%s'\n", nodePool.Name, nodePoolID)
	return nil
}

// CreateNodeInPool creates a new node within a specific node pool
func (npo *NodePoolOperations) CreateNodeInPool(nodePoolID string, req *models.CreateNodeRequest) (*models.Node, error) {
	logger.Info("Creating node in node pool", zap.String("nodePoolID", nodePoolID))

	// Get node pool from database
	nodePool, err := npo.GetNodePool(nodePoolID)
	if err != nil {
		logger.Error("Failed to get node pool", zap.String("nodePoolID", nodePoolID), zap.Error(err))
		return nil, err
	}

	nodeYAMLPreview := nodePool.NodeYAML
	if len(nodeYAMLPreview) > 100 {
		nodeYAMLPreview = nodeYAMLPreview[:100] + "..."
	}
	logger.Info("Retrieved node pool", 
		zap.String("name", nodePool.Name),
		zap.Int("currentNodes", nodePool.CurrentNodes),
		zap.Int("maxNodes", nodePool.MaxNodeCount),
		zap.String("nodeYAML", nodeYAMLPreview))

	// Check if we can create more nodes
	if nodePool.CurrentNodes >= nodePool.MaxNodeCount {
		return nil, fmt.Errorf("cannot create node: node pool '%s' has reached maximum node count (%d)", nodePool.Name, nodePool.MaxNodeCount)
	}

	// Use node pool's YAML template if no YAML provided
	if req.YAML == "" {
		if nodePool.NodeYAML == "" {
			logger.Error("Node pool has no YAML template", zap.String("nodePoolName", nodePool.Name))
			return nil, fmt.Errorf("node pool '%s' has no NodeYAML template and no YAML provided in request", nodePool.Name)
		}
		req.YAML = nodePool.NodeYAML
		yamlPreview := nodePool.NodeYAML
		if len(yamlPreview) > 200 {
			yamlPreview = yamlPreview[:200]
		}
		logger.Info("Using node pool YAML template", 
			zap.String("nodePoolName", nodePool.Name),
			zap.Int("yamlLength", len(req.YAML)),
			zap.String("yamlPreview", yamlPreview))
	} else {
		logger.Info("Using provided YAML in request", zap.Int("yamlLength", len(req.YAML)))
	}
	if req.Name == "" {
		req.Name = nodePool.Name + "-" + strconv.Itoa(nodePool.CurrentNodes+1)
		logger.Info("Generated node name", zap.String("nodeName", req.Name))
	} else {
		logger.Info("Using provided node name", zap.String("nodeName", req.Name))
	}

	logger.Info("Creating node", 
		zap.String("nodeName", req.Name),
		zap.Bool("hasYAML", req.YAML != ""),
		zap.Int("yamlLength", len(req.YAML)))

	// Create node using existing node operations
	node, err := npo.nodeOps.CreateNode(req, req.Name)
	if err != nil {
		logger.Error("Failed to create node", zap.String("nodeName", req.Name), zap.Error(err))
		return nil, fmt.Errorf("failed to create node: %v", err)
	}

	logger.Info("Node created successfully", zap.String("nodeName", node.Name), zap.String("nodeID", node.ID))

	// Database is the only source of truth - no file operations needed

	// Generate daemon set pods for this node using node pool's daemon set files
	// err = npo.generateDaemonSetsForNode(nodePool, node.Name)
	// if err != nil {
	// 	fmt.Printf("Warning: failed to generate daemon sets for node: %v\n", err)
	// }

	// Update node pool current node count in database
	if err := npo.db.Model(&db.NodePool{}).Where("id = ?", nodePool.ID).Update("current_nodes", gorm.Expr("current_nodes + 1")).Error; err != nil {
		logger.Warn("Failed to update node pool current node count", zap.Error(err))
	} else {
		logger.Info("Updated node pool current node count", 
			zap.String("nodePoolID", nodePool.ID),
			zap.String("nodePoolName", nodePool.Name),
			zap.Int("newCount", nodePool.CurrentNodes+1))
	}

	logger.Info("Successfully created node in node pool", 
		zap.String("nodeName", node.Name),
		zap.String("nodePoolName", nodePool.Name))
	return node, nil
}

// Helper functions - removed file operations as database is the only source of truth

// ScaleNodePool coordinates both scale-up and scale-down operations
func (npp *NodePoolOperations) ScaleNodePool(nodePoolID string, namespaces []string, eventsInInterval []models.DownscalingEvent) (int, error) {
	// First scale down to remove empty nodes
	err := npp.ScaleDownNodePool(eventsInInterval)
	if err != nil {
		return 0, fmt.Errorf("failed to scale down node pool: %v", err)
	}

	// Get the current node count from kubectl
	nodeCount, err := npp.GetCurrentNodeCount()
	if err != nil {
		return 0, fmt.Errorf("failed to get node count from kubectl: %w", err)
	}
	return nodeCount, nil
}

// convertDBToModel converts a database NodePool to a models.NodePool
func (npo *NodePoolOperations) convertDBToModel(dbNodePool *db.NodePool) (*models.NodePool, error) {
	nodePool := &models.NodePool{
		ID:           dbNodePool.ID,
		Name:         dbNodePool.Name,
		NodeYAML:     dbNodePool.NodeYAML,
		MinNodeCount: dbNodePool.MinNodeCount,
		MaxNodeCount: dbNodePool.MaxNodeCount,
		CurrentNodes: dbNodePool.CurrentNodes,
		CreatedAt:    dbNodePool.CreatedAt,
		UpdatedAt:    dbNodePool.UpdatedAt,
	}

	// DaemonSetFiles removed - not needed for node pool operations

	// Parse Labels from JSON
	if dbNodePool.Labels != "" {
		var labels map[string]string
		if err := json.Unmarshal([]byte(dbNodePool.Labels), &labels); err != nil {
			return nil, fmt.Errorf("failed to unmarshal labels: %w", err)
		}
		nodePool.Labels = labels
	}

	return nodePool, nil
}
