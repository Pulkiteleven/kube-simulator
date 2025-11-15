package simulator

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"kwok-simulator/internal/models"
)

// ============================================================================
// Scale-Up Operations
// ============================================================================

// CreateNewNodes creates new nodes when pending deployments are detected
func (npo *NodePoolOperations) CreateNewNodes(nodePoolID string) error {
	fmt.Printf("KWOK: CreateNewNodes() called\n")

	req := &models.CreateNodeRequest{
		// Add any required fields for node creation
	}

	// fmt.Printf("KWOK: Attempting to create node in pool: np-supl-xsupl-sumoduo-cm-prd-ase1\n")
	_, err := npo.CreateNodeInPool(nodePoolID, req)
	if err != nil {
		fmt.Printf("KWOK: Error creating node in pool: %v\n", err)
		return fmt.Errorf("failed to create new nodes in pool: %v", err)
	}
	// fmt.Printf("KWOK: Successfully created new node in pool\n")
	return nil
}

// ScaleUpNodePool scales up the node pool using event-driven approach for real-time scaling
func (npp *NodePoolOperations) ScaleUpNodePool(nodePoolID string) error {
	// fmt.Printf("KWOK: ScaleUpNodePool() called\n")

	// Start event watchers for real-time scaling
	// fmt.Printf("KWOK: About to start event watchers\n")
	if err := npp.eventWatcher.StartEventWatching(npp, nodePoolID); err != nil {
		fmt.Printf("KWOK: ERROR - failed to start event watchers: %v\n", err)
		return fmt.Errorf("failed to start event watchers: %v", err)
	}
	// fmt.Printf("KWOK: Event watchers started successfully\n")

	// fmt.Printf("KWOK: Event-driven scale up monitoring started successfully\n")
	return nil
}



// ============================================================================
// EventWatcher Methods for Real-time Scaling
// ============================================================================

// StartEventWatching starts the event watchers for real-time scaling
func (ew *EventWatcher) StartEventWatching(nodePoolOps *NodePoolOperations, nodePoolID string) error {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	if ew.running {
		// fmt.Printf("KWOK: Event watcher is already running, skipping start\n")
		return fmt.Errorf("event watcher is already running")
	}

	fmt.Printf("KWOK: Starting event watchers...\n")
	ew.running = true

	// Start scheduler events watcher
	go func() {
		// fmt.Printf("KWOK: Starting scheduler events watcher goroutine\n")
		if err := ew.WatchSchedulerEvents(nodePoolOps, nodePoolID); err != nil {
			fmt.Printf("KWOK: Error watching scheduler events: %v\n", err)
		}
	}()

	// fmt.Printf("KWOK: Event watchers started successfully\n")
	return nil
}

// StopEventWatching stops the event watchers
func (ew *EventWatcher) StopEventWatching() {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	if !ew.running {
		return
	}

	close(ew.stopCh)
	ew.running = false
	fmt.Printf("KWOK: Event watchers stopped\n")
}

// // WatchPendingPods watches for pending pod events in real-time
// func (ew *EventWatcher) WatchPendingPods(nodePoolOps *NodePoolOperations) error {
// 	fmt.Printf("KWOK: Starting pending pods watcher\n")

// 	// Watch for pod events with --watch flag
// 	args := []string{"get", "pods", "--watch", "--all-namespaces", "--field-selector", "status.phase=Pending", "-o", "json"}
// 	fmt.Printf("KWOK: Executing kubectl command: kubectl %v\n", args)

// 	cmd, stdout, err := ew.kubectlOps.ExecuteStreamingCommand("kubectl", args...)
// 	if err != nil {
// 		fmt.Printf("KWOK: Failed to start kubectl watch: %v\n", err)
// 		return fmt.Errorf("failed to start kubectl watch: %v", err)
// 	}

// 	fmt.Printf("KWOK: Successfully started kubectl watch command\n")
// 	decoder := json.NewDecoder(stdout)

// 	go func() {
// 		defer func() {
// 			if cmd.Process != nil {
// 				cmd.Process.Kill()
// 			}
// 		}()

