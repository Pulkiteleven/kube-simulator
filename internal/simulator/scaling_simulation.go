package simulator

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"kwok-simulator/internal/models"
	"kwok-simulator/pkg/db"
	"log"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// ScalingSimulationRequest represents the request for scaling simulation
type ScalingSimulationRequest struct {
	SimulationID string   `json:"simulation_id" binding:"required"`
	EndTime      string   `json:"end_time" binding:"required"`
	Interval     int      `json:"interval" binding:"required"` // in seconds
	NodePrefixes []string `json:"node_prefixes" binding:"required"`
	AuthToken    string   `json:"auth_token" binding:"omitempty"`
}

// NodeLifecycle represents the creation and destruction times of a node
type NodeLifecycle struct {
	NodeName        string     `json:"node_name"`
	CreationTime    time.Time  `json:"creation_time"`
	DestructionTime *time.Time `json:"destruction_time,omitempty"` // nil if node still exists at end
	CPUCores        float64    `json:"cpu_cores"`
}

// ScalingSimulationResponse represents the response for scaling simulation
type ScalingSimulationResponse struct {
	SimulationID         string          `json:"simulation_id"`
	Message              string          `json:"message"`
	Namespaces           []string        `json:"namespaces"`
	StartTime            string          `json:"start_time"`
	EndTime              string          `json:"end_time"`
	Interval             int             `json:"interval"`
	CSVData              string          `json:"csv_data"`
	TotalDeployments     int             `json:"total_deployments"`
	TotalIntervals       int             `json:"total_intervals"`
	Status               string          `json:"status"`
	NodeLifecycles       []NodeLifecycle `json:"node_lifecycles"`
	TimestampToNodeCount map[string]int  `json:"timestamp_to_node_count"`
	CPUHours             float64         `json:"cpu_hours"`
}

