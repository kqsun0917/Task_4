package controllers

import (
	"blog-backend/database"
	"blog-backend/models"
	"blog-backend/utils"
	"github.com/gin-gonic/gin"
	"strconv"
)

// CreateCommentRequest 创建评论请求参数
type CreateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=1000"`
}

// CreateComment 创建评论（需要认证）
func CreateComment(c *gin.Context) {
	// 获取当前登录用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "未认证")
		return
	}

	// 获取文章ID
	postID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的文章ID")
		return
	}

	// 检查文章是否存在
	var post models.Post
	if err := database.DB.First(&post, uint(postID)).Error; err != nil {
		if database.IsRecordNotFound(err) {
			utils.NotFound(c, "文章不存在，无法评论")
		} else {
			utils.LogError("查询文章失败: ", err)
			utils.InternalServerError(c, "查询文章失败")
		}
		return
	}

	// 绑定请求参数
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 创建评论
	comment := models.Comment{
		Content: req.Content,
		UserID:  userID.(uint),
		PostID:  uint(postID),
	}

	if err := database.DB.Create(&comment).Error; err != nil {
		utils.LogError("发表评论失败: ", err)
		utils.InternalServerError(c, "发表评论失败")
		return
	}

	// 预加载用户信息
	database.DB.Preload("User").First(&comment, comment.ID)

	utils.LogInfo("评论发表成功: 文章ID=", postID, " 用户ID=", userID)
	utils.SuccessWithMessage(c, "评论成功", comment)
}

// GetComments 获取文章的所有评论列表（公开）
func GetComments(c *gin.Context) {
	// 获取文章ID
	postID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的文章ID")
		return
	}

	// 检查文章是否存在
	var post models.Post
	if err := database.DB.First(&post, uint(postID)).Error; err != nil {
		if database.IsRecordNotFound(err) {
			utils.NotFound(c, "文章不存在")
		} else {
			utils.LogError("查询文章失败: ", err)
			utils.InternalServerError(c, "查询文章失败")
		}
		return
	}

	// 获取分页参数
	pagination := utils.GetPagination(c)

	// 查询评论总数
	var total int64
	database.DB.Model(&models.Comment{}).Where("post_id = ?", postID).Count(&total)

	// 查询评论列表（按创建时间倒序）
	var comments []models.Comment
	offset := (pagination.Page - 1) * pagination.PageSize
	result := database.DB.
		Where("post_id = ?", postID).
		Preload("User").
		Order("created_at DESC").
		Offset(offset).
		Limit(pagination.PageSize).
		Find(&comments)

	if result.Error != nil {
		utils.LogError("获取评论列表失败: ", result.Error)
		utils.InternalServerError(c, "获取评论列表失败")
		return
	}

	// 构造分页信息
	pagination.Total = total
	pagination.CalculateTotalPages()

	utils.Success(c, gin.H{
		"data":       comments,
		"pagination": pagination,
		"post": gin.H{
			"id":    post.ID,
			"title": post.Title,
		},
	})
}

// GetComment 获取单条评论详情（公开）
func GetComment(c *gin.Context) {
	// 获取评论ID
	commentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的评论ID")
		return
	}

	// 查询评论
	var comment models.Comment
	if err := database.DB.Preload("User").Preload("Post").First(&comment, uint(commentID)).Error; err != nil {
		if database.IsRecordNotFound(err) {
			utils.NotFound(c, "评论不存在")
		} else {
			utils.LogError("查询评论失败: ", err)
			utils.InternalServerError(c, "查询评论失败")
		}
		return
	}

	utils.Success(c, gin.H{
		"comment": comment,
	})
}

// DeleteComment 删除评论（需要认证，只能删除自己的评论）
func DeleteComment(c *gin.Context) {
	// 获取当前登录用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "未认证")
		return
	}

	// 获取评论ID
	commentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的评论ID")
		return
	}

	// 查询评论
	var comment models.Comment
	if err := database.DB.First(&comment, uint(commentID)).Error; err != nil {
		if database.IsRecordNotFound(err) {
			utils.NotFound(c, "评论不存在")
		} else {
			utils.LogError("查询评论失败: ", err)
			utils.InternalServerError(c, "查询评论失败")
		}
		return
	}

	// 检查是否是评论作者
	if comment.UserID != userID.(uint) {
		utils.LogWarn("用户无权删除评论: 用户ID=", userID, " 评论作者ID=", comment.UserID)
		utils.Forbidden(c, "无权删除此评论")
		return
	}

	// 删除评论
	if err := database.DB.Delete(&comment).Error; err != nil {
		utils.LogError("删除评论失败: ", err)
		utils.InternalServerError(c, "删除评论失败")
		return
	}

	utils.LogInfo("评论删除成功: 评论ID=", commentID, " 用户ID=", userID)
	utils.SuccessWithMessage(c, "评论删除成功", nil)
}
