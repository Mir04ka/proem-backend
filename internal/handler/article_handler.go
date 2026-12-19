package handler

import (
	"net/http"
	"strconv"

	"proem-backend/internal/middleware"
	"proem-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ArticleHandler struct {
	articleService service.ArticleService
}

func NewArticleHandler(as service.ArticleService) *ArticleHandler {
	return &ArticleHandler{articleService: as}
}

type articleUpsertDTO struct {
	Title    string   `json:"title" binding:"required,min=3"`
	Content  string   `json:"content" binding:"required"`
	Tags     []string `json:"tags"`
	IsPublic *bool    `json:"is_public"`
}

func (h *ArticleHandler) Publish(c *gin.Context) {
	authorID := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)

	var dto articleUpsertDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isPublic := false
	if dto.IsPublic != nil {
		isPublic = *dto.IsPublic
	}

	article, err := h.articleService.Publish(c.Request.Context(), authorID, dto.Title, dto.Content, dto.Tags, isPublic)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, article)
}

func (h *ArticleHandler) Update(c *gin.Context) {
	authorID := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	articleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	var dto articleUpsertDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	article, err := h.articleService.Update(c.Request.Context(), authorID, articleID, dto.Title, dto.Content, dto.Tags, dto.IsPublic)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, article)
}

func (h *ArticleHandler) GetByID(c *gin.Context) {
	articleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	viewerID := middleware.GetOptionalUserID(c)
	article, err := h.articleService.GetByID(c.Request.Context(), articleID, viewerID)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, article)
}

func (h *ArticleHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	query := c.Query("q")
	tags := c.QueryArray("tag")

	articles, total, err := h.articleService.List(c.Request.Context(), limit, offset, query, tags)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":  articles,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *ArticleHandler) ListByUser(c *gin.Context) {
	authorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid author ID"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filter := c.DefaultQuery("filter", "all")
	viewerID := middleware.GetOptionalUserID(c)

	articles, total, err := h.articleService.ListByAuthor(c.Request.Context(), authorID, viewerID, filter, limit, offset)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":  articles,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *ArticleHandler) ListMyArticles(c *gin.Context) {
	userID := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filter := c.DefaultQuery("filter", "all")

	articles, total, err := h.articleService.ListByAuthor(c.Request.Context(), userID, &userID, filter, limit, offset)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":  articles,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// POST /api/v1/articles/:id/vote
type voteDTO struct {
	Value int16 `json:"value" binding:"required,oneof=1 -1"`
}

func (h *ArticleHandler) Vote(c *gin.Context) {
	userID := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	articleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	var dto voteDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Value must be 1 or -1"})
		return
	}

	score, userVote, err := h.articleService.Vote(c.Request.Context(), articleID, userID, dto.Value)
	if err != nil {
		HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rating_score": score,
		"user_vote":    userVote,
	})
}

// GET /api/v1/articles/:id/comments
func (h *ArticleHandler) GetComments(c *gin.Context) {
	articleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	comments, err := h.articleService.GetComments(c.Request.Context(), articleID)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, comments)
}

// POST /api/v1/articles/:id/comments
type commentDTO struct {
	ParentID *string `json:"parent_id"`
	Content  string  `json:"content" binding:"required,min=1"`
}

func (h *ArticleHandler) AddComment(c *gin.Context) {
	userID := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	articleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	var dto commentDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var parentID *uuid.UUID
	if dto.ParentID != nil && *dto.ParentID != "" {
		parsed, err := uuid.Parse(*dto.ParentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid parent_id"})
			return
		}
		parentID = &parsed
	}

	comment, err := h.articleService.AddComment(c.Request.Context(), articleID, userID, parentID, dto.Content)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, comment)
}

func (h *ArticleHandler) ListTags(c *gin.Context) {
	showSystem, _ := strconv.ParseBool(c.DefaultQuery("show_system", "true"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "24"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	tags, total, err := h.articleService.ListTags(c.Request.Context(), showSystem, limit, offset)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":  tags,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}
