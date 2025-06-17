package middleware

import (
	"log"
	"runtime/debug"

	"go-blog/pkg/response"

	"github.com/gin-gonic/gin"
)

func CustomRecovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			log.Printf("PANIC: %s\nStack trace:\n%s", err, debug.Stack())
			response.InternalError(c, "Internal server error", "Something went wrong")
		} else {
			log.Printf("PANIC: %v\nStack trace:\n%s", recovered, debug.Stack())
			response.InternalError(c, "Internal server error", "Something went wrong")
		}
	})
}
