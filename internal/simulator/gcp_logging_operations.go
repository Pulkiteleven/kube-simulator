package simulator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"kwok-simulator/internal/models"
)

// GCPLoggingOperations handles GCP Cloud Logging operations
type GCPLoggingOperations struct{}

// NewGCPLoggingOperations creates a new GCP logging operations instance
func NewGCPLoggingOperations() *GCPLoggingOperations {
	return &GCPLoggingOperations{}
}

// FetchDownscalingEvents fetches downscaling events from GCP Cloud Logging using REST API
func (g *GCPLoggingOperations) FetchDownscalingEvents(req *models.DownscalingEventRequest) (*models.DownscalingEventResponse, error) {
	// Validate time format
	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return nil, fmt.Errorf("invalid start time format: %v", err)
	}

	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return nil, fmt.Errorf("invalid end time format: %v", err)
	}

	if endTime.Before(startTime) {
		return nil, fmt.Errorf("end time must be after start time")
	}

	// Get the GCP access token from environment variable (same as deployment JSON)
	authToken := req.AuthToken

	// Build the filter query
	filter := fmt.Sprintf(`jsonPayload.message:"(combined from similar events): Scale-down: removing node %s" AND timestamp>="%s" AND timestamp<="%s"`,
		req.NodePrefix, req.StartTime, req.EndTime)

	// Build the request body
	requestBody := map[string]interface{}{
		"resourceNames": []string{fmt.Sprintf("projects/%s", req.ProjectID)},
		"filter":        filter,
		"orderBy":       "timestamp desc",
		"pageSize":      1000,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %v", err)
	}

	// Create HTTP request
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	apiURL := "https://logging.googleapis.com/v2/entries:list"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %v", err)
	}

	// Set headers
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", authToken))
	httpReq.Header.Set("Content-Type", "application/json")


	// Execute the request
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute HTTP request: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// Check HTTP status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the JSON response
	var apiResponse struct {
		Entries []map[string]interface{} `json:"entries"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %v", err)
	}

	// Parse and extract downscaling events
	events, err := g.parseDownscalingEvents(apiResponse.Entries)
	if err != nil {
		return nil, fmt.Errorf("failed to parse downscaling events: %v", err)
	}

	response := &models.DownscalingEventResponse{
		Events:     events,
		TotalCount: len(events),
		Message:    fmt.Sprintf("Found %d downscaling events for node prefix %s", len(events), req.NodePrefix),
	}

	return response, nil
}

// parseDownscalingEvents parses the raw log entries and extracts downscaling event data
func (g *GCPLoggingOperations) parseDownscalingEvents(logEntries []map[string]interface{}) ([]models.DownscalingEvent, error) {
	var events []models.DownscalingEvent

	for _, entry := range logEntries {
		event, err := g.parseLogEntry(entry)
		if err != nil {
			log.Printf("Warning: failed to parse log entry: %v", err)
			continue
		}
		if event != nil {
			events = append(events, *event)
		}
	}

	return events, nil
}

// parseLogEntry parses a single log entry and extracts downscaling event information
func (g *GCPLoggingOperations) parseLogEntry(entry map[string]interface{}) (*models.DownscalingEvent, error) {
	// Extract jsonPayload
	jsonPayload, ok := entry["jsonPayload"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("jsonPayload not found in log entry")
	}

	// Extract message
	message, ok := jsonPayload["message"].(string)
	if !ok {
		return nil, fmt.Errorf("message not found in jsonPayload")
	}

	// Check if this is a downscaling event
	if !strings.Contains(message, "Scale-down: removing node") {
		return nil, nil // Not a downscaling event
	}

	// Extract timestamp
	timestampStr, ok := entry["timestamp"].(string)
	if !ok {
		return nil, fmt.Errorf("timestamp not found in log entry")
	}

	timestamp, err := time.Parse(time.RFC3339, timestampStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse timestamp: %v", err)
	}

	// Extract resource information
	resource, ok := entry["resource"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("resource not found in log entry")
	}

	labels, ok := resource["labels"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("resource labels not found")
	}

	// Extract cluster and location information
	clusterName, _ := labels["cluster_name"].(string)
	location, _ := labels["location"].(string)
	projectID, _ := labels["project_id"].(string)

	// Parse the message to extract node name, utilization, and pods to reschedule
	nodeName, utilization, podsToReschedule, err := g.parseDownscalingMessage(message)
	if err != nil {
		return nil, fmt.Errorf("failed to parse downscaling message: %v", err)
	}

	// Extract node prefix from node name (everything before the last part)
	nodePrefix := g.extractNodePrefix(nodeName)

	event := &models.DownscalingEvent{
		Timestamp:        timestamp,
		NodeName:         nodeName,
		NodePrefix:       nodePrefix,
		Utilization:      utilization,
		PodsToReschedule: podsToReschedule,
		Message:          message,
		ProjectID:        projectID,
		ClusterName:      clusterName,
		Location:         location,
	}

	return event, nil
}

// parseDownscalingMessage parses the downscaling message to extract node name, utilization, and pods
func (g *GCPLoggingOperations) parseDownscalingMessage(message string) (nodeName, utilization string, podsToReschedule []string, err error) {
	// Example message: "(combined from similar events): Scale-down: removing node gke-k8s-supply-prd-a-np-supl-xsupl-su-1d3f5bb5-7vtp, utilization: {0.475336113894261 0.4525820908242394 0 cpu 0.475336113894261}, pods to reschedule: prd-price-aggregator-go-ranking-primary-7c6f96c755-2gvjw"

	// Extract node name using regex
	nodeRegex := regexp.MustCompile(`Scale-down: removing node ([^,]+)`)
	nodeMatches := nodeRegex.FindStringSubmatch(message)
	if len(nodeMatches) < 2 {
		return "", "", nil, fmt.Errorf("could not extract node name from message")
	}
	nodeName = nodeMatches[1]

	// Extract utilization using regex
	utilizationRegex := regexp.MustCompile(`utilization: ([^,]+)`)
	utilizationMatches := utilizationRegex.FindStringSubmatch(message)
	if len(utilizationMatches) >= 2 {
		utilization = strings.TrimSpace(utilizationMatches[1])
	}

	// Extract pods to reschedule using regex
	podsRegex := regexp.MustCompile(`pods to reschedule: ([^,]+)`)
	podsMatches := podsRegex.FindStringSubmatch(message)
	if len(podsMatches) >= 2 {
		podsStr := strings.TrimSpace(podsMatches[1])
		// Split by comma if there are multiple pods
		podsToReschedule = strings.Split(podsStr, ",")
		for i, pod := range podsToReschedule {
			podsToReschedule[i] = strings.TrimSpace(pod)
		}
	}

	return nodeName, utilization, podsToReschedule, nil
}

// extractNodePrefix extracts the node prefix from a full node name
func (g *GCPLoggingOperations) extractNodePrefix(nodeName string) string {
	// Example: gke-k8s-supply-prd-a-np-supl-xsupl-su-1d3f5bb5-7vtp
	// We want to extract: gke-k8s-supply-prd-a-np-supl-xsupl-su-1d3f5bb5

	// Split by the last dash and take everything except the last part
	parts := strings.Split(nodeName, "-")
	if len(parts) > 1 {
		// Remove the last part (usually the instance identifier)
		return strings.Join(parts[:len(parts)-1], "-")
	}

	return nodeName
}

// GetAvailableNodePrefixes returns a list of available node prefixes from the cluster
func (g *GCPLoggingOperations) GetAvailableNodePrefixes(projectID string) ([]string, error) {
	// This is a placeholder implementation
	// In a real scenario, you might query the GKE cluster to get actual node prefixes
	// For now, return some common patterns based on the example data

	commonPrefixes := []string{
		"gke-k8s-supply-prd-a-np-supl-xsupl-su-1d3f5bb5",
		"gke-k8s-supply-prd-b-np-supl-xsupl-su-1d3f5bb5",
		"gke-k8s-supply-prd-c-np-supl-xsupl-su-1d3f5bb5",
	}

	return commonPrefixes, nil
}
