package controller

import (
	"context"
	"net/http"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type tenantService interface {
	List(ctx context.Context) ([]models.Tenant, error)
	Get(ctx context.Context, id string) (*models.Tenant, error)
	Create(ctx context.Context, t *models.Tenant) error
	Update(ctx context.Context, t *models.Tenant) error
	Delete(ctx context.Context, id string) error
}

type TenantController struct {
	svc tenantService
}

func NewTenantController(svc tenantService) *TenantController {
	return &TenantController{svc: svc}
}

type TenantRequest struct {
	RegionID   string `json:"region_id" binding:"required"`
	AppName    string `json:"app_name" binding:"required"`
	SchemaName string `json:"schema_name" binding:"required"`
}

func (t TenantRequest) toModel() models.Tenant {
	return models.Tenant{
		RegionID:   t.RegionID,
		AppName:    t.AppName,
		SchemaName: t.SchemaName,
	}
}

func (h *TenantController) List(c *gin.Context) {
	tenants, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tenants)
}

func (h *TenantController) Get(c *gin.Context) {
	id := c.Param("tenant_id")
	t, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if t == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *TenantController) Create(c *gin.Context) {
	var input TenantRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t := input.toModel()
	if err := h.svc.Create(c.Request.Context(), &t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *TenantController) Update(c *gin.Context) {
	id := c.Param("tenant_id")
	var input TenantRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t := input.toModel()
	t.ID = id
	if err := h.svc.Update(c.Request.Context(), &t); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *TenantController) Delete(c *gin.Context) {
	id := c.Param("tenant_id")
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
