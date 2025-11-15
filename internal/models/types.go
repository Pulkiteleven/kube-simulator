package models

import (
	"time"
)

// Cluster represents a simulated Kubernetes cluster
type Cluster struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Status      string            `json:"status"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

// Node represents a simulated Kubernetes node
type Node struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Status        string            `json:"status"`
	Ready         bool              `json:"ready"`
	Unschedulable bool              `json:"unschedulable"`
	Capacity      ResourceList      `json:"capacity"`
	Allocatable   ResourceList      `json:"allocatable"`
	Labels        map[string]string `json:"labels,omitempty"`
	Taints        []Taint           `json:"taints,omitempty"`
	CreatedAt     time.Time         `json:"createdAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
}

// Pod represents a simulated Kubernetes pod
type Pod struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	NodeID      string            `json:"nodeId,omitempty"`
	Status      string            `json:"status"`
	Phase       string            `json:"phase"`
	Ready       bool              `json:"ready"`
	Containers  []Container       `json:"containers"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
}

// Container represents a container within a pod
type Container struct {
	Name      string             `json:"name"`
	Image     string             `json:"image"`
	Ready     bool               `json:"ready"`
	Resources ContainerResources `json:"resources"`
}

// ContainerResources represents container resource requirements
type ContainerResources struct {
	Requests ResourceList `json:"requests"`
	Limits   ResourceList `json:"limits,omitempty"`
}

// Taint represents a node taint
type Taint struct {
	Key    string `json:"key"`
	Value  string `json:"value,omitempty"`
	Effect string `json:"effect"`
}

// NodeSelector represents node selection criteria
type NodeSelector struct {
	MatchLabels map[string]string `json:"matchLabels,omitempty"`
}

// NodeAffinity represents node affinity rules
type NodeAffinity struct {
	RequiredDuringSchedulingIgnoredDuringExecution  *NodeSelectorTerm         `json:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
	PreferredDuringSchedulingIgnoredDuringExecution []PreferredSchedulingTerm `json:"preferredDuringSchedulingIgnoredDuringExecution,omitempty"`
}

// NodeSelectorTerm represents a node selector term
type NodeSelectorTerm struct {
	MatchExpressions []NodeSelectorRequirement `json:"matchExpressions,omitempty"`
}

// NodeSelectorRequirement represents a node selector requirement
type NodeSelectorRequirement struct {
	Key      string   `json:"key"`
	Operator string   `json:"operator"`
	Values   []string `json:"values,omitempty"`
}

// PreferredSchedulingTerm represents a preferred scheduling term
type PreferredSchedulingTerm struct {
	Weight     int32            `json:"weight"`
	Preference NodeSelectorTerm `json:"preference"`
}

