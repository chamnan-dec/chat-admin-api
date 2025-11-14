# Chat Admin API

## Run

```bash
export POSTGRES_DSN="postgres://user:pass@localhost:5432/chat_admin?sslmode=disable"

go mod tidy
go run ./cmd/api
```

API base path: `/api`
- `GET /api/regions`
- `GET /api/regions/:id`
- `POST /api/regions`
- `PUT /api/regions/:id`
- `DELETE /api/regions/:id`

- `GET /api/tenants`
- `GET /api/tenants/:id`
- `POST /api/tenants`
- `PUT /api/tenants/:id`
- `DELETE /api/tenants/:id`

- `GET /api/tenants/:tenant_id/api-keys`
- `POST /api/tenants/:tenant_id/api-keys`
- `DELETE /api/tenants/:tenant_id/api-keys/:id`
```
