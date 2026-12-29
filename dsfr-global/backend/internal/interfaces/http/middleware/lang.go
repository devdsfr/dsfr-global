package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/dsfr-global/backend/internal/application/practice"
)

// Lang reads the site language (X-App-Lang: pt | en) into the request
// context, where the AI prompts pick it up.
func Lang() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(practice.WithLang(c.Request.Context(), c.GetHeader("X-App-Lang")))
		c.Next()
	}
}