// 		for {
// 			select {
// 			case <-ew.stopCh:
// 				fmt.Printf("KWOK: Pending pods watcher stopped\n")
// 				return
// 			default:
// 				// Parse as direct pod object (kubectl watch returns pod objects directly)
// 				var podObject struct {
// 					Metadata struct {
// 						Name            string `json:"name"`
// 						Namespace       string `json:"namespace"`
// 						OwnerReferences []struct {
// 							Kind string `json:"kind"`
// 							Name string `json:"name"`
// 						} `json:"ownerReferences"`
// 						Labels map[string]string `json:"labels"`
// 					} `json:"metadata"`
// 					Status struct {
// 						Phase string `json:"phase"`
// 					} `json:"status"`
// 				}

// 				// Decode as direct pod object (kubectl watch returns pod objects directly)
// 				if err := decoder.Decode(&podObject); err != nil {
// 					if err == io.EOF {
// 						fmt.Printf("KWOK: Pending pods watcher stream ended\n")
// 						return
// 					}
// 					fmt.Printf("KWOK: Error decoding pod object: %v\n", err)
// 					continue
// 				}

// 				// Check if we have a valid pod object
// 				if podObject.Metadata.Name != "" {
// 					fmt.Printf("KWOK: Received pod: %s/%s, Phase=%s\n",
// 						podObject.Metadata.Namespace, podObject.Metadata.Name, podObject.Status.Phase)

// 					if podObject.Status.Phase == "Pending" {
// 						fmt.Printf("KWOK: Detected pending pod: %s/%s\n",
// 							podObject.Metadata.Namespace, podObject.Metadata.Name)

// 						// Check if this pod should trigger node creation (filter out DaemonSets, system pods, etc.)
// 						if ew.shouldTriggerNodeCreation(podObject.Metadata.Name, podObject.Metadata.Namespace,
// 							podObject.Metadata.OwnerReferences, podObject.Metadata.Labels) {

// 							// Check if we should create nodes (throttling)
// 							if ew.shouldCreateNode() {
// 								if err := nodePoolOps.CreateNewNodes(); err != nil {
// 									fmt.Printf("KWOK: Error creating nodes for pending pod %s: %v\n",
// 										podObject.Metadata.Name, err)
// 								} else {
// 									fmt.Printf("KWOK: Successfully created new nodes for pending pod %s\n",
// 										podObject.Metadata.Name)
// 									ew.recordNodeCreation()
// 								}
// 							} else {
// 								fmt.Printf("KWOK: Skipping node creation for pending pod %s due to throttling\n",
// 									podObject.Metadata.Name)
// 							}
// 						}
// 					}
// 				} else {
// 					fmt.Printf("KWOK: Received pod with empty metadata: %+v\n", podObject)
// 				}
// 			}
// 		}
// 	}()

// 	return nil
// }

