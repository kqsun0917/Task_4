package main

import (
	"blog-backend/config"
	"blog-backend/controllers"
	"blog-backend/database"
	"blog-backend/middleware"
	"blog-backend/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 首先初始化日志
	utils.InitLogger()
	utils.LogInfo("日志系统初始化成功")

	// 2. 加载配置
	if err := config.LoadConfig(); err != nil {
		utils.LogError("加载配置失败: ", err)
		return
	}
	utils.LogInfo("配置加载成功")

	// 3. 连接数据库
	if err := database.Connect(); err != nil {
		utils.LogError("数据库连接失败: ", err)
		return
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 使用全局错误处理中间件
	r.Use(middleware.ErrorHandler())

	// 恢复中间件（防止panic导致程序崩溃）
	r.Use(gin.Recovery())

	// 公开路由
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	// 公开API路由
	api := r.Group("/api")
	{
		api.GET("/posts", controllers.GetPosts)
		api.GET("/posts/:id", controllers.GetPost)
		api.GET("/posts/:id/comments", controllers.GetComments)
		api.GET("/comments/:id", controllers.GetComment)
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			username, _ := c.Get("username")
			utils.Success(c, gin.H{
				"user_id":  userID,
				"username": username,
			})
		})

		protected.POST("/posts", controllers.CreatePost)
		protected.PUT("/posts/:id", controllers.UpdatePost)
		protected.DELETE("/posts/:id", controllers.DeletePost)
		protected.POST("/posts/:id/comments", controllers.CreateComment)
		protected.DELETE("/comments/:id", controllers.DeleteComment)
	}

	// 打印路由信息
	utils.LogInfo("=== 已注册的路由 ===")
	for _, route := range r.Routes() {
		utils.LogInfo(route.Method, " ", route.Path)
	}

	// 启动服务器
	utils.LogInfo("服务器启动在 :8080")
	if err := r.Run(":8080"); err != nil {
		utils.LogError("服务器启动失败: ", err)
	}
}
