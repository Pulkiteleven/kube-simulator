package simulator

import (
	"encoding/json"
	"fmt"
	"kwok-simulator/internal/models"
	"strings"

	"gopkg.in/yaml.v3"
)

// YAMLSimplifier handles simplification of Kubernetes YAML manifests
type YAMLSimplifier struct{}

// NewYAMLSimplifier creates a new YAML simplifier instance
func NewYAMLSimplifier() *YAMLSimplifier {
	return &YAMLSimplifier{}
}

// NodeYAML represents the structure of a Kubernetes node YAML
type NodeYAML struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name   string            `yaml:"name"`
		Labels map[string]string `yaml:"labels,omitempty"`
	} `yaml:"metadata"`
	Spec struct {
		Taints []struct {
			Key    string `yaml:"key"`
			Value  string `yaml:"value,omitempty"`
			Effect string `yaml:"effect"`
		} `yaml:"taints,omitempty"`
		Unschedulable bool `yaml:"unschedulable,omitempty"`
	} `yaml:"spec,omitempty"`
	Status struct {
		Allocatable struct {
			CPU    string `yaml:"cpu"`
			Memory string `yaml:"memory"`
			Pods   string `yaml:"pods"`
		} `yaml:"allocatable"`
		Capacity struct {
			CPU    string `yaml:"cpu"`
			Memory string `yaml:"memory"`
			Pods   string `yaml:"pods"`
		} `yaml:"capacity"`
	} `yaml:"status"`
}

// PodYAML represents the structure of a Kubernetes pod YAML
type PodYAML struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name      string            `yaml:"name"`
		Namespace string            `yaml:"namespace"`
		Labels    map[string]string `yaml:"labels,omitempty"`
	} `yaml:"metadata"`
	Spec struct {
		Containers []struct {
			Name      string `yaml:"name"`
			Image     string `yaml:"image"`
			Resources struct {
				Requests struct {
					CPU    string `yaml:"cpu,omitempty"`
					Memory string `yaml:"memory,omitempty"`
				} `yaml:"requests"`
				Limits struct {
					CPU    string `yaml:"cpu,omitempty"`
					Memory string `yaml:"memory,omitempty"`
				} `yaml:"limits,omitempty"`
			} `yaml:"resources,omitempty"`
		} `yaml:"containers"`
		NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
		Affinity     struct {
			NodeAffinity struct {
				RequiredDuringSchedulingIgnoredDuringExecution struct {
					NodeSelectorTerms []struct {
						MatchExpressions []struct {
							Key      string   `yaml:"key"`
							Operator string   `yaml:"operator"`
							Values   []string `yaml:"values"`
						} `yaml:"matchExpressions,omitempty"`
						MatchFields []struct {
							Key      string   `yaml:"key"`
							Operator string   `yaml:"operator"`
							Values   []string `yaml:"values"`
						} `yaml:"matchFields,omitempty"`
					} `yaml:"nodeSelectorTerms,omitempty"`
				} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
			} `yaml:"nodeAffinity,omitempty"`
		} `yaml:"affinity,omitempty"`
		Tolerations []struct {
			Key               string `yaml:"key,omitempty"`
			Operator          string `yaml:"operator,omitempty"`
			Value             string `yaml:"value,omitempty"`
			Effect            string `yaml:"effect,omitempty"`
			TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
		} `yaml:"tolerations,omitempty"`
	} `yaml:"spec"`
}

// SimplifyNodeYAML extracts only scheduling-relevant fields from a node YAML
func (ys *YAMLSimplifier) SimplifyNodeYAML(yamlContent string, nodeName string) (string, error) {
	var nodeYAML NodeYAML
	if err := yaml.Unmarshal([]byte(yamlContent), &nodeYAML); err != nil {
		return "", fmt.Errorf("failed to parse node YAML: %v", err)
	}

	// Extract only scheduling-relevant information
	simplifiedNode := NodeYAML{
		APIVersion: nodeYAML.APIVersion,
		Kind:       nodeYAML.Kind,
		Metadata: struct {
			Name   string            `yaml:"name"`
			Labels map[string]string `yaml:"labels,omitempty"`
		}{
			Name:   nodeName,
			Labels: nodeYAML.Metadata.Labels,
		},
		Spec: struct {
			Taints []struct {
				Key    string `yaml:"key"`
				Value  string `yaml:"value,omitempty"`
				Effect string `yaml:"effect"`
			} `yaml:"taints,omitempty"`
			Unschedulable bool `yaml:"unschedulable,omitempty"`
		}{
			Taints:        nodeYAML.Spec.Taints,
			Unschedulable: nodeYAML.Spec.Unschedulable,
		},
		Status: struct {
			Allocatable struct {
				CPU    string `yaml:"cpu"`
				Memory string `yaml:"memory"`
				Pods   string `yaml:"pods"`
			} `yaml:"allocatable"`
			Capacity struct {
				CPU    string `yaml:"cpu"`
				Memory string `yaml:"memory"`
				Pods   string `yaml:"pods"`
			} `yaml:"capacity"`
		}{
			Allocatable: nodeYAML.Status.Allocatable,
			Capacity:    nodeYAML.Status.Capacity,
		},
	}

	// Add KWOK-specific annotations and labels for simulation
	simplifiedNode.Metadata.Labels["node.alpha.kubernetes.io/ttl"] = "0"
	simplifiedNode.Metadata.Labels["kwok.x-k8s.io/node"] = "fake"
	simplifiedNode.Metadata.Labels["beta.kubernetes.io/arch"] = "amd64"
	simplifiedNode.Metadata.Labels["beta.kubernetes.io/os"] = "linux"
	simplifiedNode.Metadata.Labels["kubernetes.io/arch"] = "amd64"
	simplifiedNode.Metadata.Labels["kubernetes.io/hostname"] = simplifiedNode.Metadata.Name
	simplifiedNode.Metadata.Labels["kubernetes.io/os"] = "linux"
	simplifiedNode.Metadata.Labels["kubernetes.io/role"] = "agent"
	simplifiedNode.Metadata.Labels["node-role.kubernetes.io/agent"] = ""
	simplifiedNode.Metadata.Labels["type"] = "kwok"

	// Convert back to YAML
	simplifiedYAML, err := yaml.Marshal(simplifiedNode)
	if err != nil {
		return "", fmt.Errorf("failed to marshal simplified node YAML: %v", err)
	}

	return string(simplifiedYAML), nil
}