// WatchSchedulerEvents watches for scheduler-related events
func (ew *EventWatcher) WatchSchedulerEvents(nodePoolOps *NodePoolOperations, nodePoolID string) error {
	fmt.Printf("KWOK: Starting scheduler events watcher\n")

	args := []string{"get", "events", "--watch", "--all-namespaces", "--field-selector",
		"reason=FailedScheduling", "-o", "json"}

	cmd, stdout, err := ew.kubectlOps.ExecuteStreamingCommand("kubectl", args...)
	if err != nil {
		return fmt.Errorf("failed to start kubectl watch: %v", err)
	}

	decoder := json.NewDecoder(stdout)

	go func() {
		defer func() {
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
		}()

		for {
			select {
			case <-ew.stopCh:
				fmt.Printf("KWOK: Scheduler events watcher stopped\n")
				return
			default:
				var event struct {
					Type           string `json:"type"`
					Reason         string `json:"reason"`
					Message        string `json:"message"`
					InvolvedObject struct {
						Kind      string `json:"kind"`
						Name      string `json:"name"`
						Namespace string `json:"namespace"`
					} `json:"involvedObject"`
					Metadata struct {
						Name      string `json:"name"`
						Namespace string `json:"namespace"`
					} `json:"metadata"`
				}

				if err := decoder.Decode(&event); err != nil {
					if err == io.EOF {
						fmt.Printf("KWOK: Scheduler events watcher stream ended\n")
						return
					}
					fmt.Printf("KWOK: Error decoding scheduler event: %v\n", err)
					continue
				}

				// Log all events for debugging
				// fmt.Printf("KWOK: Received scheduler event - Type: %s, Reason: %s, Message: %s, InvolvedObject: %s/%s\n",
				// 	event.Type, event.Reason, event.Message,
				// 	event.InvolvedObject.Kind, event.InvolvedObject.Name)

				// React to FailedScheduling events
				// Check for various patterns that indicate insufficient resources or scheduling issues
				isFailedScheduling := event.Reason == "FailedScheduling"
				hasInsufficientResources := strings.Contains(event.Message, "Insufficient") ||
					strings.Contains(event.Message, "insufficient") ||
					strings.Contains(event.Message, "no nodes available") ||
					strings.Contains(event.Message, "0/0 nodes are available") ||
					strings.Contains(event.Message, "untolerated taint") ||
					strings.Contains(event.Message, "Preemption is not helpful")

				if isFailedScheduling && hasInsufficientResources {
					// fmt.Printf("KWOK: Scheduler detected insufficient resources: %s\n",
					// 	event.Message)

					// Check if we have recently performed bin-packing analysis
					if ew.hasRecentNodeCreation(10 * time.Second) {
						// fmt.Printf("KWOK: Nodes were recently created (within last 60s), waiting for them to become ready before analyzing again\n")
						continue
					}

					// Check if we should perform bin-packing analysis (throttling)
					if ew.shouldCreateNode() {
						// fmt.Printf("KWOK: Triggering bin-packing analysis for optimal node provisioning\n")
						if err := ew.ProvisionOptimalNodes(nodePoolOps,nodePoolID); err != nil {
							// fmt.Printf("KWOK: Error during optimal node provisioning: %v\n", err)
						} else {
							// fmt.Printf("KWOK: Successfully completed optimal node provisioning\n")
							ew.recordNodeCreation()
						}
					} else {
						// fmt.Printf("KWOK: Skipping bin-packing analysis due to throttling\n")
					}
				} else {
					// fmt.Printf("KWOK: Event does not match criteria - Reason: %s, Message contains insufficient resources: %v\n",
					// 	event.Reason, hasInsufficientResources)
				}
			}
		}
	}()

	return nil
}

// IsRunning returns whether the event watcher is currently running
func (ew *EventWatcher) IsRunning() bool {
	ew.mu.RLock()
	defer ew.mu.RUnlock()
	return ew.running
}

// shouldCreateNode checks if it's safe to create a new node based on throttling rules
func (ew *EventWatcher) shouldCreateNode() bool {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	now := time.Now()

	fmt.Printf("KWOK: Checking if node creation is allowed - cooldown: %v, last creation: %v, count: %d/%d\n",
		ew.cooldownPeriod, ew.lastNodeCreation, ew.nodeCreationCount, ew.maxNodesPerMinute)

	// Check cooldown period
	if now.Sub(ew.lastNodeCreation) < ew.cooldownPeriod {
		fmt.Printf("KWOK: Node creation throttled - cooldown period active (%.1fs remaining)\n",
			ew.cooldownPeriod.Seconds()-now.Sub(ew.lastNodeCreation).Seconds())
		return false
	}

	// Reset counter if a minute has passed
	if now.Sub(ew.resetTime) >= time.Minute {
		fmt.Printf("KWOK: Resetting node creation counter (minute elapsed)\n")
		ew.nodeCreationCount = 0
		ew.resetTime = now
	}

	// Check rate limit (only if maxNodesPerMinute > 0)
	if ew.maxNodesPerMinute > 0 && ew.nodeCreationCount >= ew.maxNodesPerMinute {
		fmt.Printf("KWOK: Node creation throttled - rate limit reached (%d/%d nodes per minute)\n",
			ew.nodeCreationCount, ew.maxNodesPerMinute)
		return false
	}

	fmt.Printf("KWOK: Node creation allowed\n")
	return true
}

