package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	authModel "qris-automation-backend/internal/modules/auth/model"
	deviceModel "qris-automation-backend/internal/modules/device/model"
	"qris-automation-backend/internal/platform/crypto"
	"qris-automation-backend/internal/platform/jwt"
)

const (
	CtxKeyRole     = "ctx_role"
	CtxKeyUserID   = "ctx_user_id"
	CtxKeyEmail    = "ctx_email"
	CtxKeyDeviceID = "ctx_device_id"
	CtxKeyAPIKeyID = "ctx_api_key_id"
)

func setAuthContext(c *gin.Context, role string, pairs map[string]interface{}) {
	c.Set(CtxKeyRole, role)
	reqCtx := context.WithValue(c.Request.Context(), CtxKeyRole, role)
	for k, v := range pairs {
		c.Set(k, v)
		reqCtx = context.WithValue(reqCtx, k, v)
	}
	c.Request = c.Request.WithContext(reqCtx)
}

func AuthMiddleware(db *gorm.DB, jwtMgr *jwt.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Default to anonymous
		setAuthContext(c, "anonymous", nil)

		// 1. Check Device Token header (X-Device-Token)
		if deviceToken := c.GetHeader("X-Device-Token"); deviceToken != "" {
			tokenHash := crypto.SHA256Hex(deviceToken)
			var device deviceModel.AndroidDevice
			if err := db.Where("device_token_hash = ? AND status = ?", tokenHash, deviceModel.DeviceStatusActive).First(&device).Error; err == nil {
				setAuthContext(c, "device", map[string]interface{}{
					CtxKeyDeviceID: device.ID,
				})
				c.Next()
				return
			}
		}

		// 2. Check API Key header (X-API-Key or Bearer csk_...)
		apiKeyVal := c.GetHeader("X-API-Key")
		authHeader := c.GetHeader("Authorization")
		if apiKeyVal == "" && strings.HasPrefix(authHeader, "Bearer csk_") {
			apiKeyVal = strings.TrimPrefix(authHeader, "Bearer ")
		}

		if apiKeyVal != "" {
			keyHash := crypto.SHA256Hex(apiKeyVal)
			var apiKey authModel.APIKey
			if err := db.Where("key_hash = ? AND is_active = ?", keyHash, true).First(&apiKey).Error; err == nil {
				setAuthContext(c, "api_client", map[string]interface{}{
					CtxKeyAPIKeyID: apiKey.ID,
				})

				// Update last used asynchronously or in place
				now := time.Now().UTC()
				db.Model(&apiKey).Update("last_used_at", &now)

				c.Next()
				return
			}
		}

		// 3. Check JWT Bearer token (Authorization: Bearer <jwt>)
		if strings.HasPrefix(authHeader, "Bearer ") {
			rawToken := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwtMgr.ValidateToken(rawToken)
			if err == nil && claims != nil {
				setAuthContext(c, claims.Role, map[string]interface{}{
					CtxKeyUserID: claims.UserID,
					CtxKeyEmail:  claims.Email,
				})
				c.Next()
				return
			}
		}

		c.Next()
	}
}

func CasbinMiddleware(enforcer casbinEnforcerWrapper) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get(CtxKeyRole)
		role := "anonymous"
		if exists {
			role = roleVal.(string)
		}

		path := c.Request.URL.Path
		method := c.Request.Method

		// Let OPTIONS and docs pass
		if method == http.MethodOptions || strings.HasPrefix(path, "/docs") || strings.HasPrefix(path, "/openapi") {
			c.Next()
			return
		}

		allowed, err := enforcer.Enforce(role, path, method)
		if err != nil || !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "FORBIDDEN",
					"message": "You do not have permission to access this resource",
				},
			})
			return
		}

		c.Next()
	}
}

type casbinEnforcerWrapper interface {
	Enforce(rvals ...interface{}) (bool, error)
}