// SimplifyPodYAML extracts only scheduling-relevant fields from a pod YAML
func (ys *YAMLSimplifier) SimplifyPodYAML(yamlContent string) (string, error) {
	var podYAML PodYAML
	if err := yaml.Unmarshal([]byte(yamlContent), &podYAML); err != nil {
		return "", fmt.Errorf("failed to parse pod YAML: %v", err)
	}

	// Extract only scheduling-relevant information
	simplifiedPod := PodYAML{
		APIVersion: podYAML.APIVersion,
		Kind:       podYAML.Kind,
		Metadata: struct {
			Name      string            `yaml:"name"`
			Namespace string            `yaml:"namespace"`
			Labels    map[string]string `yaml:"labels,omitempty"`
		}{
			Name:      podYAML.Metadata.Name,
			Namespace: "default", // Always use "default" namespace
			Labels:    podYAML.Metadata.Labels,
		},
		Spec: struct {
			Containers []struct {
				Name      string `yaml:"name"`
				Image     string `yaml:"image"`
				Resources struct {
					Requests struct {
						CPU    string `yaml:"cpu,omitempty"`
						Memory string `yaml:"memory,omitempty"`
					} `yaml:"requests"`
					Limits struct {
						CPU    string `yaml:"cpu,omitempty"`
						Memory string `yaml:"memory,omitempty"`
					} `yaml:"limits,omitempty"`
				} `yaml:"resources,omitempty"`
			} `yaml:"containers"`
			NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
			Affinity     struct {
				NodeAffinity struct {
					RequiredDuringSchedulingIgnoredDuringExecution struct {
						NodeSelectorTerms []struct {
							MatchExpressions []struct {
								Key      string   `yaml:"key"`
								Operator string   `yaml:"operator"`
								Values   []string `yaml:"values"`
							} `yaml:"matchExpressions,omitempty"`
							MatchFields []struct {
								Key      string   `yaml:"key"`
								Operator string   `yaml:"operator"`
								Values   []string `yaml:"values"`
							} `yaml:"matchFields,omitempty"`
						} `yaml:"nodeSelectorTerms,omitempty"`
					} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
				} `yaml:"nodeAffinity,omitempty"`
			} `yaml:"affinity,omitempty"`
			Tolerations []struct {
				Key               string `yaml:"key,omitempty"`
				Operator          string `yaml:"operator,omitempty"`
				Value             string `yaml:"value,omitempty"`
				Effect            string `yaml:"effect,omitempty"`
				TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
			} `yaml:"tolerations,omitempty"`
		}{
			Containers:   podYAML.Spec.Containers,
			NodeSelector: podYAML.Spec.NodeSelector,
			Affinity:     podYAML.Spec.Affinity,
			Tolerations:  podYAML.Spec.Tolerations,
		},
	}

	// Set all container images to "test" for simulation
	for i := range simplifiedPod.Spec.Containers {
		simplifiedPod.Spec.Containers[i].Image = "test"
		// Ensure resources are set with defaults if missing
		if simplifiedPod.Spec.Containers[i].Resources.Requests.CPU == "" {
			simplifiedPod.Spec.Containers[i].Resources.Requests.CPU = "100m"
		}
		if simplifiedPod.Spec.Containers[i].Resources.Requests.Memory == "" {
			simplifiedPod.Spec.Containers[i].Resources.Requests.Memory = "128Mi"
		}
	}

	// Convert back to YAML
	simplifiedYAML, err := yaml.Marshal(simplifiedPod)
	if err != nil {
		return "", fmt.Errorf("failed to marshal simplified pod YAML: %v", err)
	}

	return string(simplifiedYAML), nil
}

// SimplifyPodYAMLforDaemonSet extracts only scheduling-relevant fields from a pod YAML for daemon set
func (ys *YAMLSimplifier) SimplifyPodYAMLforDaemonSet(yamlContent string, podName string, nodeName string) (string, error) {
	var podYAML PodYAML
	if err := yaml.Unmarshal([]byte(yamlContent), &podYAML); err != nil {
		return "", fmt.Errorf("failed to parse pod YAML: %v", err)
	}

	// Extract only scheduling-relevant information
	simplifiedPod := PodYAML{
		APIVersion: podYAML.APIVersion,
		Kind:       podYAML.Kind,
		Metadata: struct {
			Name      string            `yaml:"name"`
			Namespace string            `yaml:"namespace"`
			Labels    map[string]string `yaml:"labels,omitempty"`
		}{
			Name:      podName,
			Namespace: "default", // Always use "default" namespace
			Labels:    podYAML.Metadata.Labels,
		},
		Spec: struct {
			Containers []struct {
				Name      string `yaml:"name"`
				Image     string `yaml:"image"`
				Resources struct {
					Requests struct {
						CPU    string `yaml:"cpu,omitempty"`
						Memory string `yaml:"memory,omitempty"`
					} `yaml:"requests"`
					Limits struct {
						CPU    string `yaml:"cpu,omitempty"`
						Memory string `yaml:"memory,omitempty"`
					} `yaml:"limits,omitempty"`
				} `yaml:"resources,omitempty"`
			} `yaml:"containers"`
			NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
			Affinity     struct {
				NodeAffinity struct {
					RequiredDuringSchedulingIgnoredDuringExecution struct {
						NodeSelectorTerms []struct {
							MatchExpressions []struct {
								Key      string   `yaml:"key"`
								Operator string   `yaml:"operator"`
								Values   []string `yaml:"values"`
							} `yaml:"matchExpressions,omitempty"`
							MatchFields []struct {
								Key      string   `yaml:"key"`
								Operator string   `yaml:"operator"`
								Values   []string `yaml:"values"`
							} `yaml:"matchFields,omitempty"`
						} `yaml:"nodeSelectorTerms,omitempty"`
					} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
				} `yaml:"nodeAffinity,omitempty"`
			} `yaml:"affinity,omitempty"`
			Tolerations []struct {
				Key               string `yaml:"key,omitempty"`
				Operator          string `yaml:"operator,omitempty"`
				Value             string `yaml:"value,omitempty"`
				Effect            string `yaml:"effect,omitempty"`
				TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
			} `yaml:"tolerations,omitempty"`
		}{
			Containers:   podYAML.Spec.Containers,
			NodeSelector: podYAML.Spec.NodeSelector,
			Affinity:     podYAML.Spec.Affinity,
			Tolerations:  podYAML.Spec.Tolerations,
		},
	}

	simplifiedPod.Spec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms[0].MatchFields[0].Values = []string{nodeName}

	// Convert back to YAML
	simplifiedYAML, err := yaml.Marshal(simplifiedPod)
	if err != nil {
		return "", fmt.Errorf("failed to marshal simplified pod YAML: %v", err)
	}

	return string(simplifiedYAML), nil
}

