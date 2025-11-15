package db

import (
	"time"

	"gorm.io/gorm"
)

// NodePool represents a node pool configuration in the database
type NodePool struct {
	ID           string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name         string         `gorm:"size:255;not null;uniqueIndex" json:"name"`
	NodeYAML     string         `gorm:"type:text;not null" json:"nodeYaml"`
	MinNodeCount int            `gorm:"default:0" json:"minNodeCount"`
	MaxNodeCount int            `gorm:"default:10" json:"maxNodeCount"`
	CurrentNodes int            `gorm:"default:0" json:"currentNodes"`
	Labels       string         `gorm:"type:json" json:"labels"` // JSON object for labels
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}

// Node represents a simulated Kubernetes node in the database
type Node struct {
	ID            string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name          string         `gorm:"size:255;not null;uniqueIndex" json:"name"`
	NodePoolID    string         `gorm:"type:varchar(36);not null;index" json:"nodePoolId"`
	Status        string         `gorm:"size:50;default:'pending'" json:"status"`
	Ready         bool           `gorm:"default:false" json:"ready"`
	Unschedulable bool           `gorm:"default:false" json:"unschedulable"`
	Capacity      string         `gorm:"type:json" json:"capacity"`    // JSON object for resource capacity
	Allocatable   string         `gorm:"type:json" json:"allocatable"` // JSON object for allocatable resources
	Labels        string         `gorm:"type:json" json:"labels"`      // JSON object for labels
	Taints        string         `gorm:"type:json" json:"taints"`      // JSON array for taints
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}

// Pod represents a simulated Kubernetes pod in the database
type Pod struct {
	ID          string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name        string         `gorm:"size:255;not null;index" json:"name"`
	Namespace   string         `gorm:"size:255;not null;index" json:"namespace"`
	NodeID      string         `gorm:"type:varchar(36);index" json:"nodeId,omitempty"`
	NodePoolID  string         `gorm:"type:varchar(36);index" json:"nodePoolId,omitempty"`
	Status      string         `gorm:"size:50;default:'pending'" json:"status"`
	Phase       string         `gorm:"size:50;default:'pending'" json:"phase"`
	Ready       bool           `gorm:"default:false" json:"ready"`
	Containers  string         `gorm:"type:json" json:"containers"`  // JSON array for containers
	Labels      string         `gorm:"type:json" json:"labels"`      // JSON object for labels
	Annotations string         `gorm:"type:json" json:"annotations"` // JSON object for annotations
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}

// Deployment represents a simulated Kubernetes deployment in the database
type Deployment struct {
	ID            string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name          string         `gorm:"size:255;not null;index" json:"name"`
	Namespace     string         `gorm:"size:255;not null;index" json:"namespace"`
	Replicas      int32          `gorm:"default:1" json:"replicas"`
	ReadyReplicas int32          `gorm:"default:0" json:"readyReplicas"`
	Status        string         `gorm:"size:50;default:'pending'" json:"status"`
	Labels        string         `gorm:"type:json" json:"labels"`      // JSON object for labels
	Annotations   string         `gorm:"type:json" json:"annotations"` // JSON object for annotations
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}

// DownscalingEvent represents a GCP downscaling event in the database
type DownscalingEvent struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	Timestamp        time.Time `gorm:"not null;index" json:"timestamp"`
	NodeName         string    `gorm:"size:255;not null;index" json:"nodeName"`
	NodePrefix       string    `gorm:"size:255;not null;index" json:"nodePrefix"`
	Utilization      string    `gorm:"type:text" json:"utilization"`
	PodsToReschedule string    `gorm:"type:json" json:"podsToReschedule"` // JSON array
	Message          string    `gorm:"type:text" json:"message"`
	ProjectID        string    `gorm:"size:255;not null;index" json:"projectId"`
	ClusterName      string    `gorm:"size:255;not null;index" json:"clusterName"`
	Location         string    `gorm:"size:255;not null" json:"location"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

// Simulation represents a simulation run in the database
type Simulation struct {
	ID           string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	SimulationID string         `gorm:"type:varchar(36);not null;uniqueIndex" json:"simulationId"`
	Namespaces   string         `gorm:"type:json" json:"namespaces"` // JSON array of namespaces
	StartTime    string         `gorm:"size:255;not null" json:"startTime"`
	NodePoolID   string         `gorm:"type:varchar(36);not null;index" json:"nodePoolId"`
	NodePrefix   string         `gorm:"size:255;not null;index" json:"nodePrefix"`
	ClusterName  string         `gorm:"size:255;not null;index" json:"clusterName"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}

// Create Simulation
type SimulationStart struct {
	ID                       string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	SimulationID             string         `gorm:"type:varchar(36);not null;uniqueIndex" json:"simulationId"`
	Namespaces               string         `gorm:"type:json" json:"namespaces"` // JSON array of namespaces
	StartTime                string         `gorm:"size:255;not null" json:"startTime"`
	EndTime                  string         `gorm:"size:255;not null" json:"endTime"`
	LocalNodePool            string         `gorm:"type:varchar(36);not null;index" json:"localNodePool"`
	LocalClusterName         string         `gorm:"size:255;not null;index" json:"localClusterName"`
	Cluster                  string         `gorm:"size:255;not null;index" json:"cluster"`
	NodeTaint                string         `gorm:"size:255;not null;index" json:"nodeTaint"`
	NamespaceWithDeployments string         `gorm:"type:json" json:"namespaceWithDeployments"` // JSON array of namespace with deployments
	CreatedAt                time.Time      `json:"createdAt"`
	UpdatedAt                time.Time      `json:"updatedAt"`
	DeletedAt                gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}

// CompletedSimulation represents a completed simulation run with results
type CompletedSimulation struct {
	ID               string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	SimulationID     string         `gorm:"type:varchar(36);not null;index" json:"simulationId"`
	Namespaces       string         `gorm:"type:json" json:"namespaces"` // JSON array of namespaces
	StartTime        string         `gorm:"size:255;not null" json:"startTime"`
	EndTime          string         `gorm:"size:255;not null" json:"endTime"`
	Interval         int            `gorm:"not null" json:"interval"` // in seconds
	NodePoolID       string         `gorm:"type:varchar(36);not null;index" json:"nodePoolId"`
	NodePrefixes     string         `gorm:"type:json" json:"nodePrefixes"` // JSON array of node prefixes
	ClusterName      string         `gorm:"size:255;not null;index" json:"clusterName"`
	CSVData          string         `gorm:"type:text" json:"csvData"` // CSV content as string
	TotalDeployments int            `gorm:"default:0" json:"totalDeployments"`
	TotalIntervals   int            `gorm:"default:0" json:"totalIntervals"`
	Status           string         `gorm:"size:50;default:'completed'" json:"status"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}

// SimulationExecution represents a simulation execution result
type SimulationExecution struct {
	ID                string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	SimulationID      string         `gorm:"type:varchar(36);not null;index" json:"simulationId"`
	ResourceOverrides string         `gorm:"type:json" json:"resourceOverrides"` // JSON object for resource overrides
	CPUHours          float64        `gorm:"type:double" json:"cpuHours"`
	CreatedAt         time.Time      `json:"createdAt"`
	UpdatedAt         time.Time      `json:"updatedAt"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
}
