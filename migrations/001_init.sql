
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS region (
    id      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name    VARCHAR(100) NOT NULL,
    db_name VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS tenant (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    region_id   UUID NOT NULL REFERENCES region(id) ON DELETE CASCADE,
    app_name    VARCHAR(100) NOT NULL,
    schema_name VARCHAR(100) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tenant_app_name ON tenant(app_name);

CREATE TABLE IF NOT EXISTS tenant_api_key (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id  UUID NOT NULL REFERENCES tenant(id) ON DELETE CASCADE,
    api_token  TEXT NOT NULL,
    enable     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ,
    UNIQUE (tenant_id, api_token)
);

CREATE INDEX IF NOT EXISTS idx_tenant_api_key_tenant_id   ON tenant_api_key(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_api_key_api_token   ON tenant_api_key(api_token);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tenant_api_key_unique_token
    ON tenant_api_key(api_token);
