package router

import (
	"embed"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

// ThemeAssets holds the embedded frontend assets for both themes.
type ThemeAssets struct {
	DefaultBuildFS   embed.FS
	DefaultIndexPage []byte
	ClassicBuildFS   embed.FS
	ClassicIndexPage []byte
}

func SetWebRouter(router *gin.Engine, assets ThemeAssets) {
	defaultFS := common.EmbedFolder(assets.DefaultBuildFS, "web/default/dist")
	classicFS := common.EmbedFolder(assets.ClassicBuildFS, "web/classic/dist")
	themeFS := common.NewThemeAwareFS(defaultFS, classicFS)

	router.Use(gzip.Gzip(gzip.DefaultCompression))
	router.Use(middleware.GlobalWebRateLimit())
	router.Use(middleware.Cache())
	router.Use(static.Serve("/", themeFS))
	router.NoRoute(func(c *gin.Context) {
		c.Set(middleware.RouteTagKey, "web")

		path := c.Request.URL.Path
		// Skip known API prefixes that are handled by explicit routes
		knownPrefixes := []string{"/v1/", "/v1beta/", "/mj/", "/suno/", "/pg/", "/api/", "/assets/", "/oauth/"}
		for _, prefix := range knownPrefixes {
			if strings.HasPrefix(path, prefix) {
				controller.RelayNotFound(c)
				return
			}
		}

		// Check if this is a REST API transparent proxy request
		// Format: /{model_name} or /{model_name}/*upstream_path
		parts := strings.Split(path, "/")
		if len(parts) >= 2 { // /model -> ["", "model"] or /model/path -> ["", "model", "path"]
			if c.GetHeader("Authorization") != "" {
				modelName := parts[1]
				if modelName != "" {
					// Authenticate the token
					tokenAuth := middleware.TokenAuth()
					tokenAuth(c)
					if !c.IsAborted() {
						// Proxy the request to REST API channel
						controller.RelayRestAPI(c, modelName)
						return
					}
					// Auth failed, response already written by TokenAuth
					return
				}
			}
		}

		// Fallback to SPA index page
		c.Header("Cache-Control", "no-cache")
		if common.GetTheme() == "classic" {
			c.Data(http.StatusOK, "text/html; charset=utf-8", assets.ClassicIndexPage)
		} else {
			c.Data(http.StatusOK, "text/html; charset=utf-8", assets.DefaultIndexPage)
		}
	})
}