// DeploymentYAML represents the structure of a Kubernetes deployment YAML
type DeploymentYAML struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name      string            `yaml:"name"`
		Namespace string            `yaml:"namespace"`
		Labels    map[string]string `yaml:"labels,omitempty"`
	} `yaml:"metadata"`
	Spec struct {
		Replicas int32 `yaml:"replicas"`
		Selector struct {
			MatchLabels map[string]string `yaml:"matchLabels"`
		} `yaml:"selector"`
		Template struct {
			Metadata struct {
				Name   string            `yaml:"name"`
				Labels map[string]string `yaml:"labels,omitempty"`
			} `yaml:"metadata"`
			Spec struct {
				Containers []struct {
					Name      string `yaml:"name"`
					Image     string `yaml:"image"`
					Resources struct {
						Requests struct {
							CPU    string `yaml:"cpu,omitempty"`
							Memory string `yaml:"memory,omitempty"`
						} `yaml:"requests"`
						Limits struct {
							CPU    string `yaml:"cpu,omitempty"`
							Memory string `yaml:"memory,omitempty"`
						} `yaml:"limits,omitempty"`
					} `yaml:"resources,omitempty"`
				} `yaml:"containers"`
				NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
				Affinity     struct {
					NodeAffinity struct {
						RequiredDuringSchedulingIgnoredDuringExecution struct {
							NodeSelectorTerms []struct {
								MatchExpressions []struct {
									Key      string   `yaml:"key"`
									Operator string   `yaml:"operator"`
									Values   []string `yaml:"values"`
								} `yaml:"matchExpressions,omitempty"`
								MatchFields []struct {
									Key      string   `yaml:"key"`
									Operator string   `yaml:"operator"`
									Values   []string `yaml:"values"`
								} `yaml:"matchFields,omitempty"`
							} `yaml:"nodeSelectorTerms,omitempty"`
						} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
					} `yaml:"nodeAffinity,omitempty"`
				} `yaml:"affinity,omitempty"`
				Tolerations []struct {
					Key               string `yaml:"key,omitempty"`
					Operator          string `yaml:"operator,omitempty"`
					Value             string `yaml:"value,omitempty"`
					Effect            string `yaml:"effect,omitempty"`
					TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
				} `yaml:"tolerations,omitempty"`
			} `yaml:"spec"`
		} `yaml:"template"`
	} `yaml:"spec"`
}