// PodAffinity represents pod affinity rules
type PodAffinity struct {
	RequiredDuringSchedulingIgnoredDuringExecution  []PodAffinityTerm         `json:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
	PreferredDuringSchedulingIgnoredDuringExecution []WeightedPodAffinityTerm `json:"preferredDuringSchedulingIgnoredDuringExecution,omitempty"`
}

// PodAntiAffinity represents pod anti-affinity rules
type PodAntiAffinity struct {
	RequiredDuringSchedulingIgnoredDuringExecution  []PodAffinityTerm         `json:"requiredDuringSchedulingIgnoredDuringExecution,omitempty"`
	PreferredDuringSchedulingIgnoredDuringExecution []WeightedPodAffinityTerm `json:"preferredDuringSchedulingIgnoredDuringExecution,omitempty"`
}

// PodAffinityTerm represents a pod affinity term
type PodAffinityTerm struct {
	LabelSelector *LabelSelector `json:"labelSelector,omitempty"`
	Namespaces    []string       `json:"namespaces,omitempty"`
	TopologyKey   string         `json:"topologyKey"`
}

// WeightedPodAffinityTerm represents a weighted pod affinity term
type WeightedPodAffinityTerm struct {
	Weight          int32           `json:"weight"`
	PodAffinityTerm PodAffinityTerm `json:"podAffinityTerm"`
}

// LabelSelector represents a label selector
type LabelSelector struct {
	MatchLabels      map[string]string          `json:"matchLabels,omitempty"`
	MatchExpressions []LabelSelectorRequirement `json:"matchExpressions,omitempty"`
}

// LabelSelectorRequirement represents a label selector requirement
type LabelSelectorRequirement struct {
	Key      string   `json:"key"`
	Operator string   `json:"operator"`
	Values   []string `json:"values,omitempty"`
}

// Toleration represents a pod toleration
type Toleration struct {
	Key               string `json:"key,omitempty"`
	Operator          string `json:"operator,omitempty"`
	Value             string `json:"value,omitempty"`
	Effect            string `json:"effect,omitempty"`
	TolerationSeconds *int64 `json:"tolerationSeconds,omitempty"`
}

// ResourceList represents resource quantities
type ResourceList struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

// NodeCondition represents a condition of a node
type NodeCondition struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// CreateClusterRequest represents a request to create a cluster
type CreateClusterRequest struct {
	Name        string            `json:"name" binding:"required"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

// CreateNodePoolRequest represents a request to create a node pool
type CreateNodePoolRequest struct {
	Name         string            `json:"name" binding:"required"`
	NodeTaint    NodeTaint         `json:"nodeTaint" binding:"required"`
	NodeYAML     string            `json:"nodeYaml,omitempty"` // Used internally after fetching from API
	MinNodeCount int               `json:"minNodeCount"`
	MaxNodeCount int               `json:"maxNodeCount"`
	Labels       map[string]string `json:"labels,omitempty"`
}

// NodeTaint represents a node taint for querying nodes
type NodeTaint struct {
	Key    string `json:"key" binding:"required"`
	Value  string `json:"value" binding:"required"`
	Effect string `json:"effect" binding:"required"`
}

// CreateNodeRequest represents a request to create a node
type CreateNodeRequest struct {
	Name          string            `json:"name"`                    // Optional, will be auto-generated if not provided
	Capacity      ResourceList      `json:"capacity,omitempty"`     // Optional, will use node pool template
	Allocatable   ResourceList      `json:"allocatable,omitempty"`  // Optional, will use node pool template
	Labels        map[string]string `json:"labels,omitempty"`
	Taints        []Taint           `json:"taints,omitempty"`
	Unschedulable bool              `json:"unschedulable,omitempty"`
	YAML          string            `json:"yaml,omitempty"`       // Optional YAML content
	NodePoolID    string            `json:"nodePoolId,omitempty"` // Optional node pool ID
}

// NodePool represents a node pool configuration
type NodePool struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	NodeYAML     string            `json:"nodeYaml"`
	MinNodeCount int               `json:"minNodeCount"`
	MaxNodeCount int               `json:"maxNodeCount"`
	CurrentNodes int               `json:"currentNodes"`
	Labels       map[string]string `json:"labels,omitempty"`
	CreatedAt    time.Time         `json:"createdAt"`
	UpdatedAt    time.Time         `json:"updatedAt"`
}

// Deployment represents a simulated Kubernetes deployment
type Deployment struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Namespace     string            `json:"namespace"`
	Replicas      int32             `json:"replicas"`
	ReadyReplicas int32             `json:"readyReplicas"`
	Status        string            `json:"status"`
	Labels        map[string]string `json:"labels,omitempty"`
	Annotations   map[string]string `json:"annotations,omitempty"`
	CreatedAt     time.Time         `json:"createdAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
}

// CreatePodRequest represents a request to create a pod
type CreatePodRequest struct {
	Name            string            `json:"name" binding:"required"`
	Namespace       string            `json:"namespace" binding:"required"`
	Containers      []Container       `json:"containers" binding:"required"`
	Labels          map[string]string `json:"labels,omitempty"`
	Annotations     map[string]string `json:"annotations,omitempty"`
	NodeSelector    *NodeSelector     `json:"nodeSelector,omitempty"`
	NodeAffinity    *NodeAffinity     `json:"nodeAffinity,omitempty"`
	PodAffinity     *PodAffinity      `json:"podAffinity,omitempty"`
	PodAntiAffinity *PodAntiAffinity  `json:"podAntiAffinity,omitempty"`
	Tolerations     []Toleration      `json:"tolerations,omitempty"`
	YAML            string            `json:"yaml,omitempty"` // Optional YAML content
}

// CreateDeploymentRequest represents a request to create a deployment
type CreateDeploymentRequest struct {
	Name            string            `json:"name"`            // Required only if YAML is not provided
	Namespace       string            `json:"namespace"`     // Required only if YAML is not provided
	Replicas        int32             `json:"replicas"`        // Required only if YAML is not provided
	AppName         string            `json:"appName"`         // Optional, defaults to Name if not provided
	PodName         string            `json:"podName"`         // Optional, defaults to Name-pod if not provided
	Containers      []Container       `json:"containers"`      // Required only if YAML is not provided
	Labels          map[string]string `json:"labels,omitempty"`
	Annotations     map[string]string `json:"annotations,omitempty"`
	NodeSelector    *NodeSelector     `json:"nodeSelector,omitempty"`
	NodeAffinity    *NodeAffinity     `json:"nodeAffinity,omitempty"`
	PodAffinity     *PodAffinity      `json:"podAffinity,omitempty"`
	PodAntiAffinity *PodAntiAffinity  `json:"podAntiAffinity,omitempty"`
	Tolerations     []Toleration      `json:"tolerations,omitempty"`
	YAML            string            `json:"yaml,omitempty"` // Optional YAML content
}

// SchedulePodRequest represents a request to schedule a pod to a node
type SchedulePodRequest struct {
	PodID  string `json:"podId" binding:"required"`
	NodeID string `json:"nodeId" binding:"required"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ListResponse represents a paginated list response
