package controller

import (
	"bytes"
	"encoding/json"
	"github.com/chamnan-dec/chat-admin-api/internal/controller/mocks"
	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTenantController_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := mocks.NewMocktenantService(t)
	mockSvc.On("List", mock.Anything).Return([]models.Tenant{
		{ID: "t1", RegionID: "r1", AppName: "app-a", SchemaName: "tenant_a"},
	}, nil)

	ctrl := NewTenantController(mockSvc)

	r := gin.New()
	r.GET("/tenants", ctrl.List)

	req, _ := http.NewRequest(http.MethodGet, "/tenants", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var got []models.Tenant
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Len(t, got, 1)
	require.Equal(t, "app-a", got[0].AppName)
}

func TestTenantController_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := mocks.NewMocktenantService(t)
	mockSvc.
		On("Create", mock.Anything, mock.IsType(&models.Tenant{})).
		Run(func(args mock.Arguments) {
			tn := args.Get(1).(*models.Tenant)
			tn.ID = "t1"
		}).
		Return(nil)

	ctrl := NewTenantController(mockSvc)

	r := gin.New()
	r.POST("/tenants", ctrl.Create)

	body := TenantRequest{
		RegionID:   "r1",
		AppName:    "app-a",
		SchemaName: "tenant_a",
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/tenants", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var resp models.Tenant
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, "t1", resp.ID)
	require.Equal(t, body.AppName, resp.AppName)
}