// SimplifyDeploymentYAML extracts only scheduling-relevant fields from a deployment YAML
func (ys *YAMLSimplifier) SimplifyDeploymentYAML(yamlContent string, deploymentName string, appName string, podName string, replicas int32) (string, error) {
	var deploymentYAML DeploymentYAML
	if err := yaml.Unmarshal([]byte(yamlContent), &deploymentYAML); err != nil {
		return "", fmt.Errorf("failed to parse deployment YAML: %v", err)
	}

	// Extract only scheduling-relevant information
	simplifiedDeployment := DeploymentYAML{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Metadata: struct {
			Name      string            `yaml:"name"`
			Namespace string            `yaml:"namespace"`
			Labels    map[string]string `yaml:"labels,omitempty"`
		}{
			Name:      deploymentName,
			Namespace: "default", // Always use "default" namespace
			Labels:    deploymentYAML.Metadata.Labels,
		},
		Spec: struct {
			Replicas int32 `yaml:"replicas"`
			Selector struct {
				MatchLabels map[string]string `yaml:"matchLabels"`
			} `yaml:"selector"`
			Template struct {
				Metadata struct {
					Name   string            `yaml:"name"`
					Labels map[string]string `yaml:"labels,omitempty"`
				} `yaml:"metadata"`
				Spec struct {
					Containers []struct {
						Name      string `yaml:"name"`
						Image     string `yaml:"image"`
						Resources struct {
							Requests struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"requests"`
							Limits struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"limits,omitempty"`
						} `yaml:"resources,omitempty"`
					} `yaml:"containers"`
					NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity     struct {
						NodeAffinity struct {
							RequiredDuringSchedulingIgnoredDuringExecution struct {
								NodeSelectorTerms []struct {
									MatchExpressions []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchExpressions,omitempty"`
									MatchFields []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchFields,omitempty"`
								} `yaml:"nodeSelectorTerms,omitempty"`
							} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
						} `yaml:"nodeAffinity,omitempty"`
					} `yaml:"affinity,omitempty"`
					Tolerations []struct {
						Key               string `yaml:"key,omitempty"`
						Operator          string `yaml:"operator,omitempty"`
						Value             string `yaml:"value,omitempty"`
						Effect            string `yaml:"effect,omitempty"`
						TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
					} `yaml:"tolerations,omitempty"`
				} `yaml:"spec"`
			} `yaml:"template"`
		}{
			Replicas: replicas,
			Selector: struct {
				MatchLabels map[string]string `yaml:"matchLabels"`
			}{
				MatchLabels: map[string]string{
					"app": appName,
				},
			},
			Template: struct {
				Metadata struct {
					Name   string            `yaml:"name"`
					Labels map[string]string `yaml:"labels,omitempty"`
				} `yaml:"metadata"`
				Spec struct {
					Containers []struct {
						Name      string `yaml:"name"`
						Image     string `yaml:"image"`
						Resources struct {
							Requests struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"requests"`
							Limits struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"limits,omitempty"`
						} `yaml:"resources,omitempty"`
					} `yaml:"containers"`
					NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity     struct {
						NodeAffinity struct {
							RequiredDuringSchedulingIgnoredDuringExecution struct {
								NodeSelectorTerms []struct {
									MatchExpressions []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchExpressions,omitempty"`
									MatchFields []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchFields,omitempty"`
								} `yaml:"nodeSelectorTerms,omitempty"`
							} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
						} `yaml:"nodeAffinity,omitempty"`
					} `yaml:"affinity,omitempty"`
					Tolerations []struct {
						Key               string `yaml:"key,omitempty"`
						Operator          string `yaml:"operator,omitempty"`
						Value             string `yaml:"value,omitempty"`
						Effect            string `yaml:"effect,omitempty"`
						TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
					} `yaml:"tolerations,omitempty"`
				} `yaml:"spec"`
			}{
				Metadata: struct {
					Name   string            `yaml:"name"`
					Labels map[string]string `yaml:"labels,omitempty"`
				}{
					Name:   podName,
					Labels: deploymentYAML.Spec.Template.Metadata.Labels,
				},
				Spec: struct {
					Containers []struct {
						Name      string `yaml:"name"`
						Image     string `yaml:"image"`
						Resources struct {
							Requests struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"requests"`
							Limits struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"limits,omitempty"`
						} `yaml:"resources,omitempty"`
					} `yaml:"containers"`
					NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity     struct {
						NodeAffinity struct {
							RequiredDuringSchedulingIgnoredDuringExecution struct {
								NodeSelectorTerms []struct {
									MatchExpressions []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchExpressions,omitempty"`
									MatchFields []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchFields,omitempty"`
								} `yaml:"nodeSelectorTerms,omitempty"`
							} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
						} `yaml:"nodeAffinity,omitempty"`
					} `yaml:"affinity,omitempty"`
					Tolerations []struct {
						Key               string `yaml:"key,omitempty"`
						Operator          string `yaml:"operator,omitempty"`
						Value             string `yaml:"value,omitempty"`
						Effect            string `yaml:"effect,omitempty"`
						TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
					} `yaml:"tolerations,omitempty"`
				}{
					Containers:   deploymentYAML.Spec.Template.Spec.Containers,
					NodeSelector: deploymentYAML.Spec.Template.Spec.NodeSelector,
					Affinity:     deploymentYAML.Spec.Template.Spec.Affinity,
					Tolerations:  deploymentYAML.Spec.Template.Spec.Tolerations,
				},
			},
		},
	}

	// Ensure the app label is set for the selector
	simplifiedDeployment.Spec.Selector.MatchLabels["app"] = appName

	// Ensure the pod template has the app label
	if simplifiedDeployment.Spec.Template.Metadata.Labels == nil {
		simplifiedDeployment.Spec.Template.Metadata.Labels = make(map[string]string)
	}
	simplifiedDeployment.Spec.Template.Metadata.Labels["app"] = appName

	// Set all container images to "test" for simulation
	for i := range simplifiedDeployment.Spec.Template.Spec.Containers {
		simplifiedDeployment.Spec.Template.Spec.Containers[i].Image = "test"
		// Ensure resources are set with defaults if missing
		if simplifiedDeployment.Spec.Template.Spec.Containers[i].Resources.Requests.CPU == "" {
			simplifiedDeployment.Spec.Template.Spec.Containers[i].Resources.Requests.CPU = "100m"
		}
		if simplifiedDeployment.Spec.Template.Spec.Containers[i].Resources.Requests.Memory == "" {
			simplifiedDeployment.Spec.Template.Spec.Containers[i].Resources.Requests.Memory = "128Mi"
		}
	}

	// Convert back to YAML
	simplifiedYAML, err := yaml.Marshal(simplifiedDeployment)
	if err != nil {
		return "", fmt.Errorf("failed to marshal simplified deployment YAML: %v", err)
	}

	return string(simplifiedYAML), nil
}

