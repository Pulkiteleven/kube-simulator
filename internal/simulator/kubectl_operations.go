package simulator

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// KubectlOperations handles kubectl command execution and operations
type KubectlOperations struct{}

// NewKubectlOperations creates a new kubectl operations instance
func NewKubectlOperations() *KubectlOperations {
	return &KubectlOperations{}
}

// ExecuteCommand executes a shell command and returns the output
func (ko *KubectlOperations) ExecuteCommand(command string, args ...string) (string, error) {
	cmd := exec.Command(command, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// ExecuteStreamingCommand executes a shell command and returns a pipe for streaming output
func (ko *KubectlOperations) ExecuteStreamingCommand(command string, args ...string) (*exec.Cmd, io.ReadCloser, error) {
	cmd := exec.Command(command, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create stdout pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		stdout.Close()
		return nil, nil, fmt.Errorf("failed to start command: %v", err)
	}

	return cmd, stdout, nil
}

// TestKubectlWatch tests if kubectl watch commands work properly
func (ko *KubectlOperations) TestKubectlWatch() error {
	fmt.Printf("KWOK: Testing kubectl watch command\n")

	// Test a simple kubectl get pods command first
	args := []string{"get", "pods", "-o", "json"}
	output, err := ko.ExecuteCommand("kubectl", args...)
	if err != nil {
		return fmt.Errorf("kubectl get pods failed: %v, output: %s", err, output)
	}

	fmt.Printf("KWOK: kubectl get pods works, output length: %d\n", len(output))

	// Test streaming command
	cmd, stdout, err := ko.ExecuteStreamingCommand("kubectl", "get", "pods", "--watch", "-o", "json")
	if err != nil {
		return fmt.Errorf("kubectl watch failed: %v", err)
	}

	// Read a few lines to test
	decoder := json.NewDecoder(stdout)
	var testEvent struct {
		Type   string `json:"type"`
		Object struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
		} `json:"object"`
	}

	// Try to decode one event with timeout
	go func() {
		time.Sleep(2 * time.Second)
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	}()

	if err := decoder.Decode(&testEvent); err != nil {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		return fmt.Errorf("failed to decode watch event: %v", err)
	}

	if cmd.Process != nil {
		cmd.Process.Kill()
	}

	fmt.Printf("KWOK: kubectl watch test successful, received event type: %s\n", testEvent.Type)
	return nil
}

func (ko *KubectlOperations) ChangeContext(clusterName string) (string, error) {
	return ko.ExecuteCommand("kubectl", "config", "use-context", clusterName)
}

// GetCurrentContext returns the current kubectl context
func (ko *KubectlOperations) GetCurrentContext() (string, error) {
	output, err := ko.ExecuteCommand("kubectl", "config", "current-context")
	if err != nil {
		return "", fmt.Errorf("failed to get current context: %v, output: %s", err, output)
	}
	return strings.TrimSpace(output), nil
}

// ApplyYAML applies YAML content using kubectl
func (ko *KubectlOperations) ApplyYAML(yamlContent string) (string, error) {
	fmt.Printf("KWOK: ApplyYAML called, YAML length: %d\n", len(yamlContent))
	fmt.Printf("KWOK: YAML content:\n%s\n", yamlContent)
	
	cmd := exec.Command("kubectl", "apply", "-f", "-")
	cmd.Stdin = strings.NewReader(yamlContent)
	outputBytes, err := cmd.CombinedOutput()
	
	fmt.Printf("KWOK: kubectl apply output: %s\n", string(outputBytes))
	if err != nil {
		fmt.Printf("KWOK: kubectl apply error: %v\n", err)
		return "", fmt.Errorf("failed to apply YAML with kubectl: %v, output: %s", err, string(outputBytes))
	}
	fmt.Printf("KWOK: kubectl apply succeeded\n")
	return string(outputBytes), nil
}

// DeleteResource deletes a Kubernetes resource using kubectl
func (ko *KubectlOperations) DeleteResource(resourceType, resourceName string, namespace ...string) (string, error) {
	args := []string{"delete", resourceType, resourceName}
	if len(namespace) > 0 && namespace[0] != "" {
		args = append(args, "-n", namespace[0])
	}
	return ko.ExecuteCommand("kubectl", args...)
}

// PatchResource patches a Kubernetes resource using kubectl
func (ko *KubectlOperations) PatchResource(resourceType, resourceName, patch string, namespace ...string) (string, error) {
	args := []string{"patch", resourceType, resourceName, "--type", "merge", "-p", patch}
	if len(namespace) > 0 && namespace[0] != "" {
		args = append(args, "-n", namespace[0])
	}
	return ko.ExecuteCommand("kubectl", args...)
}

// SaveYAMLToFile saves YAML content to a file
func (ko *KubectlOperations) SaveYAMLToFile(yamlContent, filePath string) error {
	err := os.WriteFile(filePath, []byte(yamlContent), 0644)
	if err != nil {
		return fmt.Errorf("failed to write YAML to file '%s': %v", filePath, err)
	}
	return nil
}

// ScaleResource scales a Kubernetes resource using kubectl
func (ko *KubectlOperations) ScaleResource(resourceType, resourceName string, replicas int, namespace ...string) (string, error) {
	args := []string{"scale", resourceType, resourceName, "--replicas", fmt.Sprintf("%d", replicas)}
	if len(namespace) > 0 && namespace[0] != "" {
		args = append(args, "-n", namespace[0])
	}
	return ko.ExecuteCommand("kubectl", args...)
}

// EnsureDirectoryExists ensures that the directory exists
func (ko *KubectlOperations) EnsureDirectoryExists(dirPath string) error {
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		err := os.MkdirAll(dirPath, 0755)
		if err != nil {
			return fmt.Errorf("failed to create directory '%s': %v", dirPath, err)
		}
	}
	return nil
}

