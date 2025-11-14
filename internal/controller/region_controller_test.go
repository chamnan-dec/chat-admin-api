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

func TestRegionController_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := mocks.NewMockRegionService(t)
	mockSvc.On("List", mock.Anything).Return([]models.Region{
		{ID: "1", Name: "ap-southeast-1", DBName: "db1"},
	}, nil)

	ctrl := NewRegionController(mockSvc)

	r := gin.New()
	r.GET("/regions", ctrl.List)

	req, _ := http.NewRequest(http.MethodGet, "/regions", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var got []models.Region
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Len(t, got, 1)
	require.Equal(t, "ap-southeast-1", got[0].Name)
}

func TestRegionController_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := mocks.NewMockRegionService(t)
	mockSvc.
		On("Create", mock.Anything, mock.IsType(&models.Region{})).
		Run(func(args mock.Arguments) {
			r := args.Get(1).(*models.Region)
			r.ID = "new-id"
		}).
		Return(nil)

	ctrl := NewRegionController(mockSvc)

	r := gin.New()
	r.POST("/regions", ctrl.Create)

	body := RegionRequest{
		Name:   "ap-southeast-1",
		DBName: "db1",
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/regions", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var resp models.Region
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, "new-id", resp.ID)
	require.Equal(t, body.Name, resp.Name)
}