// hasPodBeenProcessed checks if a pod has already triggered node creation recently
func (ew *EventWatcher) hasPodBeenProcessed(podName, namespace string) bool {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	podKey := fmt.Sprintf("%s/%s", namespace, podName)
	now := time.Now()

	// Check if pod was processed within the last 30 seconds (for fast simulation)
	if lastProcessed, exists := ew.processedPods[podKey]; exists {
		if now.Sub(lastProcessed) < 30*time.Second {
			fmt.Printf("KWOK: Pod %s already processed recently (%.1fs ago), skipping\n",
				podKey, now.Sub(lastProcessed).Seconds())
			return true
		}
	}

	return false
}

// markPodAsProcessed marks a pod as having triggered node creation
func (ew *EventWatcher) markPodAsProcessed(podName, namespace string) {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	podKey := fmt.Sprintf("%s/%s", namespace, podName)
	ew.processedPods[podKey] = time.Now()

	// Clean up old entries (older than 2 minutes for fast simulation)
	now := time.Now()
	for key, timestamp := range ew.processedPods {
		if now.Sub(timestamp) > 2*time.Minute {
			delete(ew.processedPods, key)
		}
	}

	fmt.Printf("KWOK: Marked pod %s as processed\n", podKey)
}

// recordNodeCreation records that a node was created for throttling purposes
func (ew *EventWatcher) recordNodeCreation() {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	ew.lastNodeCreation = time.Now()
	ew.nodeCreationCount++

	if ew.maxNodesPerMinute > 0 {
		fmt.Printf("KWOK: Node creation recorded (count: %d/%d per minute)\n",
			ew.nodeCreationCount, ew.maxNodesPerMinute)
	} else {
		fmt.Printf("KWOK: Node creation recorded (rate limiting disabled)\n")
	}
}

// hasRecentNodeCreation checks if nodes were created within the specified duration
func (ew *EventWatcher) hasRecentNodeCreation(within time.Duration) bool {
	ew.mu.RLock()
	defer ew.mu.RUnlock()

	// If no nodes have been created yet, return false
	if ew.lastNodeCreation.IsZero() {
		return false
	}

	return time.Since(ew.lastNodeCreation) < within
}

