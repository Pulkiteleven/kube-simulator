package routes

import (
	"kwok-simulator/internal/api"
	"kwok-simulator/internal/simulator"

	"github.com/gin-gonic/gin"
)

// NewRouter creates and configures a new Gin router
func NewRouter() *gin.Engine {
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize dependencies for NodePoolOperations
	kubectlOps := simulator.NewKubectlOperations()
	yamlSimplifier := simulator.NewYAMLSimplifier()
	yamlGenerator := simulator.NewYAMLGenerator()
	daemonSetGen := simulator.NewDaemonSetGenerator(yamlSimplifier, kubectlOps)
	nodeOps := simulator.NewNodeOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen)
	nodePoolOps := simulator.NewNodePoolOperations(yamlGenerator, yamlSimplifier, kubectlOps, daemonSetGen, nodeOps)

	// Initialize API handlers
	apiHandlers := api.NewHandlers(nodePoolOps)

	// Setup routes
	setupRoutes(router, apiHandlers)

	return router
}

// setupRoutes configures all the API routes
func setupRoutes(router *gin.Engine, handlers *api.Handlers) {
	// Health check
	router.GET("/health", handlers.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Cluster management
		clusters := v1.Group("/clusters")
		{
			clusters.POST("", handlers.CreateCluster)
			clusters.GET("", handlers.ListClusters)
			clusters.GET("/current", handlers.GetCurrentCluster)
			clusters.POST("/switch", handlers.SwitchCluster)
			clusters.GET("/:id", handlers.GetCluster)
			clusters.DELETE("/:id", handlers.DeleteCluster)
		}

		// Node pool management
		nodePools := v1.Group("/nodepools")
		{
			nodePools.POST("", handlers.CreateNodePool)
			nodePools.POST("/form", handlers.CreateNodePoolFromForm) // Form API with file uploads
			nodePools.GET("", handlers.ListNodePools)
			// More specific routes must come before parameterized routes
			nodePools.POST("/:id/nodes", handlers.CreateNodeInPool)
			nodePools.GET("/:id", handlers.GetNodePool)
			nodePools.DELETE("/:id", handlers.DeleteNodePool)
		}

		// Deployment management
		deployments := v1.Group("/deployments")
		{
			deployments.POST("", handlers.CreateDeployment)
			deployments.GET("", handlers.ListDeployments)
			deployments.GET("/:id", handlers.GetDeployment)
			deployments.DELETE("/:id", handlers.DeleteDeployment)
		}

		// Pod management
		pods := v1.Group("/pods")
		{
			pods.POST("", handlers.CreatePod)
			pods.GET("", handlers.ListPods)
			pods.GET("/:id", handlers.GetPod)
			pods.DELETE("/:id", handlers.DeletePod)
			pods.GET("/pending", handlers.GetUnscheduledPods)
			pods.POST("/schedule", handlers.SchedulePendingPods)
		}

		// Node management (nodes in current cluster)
		nodes := v1.Group("/nodes")
		{
			nodes.GET("", handlers.ListNodes)
		}
	}
}
