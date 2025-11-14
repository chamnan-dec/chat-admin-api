package httpserver

import (
	"github.com/chamnan-dec/chat-admin-api/internal/controller"
	"github.com/chamnan-dec/chat-admin-api/internal/repository"
	"github.com/chamnan-dec/chat-admin-api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool) *gin.Engine {
	r := gin.Default()

	// repositories
	regionRepo := repository.NewRegionRepository(pool)
	tenantRepo := repository.NewTenantRepository(pool)
	keyRepo := repository.NewTenantAPIKeyRepository(pool)

	// services
	regionSvc := service.NewRegionService(regionRepo)
	tenantSvc := service.NewTenantService(tenantRepo)
	keySvc := service.NewTenantAPIKeyService(keyRepo)

	// controllers
	regionCtrl := controller.NewRegionController(regionSvc)
	tenantCtrl := controller.NewTenantController(tenantSvc)
	keyCtrl := controller.NewTenantAPIKeyController(keySvc)

	api := r.Group("/api")

	// Region routes
	api.GET("/regions", regionCtrl.List)
	api.GET("/regions/:id", regionCtrl.Get)
	api.POST("/regions", regionCtrl.Create)
	api.PUT("/regions/:id", regionCtrl.Update)
	api.DELETE("/regions/:id", regionCtrl.Delete)

	// Tenant routes
	api.GET("/tenants", tenantCtrl.List)
	api.GET("/tenants/:tenant_id", tenantCtrl.Get)
	api.POST("/tenants", tenantCtrl.Create)
	api.PUT("/tenants/:tenant_id", tenantCtrl.Update)
	api.DELETE("/tenants/:tenant_id", tenantCtrl.Delete)

	// Tenant API Keys
	api.GET("/tenants/:tenant_id/api-keys", keyCtrl.ListByTenant)
	api.POST("/tenants/:tenant_id/api-keys", keyCtrl.Create)
	api.DELETE("/tenants/:tenant_id/api-keys/:id", keyCtrl.Delete)

	return r
}
