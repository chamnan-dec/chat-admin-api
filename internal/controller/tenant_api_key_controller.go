package controller

import (
	"context"
	"net/http"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type tenantAPIKeyService interface {
	ListByTenant(ctx context.Context, tenantID string) ([]models.TenantAPIKey, error)
	Create(ctx context.Context, key *models.TenantAPIKey) error
	Delete(ctx context.Context, id string) error
}

type TenantAPIKeyController struct {
	svc tenantAPIKeyService
}

func NewTenantAPIKeyController(svc tenantAPIKeyService) *TenantAPIKeyController {
	return &TenantAPIKeyController{svc: svc}
}

type TenantAPIKeyRequest struct {
	APIToken string `json:"api_token" binding:"required"`
	Enable   *bool  `json:"enable"`
}

func (k TenantAPIKeyRequest) toModel() models.TenantAPIKey {
	enable := true
	if k.Enable != nil {
		enable = *k.Enable
	}
	return models.TenantAPIKey{
		APIToken: k.APIToken,
		Enable:   enable,
	}
}

func (h *TenantAPIKeyController) ListByTenant(c *gin.Context) {
	tenantID := c.Param("tenant_id")
	keys, err := h.svc.ListByTenant(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, keys)
}

func (h *TenantAPIKeyController) Create(c *gin.Context) {
	tenantID := c.Param("tenant_id")
	var input TenantAPIKeyRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key := input.toModel()
	key.TenantID = tenantID
	if err := h.svc.Create(c.Request.Context(), &key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, key)
}

func (h *TenantAPIKeyController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "api key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
