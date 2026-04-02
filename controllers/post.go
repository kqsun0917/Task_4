package controllers

import (
	"blog-backend/database"
	"blog-backend/models"
	"blog-backend/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreatePostRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required,min=1"`
}

type UpdatePostRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required,min=1"`
}

// CreatePost 创建文章
func CreatePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "未认证")
		return
	}

	var req CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogWarn("创建文章参数错误: ", err)
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	post := models.Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  userID.(uint),
	}

	if err := database.DB.Create(&post).Error; err != nil {
		utils.LogError("创建文章失败: ", err)
		utils.InternalServerError(c, "创建文章失败")
		return
	}

	// 加载作者信息
	database.DB.Preload("User").First(&post, post.ID)

	utils.LogInfo("文章创建成功: ", post.ID, " 作者ID: ", userID)
	utils.SuccessWithMessage(c, "文章创建成功", post)
}

// GetPost 获取单篇文章详情
func GetPost(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的文章ID")
		return
	}

	var post models.Post
	if err := database.DB.Preload("User").First(&post, uint(id)).Error; err != nil {
		if database.IsRecordNotFound(err) {
			utils.NotFound(c, "文章不存在")
		} else {
			utils.LogError("查询文章失败: ", err)
			utils.InternalServerError(c, "查询文章失败")
		}
		return
	}

	utils.Success(c, post)
}

// UpdatePost 更新文章
func UpdatePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "未认证")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的文章ID")
		return
	}

	var post models.Post
	if err := database.DB.First(&post, uint(id)).Error; err != nil {
		if database.IsRecordNotFound(err) {
			utils.NotFound(c, "文章不存在")
		} else {
			utils.LogError("查询文章失败: ", err)
			utils.InternalServerError(c, "查询文章失败")
		}
		return
	}

	// 权限检查
	if post.UserID != userID.(uint) {
		utils.LogWarn("用户无权修改文章: 用户ID=", userID, " 文章作者ID=", post.UserID)
		utils.Forbidden(c, "无权修改此文章")
		return
	}

	var req UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	post.Title = req.Title
	post.Content = req.Content

	if err := database.DB.Save(&post).Error; err != nil {
		utils.LogError("更新文章失败: ", err)
		utils.InternalServerError(c, "更新文章失败")
		return
	}

	database.DB.Preload("User").First(&post, post.ID)
	utils.LogInfo("文章更新成功: ", post.ID)
	utils.SuccessWithMessage(c, "文章更新成功", post)
}

// DeletePost 删除文章
func DeletePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "未认证")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的文章ID")
		return
	}

	var post models.Post
	if err := database.DB.First(&post, uint(id)).Error; err != nil {
		if database.IsRecordNotFound(err) {
			utils.NotFound(c, "文章不存在")
		} else {
			utils.LogError("查询文章失败: ", err)
			utils.InternalServerError(c, "查询文章失败")
		}
		return
	}

	// 权限检查
	if post.UserID != userID.(uint) {
		utils.LogWarn("用户无权删除文章: 用户ID=", userID, " 文章作者ID=", post.UserID)
		utils.Forbidden(c, "无权删除此文章")
		return
	}

	if err := database.DB.Delete(&post).Error; err != nil {
		utils.LogError("删除文章失败: ", err)
		utils.InternalServerError(c, "删除文章失败")
		return
	}

	utils.LogInfo("文章删除成功: ", post.ID)
	utils.SuccessWithMessage(c, "文章删除成功", nil)
}

// GetPosts 获取文章列表（带分页、搜索、排序）
func GetPosts(c *gin.Context) {
	pagination := utils.GetPagination(c)
	sort := c.DefaultQuery("sort", "-created_at")
	search := c.Query("search")

	query := database.DB.Model(&models.Post{})

	if search != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	var total int64
	query.Count(&total)

	// 排序
	switch sort {
	case "-created_at":
		query = query.Order("created_at DESC")
	case "created_at":
		query = query.Order("created_at ASC")
	case "-updated_at":
		query = query.Order("updated_at DESC")
	case "updated_at":
		query = query.Order("updated_at ASC")
	default:
		query = query.Order("created_at DESC")
	}

	var posts []models.Post
	offset := (pagination.Page - 1) * pagination.PageSize
	if err := query.Offset(offset).Limit(pagination.PageSize).Find(&posts).Error; err != nil {
		utils.LogError("获取文章列表失败: ", err)
		utils.InternalServerError(c, "获取文章列表失败")
		return
	}

	// 加载作者信息
	for i := range posts {
		database.DB.Preload("User").First(&posts[i], posts[i].ID)
	}

	pagination.Total = total
	pagination.CalculateTotalPages()

	utils.Success(c, gin.H{
		"data":       posts,
		"pagination": pagination,
	})
}
