package controllers

import (
	"blog-backend/database"
	"blog-backend/models"
	"blog-backend/utils"

	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"required,email"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 用户注册
func Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogWarn("注册参数错误: ", err)
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 检查用户名是否已存在
	var existingUser models.User
	if err := database.DB.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		utils.LogWarn("用户名已存在: ", req.Username)
		utils.Conflict(c, "用户名已存在")
		return
	}

	// 检查邮箱是否已存在
	if err := database.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		utils.LogWarn("邮箱已被注册: ", req.Email)
		utils.Conflict(c, "邮箱已被注册")
		return
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.LogError("密码加密失败: ", err)
		utils.InternalServerError(c, "密码加密失败")
		return
	}

	// 创建用户
	user := models.User{
		Username: req.Username,
		Password: hashedPassword,
		Email:    req.Email,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		utils.LogError("创建用户失败: ", err)
		utils.InternalServerError(c, "创建用户失败")
		return
	}

	utils.LogInfo("用户注册成功: ", user.Username)
	utils.SuccessWithMessage(c, "注册成功", gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

// Login 用户登录
func Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogWarn("登录参数错误: ", err)
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 查询用户
	var user models.User
	if err := database.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		utils.LogWarn("用户不存在: ", req.Username)
		utils.Unauthorized(c, "用户名或密码错误")
		return
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.Password) {
		utils.LogWarn("密码错误: ", req.Username)
		utils.Unauthorized(c, "用户名或密码错误")
		return
	}

	// 生成 JWT
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		utils.LogError("生成令牌失败: ", err)
		utils.InternalServerError(c, "生成令牌失败")
		return
	}

	utils.LogInfo("用户登录成功: ", user.Username)
	utils.Success(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}
