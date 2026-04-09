package middleware

import (
	"net/http"
	"os"
	"strconv"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(r models.EnvironmentInterface) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.GetHeader("x-user-id")
		if id == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, "Unauthorized")
			return
		}
		uid, _ := strconv.ParseUint(id, 10, 32)
		if uid <= 0 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, "Unauthorized")
			return
		}
		ctx.Next()
	}
}

func SetServerMiddlewareAuthentication() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := ctx.Query("token")
		if token == "" || token != os.Getenv("API_SECRET") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, "Unauthorized")
			return
		}
		ctx.Next()
	}
}
