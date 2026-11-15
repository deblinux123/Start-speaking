package middleware

import (
	"fmt"
	"net/http"
	"start-speek/db"
	"start-speek/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleWare() gin.HandlerFunc {
	return func(context *gin.Context) {

		authHeader := context.GetHeader("Authorization")

		if authHeader == "" {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header required.",
			})
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer"))

		userId, err := utils.ParseToken(tokenString, "access")

		if err != nil {
			context.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Invalid token.",
				},
			)
		}

		// redis session check
		sessionKey := fmt.Sprintf("session:user:%d", userId)

		val, err := db.RedisClient.Get(db.Ctx, sessionKey).Result()

		if err != nil || val != "active" {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session expire or logged out"})
			return
		}

		context.Set("user_id", userId)

		context.Next()
	}
}
