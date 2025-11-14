package controller

import (
	"bytes"
	"encoding/json"
	"github.com/chamnan-dec/chat-admin-api/internal/controller/mocks"
	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTenantAPIKeyController_ListByTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := "tenant-1"
	now := time.Now()

	mockSvc := mocks.NewMocktenantAPIKeyService(t)
	mockSvc.On("ListByTenant", mock.Anything, tenantID).Return([]models.TenantAPIKey{
		{ID: "k1", TenantID: tenantID, APIToken: "abc", Enable: true, CreatedAt: now},
	}, nil)

	ctrl := NewTenantAPIKeyController(mockSvc)

	r := gin.New()
	r.GET("/tenants/:tenant_id/api-keys", ctrl.ListByTenant)

	req, _ := http.NewRequest(http.MethodGet, "/tenants/"+tenantID+"/api-keys", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var got []models.TenantAPIKey
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Len(t, got, 1)
	require.Equal(t, tenantID, got[0].TenantID)
}

func TestTenantAPIKeyController_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := "tenant-1"

	mockSvc := mocks.NewMocktenantAPIKeyService(t)
	mockSvc.
		On("Create", mock.Anything, mock.IsType(&models.TenantAPIKey{})).
		Run(func(args mock.Arguments) {
			key := args.Get(1).(*models.TenantAPIKey)
			key.ID = "k1"
		}).
		Return(nil)

	ctrl := NewTenantAPIKeyController(mockSvc)

	r := gin.New()
	r.POST("/tenants/:tenant_id/api-keys", ctrl.Create)

	body := TenantAPIKeyRequest{
		APIToken: "abc",
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/tenants/"+tenantID+"/api-keys", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var resp models.TenantAPIKey
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, "k1", resp.ID)
	require.Equal(t, tenantID, resp.TenantID)
	require.Equal(t, body.APIToken, resp.APIToken)
}
