package middleware

import (
	"net/http"
	"strings"

	fromproto "github.com/YakovlevIgA/authService/protos/gen/proto"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
	"google.golang.org/grpc/status"
)

// AuthMiddleware проверяет access token через gRPC-сервис авторизации
func AuthMiddleware(authClient fromproto.AuthServiceClient) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			zlog.Logger.Warn().Msg("Missing Authorization header")
			c.JSON(http.StatusUnauthorized, ginext.H{"error": "missing Authorization header"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			zlog.Logger.Warn().Msg("Invalid Authorization header format")
			c.JSON(http.StatusUnauthorized, ginext.H{"error": "invalid Authorization header format"})
			c.Abort()
			return
		}
		accessToken := parts[1]

		resp, err := authClient.Validate(c.Request.Context(), &fromproto.ValidateRequest{
			AccessToken: accessToken,
		})
		if err != nil {
			st := status.Convert(err)
			zlog.Logger.Error().Str("error", st.Message()).Msg("Auth validation failed")
			c.JSON(http.StatusUnauthorized, ginext.H{"error": st.Message()})
			c.Abort()
			return
		}

		c.Set("userID", resp.UserId)
		c.Set("role", resp.Role)

		zlog.Logger.Info().
			Int64("userID", resp.UserId).
			Str("role", resp.Role).
			Msg("User authenticated successfully")

		c.Next()
	}
}
func RoleMiddleware(allowedRoles ...string) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		roleValue, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, ginext.H{"error": "role not found"})
			c.Abort()
			return
		}

		role, ok := roleValue.(string)
		if !ok {
			c.JSON(http.StatusForbidden, ginext.H{"error": "invalid role type"})
			c.Abort()
			return
		}

		for _, allowed := range allowedRoles {
			if role == allowed {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, ginext.H{"error": "access denied"})
		c.Abort()
	}
}
