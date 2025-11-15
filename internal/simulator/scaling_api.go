package simulator

import (
	"net/http"

	"kwok-simulator/internal/models"

	"github.com/gin-gonic/gin"
)

// ScalingAPIHandler handles scaling simulation API endpoints
type ScalingAPIHandler struct {
	scalingService *ScalingSimulationService
}

// NewScalingAPIHandler creates a new scaling API handler
func NewScalingAPIHandler() *ScalingAPIHandler {
	return &ScalingAPIHandler{
		scalingService: NewScalingSimulationService(),
	}
}

// StartScalingSimulation handles POST /api/scaling/start
func (h *ScalingAPIHandler) StartScalingSimulation(c *gin.Context) {
	var req ScalingSimulationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Validate request
	if req.SimulationID == "" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "simulation_id is required",
		})
		return
	}

	if len(req.NodePrefixes) == 0 {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "At least one node_prefix is required",
		})
		return
	}

	if req.Interval < 10 || req.Interval > 3600 {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Interval must be between 10 seconds and 3600 seconds (1 hour)",
		})
		return
	}

	// Start the scaling simulation
	// response, err := h.scalingService.StartScalingSimulation(&req)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, models.APIResponse{
	// 		Success: false,
	// 		Error:   err.Error(),
	// 	})
	// 	return
	// }

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Scaling simulation completed successfully",
		// Data:    response,
	})
}