// DeploymentScalingData represents scaling data for a deployment
type DeploymentScalingData struct {
	Namespace  string    `json:"namespace"`
	Deployment string    `json:"deployment"`
	Replicas   []int32   `json:"replicas"`
	Timestamps []int64   `json:"timestamps"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
}

// eventWithTime stores an event with its parsed timestamp for efficient searching
type eventWithTime struct {
	event     models.DownscalingEvent
	timestamp time.Time
}

// ScalingSimulationService handles scaling simulation operations
type ScalingSimulationService struct {
	vmQueryOps        *VMQueryOperations
	kubectlOps        *KubectlOperations
	yamlSimplifier    *YAMLSimplifier
	nodePoolOps       *NodePoolOperations
	gcpLoggingOps     *GCPLoggingOperations
	db                *gorm.DB
	eventsByTimestamp map[string][]models.DownscalingEvent // Store events by timestamp (for backward compatibility)
	sortedEvents      []eventWithTime                      // Pre-sorted events with parsed timestamps for fast lookup
	istLocation       *time.Location                       // Cached IST location
	createdNamespaces map[string]bool                      // Cache of created namespaces to avoid repeated checks
	// Node lifecycle tracking
	nodeLifecycles     map[string]*NodeLifecycle // Track node creation and destruction times
	nodeLifecycleMutex sync.RWMutex              // Mutex for thread-safe node tracking
	nodeCPUMap         map[string]float64        // Map node name to CPU cores
}

// NewScalingSimulationService creates a new scaling simulation service
func NewScalingSimulationService() *ScalingSimulationService {
	kubectlOps := NewKubectlOperations()
	yamlSimplifier := NewYAMLSimplifier()
	yamlGenerator := NewYAMLGenerator()
	daemonSetGen := NewDaemonSetGenerator(yamlSimplifier, kubectlOps)
	nodeOps := NewNodeOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen)
	nodePoolOps := NewNodePoolOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen, nodeOps)

	istLocation, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Printf("Warning: failed to load IST location, using UTC: %v", err)
		istLocation = time.UTC
	}

	return &ScalingSimulationService{
		vmQueryOps:        NewVMQueryOperations(),
		kubectlOps:        kubectlOps,
		yamlSimplifier:    yamlSimplifier,
		nodePoolOps:       nodePoolOps,
		gcpLoggingOps:     NewGCPLoggingOperations(),
		db:                db.DatabaseConnection(),
		eventsByTimestamp: make(map[string][]models.DownscalingEvent),
		sortedEvents:      make([]eventWithTime, 0),
		istLocation:       istLocation,
		createdNamespaces: make(map[string]bool),
		nodeLifecycles:    make(map[string]*NodeLifecycle),
		nodeCPUMap:        make(map[string]float64),
	}
}

// StartScalingSimulation starts a scaling simulation for multiple namespaces
func (s *ScalingSimulationService) StartScalingSimulation(simulationStart *db.SimulationStart, namespaces []string, nodePrefixes []string) (*ScalingSimulationResponse, error) {
	// Parse start and end times

	startTime, err := time.Parse(time.RFC3339, simulationStart.StartTime)
	if err != nil {
		return nil, fmt.Errorf("invalid start time format in database: %v", err)
	}

	endTime, err := time.Parse(time.RFC3339, simulationStart.EndTime)
	if err != nil {
		return nil, fmt.Errorf("invalid end time format: %v", err)
	}

	if endTime.Before(startTime) {
		return nil, fmt.Errorf("end time must be after start time")
	}

	// Process all namespaces concurrently
	var wg sync.WaitGroup
	deploymentDataChan := make(chan DeploymentScalingData, 100)
	errorChan := make(chan error, len(namespaces))

	// Start goroutines for each namespace
	startTimeStr := simulationStart.StartTime
	endTimeStr := simulationStart.EndTime
	for _, namespace := range namespaces {
		wg.Add(1)
		go func(ns string) {
			defer wg.Done()
			if err := s.processNamespace(ns, startTimeStr, endTimeStr, deploymentDataChan); err != nil {
				errorChan <- fmt.Errorf("namespace %s: %v", ns, err)
			}
		}(namespace)
	}

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(deploymentDataChan)
		close(errorChan)
	}()

	// Collect all deployment data
	var allDeployments []DeploymentScalingData
	for deploymentData := range deploymentDataChan {
		allDeployments = append(allDeployments, deploymentData)
	}

	// Check for errors
	var errors []string
	for err := range errorChan {
		errors = append(errors, err.Error())
	}

	if len(errors) > 0 {
		log.Printf("Some namespaces had errors: %v", errors)
	}

	// Initialize node tracking
	s.nodeLifecycles = make(map[string]*NodeLifecycle)
	s.nodeCPUMap = make(map[string]float64)

	// Get initial nodes that exist at startTime and track them
	if err := s.trackInitialNodes(startTime, simulationStart.LocalNodePool); err != nil {
		log.Printf("Warning: failed to track initial nodes: %v", err)
	}

	// Get GCP access token dynamically
	cmd := exec.Command("gcloud", "auth", "print-access-token")
	tokenBytes, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get GCP access token: %v", err)
	}
	token := strings.TrimSpace(string(tokenBytes))

	// Run the simulation and get timestamp to nodeCount map
	timestampToNodeCount, err := s.runSimulation(simulationStart.SimulationID, allDeployments, namespaces, 60, startTime, endTime, nodePrefixes, simulationStart.LocalNodePool, token,simulationStart.Cluster)
	if err != nil {
		return nil, fmt.Errorf("failed to run simulation: %v", err)
	}
	fmt.Println("timestampToNodeCount: ", timestampToNodeCount)

	// Set destruction time to endTime for nodes that still exist
	s.finalizeNodeLifecycles(endTime)

	// Calculate CPU hours
	cpuHours := s.calculateCPUHours()

	// Convert node lifecycles map to slice
	nodeLifecycles := make([]NodeLifecycle, 0, len(s.nodeLifecycles))
	s.nodeLifecycleMutex.RLock()
	for _, lifecycle := range s.nodeLifecycles {
		nodeLifecycles = append(nodeLifecycles, *lifecycle)
	}
	s.nodeLifecycleMutex.RUnlock()

	response := &ScalingSimulationResponse{
		SimulationID:         simulationStart.SimulationID,
		Status:               "completed",
		StartTime:            simulationStart.StartTime,
		EndTime:              simulationStart.EndTime,
		Namespaces:           namespaces,
		NodeLifecycles:       nodeLifecycles,
		TimestampToNodeCount: timestampToNodeCount,
		CPUHours:             cpuHours,
	}

	return response, nil
}

// nodePrefixesToJSON converts node prefixes slice to JSON string
func (s *ScalingSimulationService) nodePrefixesToJSON(nodePrefixes []string) string {
	jsonData, err := json.Marshal(nodePrefixes)
	if err != nil {
		log.Printf("Warning: failed to marshal node prefixes to JSON: %v", err)
		return "[]"
	}
	return string(jsonData)
}

// processNamespace processes a single namespace and collects deployment data
func (s *ScalingSimulationService) processNamespace(namespace, startTime, endTime string, dataChan chan<- DeploymentScalingData) error {
	log.Printf("Processing namespace: %s", namespace)

	// Query Victoria Metrics for deployments in this namespace
	query := fmt.Sprintf(`sum by (deployment) (kube_deployment_spec_replicas{namespace="%s"})`, namespace)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := s.vmQueryOps.vmClient.Query(ctx, query, startTime, endTime, "1m")
	if err != nil {
		return fmt.Errorf("failed to query VM: %v", err)
	}

	// Process each deployment result
	for _, deploymentResult := range result.Data.Result {
		deploymentName := deploymentResult.Metric["deployment"]
		if deploymentName == "" {
			continue
		}

		// Extract replica values and timestamps
		var replicas []int32
		var timestamps []int64

		for _, value := range deploymentResult.Values {
			if len(value) >= 2 {
				// Parse timestamp
				if timestamp, ok := value[0].(float64); ok {
					timestamps = append(timestamps, int64(timestamp))
				}

				// Parse replica count
				if replicaStr, ok := value[1].(string); ok {
					if replica, err := strconv.Atoi(replicaStr); err == nil {
						replicas = append(replicas, int32(replica))
					}
				}
			}
		}

		// Parse times for this deployment
		start, _ := time.Parse(time.RFC3339, startTime)
		end, _ := time.Parse(time.RFC3339, endTime)

		deploymentData := DeploymentScalingData{
			Namespace:  namespace,
			Deployment: deploymentName,
			Replicas:   replicas,
			Timestamps: timestamps,
			StartTime:  start,
			EndTime:    end,
		}

		dataChan <- deploymentData
		// log.Printf("Collected data for deployment %s in namespace %s: %d data points",
		// 	deploymentName, namespace, len(replicas))
	}

	return nil
}

// createCSVFile creates a CSV file with deployment scaling data
func (s *ScalingSimulationService) createCSVFile(filename string, deployments []DeploymentScalingData) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"Namespace", "Deployment", "Timestamp", "Replicas", "DateTime"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %v", err)
	}

	// Write data for each deployment
	for _, deployment := range deployments {
		for i, replica := range deployment.Replicas {
			var timestamp int64
			if i < len(deployment.Timestamps) {
				timestamp = deployment.Timestamps[i]
			}

			// Convert timestamp to readable datetime in IST
			var datetime string
			istLocation, err := time.LoadLocation("Asia/Kolkata")
			if err != nil {
				// Fallback to UTC if IST location fails to load
				datetime = time.Unix(timestamp, 0).Format(time.RFC3339)
			} else {
				datetime = time.Unix(timestamp, 0).In(istLocation).Format(time.RFC3339)
			}

			record := []string{
				deployment.Namespace,
				deployment.Deployment,
				strconv.FormatInt(timestamp, 10),
				strconv.FormatInt(int64(replica), 10),
				datetime,
			}

			if err := writer.Write(record); err != nil {
				return fmt.Errorf("failed to write CSV record: %v", err)
			}
		}
	}

	log.Printf("CSV file created: %s", filename)
	return nil
}

// runSimulation runs the actual scaling simulation and returns a map of timestamps to node counts
func (s *ScalingSimulationService) runSimulation(simulationID string, deployments []DeploymentScalingData, namespaces []string, interval int, startTime, endTime time.Time, nodePrefixes []string, nodePoolID string, authToken string, cluster string) (map[string]int, error) {
	// Calculate total duration and number of intervals
	duration := endTime.Sub(startTime)
	totalIntervals := int(duration.Seconds()) / interval

	// Create map to store timestamp -> nodeCount
	timestampToNodeCount := make(map[string]int)

	// Fetch downscaling events for all provided node prefixes
	allDownscalingEvents := make(map[string][]models.DownscalingEvent)

	projectId := fmt.Sprintf("meesho-%s-prd-0622", strings.ToLower(cluster))

	// Fetch downscaling events for each node prefix
	for _, nodePrefix := range nodePrefixes {
		// Create request for this node prefix
		downscalingReq := &models.DownscalingEventRequest{
			NodePrefix: nodePrefix,
			StartTime:  startTime.Format(time.RFC3339),
			EndTime:    endTime.Format(time.RFC3339),
			ProjectID:  projectId, // This should be configurable
			AuthToken:  authToken,
		}

		// Fetch downscaling events
		response, err := s.gcpLoggingOps.FetchDownscalingEvents(downscalingReq)
		if err != nil {
			log.Printf("Warning: failed to fetch downscaling events for node prefix %s: %v", nodePrefix, err)
			continue
		}

		// Store the events
		allDownscalingEvents[nodePrefix] = response.Events
	}

	// Store downscaling events for simulation use
	s.storeDownscalingEventsForSimulation(allDownscalingEvents)

	// Pre-process events into sorted slice for efficient lookup
	s.preprocessEventsForSimulation()

	// Start event-driven scaling for node pools
	if err := s.nodePoolOps.ScaleUpNodePool(nodePoolID); err != nil {
		log.Printf("KWOK: ERROR - failed to start event-driven scaling: %v", err)
	} else {
		log.Printf("KWOK: ScaleUpNodePool() completed successfully")
	}

	// Set node lifecycle callbacks for tracking node creation/destruction
	// Node creation will be tracked from ProvisionOptimalNodes (called by event watcher)
	// Node destruction will be tracked from ScaleDownNodePool -> deleteEmptyNode
	s.nodePoolOps.SetNodeLifecycleCallbacks(
		func(nodeName string, timestamp time.Time, nodePoolID string) {
			s.trackNodeCreation(nodeName, timestamp, nodePoolID)
		},
		func(nodeName string, timestamp time.Time) {
			s.trackNodeDestruction(nodeName, timestamp)
		},
		nodePoolID,
	)

	// Pre-create all namespaces to avoid repeated checks
	s.precreateNamespaces(deployments)

	// Process each interval
	for i := 0; i < totalIntervals; i++ {
		currentTime := startTime.Add(time.Duration(i*interval) * time.Second)

		// Calculate previous time (start of current interval)
		var previousTime time.Time
		if i == 0 {
			// For the first interval, previous time is the start time
			previousTime = startTime
		} else {
			// For subsequent intervals, previous time is the start of the previous interval
			previousTime = startTime.Add(time.Duration((i-1)*interval) * time.Second)
		}

		// Find downscaling events between previous time and current time (optimized)
		eventsInInterval := s.findDownscalingEventsInIntervalOptimized(previousTime, currentTime)

		if (i+1)%10 == 0 || i == 0 || i == totalIntervals-1 {
			log.Printf("Processing interval %d/%d at time %s", i+1, totalIntervals, currentTime.Format(time.RFC3339))
		}

		// Scale all deployments for this time interval
		for _, deployment := range deployments {
			if err := s.scaleDeploymentAtTime(deployment, currentTime, i); err != nil {
				log.Printf("Warning: failed to scale deployment %s in namespace %s: %v",
					deployment.Deployment, deployment.Namespace, err)
			}
		}

		// Update current simulation time for accurate node lifecycle tracking
		s.nodePoolOps.SetCurrentSimulationTime(currentTime)

		// node pool scale
		// Node creation tracking happens in ProvisionOptimalNodes (called by event watcher in ScaleUpNodePool)
		// Node destruction tracking happens in deleteEmptyNode (called by ScaleDownNodePool)
		nodeCount, err := s.nodePoolOps.ScaleNodePool(nodePoolID, namespaces, eventsInInterval)
		if err != nil {
			log.Printf("Warning: failed to scale node pool: %v", err)
			// Use 0 as default if scaling fails
			nodeCount = 0
		}

		// Store timestamp -> nodeCount in map
		timestampToNodeCount[currentTime.Format(time.RFC3339)] = nodeCount
	}

	log.Printf("Simulation %s completed", simulationID)
	return timestampToNodeCount, nil
}

// scaleDeploymentAtTime scales a deployment to the replica count at the given time
func (s *ScalingSimulationService) scaleDeploymentAtTime(deployment DeploymentScalingData, currentTime time.Time, intervalIndex int) error {
	// Get the replica count for this time interval
	if intervalIndex >= len(deployment.Replicas) {
		return fmt.Errorf("no replica data for interval %d", intervalIndex)
	}

	targetReplicas := deployment.Replicas[intervalIndex]

	// Namespace should already be created by precreateNamespaces, but check cache first
	if !s.createdNamespaces[deployment.Namespace] {
		if err := s.createNamespaceIfNotExists(deployment.Namespace); err != nil {
			return fmt.Errorf("failed to create namespace: %v", err)
		}
		s.createdNamespaces[deployment.Namespace] = true
	}

	// Scale the deployment
	_, err := s.kubectlOps.ExecuteCommand("kubectl", "scale", "deployment", deployment.Deployment,
		"-n", deployment.Namespace, "--replicas", strconv.FormatInt(int64(targetReplicas), 10))
	if err != nil {
		return fmt.Errorf("failed to scale deployment: %v", err)
	}

	return nil
}

// createNamespaceIfNotExists creates a namespace if it doesn't exist
func (s *ScalingSimulationService) createNamespaceIfNotExists(namespace string) error {
	// Check if namespace exists
	_, err := s.kubectlOps.ExecuteCommand("kubectl", "get", "namespace", namespace)
	if err == nil {
		// Namespace exists
		return nil
	}

	// Create namespace
	_, err = s.kubectlOps.ExecuteCommand("kubectl", "create", "namespace", namespace)
	if err != nil {
		return fmt.Errorf("failed to create namespace %s: %v", namespace, err)
	}

	log.Printf("Created namespace: %s", namespace)
	return nil
}

// storeDownscalingEventsForSimulation stores downscaling events for use in simulation
func (s *ScalingSimulationService) storeDownscalingEventsForSimulation(events map[string][]models.DownscalingEvent) {
	// This method stores the downscaling events in a data structure organized by timestamp
	// for easier simulation timeline management

	totalEvents := 0

	// Collect all events from all node prefixes into the persistent timestamp map
	for _, nodeEvents := range events {
		// log.Printf("Processing %d downscaling events for node prefix %s", len(nodeEvents), nodePrefix)
		totalEvents += len(nodeEvents)

		// Group events by timestamp - append to existing events for the same timestamp
		for _, event := range nodeEvents {
			// Add 5 hours 30 minutes to convert to IST
			timestampKey := event.Timestamp.Format(time.RFC3339)
			// Append to existing events for this timestamp (accumulates across all calls)
			s.eventsByTimestamp[timestampKey] = append(s.eventsByTimestamp[timestampKey], event)
		}
	}

	// Log events organized by timestamp
	log.Printf("Total downscaling events stored: %d", totalEvents)
	// log.Printf("Events organized by %d unique timestamps", len(s.eventsByTimestamp))

	// // Log timeline of events
	// for timestamp, timestampEvents := range s.eventsByTimestamp {
	// 	log.Printf("Timestamp %s: %d events", timestamp, len(timestampEvents))
	// 	for _, event := range timestampEvents {
	// 		log.Printf("  - Node=%s, Utilization=%s, Pods=%v",
	// 			event.NodeName, event.Utilization, event.PodsToReschedule)
	// 	}
	// }

	// Note: Events are now pre-processed in preprocessEventsForSimulation() for efficient lookup
}

// ExportDownscalingEventsCSV creates a CSV file with all downscaling events
func (s *ScalingSimulationService) ExportDownscalingEventsCSV(filename string) error {
	if len(s.eventsByTimestamp) == 0 {
		return fmt.Errorf("no downscaling events to export")
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"Timestamp",
		"NodeName",
		"NodePrefix",
		"Utilization",
		"PodsToReschedule",
		"Message",
		"ProjectID",
		"ClusterName",
		"Location",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %v", err)
	}

	// Sort timestamps for chronological order using standard library sort
	var timestamps []string
	for timestamp := range s.eventsByTimestamp {
		timestamps = append(timestamps, timestamp)
	}
	sort.Strings(timestamps)

	// Write data for each timestamp
	for _, timestamp := range timestamps {
		events := s.eventsByTimestamp[timestamp]
		for _, event := range events {
			// Convert pods slice to comma-separated string
			podsStr := strings.Join(event.PodsToReschedule, "; ")

			// Convert timestamp to IST using cached location
			istTimestamp := event.Timestamp.In(s.istLocation).Format(time.RFC3339)

			record := []string{
				istTimestamp,
				event.NodeName,
				event.NodePrefix,
				event.Utilization,
				podsStr,
				event.Message,
				event.ProjectID,
				event.ClusterName,
				event.Location,
			}

			if err := writer.Write(record); err != nil {
				return fmt.Errorf("failed to write CSV record: %v", err)
			}
		}
	}

	log.Printf("Downscaling events CSV file created: %s", filename)
	return nil
}

// preprocessEventsForSimulation pre-processes events into a sorted slice for efficient lookup
func (s *ScalingSimulationService) preprocessEventsForSimulation() {
	s.sortedEvents = make([]eventWithTime, 0)

	// Collect all events with parsed timestamps
	for _, events := range s.eventsByTimestamp {
		for _, event := range events {
			s.sortedEvents = append(s.sortedEvents, eventWithTime{
				event:     event,
				timestamp: event.Timestamp,
			})
		}
	}

	// Sort events by timestamp using standard library sort (O(n log n))
	sort.Slice(s.sortedEvents, func(i, j int) bool {
		return s.sortedEvents[i].timestamp.Before(s.sortedEvents[j].timestamp)
	})

	log.Printf("Preprocessed %d events for efficient lookup", len(s.sortedEvents))
}

// findDownscalingEventsInIntervalOptimized finds events using binary search on pre-sorted events
func (s *ScalingSimulationService) findDownscalingEventsInIntervalOptimized(startTime, endTime time.Time) []models.DownscalingEvent {
	if len(s.sortedEvents) == 0 {
		return []models.DownscalingEvent{}
	}

	// Use binary search to find the start index
	startIdx := sort.Search(len(s.sortedEvents), func(i int) bool {
		return !s.sortedEvents[i].timestamp.Before(startTime)
	})

	// Collect all events in the interval
	var eventsInInterval []models.DownscalingEvent
	for i := startIdx; i < len(s.sortedEvents); i++ {
		eventTime := s.sortedEvents[i].timestamp
		if eventTime.Before(endTime) {
			eventsInInterval = append(eventsInInterval, s.sortedEvents[i].event)
		} else {
			// Events are sorted, so we can break early
			break
		}
	}

	return eventsInInterval
}

// findDownscalingEventsInInterval finds all downscaling events that occurred between startTime and endTime
// This is the original implementation kept for backward compatibility
func (s *ScalingSimulationService) findDownscalingEventsInInterval(startTime, endTime time.Time) []models.DownscalingEvent {
	var eventsInInterval []models.DownscalingEvent

	// Iterate through all stored events by timestamp
	for timestampKey, events := range s.eventsByTimestamp {
		// Parse the timestamp key back to time
		eventTimeUTC, err := time.Parse(time.RFC3339, timestampKey)
		if err != nil {
			log.Printf("Warning: failed to parse timestamp key %s: %v", timestampKey, err)
			continue
		}
		eventTime := eventTimeUTC.In(s.istLocation)

		// Check if the event time is within the interval (inclusive of start, exclusive of end)
		// This means: startTime <= eventTime < endTime
		if (eventTime.Equal(startTime) || eventTime.After(startTime)) && eventTime.Before(endTime) {
			// Add all events for this timestamp to the result
			eventsInInterval = append(eventsInInterval, events...)
		}
	}

	// Sort events by timestamp using standard library sort
	sort.Slice(eventsInInterval, func(i, j int) bool {
		return eventsInInterval[i].Timestamp.Before(eventsInInterval[j].Timestamp)
	})

	return eventsInInterval
}

// precreateNamespaces pre-creates all unique namespaces to avoid repeated checks
func (s *ScalingSimulationService) precreateNamespaces(deployments []DeploymentScalingData) {
	namespaceSet := make(map[string]bool)
	for _, deployment := range deployments {
		namespaceSet[deployment.Namespace] = true
	}

	for namespace := range namespaceSet {
		if err := s.createNamespaceIfNotExists(namespace); err != nil {
			log.Printf("Warning: failed to pre-create namespace %s: %v", namespace, err)
		} else {
			s.createdNamespaces[namespace] = true
		}
	}

	log.Printf("Pre-created %d namespaces", len(s.createdNamespaces))
}

// initializeCSVFile creates and initializes a CSV file with headers for incremental writing
func (s *ScalingSimulationService) initializeCSVFile(filename string, deployments []DeploymentScalingData, namespaces []string) (*os.File, *csv.Writer, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create CSV file: %v", err)
	}

	writer := csv.NewWriter(file)

	// Create header with timestamp, node count, and deployment columns for each namespace
	header := []string{"Timestamp", "NodeCount"}

	// Add columns for each namespace-deployment combination
	for _, deployment := range deployments {
		header = append(header, deployment.Deployment)
	}

	if err := writer.Write(header); err != nil {
		file.Close()
		return nil, nil, fmt.Errorf("failed to write CSV header: %v", err)
	}

	log.Printf("CSV file initialized: %s", filename)
	return file, writer, nil
}

// writeIntervalDataToCSV writes data for a single interval to the CSV file
func (s *ScalingSimulationService) writeIntervalDataToCSV(writer *csv.Writer, currentTime time.Time, nodeCount int, deployments []DeploymentScalingData, intervalIndex int, namespaces []string) error {
	// Convert timestamp to IST using cached location
	istTimestamp := currentTime.In(s.istLocation).Format(time.RFC3339)

	record := []string{
		istTimestamp,
		strconv.Itoa(nodeCount),
	}

	// Add replica counts for each deployment
	for _, deployment := range deployments {
		replicaCount := "0" // Default to 0 if no data for this interval
		if intervalIndex < len(deployment.Replicas) {
			replicaCount = strconv.FormatInt(int64(deployment.Replicas[intervalIndex]), 10)
		}
		record = append(record, replicaCount)
	}

	if err := writer.Write(record); err != nil {
		return fmt.Errorf("failed to write CSV record: %v", err)
	}

	// Flush to ensure data is written immediately
	writer.Flush()

	log.Printf("Wrote interval data for %s: %d nodes, %d deployments",
		istTimestamp, nodeCount, len(deployments))

	return nil
}

// writeIntervalDataToCSVBuffer writes data for a single interval to the CSV buffer
func (s *ScalingSimulationService) writeIntervalDataToCSVBuffer(writer *csv.Writer, currentTime time.Time, nodeCount int, deployments []DeploymentScalingData, intervalIndex int, namespaces []string) error {
	// Convert timestamp to IST using cached location
	istTimestamp := currentTime.In(s.istLocation).Format(time.RFC3339)

	record := []string{
		istTimestamp,
		strconv.Itoa(nodeCount),
	}

	// Add replica counts for each deployment
	for _, deployment := range deployments {
		replicaCount := "0" // Default to 0 if no data for this interval
		if intervalIndex < len(deployment.Replicas) {
			replicaCount = strconv.FormatInt(int64(deployment.Replicas[intervalIndex]), 10)
		}
		record = append(record, replicaCount)
	}

	if err := writer.Write(record); err != nil {
		return fmt.Errorf("failed to write CSV record: %v", err)
	}

	// log.Printf("Wrote interval data for %s: %d nodes, %d deployments",
	// 	istTimestamp, nodeCount, len(deployments))

	return nil
}

// trackInitialNodes tracks nodes that exist at the start of simulation
func (s *ScalingSimulationService) trackInitialNodes(startTime time.Time, nodePoolID string) error {
	// Get all existing nodes using kubectl
	allNodes, err := s.nodePoolOps.getAllNodes()
	if err != nil {
		return fmt.Errorf("failed to get initial nodes: %v", err)
	}

	// Get node pool to extract CPU cores from node template
	nodePool, err := s.nodePoolOps.GetNodePool(nodePoolID)
	if err != nil {
		log.Printf("Warning: failed to get node pool %s: %v", nodePoolID, err)
	}

	cpuCores := 4.0 // Default CPU cores
	if nodePool != nil {
		cpuCores = s.getNodeCPUCoresFromYAML(nodePool.NodeYAML)
	}

	// Track each existing node with startTime as creation time
	s.nodeLifecycleMutex.Lock()
	defer s.nodeLifecycleMutex.Unlock()
	for _, nodeName := range allNodes {
		if _, exists := s.nodeLifecycles[nodeName]; !exists {
			s.nodeLifecycles[nodeName] = &NodeLifecycle{
				NodeName:     nodeName,
				CreationTime: startTime,
				CPUCores:     cpuCores,
			}
			s.nodeCPUMap[nodeName] = cpuCores
		}
	}

	log.Printf("Tracked %d initial nodes at start time", len(allNodes))
	return nil
}

// trackNodeCreation tracks when a node is created during simulation
func (s *ScalingSimulationService) trackNodeCreation(nodeName string, creationTime time.Time, nodePoolID string) {
	s.nodeLifecycleMutex.Lock()
	defer s.nodeLifecycleMutex.Unlock()

	// Check if node already tracked (shouldn't happen, but be safe)
	if _, exists := s.nodeLifecycles[nodeName]; exists {
		return
	}

	// Get CPU cores from node pool
	cpuCores := 4.0 // Default
	if nodePool, err := s.nodePoolOps.GetNodePool(nodePoolID); err == nil {
		cpuCores = s.getNodeCPUCoresFromYAML(nodePool.NodeYAML)
	}

	s.nodeLifecycles[nodeName] = &NodeLifecycle{
		NodeName:     nodeName,
		CreationTime: creationTime,
		CPUCores:     cpuCores,
	}
	s.nodeCPUMap[nodeName] = cpuCores
}

// trackNodeDestruction tracks when a node is destroyed during simulation
func (s *ScalingSimulationService) trackNodeDestruction(nodeName string, destructionTime time.Time) {
	s.nodeLifecycleMutex.Lock()
	defer s.nodeLifecycleMutex.Unlock()

	if lifecycle, exists := s.nodeLifecycles[nodeName]; exists {
		lifecycle.DestructionTime = &destructionTime
	} else {
		// Node was destroyed but not tracked - this shouldn't happen if tracking is correct
		// Log warning but don't create incomplete entry
		log.Printf("Warning: tracking destruction of untracked node: %s (node may have been created before tracking started)", nodeName)
	}
}

// finalizeNodeLifecycles sets destruction time to endTime for nodes that still exist
func (s *ScalingSimulationService) finalizeNodeLifecycles(endTime time.Time) {
	s.nodeLifecycleMutex.Lock()
	defer s.nodeLifecycleMutex.Unlock()

	for _, lifecycle := range s.nodeLifecycles {
		if lifecycle.DestructionTime == nil {
			lifecycle.DestructionTime = &endTime
		}
	}
}

// calculateCPUHours calculates total CPU hours from all node lifecycles
func (s *ScalingSimulationService) calculateCPUHours() float64 {
	s.nodeLifecycleMutex.RLock()
	defer s.nodeLifecycleMutex.RUnlock()

	var totalCPUHours float64
	for _, lifecycle := range s.nodeLifecycles {
		// Only calculate if both creation and destruction times are set
		if lifecycle.DestructionTime != nil && !lifecycle.CreationTime.IsZero() {
			duration := lifecycle.DestructionTime.Sub(lifecycle.CreationTime)
			hours := duration.Hours()
			cpuHours := hours * lifecycle.CPUCores
			totalCPUHours += cpuHours
		}
	}

	return totalCPUHours
}

// getNodeCPUCoresFromYAML extracts CPU cores from node YAML
func (s *ScalingSimulationService) getNodeCPUCoresFromYAML(nodeYAML string) float64 {
	// Parse the YAML to extract CPU cores
	var nodeSpec struct {
		Status struct {
			Capacity struct {
				CPU string `json:"cpu" yaml:"cpu"`
			} `json:"capacity" yaml:"status.capacity"`
			Allocatable struct {
				CPU string `json:"cpu" yaml:"cpu"`
			} `json:"allocatable" yaml:"status.allocatable"`
		} `json:"status" yaml:"status"`
		Spec struct {
			Capacity struct {
				CPU string `json:"cpu" yaml:"cpu"`
			} `json:"capacity" yaml:"spec.capacity"`
		} `json:"spec" yaml:"spec"`
	}

	// Convert YAML to JSON for easier parsing
	jsonBytes, err := s.yamlSimplifier.ConvertYAMLToJSON([]byte(nodeYAML))
	if err != nil {
		log.Printf("Warning: failed to convert node YAML to JSON: %v", err)
		return 4.0 // Default
	}

	if err := json.Unmarshal(jsonBytes, &nodeSpec); err != nil {
		log.Printf("Warning: failed to parse node spec: %v", err)
		return 4.0 // Default
	}

	// Try status.allocatable.cpu first, then status.capacity.cpu, then spec.capacity.cpu
	cpuStr := nodeSpec.Status.Allocatable.CPU
	if cpuStr == "" {
		cpuStr = nodeSpec.Status.Capacity.CPU
	}
	if cpuStr == "" {
		cpuStr = nodeSpec.Spec.Capacity.CPU
	}

	if cpuStr == "" {
		return 4.0 // Default
	}

	// Parse CPU string (e.g., "4", "4000m", "2.5")
	cpuStr = strings.TrimSpace(cpuStr)
	if strings.HasSuffix(cpuStr, "m") {
		// Millicores: convert to cores
		cpuStr = strings.TrimSuffix(cpuStr, "m")
		if cores, err := strconv.ParseFloat(cpuStr, 64); err == nil {
			return cores / 1000.0
		}
	} else {
		// Cores: parse directly
		if cores, err := strconv.ParseFloat(cpuStr, 64); err == nil {
			return cores
		}
	}

	return 4.0 // Default if parsing fails
}
