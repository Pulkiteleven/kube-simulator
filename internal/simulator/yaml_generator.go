package simulator

import (
	"fmt"
	"strings"

	"kwok-simulator/internal/models"
)

// YAMLGenerator handles generation of Kubernetes YAML manifests
type YAMLGenerator struct{}

// NewYAMLGenerator creates a new YAML generator instance
func NewYAMLGenerator() *YAMLGenerator {
	return &YAMLGenerator{}
}

// GenerateNodeYAML generates Kubernetes node YAML from the request
func (yg *YAMLGenerator) GenerateNodeYAML(req *models.CreateNodeRequest, nodeID string) string {
	// Set defaults
	capacity := req.Capacity
	if capacity.CPU == "" {
		capacity.CPU = "4"
	}
	if capacity.Memory == "" {
		capacity.Memory = "8Gi"
	}

	allocatable := req.Allocatable
	if allocatable.CPU == "" {
		allocatable.CPU = capacity.CPU
	}
	if allocatable.Memory == "" {
		allocatable.Memory = capacity.Memory
	}

	// Generate labels
	labels := ""
	if len(req.Labels) > 0 {
		var labelPairs []string
		for key, value := range req.Labels {
			// Quote the value to ensure it's treated as a string
			labelPairs = append(labelPairs, fmt.Sprintf("    %s: \"%s\"", key, value))
		}
		labels = "\n" + strings.Join(labelPairs, "\n")
	}

	// Generate taints
	taints := ""
	if len(req.Taints) > 0 {
		var taintPairs []string
		for _, taint := range req.Taints {
			taintYAML := fmt.Sprintf(`  - effect: %s
    key: %s`, taint.Effect, taint.Key)
			if taint.Value != "" {
				taintYAML += fmt.Sprintf(`
    value: %s`, taint.Value)
			}
			taintPairs = append(taintPairs, taintYAML)
		}
		taints = fmt.Sprintf(`
  taints:
%s`, strings.Join(taintPairs, "\n"))
	}

	// Generate unschedulable spec
	unschedulable := ""
	if req.Unschedulable {
		unschedulable = `
  unschedulable: true`
	}

	nodeYAML := fmt.Sprintf(`apiVersion: v1
kind: Node
metadata:
  annotations:
    node.alpha.kubernetes.io/ttl: "0"
    kwok.x-k8s.io/node: fake
    kwok-simulator/node-id: %s
  labels:
    beta.kubernetes.io/arch: amd64
    beta.kubernetes.io/os: linux
    kubernetes.io/arch: amd64
    kubernetes.io/hostname: %s
    kubernetes.io/os: linux
    kubernetes.io/role: agent
    node-role.kubernetes.io/agent: ""
    type: kwok%s
  name: %s
spec:%s
status:
  allocatable:
    cpu: "%s"
    memory: %s
    pods: "110"
  capacity:
    cpu: "%s"
    memory: %s
    pods: "110"
  nodeInfo:
    architecture: amd64
    bootID: ""
    containerRuntimeVersion: ""
    kernelVersion: ""
    kubeProxyVersion: fake
    kubeletVersion: fake
    machineID: ""
    operatingSystem: linux
    osImage: ""
    systemUUID: ""
  phase: Running%s
`, nodeID, req.Name, labels, req.Name, taints, allocatable.CPU, allocatable.Memory, capacity.CPU, capacity.Memory, unschedulable)

	return nodeYAML
}

