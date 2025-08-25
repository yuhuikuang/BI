package server

import (
	"net/http"

	"bi/internal/api"
	"bi/internal/config"

	"github.com/gin-gonic/gin"
)

func registerRoutes(r *gin.Engine) {
	if config.C.AllowCORS {
		r.Use(func(c *gin.Context) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
			c.Next()
		})
	}

	apiGroup := r.Group("/api/v1")
	api.RegisterDataSourceRoutes(apiGroup)
	api.RegisterDatasetRoutes(apiGroup)
	api.RegisterQueryRoutes(apiGroup)
	api.RegisterUploadRoutes(apiGroup)
}