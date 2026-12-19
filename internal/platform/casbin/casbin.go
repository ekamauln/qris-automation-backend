package casbin

import (
	"fmt"
	"log"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
)

const rbacModelText = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && keyMatch2(r.obj, p.obj) && (r.act == p.act || p.act == "*")
`

type Enforcer struct {
	*casbin.Enforcer
}

func NewCasbinEnforcer() (*Enforcer, error) {
	m, err := model.NewModelFromString(rbacModelText)
	if err != nil {
		return nil, fmt.Errorf("failed to load casbin model: %w", err)
	}

	e, err := casbin.NewEnforcer(m)
	if err != nil {
		return nil, fmt.Errorf("failed to create casbin enforcer: %w", err)
	}

	// Setup default RBAC policies
	policies := [][]string{
		// Admin role policies
		{"admin", "/admin/*", "*"},
		{"admin", "/dashboard/*", "*"},
		{"admin", "/api/v1/*", "*"},
		{"admin", "/internal/*", "*"},

		// API Client role policies (Public API for external systems)
		{"api_client", "/api/v1/invoices", "POST"},
		{"api_client", "/api/v1/invoices/*", "GET"},
		{"api_client", "/api/v1/invoices/*/cancel", "POST"},
		{"api_client", "/api/v1/transactions", "GET"},
		{"api_client", "/api/v1/qris", "GET"},

		// Android Device role policies
		{"device", "/internal/devices/refresh", "POST"},
		{"device", "/internal/devices/heartbeat", "POST"},
		{"device", "/internal/devices/config", "GET"},
		{"device", "/internal/devices/revoke", "POST"},
		{"device", "/internal/payment-events", "POST"},

		// Public/Anonymous endpoints
		{"anonymous", "/auth/login", "POST"},
		{"anonymous", "/internal/devices/pair", "POST"},
		{"anonymous", "/docs*", "GET"},
		{"anonymous", "/openapi*", "GET"},
		{"anonymous", "/health", "GET"},
		{"anonymous", "/qris/image/*", "GET"},
	}

	for _, p := range policies {
		if _, err := e.AddPolicy(p); err != nil {
			log.Printf("[Casbin] Failed to add policy %v: %v\n", p, err)
		}
	}

	log.Println("[Casbin] RBAC enforcer initialized successfully")
	return &Enforcer{e}, nil
}