// GetDeploymentsStatus gets the status of all deployments in a namespace
func (ko *KubectlOperations) GetDeploymentsStatus(namespace ...string) (string, error) {
	args := []string{"get", "deployments", "-o", "wide"}
	if len(namespace) > 0 && namespace[0] != "" {
		args = append(args, "-n", namespace[0])
	}
	return ko.ExecuteCommand("kubectl", args...)
}

// GetPendingDeployments gets deployments that are in pending state
func (ko *KubectlOperations) GetPendingDeployments(namespace ...string) (string, error) {
	args := []string{"get", "pods", "--field-selector", "status.phase=Pending", "-o", "wide"}
	if len(namespace) > 0 && namespace[0] != "" {
		args = append(args, "-n", namespace[0])
	}
	fmt.Println("args", args)
	return ko.ExecuteCommand("kubectl", args...)
}

// GetDeploymentReplicas gets the current replica count of a deployment
func (ko *KubectlOperations) GetDeploymentReplicas(deploymentName, namespace string) (int32, error) {
	// Get deployment information in JSON format
	args := []string{"get", "deployment", deploymentName, "-o", "json", "-n", namespace}
	output, err := ko.ExecuteCommand("kubectl", args...)
	if err != nil {
		return 0, fmt.Errorf("failed to get deployment %s: %v, output: %s", deploymentName, err, output)
	}

	// Parse the JSON output to extract replica count
	var deployment map[string]interface{}
	if err := json.Unmarshal([]byte(output), &deployment); err != nil {
		return 0, fmt.Errorf("failed to parse deployment JSON: %v", err)
	}

	// Navigate to spec.replicas
	spec, ok := deployment["spec"].(map[string]interface{})
	if !ok {
		return 0, fmt.Errorf("deployment spec not found")
	}

	replicas, ok := spec["replicas"]
	if !ok {
		return 0, fmt.Errorf("replicas field not found in deployment spec")
	}

	// Convert to int32
	var replicaCount int32
	switch v := replicas.(type) {
	case float64:
		replicaCount = int32(v)
	case int:
		replicaCount = int32(v)
	case int32:
		replicaCount = v
	case int64:
		replicaCount = int32(v)
	case string:
		// Try to parse string representation
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil {
			return 0, fmt.Errorf("failed to parse replicas as integer: %v", err)
		}
		replicaCount = int32(parsed)
	default:
		return 0, fmt.Errorf("unexpected type for replicas field: %T", replicas)
	}

	return replicaCount, nil
}

// GetNodesData gets all nodes data using kubectl
func (ko *KubectlOperations) GetNodesData() (string, error) {
	args := []string{"get", "nodes", "-o", "wide"}
	return ko.ExecuteCommand("kubectl", args...)
}

// GetPodsData gets all pods data using kubectl
func (ko *KubectlOperations) GetPodsData() (string, error) {
	args := []string{"get", "pods", "-o", "wide", "--all-namespaces"}
	return ko.ExecuteCommand("kubectl", args...)
}

// GetNodesDataWithNamespace gets nodes data for a specific namespace
func (ko *KubectlOperations) GetNodesDataWithNamespace(namespace string) (string, error) {
	args := []string{"get", "nodes", "-o", "wide", "-n", namespace}
	return ko.ExecuteCommand("kubectl", args...)
}

// GetPodsDataWithNamespace gets pods data for a specific namespace
func (ko *KubectlOperations) GetPodsDataWithNamespace(namespace string) (string, error) {
	args := []string{"get", "pods", "-o", "wide", "-n", namespace}
	return ko.ExecuteCommand("kubectl", args...)
}

// CheckNodeExists checks if a specific node exists in the cluster
func (ko *KubectlOperations) CheckNodeExists(nodeName string) (bool, error) {
	args := []string{"get", "node", nodeName, "-o", "json"}
	_, err := ko.ExecuteCommand("kubectl", args...)
	if err != nil {
		// If the command fails, the node doesn't exist
		return false, nil
	}
	return true, nil
}