// GeneratePodYAML generates Kubernetes pod YAML from the request
func (yg *YAMLGenerator) GeneratePodYAML(req *models.CreatePodRequest, podID string) string {
	var containers []string
	for _, container := range req.Containers {
		// Generate resources section
		resources := fmt.Sprintf(`
      resources:
        requests:
          cpu: %s
          memory: %s`, container.Resources.Requests.CPU, container.Resources.Requests.Memory)

		// Add limits if specified
		if container.Resources.Limits.CPU != "" || container.Resources.Limits.Memory != "" {
			resources += fmt.Sprintf(`
        limits:
          cpu: %s
          memory: %s`, container.Resources.Limits.CPU, container.Resources.Limits.Memory)
		}

		containerYAML := fmt.Sprintf(`
    - name: %s
      image: %s%s`, container.Name, container.Image, resources)
		containers = append(containers, containerYAML)
	}

	labels := ""
	if len(req.Labels) > 0 {
		var labelPairs []string
		for key, value := range req.Labels {
			labelPairs = append(labelPairs, fmt.Sprintf("        %s: %s", key, value))
		}
		labels = fmt.Sprintf(`
  labels:`+"\n"+`%s`, strings.Join(labelPairs, "\n"))
	}

	// Generate node selector
	nodeSelector := ""
	if req.NodeSelector != nil && len(req.NodeSelector.MatchLabels) > 0 {
		var selectorPairs []string
		for key, value := range req.NodeSelector.MatchLabels {
			selectorPairs = append(selectorPairs, fmt.Sprintf("      %s: %s", key, value))
		}
		nodeSelector = fmt.Sprintf(`
  nodeSelector:%s`, strings.Join(selectorPairs, "\n"))
	}

	// Generate tolerations
	tolerations := ""
	if len(req.Tolerations) > 0 {
		var tolerationPairs []string
		for _, toleration := range req.Tolerations {
			tolerationYAML := fmt.Sprintf(`  - key: %s
    operator: %s
    effect: %s`, toleration.Key, toleration.Operator, toleration.Effect)
			if toleration.Value != "" {
				tolerationYAML += fmt.Sprintf(`
    value: %s`, toleration.Value)
			}
			if toleration.TolerationSeconds != nil {
				tolerationYAML += fmt.Sprintf(`
    tolerationSeconds: %d`, *toleration.TolerationSeconds)
			}
			tolerationPairs = append(tolerationPairs, tolerationYAML)
		}
		tolerations = fmt.Sprintf(`
  tolerations:`+"\n"+`%s`, strings.Join(tolerationPairs, "\n"))
	}

	// Generate affinity
	affinity := ""
	if req.NodeAffinity != nil || req.PodAffinity != nil || req.PodAntiAffinity != nil {
		affinity = `
  affinity:`

		if req.NodeAffinity != nil {
			affinity += `
    nodeAffinity:`
			if req.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution != nil {
				affinity += `
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:`
				for _, term := range req.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.MatchExpressions {
					affinity += fmt.Sprintf(`
        - matchExpressions:
          - key: %s
            operator: %s
            values: [%s]`, term.Key, term.Operator, strings.Join(term.Values, ", "))
				}
			}
		}

		if req.PodAffinity != nil {
			affinity += `
    podAffinity:`
			// Add pod affinity logic here
		}

		if req.PodAntiAffinity != nil {
			affinity += `
    podAntiAffinity:`
			// Add pod anti-affinity logic here
		}
	}

	podYAML := fmt.Sprintf(`apiVersion: v1
kind: Pod
metadata:
  name: %s
  namespace: %s
  annotations:
    kwok-simulator/pod-id: %s%s
spec:
  containers:%s%s%s%s
  restartPolicy: Always
`, req.Name, req.Namespace, podID, labels, nodeSelector, tolerations, affinity, strings.Join(containers, ""))

	return podYAML
}

