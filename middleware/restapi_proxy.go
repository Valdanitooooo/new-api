package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// RestAPIProxyHandler is the callback function type for REST API proxying.
// It receives the gin context and the model name extracted from the URL path.
type RestAPIProxyHandler func(c *gin.Context, modelName ...string)

// RestAPIProxyMiddleware intercepts unmatched requests and tries to proxy them
// to REST API channels. The first path segment is used as the model name for
// channel selection.
//
// This middleware is added to the global chain AFTER relay routes but BEFORE
// the web router. It skips known API paths and requests without an Authorization
// header (which are frontend requests).
func RestAPIProxyMiddleware(handler RestAPIProxyHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Skip known API prefixes that are handled by other routes
		knownPrefixes := []string{"/v1/", "/v1beta/", "/mj/", "/suno/", "/pg/", "/api/", "/assets/", "/oauth/"}
		for _, prefix := range knownPrefixes {
			if strings.HasPrefix(path, prefix) {
				c.Next()
				return
			}
		}

		// Skip single-segment paths (e.g., "/", "/login", "/admin")
		// These are frontend SPA routes
		parts := strings.Split(path, "/")
		if len(parts) < 3 {
			// len(parts) is at least 3 for paths like "/v3/blacklist/parser" -> ["", "v3", "blacklist", "parser"]
			// For "/" -> [""] (len=1), "/login" -> ["", "login"] (len=2)
			c.Next()
			return
		}

		// Only handle requests with an Authorization header (API requests)
		if c.GetHeader("Authorization") == "" {
			c.Next()
			return
		}

		modelName := parts[1]
		if modelName == "" {
			c.Next()
			return
		}

		// Apply TokenAuth middleware to authenticate the request
		tokenAuth := TokenAuth()
		tokenAuth(c)
		if c.IsAborted() {
			// Auth failed, response already written by TokenAuth
			return
		}

		// Proxy the request to the REST API channel
		handler(c, modelName)
		c.Abort()
	}
}