// ProvisionOptimalNodes uses bin-packing algorithm to provision the minimum required nodes
func (ew *EventWatcher) ProvisionOptimalNodes(nodePoolOps *NodePoolOperations, nodePoolID string) error {
	fmt.Printf("KWOK: Starting optimal node provisioning using bin-packing algorithm\n")

	// Step 1: Get all pending pods and their resource requirements
	pendingPods, err := ew.GetPendingPodsResourceRequirements()
	if err != nil {
		return fmt.Errorf("failed to get pending pods: %v", err)
	}

	if len(pendingPods) == 0 {
		fmt.Printf("KWOK: No pending pods found, skipping node provisioning\n")
		return nil
	}

	fmt.Printf("KWOK: Found %d pending pods to schedule\n", len(pendingPods))

	// Step 2: Get node capacity from the node pool template
	nodeCapacity, err := nodePoolOps.GetNodeCapacity(nodePoolID)
	if err != nil {
		return fmt.Errorf("failed to get node capacity: %v", err)
	}

	// Step 3: Run bin-packing algorithm to calculate minimum nodes required
	result := CalculateRequiredNodes(pendingPods, nodeCapacity)

	if result.RequiredNodes == 0 {
		fmt.Printf("KWOK: No nodes required (all pods already scheduled or cannot be scheduled)\n")
		return nil
	}

	fmt.Printf("KWOK: Bin-packing analysis complete - Need to create %d nodes to schedule %d pods\n",
		result.RequiredNodes, result.TotalPods-len(result.UnpackedPods))

	if len(result.UnpackedPods) > 0 {
		fmt.Printf("KWOK: WARNING - %d pods cannot be scheduled (exceed node capacity): %v\n",
			len(result.UnpackedPods), result.UnpackedPods)
	}

	// Step 4: Get nodes before creation to detect newly created nodes
	nodesBefore, err := nodePoolOps.getAllNodes()
	if err != nil {
		fmt.Printf("KWOK: Warning - failed to get nodes before creation: %v\n", err)
		nodesBefore = []string{}
	}
	nodesBeforeSet := make(map[string]bool)
	for _, node := range nodesBefore {
		nodesBeforeSet[node] = true
	}

	// Step 5: Create the calculated number of nodes
	fmt.Printf("KWOK: Creating %d nodes in batch...\n", result.RequiredNodes)
	successCount := 0
	for i := 0; i < result.RequiredNodes; i++ {
		if err := nodePoolOps.CreateNewNodes(nodePoolID); err != nil {
			fmt.Printf("KWOK: Error creating node %d/%d: %v\n", i+1, result.RequiredNodes, err)
			// Continue creating other nodes even if one fails
		} else {
			successCount++
			fmt.Printf("KWOK: Successfully created node %d/%d\n", i+1, result.RequiredNodes)
		}

		// Small delay between node creations to avoid overwhelming the API
		// if i < result.RequiredNodes-1 {
		// 	time.Sleep(500 * time.Millisecond)
		// }
	}

	if successCount == 0 {
		return fmt.Errorf("failed to create any nodes (%d/%d failed)", result.RequiredNodes, result.RequiredNodes)
	}

	if successCount < result.RequiredNodes {
		fmt.Printf("KWOK: Partially successful - Created %d/%d nodes\n", successCount, result.RequiredNodes)
	} else {
		fmt.Printf("KWOK: Successfully created all %d nodes\n", result.RequiredNodes)
	}

	// Step 6: Detect newly created nodes and track them
	if nodePoolOps.onNodeCreated != nil {
		// Get nodes after creation
		nodesAfter, err := nodePoolOps.getAllNodes()
		if err != nil {
			fmt.Printf("KWOK: Warning - failed to get nodes after creation: %v\n", err)
		} else {
			// Use simulation time instead of current wall-clock time
			creationTime := nodePoolOps.getCurrentSimulationTime()
			nodePoolID := nodePoolOps.nodePoolID
			if nodePoolID == "" {
				nodePoolID = "np-supl-xsupl-sumoduo-cm-prd-ase1" // Default node pool ID
			}

			// Track newly created nodes
			for _, nodeName := range nodesAfter {
				if !nodesBeforeSet[nodeName] {
					// New node created - track it
					nodePoolOps.onNodeCreated(nodeName, creationTime, nodePoolID)
				}
			}
		}
	}

	// Step 5: Monitor pending pods until all are scheduled
	// fmt.Printf("KWOK: Starting monitoring of pending pods...\n")
	// if err := ew.monitorPendingPodsScheduling(pendingPods); err != nil {
	// 	return fmt.Errorf("failed to monitor pod scheduling: %v", err)
	// }

	return nil
}

