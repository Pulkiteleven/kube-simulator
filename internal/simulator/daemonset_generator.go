package simulator

import (
	"crypto/rand"
	"fmt"
	"os"
	"strings"
)

// DaemonSetGenerator handles generation of daemon set pods
type DaemonSetGenerator struct {
	yamlSimplifier *YAMLSimplifier
	kubectlOps     *KubectlOperations
}

// NewDaemonSetGenerator creates a new daemon set generator instance
func NewDaemonSetGenerator(yamlSimplifier *YAMLSimplifier, kubectlOps *KubectlOperations) *DaemonSetGenerator {
	return &DaemonSetGenerator{
		yamlSimplifier: yamlSimplifier,
		kubectlOps:     kubectlOps,
	}
}

// GenerateDaemonSetYAML generates pod YAMLs for all files in the "daemon-set-files" directory
func (dsg *DaemonSetGenerator) GenerateDaemonSetYAML(nodeName string) (string, error) {
	// Helper to generate a random 4-letter string
	generateRandString := func(n int) string {
		const letters = "abcdefghijklmnopqrstuvwxyz"
		b := make([]byte, n)
		for i := range b {
			num := make([]byte, 1)
			_, err := rand.Read(num)
			if err != nil {
				b[i] = letters[0]
				continue
			}
			b[i] = letters[int(num[0])%len(letters)]
		}
		return string(b)
	}

	daemonSetDir := "daemon-set-files"

	entries, err := os.ReadDir(daemonSetDir)
	if err != nil {
		return "", fmt.Errorf("failed to read daemon-set-files directory: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		filePath := fmt.Sprintf("%s/%s", daemonSetDir, entry.Name())
		yamlContentBytes, err := os.ReadFile(filePath)
		yamlContent := string(yamlContentBytes)
		if err != nil {
			fmt.Printf("Warning: failed to read file %s: %v\n", filePath, err)
			continue
		}
		podName := strings.TrimSuffix(entry.Name(), ".yaml") + "-" + generateRandString(4)

		simplifiedYAML, err := dsg.yamlSimplifier.SimplifyPodYAMLforDaemonSet(yamlContent, podName, nodeName)
		if err != nil {
			fmt.Printf("Warning: failed to simplify pod YAML in %s: %v\n", filePath, err)
			continue
		}

		// Ensure output directory exists
		err = dsg.kubectlOps.EnsureDirectoryExists("output/pod-d")
		if err != nil {
			fmt.Printf("Warning: failed to create output directory: %v\n", err)
		}

		yamlFileName := fmt.Sprintf("output/pod-d/%s.yaml", podName)
		err = dsg.kubectlOps.SaveYAMLToFile(simplifiedYAML, yamlFileName)
		if err != nil {
			fmt.Printf("Warning: failed to write pod YAML to file '%s': %v\n", yamlFileName, err)
		} else {
			fmt.Printf("KWOK: pod YAML saved to file '%s'\n", yamlFileName)
		}

		_, err = dsg.kubectlOps.ApplyYAML(simplifiedYAML)
		if err != nil {
			fmt.Printf("Warning: failed to create pod with kubectl: %v, pod: %s", err, podName)
			continue
		}
	}

	// Return a summary string
	return "Generated pod YAMLs:", nil
}