// GenerateDeploymentYAML generates Kubernetes deployment YAML from the request
func (yg *YAMLGenerator) GenerateDeploymentYAML(req *models.CreateDeploymentRequest, deploymentID string) string {
	var containers []string
	for _, container := range req.Containers {
		// Generate resources section
		resources := fmt.Sprintf(`
                  resources:
                    requests:
                      cpu: %s
                      memory: %s`, container.Resources.Requests.CPU, container.Resources.Requests.Memory)

		// Add limits if specified
		if container.Resources.Limits.CPU != "" || container.Resources.Limits.Memory != "" {
			resources += fmt.Sprintf(`
                    limits:
                      cpu: %s
                      memory: %s`, container.Resources.Limits.CPU, container.Resources.Limits.Memory)
		}

		containerYAML := fmt.Sprintf(`
                - name: %s
                  image: %s%s`, container.Name, container.Image, resources)
		containers = append(containers, containerYAML)
	}

	// Generate labels for deployment metadata
	deploymentLabels := ""
	if len(req.Labels) > 0 {
		var labelPairs []string
		for key, value := range req.Labels {
			labelPairs = append(labelPairs, fmt.Sprintf("        %s: %s", key, value))
		}
		deploymentLabels = fmt.Sprintf(`
  labels:`+"\n"+`%s`, strings.Join(labelPairs, "\n"))
	}

	// Generate labels for pod template metadata (same as deployment labels plus app label)
	podTemplateLabels := ""
	podTemplateLabelMap := make(map[string]string)
	for key, value := range req.Labels {
		podTemplateLabelMap[key] = value
	}
	podTemplateLabelMap["app"] = req.AppName
	podTemplateLabelMap["version"] = "v1.0"

	if len(podTemplateLabelMap) > 0 {
		var podLabelPairs []string
		for key, value := range podTemplateLabelMap {
			podLabelPairs = append(podLabelPairs, fmt.Sprintf("            %s: %s", key, value))
		}
		podTemplateLabels = fmt.Sprintf(`
        labels:`+"\n"+`%s`, strings.Join(podLabelPairs, "\n"))
	}

	// Generate node selector
	nodeSelector := ""
	if req.NodeSelector != nil && len(req.NodeSelector.MatchLabels) > 0 {
		var selectorPairs []string
		for key, value := range req.NodeSelector.MatchLabels {
			selectorPairs = append(selectorPairs, fmt.Sprintf("          %s: %s", key, value))
		}
		nodeSelector = fmt.Sprintf(`
          nodeSelector:%s`, strings.Join(selectorPairs, "\n"))
	}

	// Generate tolerations
	tolerations := ""
	if len(req.Tolerations) > 0 {
		var tolerationPairs []string
		for _, toleration := range req.Tolerations {
			tolerationYAML := fmt.Sprintf(`          - key: %s
            operator: %s
            effect: %s`, toleration.Key, toleration.Operator, toleration.Effect)
			if toleration.Value != "" {
				tolerationYAML += fmt.Sprintf(`
            value: %s`, toleration.Value)
			}
			if toleration.TolerationSeconds != nil {
				tolerationYAML += fmt.Sprintf(`
            tolerationSeconds: %d`, *toleration.TolerationSeconds)
			}
			tolerationPairs = append(tolerationPairs, tolerationYAML)
		}
		tolerations = fmt.Sprintf(`
          tolerations:`+"\n"+`%s`, strings.Join(tolerationPairs, "\n"))
	}

	// Generate affinity
	affinity := ""
	if req.NodeAffinity != nil || req.PodAffinity != nil || req.PodAntiAffinity != nil {
		affinity = `
          affinity:`

		if req.NodeAffinity != nil {
			affinity += `
            nodeAffinity:`
			if req.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution != nil {
				affinity += `
              requiredDuringSchedulingIgnoredDuringExecution:
                nodeSelectorTerms:`
				for _, term := range req.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.MatchExpressions {
					affinity += fmt.Sprintf(`
                - matchExpressions:
                  - key: %s
                    operator: %s
                    values: [%s]`, term.Key, term.Operator, strings.Join(term.Values, ", "))
				}
			}
		}

		if req.PodAffinity != nil {
			affinity += `
            podAffinity:`
			// Add pod affinity logic here
		}

		if req.PodAntiAffinity != nil {
			affinity += `
            podAntiAffinity:`
			// Add pod anti-affinity logic here
		}
	}

	deploymentYAML := fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: %s
  namespace: %s
  annotations:
    kwok-simulator/deployment-id: %s%s
spec:
  replicas: %d
  selector:
    matchLabels:
      app: %s
  template:
    metadata:
      name: %s%s
    spec:
      containers:%s%s%s%s
      restartPolicy: Always
`, req.Name, req.Namespace, deploymentID, deploymentLabels, req.Replicas, req.AppName, req.PodName, podTemplateLabels, nodeSelector, tolerations, affinity, strings.Join(containers, ""))

	return deploymentYAML
}