// monitorPendingPodsScheduling monitors pending pods until all are scheduled
func (ew *EventWatcher) monitorPendingPodsScheduling(originalPendingPods []PodResourceRequirements) error {
	const (
		maxWaitTime   = 5 * time.Minute  // Maximum time to wait for scheduling
		checkInterval = 10 * time.Second // How often to check pod status
		maxRetries    = 3                // Maximum retries for failed checks
	)

	startTime := time.Now()
	retryCount := 0

	fmt.Printf("KWOK: Monitoring %d pending pods for scheduling completion\n", len(originalPendingPods))

	for {
		// Check if we've exceeded the maximum wait time
		if time.Since(startTime) > maxWaitTime {
			return fmt.Errorf("timeout waiting for pod scheduling after %v", maxWaitTime)
		}

		// Get current pending pods
		currentPendingPods, err := ew.GetPendingPodsResourceRequirements()
		if err != nil {
			retryCount++
			if retryCount >= maxRetries {
				return fmt.Errorf("failed to get pending pods after %d retries: %v", maxRetries, err)
			}
			fmt.Printf("KWOK: Warning - failed to get pending pods (attempt %d/%d): %v\n", retryCount, maxRetries, err)
			time.Sleep(checkInterval)
			continue
		}

		// Reset retry count on successful check
		retryCount = 0

		// Check if all original pending pods are no longer pending
		stillPendingCount := 0
		for _, originalPod := range originalPendingPods {
			stillPending := false
			for _, currentPod := range currentPendingPods {
				if currentPod.Name == originalPod.Name && currentPod.Namespace == originalPod.Namespace {
					stillPending = true
					break
				}
			}
			if stillPending {
				stillPendingCount++
			}
		}

		scheduledCount := len(originalPendingPods) - stillPendingCount
		fmt.Printf("KWOK: Pod scheduling progress - %d/%d pods scheduled, %d still pending\n",
			scheduledCount, len(originalPendingPods), stillPendingCount)

		// If all pods are scheduled, we're done
		if stillPendingCount == 0 {
			fmt.Printf("KWOK: All %d pending pods have been successfully scheduled!\n", len(originalPendingPods))
			return nil
		}

		// Wait before next check
		time.Sleep(checkInterval)
	}
}

// ConfigureThrottling allows configuration of throttling parameters
func (ew *EventWatcher) ConfigureThrottling(cooldownPeriod time.Duration, maxNodesPerMinute int) {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	ew.cooldownPeriod = cooldownPeriod
	ew.maxNodesPerMinute = maxNodesPerMinute

	if maxNodesPerMinute > 0 {
		fmt.Printf("KWOK: Throttling configured - cooldown: %v, max nodes/minute: %d\n",
			cooldownPeriod, maxNodesPerMinute)
	} else {
		fmt.Printf("KWOK: Throttling configured - cooldown: %v, rate limiting disabled\n",
			cooldownPeriod)
	}
}

// shouldTriggerNodeCreation checks if a pod should trigger node creation
func (ew *EventWatcher) shouldTriggerNodeCreation(podName, namespace string, ownerReferences []struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}, labels map[string]string) bool {

	// Skip DaemonSet pods - they should be scheduled on existing nodes
	for _, owner := range ownerReferences {
		if owner.Kind == "DaemonSet" {
			fmt.Printf("KWOK: Skipping DaemonSet pod %s/%s - should be scheduled on existing nodes\n",
				namespace, podName)
			return false
		}
	}

	// Skip system pods in kube-system namespace
	if namespace == "kube-system" {
		fmt.Printf("KWOK: Skipping system pod %s/%s - system namespace\n",
			namespace, podName)
		return false
	}

	// Skip pods with system labels
	if labels != nil {
		if _, exists := labels["app.kubernetes.io/component"]; exists {
			component := labels["app.kubernetes.io/component"]
			if component == "controller" || component == "scheduler" || component == "proxy" {
				fmt.Printf("KWOK: Skipping system component pod %s/%s - component: %s\n",
					namespace, podName, component)
				return false
			}
		}

		// Skip pods with system prefixes
		if strings.HasPrefix(podName, "kube-") || strings.HasPrefix(podName, "system-") {
			fmt.Printf("KWOK: Skipping system pod %s/%s - system prefix\n",
				namespace, podName)
			return false
		}
	}

	// Skip pods owned by system controllers
	for _, owner := range ownerReferences {
		if owner.Kind == "ReplicaSet" || owner.Kind == "Deployment" {
			// Check if it's a system deployment
			if strings.HasPrefix(owner.Name, "kube-") || strings.HasPrefix(owner.Name, "system-") {
				fmt.Printf("KWOK: Skipping pod %s/%s - owned by system %s: %s\n",
					namespace, podName, owner.Kind, owner.Name)
				return false
			}
		}
	}

	fmt.Printf("KWOK: Pod %s/%s is eligible for node creation trigger\n", namespace, podName)
	return true
}

// ============================================================================
// NodePoolOperations Event-Driven Methods
// ============================================================================

