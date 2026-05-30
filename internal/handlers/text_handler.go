package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"ancient-texts-platform/internal/models"
	"ancient-texts-platform/internal/services"
)

type TextHandler struct {
	service *services.TextService
}

func NewTextHandler() *TextHandler {
	return &TextHandler{
		service: services.NewTextService(),
	}
}

func (h *TextHandler) UploadText(c *gin.Context) {
	scholarID := GetScholarID(c)
	if scholarID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "未授权",
		})
		return
	}

	title := c.PostForm("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "文献标题不能为空",
		})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "请选择上传文件",
		})
		return
	}

	req := &models.TextUploadRequest{
		Title:         title,
		Author:        c.PostForm("author"),
		TextType:      c.PostForm("text_type"),
		Dynasty:       c.PostForm("dynasty"),
		Description:   c.PostForm("description"),
		SourceLibrary: c.PostForm("source_library"),
		CallNumber:    c.PostForm("call_number"),
	}

	text, err := h.service.UploadText(c.Request.Context(), req, file, scholarID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "上传失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "文献上传成功",
		"data":    text,
	})
}

func (h *TextHandler) GetText(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的文献ID",
		})
		return
	}

	text, err := h.service.GetText(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "文献不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    text,
	})
}

func (h *TextHandler) ListTexts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	textType := c.Query("text_type")
	dynasty := c.Query("dynasty")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	texts, total, err := h.service.ListTexts(c.Request.Context(), page, pageSize, textType, dynasty)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "获取文献列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"texts":      texts,
			"pagination": gin.H{"page": page, "page_size": pageSize, "total": total},
		},
	})
}

func (h *TextHandler) SearchTexts(c *gin.Context) {
	keyword := c.Query("q")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "搜索关键词不能为空",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	texts, total, err := h.service.SearchTexts(c.Request.Context(), keyword, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "搜索失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"texts":      texts,
			"pagination": gin.H{"page": page, "page_size": pageSize, "total": total},
		},
	})
}

func (h *TextHandler) GetChapters(c *gin.Context) {
	textIDStr := c.Param("text_id")
	textID, err := uuid.Parse(textIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的文献ID",
		})
		return
	}

	chapters, err := h.service.GetChapters(c.Request.Context(), textID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "获取章节列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    chapters,
	})
}

func (h *TextHandler) GetChapter(c *gin.Context) {
	chapterIDStr := c.Param("id")
	chapterID, err := uuid.Parse(chapterIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的章节ID",
		})
		return
	}

	chapter, err := h.service.GetChapter(c.Request.Context(), chapterID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "章节不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    chapter,
	})
}

func (h *TextHandler) GetParagraphs(c *gin.Context) {
	chapterIDStr := c.Param("chapter_id")
	chapterID, err := uuid.Parse(chapterIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的章节ID",
		})
		return
	}

	paragraphs, err := h.service.GetParagraphs(c.Request.Context(), chapterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "获取段落列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    paragraphs,
	})
}

func (h *TextHandler) DeleteText(c *gin.Context) {
	scholarID := GetScholarID(c)
	if scholarID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "未授权",
		})
		return
	}

	textIDStr := c.Param("id")
	textID, err := uuid.Parse(textIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的文献ID",
		})
		return
	}

	if err := h.service.DeleteText(c.Request.Context(), textID, scholarID); err != nil {
		if err.Error() == "无权限删除此文献" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "文献删除成功",
	})
}

func (h *TextHandler) DeleteChapter(c *gin.Context) {
	scholarID := GetScholarID(c)
	if scholarID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "未授权",
		})
		return
	}

	chapterIDStr := c.Param("id")
	chapterID, err := uuid.Parse(chapterIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的章节ID",
		})
		return
	}

	if err := h.service.DeleteChapter(c.Request.Context(), chapterID, scholarID); err != nil {
		if err.Error() == "无权限删除此章节" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "章节删除成功",
	})
}
