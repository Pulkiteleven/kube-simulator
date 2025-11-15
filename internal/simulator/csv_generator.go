package simulator

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"

	"kwok-simulator/internal/models"
)

// CSVGenerator handles CSV generation for nodes and pods
type CSVGenerator struct{}

// NewCSVGenerator creates a new CSV generator instance
func NewCSVGenerator() *CSVGenerator {
	return &CSVGenerator{}
}

// ParseNodesOutput parses kubectl nodes output and converts to CSV format
func (cg *CSVGenerator) ParseNodesOutput(output string) ([]models.NodeCSV, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 2 {
		return []models.NodeCSV{}, nil
	}

	// Skip header line
	dataLines := lines[1:]
	var nodes []models.NodeCSV

	for _, line := range dataLines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		node := models.NodeCSV{
			Name:             getField(fields, 0),
			Status:           getField(fields, 1),
			Ready:            getField(fields, 2),
			Age:              getField(fields, 3),
			Version:          getField(fields, 4),
			InternalIP:       getField(fields, 5),
			ExternalIP:       getField(fields, 6),
			OSImage:          getField(fields, 7),
			KernelVersion:    getField(fields, 8),
			ContainerRuntime: getField(fields, 9),
			Architecture:     getField(fields, 10),
			OperatingSystem:  getField(fields, 11),
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}

// ParsePodsOutput parses kubectl pods output and converts to CSV format
func (cg *CSVGenerator) ParsePodsOutput(output string) ([]models.PodCSV, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 2 {
		return []models.PodCSV{}, nil
	}

	// Skip header line
	dataLines := lines[1:]
	var pods []models.PodCSV

	for _, line := range dataLines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		pod := models.PodCSV{
			Name:           getField(fields, 0),
			Namespace:      getField(fields, 1),
			Status:         getField(fields, 2),
			Ready:          getField(fields, 3),
			Restarts:       getField(fields, 4),
			Age:            getField(fields, 5),
			IP:             getField(fields, 6),
			Node:           getField(fields, 7),
			NominatedNode:  getField(fields, 8),
			ReadinessGates: getField(fields, 9),
		}

		pods = append(pods, pod)
	}

	return pods, nil
}

// GenerateNodesCSV generates CSV content for nodes
func (cg *CSVGenerator) GenerateNodesCSV(nodes []models.NodeCSV) (string, error) {
	var csvContent strings.Builder
	writer := csv.NewWriter(&csvContent)

	// Write header
	header := []string{
		"name", "status", "ready", "age", "version", "internal-ip",
		"external-ip", "os-image", "kernel-version", "container-runtime",
		"architecture", "operating-system",
	}
	if err := writer.Write(header); err != nil {
		return "", fmt.Errorf("failed to write CSV header: %v", err)
	}

	// Write data rows
	for _, node := range nodes {
		record := []string{
			node.Name, node.Status, node.Ready, node.Age, node.Version,
			node.InternalIP, node.ExternalIP, node.OSImage, node.KernelVersion,
			node.ContainerRuntime, node.Architecture, node.OperatingSystem,
		}
		if err := writer.Write(record); err != nil {
			return "", fmt.Errorf("failed to write CSV record: %v", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", fmt.Errorf("failed to flush CSV writer: %v", err)
	}

	return csvContent.String(), nil
}

// GeneratePodsCSV generates CSV content for pods
func (cg *CSVGenerator) GeneratePodsCSV(pods []models.PodCSV) (string, error) {
	var csvContent strings.Builder
	writer := csv.NewWriter(&csvContent)

	// Write header
	header := []string{
		"name", "namespace", "status", "ready", "restarts", "age",
		"ip", "node", "nominated-node", "readiness-gates",
	}
	if err := writer.Write(header); err != nil {
		return "", fmt.Errorf("failed to write CSV header: %v", err)
	}

	// Write data rows
	for _, pod := range pods {
		record := []string{
			pod.Name, pod.Namespace, pod.Status, pod.Ready, pod.Restarts,
			pod.Age, pod.IP, pod.Node, pod.NominatedNode, pod.ReadinessGates,
		}
		if err := writer.Write(record); err != nil {
			return "", fmt.Errorf("failed to write CSV record: %v", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", fmt.Errorf("failed to flush CSV writer: %v", err)
	}

	return csvContent.String(), nil
}

// GenerateCombinedCSV generates a combined CSV with both nodes and pods
func (cg *CSVGenerator) GenerateCombinedCSV(nodes []models.NodeCSV, pods []models.PodCSV) (string, error) {
	var csvContent strings.Builder
	writer := csv.NewWriter(&csvContent)

	// Write nodes section
	csvContent.WriteString("# NODES\n")
	nodesCSV, err := cg.GenerateNodesCSV(nodes)
	if err != nil {
		return "", fmt.Errorf("failed to generate nodes CSV: %v", err)
	}
	csvContent.WriteString(nodesCSV)
	csvContent.WriteString("\n\n")

	// Write pods section
	csvContent.WriteString("# PODS\n")
	podsCSV, err := cg.GeneratePodsCSV(pods)
	if err != nil {
		return "", fmt.Errorf("failed to generate pods CSV: %v", err)
	}
	csvContent.WriteString(podsCSV)

	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", fmt.Errorf("failed to flush CSV writer: %v", err)
	}

	return csvContent.String(), nil
}

// SaveCSVToFile saves CSV content to a file
func (cg *CSVGenerator) SaveCSVToFile(csvContent, filename string) error {
	timestamp := time.Now().Format("20060102_150405")
	fullFilename := fmt.Sprintf("%s_%s.csv", filename, timestamp)

	return writeToFile(fullFilename, csvContent)
}

// writeToFile writes content to a file
func writeToFile(filename, content string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %v", filename, err)
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		return fmt.Errorf("failed to write to file %s: %v", filename, err)
	}

	return nil
}

// getField safely gets a field from a slice, returning empty string if index is out of bounds
func getField(fields []string, index int) string {
	if index < len(fields) {
		return fields[index]
	}
	return ""
}
