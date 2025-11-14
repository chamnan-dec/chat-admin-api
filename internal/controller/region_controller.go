package controller

import (
	"context"
	"net/http"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type RegionService interface {
	List(ctx context.Context) ([]models.Region, error)
	Get(ctx context.Context, id string) (*models.Region, error)
	Create(ctx context.Context, r *models.Region) error
	Update(ctx context.Context, r *models.Region) error
	Delete(ctx context.Context, id string) error
}

type RegionController struct {
	svc RegionService
}

func NewRegionController(svc RegionService) *RegionController {
	return &RegionController{svc: svc}
}

type RegionRequest struct {
	Name   string `json:"name" binding:"required"`
	DBName string `json:"db_name" binding:"required"`
}

func (r RegionRequest) toModel() models.Region {
	return models.Region{
		Name:   r.Name,
		DBName: r.DBName,
	}
}

func (h *RegionController) List(c *gin.Context) {
	regions, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, regions)
}

func (h *RegionController) Get(c *gin.Context) {
	id := c.Param("id")
	region, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if region == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "region not found"})
		return
	}
	c.JSON(http.StatusOK, region)
}

func (h *RegionController) Create(c *gin.Context) {
	var input RegionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	reg := input.toModel()
	if err := h.svc.Create(c.Request.Context(), &reg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, reg)
}

func (h *RegionController) Update(c *gin.Context) {
	id := c.Param("id")
	var input RegionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	reg := input.toModel()
	reg.ID = id
	if err := h.svc.Update(c.Request.Context(), &reg); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "region not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reg)
}

func (h *RegionController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "region not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
