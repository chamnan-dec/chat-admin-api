package models

import "time"

type Region struct {
	ID     string `json:"id"`
	Name   string `json:"name" binding:"required"`
	DBName string `json:"db_name" binding:"required"`
}

type Tenant struct {
	ID         string `json:"id"`
	RegionID   string `json:"region_id" binding:"required"`
	AppName    string `json:"app_name" binding:"required"`
	SchemaName string `json:"schema_name" binding:"required"`
}

type TenantAPIKey struct {
	ID        string     `json:"id"`
	TenantID  string     `json:"tenant_id" binding:"required"`
	APIToken  string     `json:"api_token" binding:"required"`
	Enable    bool       `json:"enable"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}
