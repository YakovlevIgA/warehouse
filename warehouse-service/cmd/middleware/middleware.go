package middleware

import (
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
	"time"
)

func LoggingMiddleware() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		start := time.Now()

		method := c.Request.Method
		path := c.Request.URL.Path
		clientIP := c.ClientIP()

		go func() {
			zlog.Logger.Info().
				Str("method", method).
				Str("path", path).
				Str("ip", clientIP).
				Msg("Started request")
		}()

		c.Next()

		status := c.Writer.Status()
		duration := time.Since(start)

		go func() {
			entry := zlog.Logger.Info().
				Str("method", method).
				Str("path", path).
				Str("ip", clientIP).
				Int("status", status).
				Dur("duration", duration)

			if status >= 500 {
				entry.Msg("Request completed with error")
			} else {
				entry.Msg("Completed request")
			}
		}()
	}
}
