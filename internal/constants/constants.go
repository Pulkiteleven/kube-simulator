package constants

// HTTP Status Codes
const (
	StatusOK                  = 200
	StatusBadRequest          = 400
	StatusInternalServerError = 500
)

// API Response Messages
const (
	SuccessMessage = "Operation completed successfully"
	ErrorMessage   = "An error occurred"
)

// Time Constants
const (
	DefaultTimeoutSeconds = 30
	ISTOffsetHours        = 5
	ISTOffsetMinutes      = 30
)

// Date and Time Formats
const (
	DateFormat     = "2006-01-02"
	RFC3339Format  = "2006-01-02T15:04:05Z07:00"
	TimeFormat     = "15:04:05"
	DateTimeFormat = "2006-01-02 15:04:05"
)

// Victoria Metrics Query Constants
const (
	DefaultQueryStep = "1m"
	QueryTimeout     = 30
)

// Node Pool Constants
const (
	DefaultMinNodeCount = 0
	DefaultMaxNodeCount = 10
	NodePoolPrefix      = "np-"
	NodePrefix          = "node-"
)

// File System Constants
const (
	OutputDir        = "output"
	NodePoolDir      = "output/nodepool"
	NodeDir          = "output/node"
	PodDir           = "output/pod"
	DaemonSetDir     = "daemon-set-files"
	ConfigDir        = "config"
	NodesSubDir      = "nodes"
	DaemonSetsSubDir = "daemonsets"
	PodsSubDir       = "pods"
	ConfigSubDir     = "config"
)

// File Extensions
const (
	YAMLExtension = ".yaml"
	JSONExtension = ".json"
)

// Kubernetes Resource Types
const (
	DaemonSetResource  = "DaemonSet"
	DeploymentResource = "Deployment"
	PodResource        = "Pod"
	NodeResource       = "Node"
)

// Query Templates
const (
	NodeInfoQueryTemplate = `sum by (node)(kube_node_info{node=~"%s.*"})`
	PodInfoQueryTemplate  = `(kube_pod_info{node=~"%s"})`
)

// Random String Generation
const (
	RandomStringLetters = "abcdefghijklmnopqrstuvwxyz"
	DefaultRandomLength = 5
)

// Environment Variables
const (
	PortEnvVar             = "PORT"
	EnvironmentEnvVar      = "ENVIRONMENT"
	LogLevelEnvVar         = "LOG_LEVEL"
	K8SAPIURLEnvVar        = "K8S_API_URL"
	K8SAuthorizationEnvVar = "K8S_AUTHORIZATION_TOKEN"
)

// Default Values
const (
	DefaultPort        = "8080"
	DefaultEnvironment = "development"
	DefaultLogLevel    = "info"
)

// IST Location
const (
	ISTLocationName = "IST"
)

// API Endpoints
const (
	BeginSimulationEndpoint = "/api/v1/simulation/begin"
	HealthCheckEndpoint     = "/health"
)

// Error Messages
const (
	InvalidDateFormatError = "Invalid date format. Expected YYYY-MM-DD"
	QueryExecutionError    = "Failed to execute query"
	NodePoolNotFoundError  = "Node pool not found"
	NodePoolMaxNodesError  = "Node pool has reached maximum node count"
	DirectoryCreationError = "Failed to create directory"
	FileCopyError          = "Failed to copy file"
	ConfigSaveError        = "Failed to save configuration"
)

// Success Messages
const (
	NodePoolCreatedMessage   = "Node pool created successfully"
	NodeCreatedMessage       = "Node created successfully"
	SimulationStartedMessage = "Simulation started successfully"
)

// Log Messages
const (
	KWOKPrefix = "KWOK:"
	InfoLevel  = "info"
	ErrorLevel = "error"
	WarnLevel  = "warn"
	DebugLevel = "debug"
)




