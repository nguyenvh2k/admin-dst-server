package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"meocoder.me/dst/config"
)

const API_KEY = "dst@nguyen#2026@10001"

func ApiKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {

		// 🔓 Auth OFF → cho qua
		if !config.AuthEnabled {
			c.Next()
			return
		}

		// 🔐 Auth ON → check key
		if c.GetHeader("X-API-Key") != config.ApiKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		c.Next()
	}
}
