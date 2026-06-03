package auth

import (
	"strings"

	"github.com/gin-gonic/gin"

	"point-order/internal/common/response"
	"point-order/pkg/errcode"
	"point-order/pkg/utils"
)

// Middleware 认证中间件
func Middleware(jwtMgr *JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置 traceId
		c.Set("traceId", utils.GenTraceID())

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Fail(c, errcode.ErrUnauthorized)
			c.Abort()
			return
		}

		// Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Fail(c, errcode.ErrAuthTokenInvalid)
			c.Abort()
			return
		}

		claims, err := jwtMgr.ParseToken(parts[1])
		if err != nil {
			response.Fail(c, errcode.ErrAuthTokenInvalid)
			c.Abort()
			return
		}

		// 将 shopID 写入 context
		c.Set("shopId", claims.ShopID)
		c.Set("shopName", claims.ShopName)
		c.Next()
	}
}

// TraceMiddleware 为所有请求设置 traceId
func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("traceId", utils.GenTraceID())
		c.Next()
	}
}

// RecoveryMiddleware 全局 panic 恢复中间件
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		response.ServerError(c)
		c.Abort()
	})
}
