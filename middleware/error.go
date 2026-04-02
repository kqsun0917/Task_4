package middleware

import (
	"blog-backend/utils"
	"fmt"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// ErrorHandler 全局错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录panic信息
				utils.LogError(fmt.Sprintf("Panic recovered: %v\n%s", err, debug.Stack()))
				utils.InternalServerError(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}