type ListResponse struct {
	Items      interface{} `json:"items"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	TotalPages int         `json:"totalPages"`
}

// NodeCSV represents a node in CSV format
type NodeCSV struct {
	Name             string `csv:"name"`
	Status           string `csv:"status"`
	Ready            string `csv:"ready"`
	Age              string `csv:"age"`
	Version          string `csv:"version"`
	InternalIP       string `csv:"internal-ip"`
	ExternalIP       string `csv:"external-ip"`
	OSImage          string `csv:"os-image"`
	KernelVersion    string `csv:"kernel-version"`
	ContainerRuntime string `csv:"container-runtime"`
	Architecture     string `csv:"architecture"`
	OperatingSystem  string `csv:"operating-system"`
}

// PodCSV represents a pod in CSV format
type PodCSV struct {
	Name           string `csv:"name"`
	Namespace      string `csv:"namespace"`
	Status         string `csv:"status"`
	Ready          string `csv:"ready"`
	Restarts       string `csv:"restarts"`
	Age            string `csv:"age"`
	IP             string `csv:"ip"`
	Node           string `csv:"node"`
	NominatedNode  string `csv:"nominated-node"`
	ReadinessGates string `csv:"readiness-gates"`
}

// NodesAndPodsCSVResponse represents the CSV export response
type NodesAndPodsCSVResponse struct {
	Nodes []NodeCSV `json:"nodes"`
	Pods  []PodCSV  `json:"pods"`
	CSV   string    `json:"csv"`
}

// DownscalingEvent represents a GCP downscaling event
type DownscalingEvent struct {
	Timestamp        time.Time `json:"timestamp"`
	NodeName         string    `json:"nodeName"`
	NodePrefix       string    `json:"nodePrefix"`
	Utilization      string    `json:"utilization"`
	PodsToReschedule []string  `json:"podsToReschedule"`
	Message          string    `json:"message"`
	ProjectID        string    `json:"projectId"`
	ClusterName      string    `json:"clusterName"`
	Location         string    `json:"location"`
}

// DownscalingEventRequest represents a request to fetch downscaling events
type DownscalingEventRequest struct {
	NodePrefix string `json:"nodePrefix" binding:"required"`
	StartTime  string `json:"startTime" binding:"required"`
	EndTime    string `json:"endTime" binding:"required"`
	ProjectID  string `json:"projectId" binding:"required"`
	AuthToken  string `json:"authToken" binding:"omitempty"`
}

// DownscalingEventResponse represents the response for downscaling events
type DownscalingEventResponse struct {
	Events     []DownscalingEvent `json:"events"`
	TotalCount int                `json:"totalCount"`
	Message    string             `json:"message"`
}

// ResourceRequirements represents CPU and memory requirements
type ResourceRequirements struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

// ResourceConfig represents limits and requests for resources
type ResourceConfig struct {
	Limits   ResourceRequirements `json:"limits"`
	Requests ResourceRequirements `json:"requests"`
}

// StartSimulationRequest represents a request to start a simulation
type StartSimulationRequest struct {
	SimulationID      string                    `json:"simulation_id" binding:"required"`
	ResourceOverrides map[string]ResourceConfig `json:"resource_overrides,omitempty"`
}