// SimplifyFullDeploymentYAML extracts only scheduling-relevant fields from a full deployment YAML
func (ys *YAMLSimplifier) SimplifyFullDeploymentYAML(yamlContent string, deploymentName string, appName string, podName string, namespace string, replicas int32, resourceConfig *models.ResourceConfig) (string, error) {
	var deploymentYAML DeploymentYAML
	if err := yaml.Unmarshal([]byte(yamlContent), &deploymentYAML); err != nil {
		return "", fmt.Errorf("failed to parse deployment YAML: %v", err)
	}

	containerName := strings.TrimPrefix(namespace, "prd-")
	// Use index-based loop to modify the actual slice elements
	for i := range deploymentYAML.Spec.Template.Spec.Containers {
		if deploymentYAML.Spec.Template.Spec.Containers[i].Name == containerName {
			if resourceConfig != nil {
				deploymentYAML.Spec.Template.Spec.Containers[i].Resources.Requests.CPU = resourceConfig.Requests.CPU
				deploymentYAML.Spec.Template.Spec.Containers[i].Resources.Requests.Memory = resourceConfig.Requests.Memory
				deploymentYAML.Spec.Template.Spec.Containers[i].Resources.Limits.CPU = resourceConfig.Limits.CPU
				deploymentYAML.Spec.Template.Spec.Containers[i].Resources.Limits.Memory = resourceConfig.Limits.Memory
			}
		}
	}

	// Extract only scheduling-relevant information
	simplifiedDeployment := DeploymentYAML{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Metadata: struct {
			Name      string            `yaml:"name"`
			Namespace string            `yaml:"namespace"`
			Labels    map[string]string `yaml:"labels,omitempty"`
		}{
			Name:      deploymentName,
			Namespace: namespace,
			Labels:    deploymentYAML.Metadata.Labels,
		},
		Spec: struct {
			Replicas int32 `yaml:"replicas"`
			Selector struct {
				MatchLabels map[string]string `yaml:"matchLabels"`
			} `yaml:"selector"`
			Template struct {
				Metadata struct {
					Name   string            `yaml:"name"`
					Labels map[string]string `yaml:"labels,omitempty"`
				} `yaml:"metadata"`
				Spec struct {
					Containers []struct {
						Name      string `yaml:"name"`
						Image     string `yaml:"image"`
						Resources struct {
							Requests struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"requests"`
							Limits struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"limits,omitempty"`
						} `yaml:"resources,omitempty"`
					} `yaml:"containers"`
					NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity     struct {
						NodeAffinity struct {
							RequiredDuringSchedulingIgnoredDuringExecution struct {
								NodeSelectorTerms []struct {
									MatchExpressions []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchExpressions,omitempty"`
									MatchFields []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchFields,omitempty"`
								} `yaml:"nodeSelectorTerms,omitempty"`
							} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
						} `yaml:"nodeAffinity,omitempty"`
					} `yaml:"affinity,omitempty"`
					Tolerations []struct {
						Key               string `yaml:"key,omitempty"`
						Operator          string `yaml:"operator,omitempty"`
						Value             string `yaml:"value,omitempty"`
						Effect            string `yaml:"effect,omitempty"`
						TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
					} `yaml:"tolerations,omitempty"`
				} `yaml:"spec"`
			} `yaml:"template"`
		}{
			Replicas: replicas,
			Selector: struct {
				MatchLabels map[string]string `yaml:"matchLabels"`
			}{
				MatchLabels: map[string]string{
					"app": appName,
				},
			},
			Template: struct {
				Metadata struct {
					Name   string            `yaml:"name"`
					Labels map[string]string `yaml:"labels,omitempty"`
				} `yaml:"metadata"`
				Spec struct {
					Containers []struct {
						Name      string `yaml:"name"`
						Image     string `yaml:"image"`
						Resources struct {
							Requests struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"requests"`
							Limits struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"limits,omitempty"`
						} `yaml:"resources,omitempty"`
					} `yaml:"containers"`
					NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity     struct {
						NodeAffinity struct {
							RequiredDuringSchedulingIgnoredDuringExecution struct {
								NodeSelectorTerms []struct {
									MatchExpressions []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchExpressions,omitempty"`
									MatchFields []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchFields,omitempty"`
								} `yaml:"nodeSelectorTerms,omitempty"`
							} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
						} `yaml:"nodeAffinity,omitempty"`
					} `yaml:"affinity,omitempty"`
					Tolerations []struct {
						Key               string `yaml:"key,omitempty"`
						Operator          string `yaml:"operator,omitempty"`
						Value             string `yaml:"value,omitempty"`
						Effect            string `yaml:"effect,omitempty"`
						TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
					} `yaml:"tolerations,omitempty"`
				} `yaml:"spec"`
			}{
				Metadata: struct {
					Name   string            `yaml:"name"`
					Labels map[string]string `yaml:"labels,omitempty"`
				}{
					Name:   podName,
					Labels: deploymentYAML.Spec.Template.Metadata.Labels,
				},
				Spec: struct {
					Containers []struct {
						Name      string `yaml:"name"`
						Image     string `yaml:"image"`
						Resources struct {
							Requests struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"requests"`
							Limits struct {
								CPU    string `yaml:"cpu,omitempty"`
								Memory string `yaml:"memory,omitempty"`
							} `yaml:"limits,omitempty"`
						} `yaml:"resources,omitempty"`
					} `yaml:"containers"`
					NodeSelector map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity     struct {
						NodeAffinity struct {
							RequiredDuringSchedulingIgnoredDuringExecution struct {
								NodeSelectorTerms []struct {
									MatchExpressions []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchExpressions,omitempty"`
									MatchFields []struct {
										Key      string   `yaml:"key"`
										Operator string   `yaml:"operator"`
										Values   []string `yaml:"values"`
									} `yaml:"matchFields,omitempty"`
								} `yaml:"nodeSelectorTerms,omitempty"`
							} `yaml:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
						} `yaml:"nodeAffinity,omitempty"`
					} `yaml:"affinity,omitempty"`
					Tolerations []struct {
						Key               string `yaml:"key,omitempty"`
						Operator          string `yaml:"operator,omitempty"`
						Value             string `yaml:"value,omitempty"`
						Effect            string `yaml:"effect,omitempty"`
						TolerationSeconds *int64 `yaml:"tolerationSeconds,omitempty"`
					} `yaml:"tolerations,omitempty"`
				}{
					Containers:   deploymentYAML.Spec.Template.Spec.Containers,
					NodeSelector: deploymentYAML.Spec.Template.Spec.NodeSelector,
					Affinity:     deploymentYAML.Spec.Template.Spec.Affinity,
					Tolerations:  deploymentYAML.Spec.Template.Spec.Tolerations,
				},
			},
		},
	}

	// Always set container images to "test" and remove other container fields
	// Use index-based loop to modify the actual slice elements
	for i := range simplifiedDeployment.Spec.Template.Spec.Containers {
		simplifiedDeployment.Spec.Template.Spec.Containers[i].Image = "test"
		// Keep only name, image, and resources - other fields are already filtered by struct definition
	}

	// Ensure the app label is set for the selector
	simplifiedDeployment.Spec.Selector.MatchLabels["app"] = appName

	// Ensure the pod template has the app label
	if simplifiedDeployment.Spec.Template.Metadata.Labels == nil {
		simplifiedDeployment.Spec.Template.Metadata.Labels = make(map[string]string)
	}
	simplifiedDeployment.Spec.Template.Metadata.Labels["app"] = appName

	// Convert back to YAML
	simplifiedYAML, err := yaml.Marshal(simplifiedDeployment)
	if err != nil {
		return "", fmt.Errorf("failed to marshal simplified deployment YAML: %v", err)
	}

	return string(simplifiedYAML), nil
}

// DaemonSetYAML represents the structure of a Kubernetes DaemonSet YAML
type DaemonSetYAML struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name              string            `yaml:"name"`
		Namespace         string            `yaml:"namespace"`
		Labels            map[string]string `yaml:"labels,omitempty"`
		Annotations       map[string]string `yaml:"annotations,omitempty"`
		UID               string            `yaml:"uid,omitempty"`
		ResourceVersion   string            `yaml:"resourceVersion,omitempty"`
		Generation        int               `yaml:"generation,omitempty"`
		CreationTimestamp string            `yaml:"creationTimestamp,omitempty"`
	} `yaml:"metadata"`
	Spec struct {
		Selector struct {
			MatchLabels map[string]string `yaml:"matchLabels"`
		} `yaml:"selector"`
		Template struct {
			Metadata struct {
				Labels      map[string]string `yaml:"labels,omitempty"`
				Annotations map[string]string `yaml:"annotations,omitempty"`
			} `yaml:"metadata"`
			Spec struct {
				Containers                    []ContainerSpec   `yaml:"containers"`
				InitContainers                []ContainerSpec   `yaml:"initContainers,omitempty"`
				Volumes                       []VolumeSpec      `yaml:"volumes,omitempty"`
				NodeSelector                  map[string]string `yaml:"nodeSelector,omitempty"`
				Affinity                      interface{}       `yaml:"affinity,omitempty"`
				Tolerations                   []interface{}     `yaml:"tolerations,omitempty"`
				HostNetwork                   bool              `yaml:"hostNetwork,omitempty"`
				DNSPolicy                     string            `yaml:"dnsPolicy,omitempty"`
				RestartPolicy                 string            `yaml:"restartPolicy,omitempty"`
				SecurityContext               interface{}       `yaml:"securityContext,omitempty"`
				PriorityClassName             string            `yaml:"priorityClassName,omitempty"`
				TerminationGracePeriodSeconds *int32            `yaml:"terminationGracePeriodSeconds,omitempty"`
				AutomountServiceAccountToken  *bool             `yaml:"automountServiceAccountToken,omitempty"`
				SchedulerName                 string            `yaml:"schedulerName,omitempty"`
			} `yaml:"spec"`
		} `yaml:"template"`
		UpdateStrategy struct {
			Type          string `yaml:"type,omitempty"`
			RollingUpdate struct {
				MaxUnavailable interface{} `yaml:"maxUnavailable,omitempty"`
				MaxSurge       interface{} `yaml:"maxSurge,omitempty"`
			} `yaml:"rollingUpdate,omitempty"`
		} `yaml:"updateStrategy,omitempty"`
		RevisionHistoryLimit *int32 `yaml:"revisionHistoryLimit,omitempty"`
	} `yaml:"spec"`
	Status interface{} `yaml:"status,omitempty"`
}

// ContainerSpec represents a container specification
type ContainerSpec struct {
	Name                     string            `yaml:"name"`
	Image                    string            `yaml:"image"`
	Command                  []string          `yaml:"command,omitempty"`
	Args                     []string          `yaml:"args,omitempty"`
	Ports                    []PortSpec        `yaml:"ports,omitempty"`
	Env                      []EnvVar          `yaml:"env,omitempty"`
	Resources                interface{}       `yaml:"resources,omitempty"`
	VolumeMounts             []VolumeMountSpec `yaml:"volumeMounts,omitempty"`
	SecurityContext          interface{}       `yaml:"securityContext,omitempty"`
	LivenessProbe            interface{}       `yaml:"livenessProbe,omitempty"`
	ReadinessProbe           interface{}       `yaml:"readinessProbe,omitempty"`
	StartupProbe             interface{}       `yaml:"startupProbe,omitempty"`
	ImagePullPolicy          string            `yaml:"imagePullPolicy,omitempty"`
	TerminationMessagePath   string            `yaml:"terminationMessagePath,omitempty"`
	TerminationMessagePolicy string            `yaml:"terminationMessagePolicy,omitempty"`
}

// PortSpec represents a port specification
type PortSpec struct {
	Name          string `yaml:"name,omitempty"`
	ContainerPort int32  `yaml:"containerPort"`
	HostPort      int32  `yaml:"hostPort,omitempty"`
	Protocol      string `yaml:"protocol,omitempty"`
}

// EnvVar represents an environment variable
type EnvVar struct {
	Name      string      `yaml:"name"`
	Value     string      `yaml:"value,omitempty"`
	ValueFrom interface{} `yaml:"valueFrom,omitempty"`
}

// VolumeMountSpec represents a volume mount specification
type VolumeMountSpec struct {
	Name             string `yaml:"name"`
	MountPath        string `yaml:"mountPath"`
	ReadOnly         bool   `yaml:"readOnly,omitempty"`
	MountPropagation string `yaml:"mountPropagation,omitempty"`
}

// VolumeSpec represents a volume specification
type VolumeSpec struct {
	Name      string      `yaml:"name"`
	HostPath  interface{} `yaml:"hostPath,omitempty"`
	EmptyDir  interface{} `yaml:"emptyDir,omitempty"`
	Secret    interface{} `yaml:"secret,omitempty"`
	ConfigMap interface{} `yaml:"configMap,omitempty"`
	Projected interface{} `yaml:"projected,omitempty"`
}

// SimplifyDaemonSetYAML extracts only scheduling-relevant fields from a DaemonSet YAML
func (ys *YAMLSimplifier) SimplifyDaemonSetYAML(yamlContent string) (string, error) {
	var daemonSetYAML DaemonSetYAML
	if err := yaml.Unmarshal([]byte(yamlContent), &daemonSetYAML); err != nil {
		return "", fmt.Errorf("failed to parse DaemonSet YAML: %v", err)
	}

	// Create a comprehensive simplified DaemonSet that preserves the structure
	simplifiedDaemonSet := DaemonSetYAML{
		APIVersion: "apps/v1",
		Kind:       "DaemonSet",
		Metadata: struct {
			Name              string            `yaml:"name"`
			Namespace         string            `yaml:"namespace"`
			Labels            map[string]string `yaml:"labels,omitempty"`
			Annotations       map[string]string `yaml:"annotations,omitempty"`
			UID               string            `yaml:"uid,omitempty"`
			ResourceVersion   string            `yaml:"resourceVersion,omitempty"`
			Generation        int               `yaml:"generation,omitempty"`
			CreationTimestamp string            `yaml:"creationTimestamp,omitempty"`
		}{
			Name:              daemonSetYAML.Metadata.Name,
			Namespace:         "default", // Always use "default" namespace
			Labels:            daemonSetYAML.Metadata.Labels,
			Annotations:       daemonSetYAML.Metadata.Annotations,
			UID:               "8fe1d238-89d3-4e0d-bc0a-99e62d8f8e04", // Fixed UID
			ResourceVersion:   "23483889",                             // Fixed resource version
			Generation:        1,                                      // Fixed generation
			CreationTimestamp: "2025-09-25T06:49:08Z",                 // Fixed timestamp
		},
		Spec: struct {
			Selector struct {
				MatchLabels map[string]string `yaml:"matchLabels"`
			} `yaml:"selector"`
			Template struct {
				Metadata struct {
					Labels      map[string]string `yaml:"labels,omitempty"`
					Annotations map[string]string `yaml:"annotations,omitempty"`
				} `yaml:"metadata"`
				Spec struct {
					Containers                    []ContainerSpec   `yaml:"containers"`
					InitContainers                []ContainerSpec   `yaml:"initContainers,omitempty"`
					Volumes                       []VolumeSpec      `yaml:"volumes,omitempty"`
					NodeSelector                  map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity                      interface{}       `yaml:"affinity,omitempty"`
					Tolerations                   []interface{}     `yaml:"tolerations,omitempty"`
					HostNetwork                   bool              `yaml:"hostNetwork,omitempty"`
					DNSPolicy                     string            `yaml:"dnsPolicy,omitempty"`
					RestartPolicy                 string            `yaml:"restartPolicy,omitempty"`
					SecurityContext               interface{}       `yaml:"securityContext,omitempty"`
					PriorityClassName             string            `yaml:"priorityClassName,omitempty"`
					TerminationGracePeriodSeconds *int32            `yaml:"terminationGracePeriodSeconds,omitempty"`
					AutomountServiceAccountToken  *bool             `yaml:"automountServiceAccountToken,omitempty"`
					SchedulerName                 string            `yaml:"schedulerName,omitempty"`
				} `yaml:"spec"`
			} `yaml:"template"`
			UpdateStrategy struct {
				Type          string `yaml:"type,omitempty"`
				RollingUpdate struct {
					MaxUnavailable interface{} `yaml:"maxUnavailable,omitempty"`
					MaxSurge       interface{} `yaml:"maxSurge,omitempty"`
				} `yaml:"rollingUpdate,omitempty"`
			} `yaml:"updateStrategy,omitempty"`
			RevisionHistoryLimit *int32 `yaml:"revisionHistoryLimit,omitempty"`
		}{
			Selector: daemonSetYAML.Spec.Selector,
			Template: struct {
				Metadata struct {
					Labels      map[string]string `yaml:"labels,omitempty"`
					Annotations map[string]string `yaml:"annotations,omitempty"`
				} `yaml:"metadata"`
				Spec struct {
					Containers                    []ContainerSpec   `yaml:"containers"`
					InitContainers                []ContainerSpec   `yaml:"initContainers,omitempty"`
					Volumes                       []VolumeSpec      `yaml:"volumes,omitempty"`
					NodeSelector                  map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity                      interface{}       `yaml:"affinity,omitempty"`
					Tolerations                   []interface{}     `yaml:"tolerations,omitempty"`
					HostNetwork                   bool              `yaml:"hostNetwork,omitempty"`
					DNSPolicy                     string            `yaml:"dnsPolicy,omitempty"`
					RestartPolicy                 string            `yaml:"restartPolicy,omitempty"`
					SecurityContext               interface{}       `yaml:"securityContext,omitempty"`
					PriorityClassName             string            `yaml:"priorityClassName,omitempty"`
					TerminationGracePeriodSeconds *int32            `yaml:"terminationGracePeriodSeconds,omitempty"`
					AutomountServiceAccountToken  *bool             `yaml:"automountServiceAccountToken,omitempty"`
					SchedulerName                 string            `yaml:"schedulerName,omitempty"`
				} `yaml:"spec"`
			}{
				Metadata: struct {
					Labels      map[string]string `yaml:"labels,omitempty"`
					Annotations map[string]string `yaml:"annotations,omitempty"`
				}{
					Labels:      daemonSetYAML.Spec.Template.Metadata.Labels,
					Annotations: daemonSetYAML.Spec.Template.Metadata.Annotations,
				},
				Spec: struct {
					Containers                    []ContainerSpec   `yaml:"containers"`
					InitContainers                []ContainerSpec   `yaml:"initContainers,omitempty"`
					Volumes                       []VolumeSpec      `yaml:"volumes,omitempty"`
					NodeSelector                  map[string]string `yaml:"nodeSelector,omitempty"`
					Affinity                      interface{}       `yaml:"affinity,omitempty"`
					Tolerations                   []interface{}     `yaml:"tolerations,omitempty"`
					HostNetwork                   bool              `yaml:"hostNetwork,omitempty"`
					DNSPolicy                     string            `yaml:"dnsPolicy,omitempty"`
					RestartPolicy                 string            `yaml:"restartPolicy,omitempty"`
					SecurityContext               interface{}       `yaml:"securityContext,omitempty"`
					PriorityClassName             string            `yaml:"priorityClassName,omitempty"`
					TerminationGracePeriodSeconds *int32            `yaml:"terminationGracePeriodSeconds,omitempty"`
					AutomountServiceAccountToken  *bool             `yaml:"automountServiceAccountToken,omitempty"`
					SchedulerName                 string            `yaml:"schedulerName,omitempty"`
				}{
					Containers:                    []ContainerSpec{},
					InitContainers:                []ContainerSpec{},
					Volumes:                       []VolumeSpec{},
					NodeSelector:                  daemonSetYAML.Spec.Template.Spec.NodeSelector,
					Affinity:                      daemonSetYAML.Spec.Template.Spec.Affinity,
					Tolerations:                   daemonSetYAML.Spec.Template.Spec.Tolerations,
					HostNetwork:                   daemonSetYAML.Spec.Template.Spec.HostNetwork,
					DNSPolicy:                     daemonSetYAML.Spec.Template.Spec.DNSPolicy,
					RestartPolicy:                 daemonSetYAML.Spec.Template.Spec.RestartPolicy,
					SecurityContext:               daemonSetYAML.Spec.Template.Spec.SecurityContext,
					PriorityClassName:             daemonSetYAML.Spec.Template.Spec.PriorityClassName,
					TerminationGracePeriodSeconds: daemonSetYAML.Spec.Template.Spec.TerminationGracePeriodSeconds,
					AutomountServiceAccountToken:  daemonSetYAML.Spec.Template.Spec.AutomountServiceAccountToken,
					SchedulerName:                 daemonSetYAML.Spec.Template.Spec.SchedulerName,
				},
			},
			UpdateStrategy: struct {
				Type          string `yaml:"type,omitempty"`
				RollingUpdate struct {
					MaxUnavailable interface{} `yaml:"maxUnavailable,omitempty"`
					MaxSurge       interface{} `yaml:"maxSurge,omitempty"`
				} `yaml:"rollingUpdate,omitempty"`
			}{
				Type: daemonSetYAML.Spec.UpdateStrategy.Type,
				RollingUpdate: struct {
					MaxUnavailable interface{} `yaml:"maxUnavailable,omitempty"`
					MaxSurge       interface{} `yaml:"maxSurge,omitempty"`
				}{
					MaxUnavailable: daemonSetYAML.Spec.UpdateStrategy.RollingUpdate.MaxUnavailable,
					MaxSurge:       daemonSetYAML.Spec.UpdateStrategy.RollingUpdate.MaxSurge,
				},
			},
			RevisionHistoryLimit: daemonSetYAML.Spec.RevisionHistoryLimit,
		},
		Status: map[string]interface{}{
			"currentNumberScheduled": 1234,
			"desiredNumberScheduled": 1234,
			"numberAvailable":        1234,
			"numberMisscheduled":     0,
			"numberReady":            1234,
			"observedGeneration":     26,
			"updatedNumberScheduled": 1234,
		},
	}

	// Process containers and set image to "test"
	for _, container := range daemonSetYAML.Spec.Template.Spec.Containers {
		simplifiedContainer := ContainerSpec{
			Name:                     container.Name,
			Image:                    "test", // Always use "test" image
			Command:                  container.Command,
			Args:                     container.Args,
			Ports:                    container.Ports,
			Env:                      container.Env,
			Resources:                container.Resources,
			VolumeMounts:             container.VolumeMounts,
			SecurityContext:          container.SecurityContext,
			LivenessProbe:            container.LivenessProbe,
			ReadinessProbe:           container.ReadinessProbe,
			StartupProbe:             container.StartupProbe,
			ImagePullPolicy:          container.ImagePullPolicy,
			TerminationMessagePath:   container.TerminationMessagePath,
			TerminationMessagePolicy: container.TerminationMessagePolicy,
		}
		simplifiedDaemonSet.Spec.Template.Spec.Containers = append(simplifiedDaemonSet.Spec.Template.Spec.Containers, simplifiedContainer)
	}

	// Process init containers and set image to "test"
	for _, container := range daemonSetYAML.Spec.Template.Spec.InitContainers {
		simplifiedContainer := ContainerSpec{
			Name:                     container.Name,
			Image:                    "test", // Always use "test" image
			Command:                  container.Command,
			Args:                     container.Args,
			Ports:                    container.Ports,
			Env:                      container.Env,
			Resources:                container.Resources,
			VolumeMounts:             container.VolumeMounts,
			SecurityContext:          container.SecurityContext,
			LivenessProbe:            container.LivenessProbe,
			ReadinessProbe:           container.ReadinessProbe,
			StartupProbe:             container.StartupProbe,
			ImagePullPolicy:          container.ImagePullPolicy,
			TerminationMessagePath:   container.TerminationMessagePath,
			TerminationMessagePolicy: container.TerminationMessagePolicy,
		}
		simplifiedDaemonSet.Spec.Template.Spec.InitContainers = append(simplifiedDaemonSet.Spec.Template.Spec.InitContainers, simplifiedContainer)
	}

	// Process volumes
	for _, volume := range daemonSetYAML.Spec.Template.Spec.Volumes {
		simplifiedVolume := VolumeSpec{
			Name:      volume.Name,
			HostPath:  volume.HostPath,
			EmptyDir:  volume.EmptyDir,
			Secret:    volume.Secret,
			ConfigMap: volume.ConfigMap,
			Projected: volume.Projected,
		}
		simplifiedDaemonSet.Spec.Template.Spec.Volumes = append(simplifiedDaemonSet.Spec.Template.Spec.Volumes, simplifiedVolume)
	}

	// Convert back to YAML
	simplifiedYAML, err := yaml.Marshal(simplifiedDaemonSet)
	if err != nil {
		return "", fmt.Errorf("failed to marshal simplified DaemonSet YAML: %v", err)
	}

	return string(simplifiedYAML), nil
}

// ConvertYAMLToJSON converts YAML content to JSON
func (ys *YAMLSimplifier) ConvertYAMLToJSON(yamlContent []byte) ([]byte, error) {
	var data interface{}

	// Parse YAML
	if err := yaml.Unmarshal(yamlContent, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %v", err)
	}

	// Convert to JSON
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal to JSON: %v", err)
	}

	return jsonBytes, nil
}