// StopEventWatching stops the event watchers for this node pool
func (npp *NodePoolOperations) StopEventWatching() {
	if npp.eventWatcher != nil {
		npp.eventWatcher.StopEventWatching()
	}
}

// IsEventWatchingRunning returns whether event watching is currently active
func (npp *NodePoolOperations) IsEventWatchingRunning() bool {
	if npp.eventWatcher != nil {
		return npp.eventWatcher.IsRunning()
	}
	return false
}

// ConfigureEventThrottling configures throttling parameters for event-driven scaling
func (npp *NodePoolOperations) ConfigureEventThrottling(cooldownPeriod time.Duration, maxNodesPerMinute int) {
	if npp.eventWatcher != nil {
		npp.eventWatcher.ConfigureThrottling(cooldownPeriod, maxNodesPerMinute)
	}
}


// ============================================================================
// Helper Methods for Scale-Up Operations
// ============================================================================

// getAllNamespaces gets all namespaces in the cluster
func (npp *NodePoolOperations) getAllNamespaces() ([]string, error) {
	args := []string{"get", "namespaces", "-o", "json"}
	output, err := npp.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get namespaces: %v", err)
	}

	// Parse the JSON output
	var namespaceList struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &namespaceList); err != nil {
		return nil, fmt.Errorf("failed to parse namespace list JSON: %v", err)
	}

	var namespaces []string
	for _, ns := range namespaceList.Items {
		// Skip system namespaces
		if ns.Metadata.Name != "kube-system" && ns.Metadata.Name != "kube-public" && ns.Metadata.Name != "kube-node-lease" {
			namespaces = append(namespaces, ns.Metadata.Name)
		}
	}

	return namespaces, nil
}

// getPendingPodsCount gets the count of pending pods in a specific namespace
func (npp *NodePoolOperations) getPendingPodsCount(namespace string) (int, error) {
	args := []string{"get", "pods", "--field-selector", "status.phase=Pending", "-o", "json", "-n", namespace}
	output, err := npp.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		return 0, fmt.Errorf("failed to get pending pods for namespace %s: %v", namespace, err)
	}

	// Parse the JSON output
	var podList struct {
		Items []struct {
			Metadata struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
			Status struct {
				Phase string `json:"phase"`
			} `json:"status"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &podList); err != nil {
		return 0, fmt.Errorf("failed to parse pod list JSON for namespace %s: %v", namespace, err)
	}

	return len(podList.Items), nil
}

// getPendingPodsForDeployment gets the count of pending pods for a specific deployment
func (npp *NodePoolOperations) getPendingPodsForDeployment(deploymentName, namespace string) (int, error) {
	// Get pods for the deployment
	args := []string{"get", "pods", "-l", fmt.Sprintf("app=%s", deploymentName), "-o", "json", "-n", namespace}
	output, err := npp.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		return 0, fmt.Errorf("failed to get pods for deployment %s in namespace %s: %v", deploymentName, namespace, err)
	}

	// Parse the JSON output
	var podList struct {
		Items []struct {
			Metadata struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
			Status struct {
				Phase string `json:"phase"`
			} `json:"status"`
		} `json:"items"`
	}

	if err := json.Unmarshal([]byte(output), &podList); err != nil {
		return 0, fmt.Errorf("failed to parse pod list JSON for deployment %s: %v", deploymentName, err)
	}

	// Count pending pods
	pendingCount := 0
	for _, pod := range podList.Items {
		if pod.Status.Phase == "Pending" {
			pendingCount++
		}
	}

	return pendingCount, nil
}

// GetCurrentNodeCount returns the current number of nodes in the cluster using kubectl
func (npp *NodePoolOperations) GetCurrentNodeCount() (int, error) {
	// Use kubectl to get all nodes and count them
	args := []string{"get", "nodes", "--no-headers"}
	output, err := npp.kubectlOps.ExecuteCommand("kubectl", args...)
	if err != nil {
		return 0, fmt.Errorf("failed to get nodes: %v", err)
	}

	// Count non-empty lines
	lines := strings.Split(strings.TrimSpace(output), "\n")
	count := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}

	return count, nil
}
