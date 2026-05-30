package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"ancient-texts-platform/internal/models"
	"ancient-texts-platform/internal/services"
)

type AnnotationHandler struct {
	service *services.AnnotationService
}

func NewAnnotationHandler() *AnnotationHandler {
	return &AnnotationHandler{
		service: services.NewAnnotationService(),
	}
}

func (h *AnnotationHandler) CreateAnnotation(c *gin.Context) {
	scholarID := GetScholarID(c)
	if scholarID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "未授权",
		})
		return
	}

	var req models.AnnotationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "请求参数错误: " + err.Error(),
		})
		return
	}

	annotation, err := h.service.CreateAnnotation(c.Request.Context(), &req, scholarID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "创建标注失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "标注创建成功",
		"data":    annotation,
	})
}

func (h *AnnotationHandler) UpdateAnnotation(c *gin.Context) {
	scholarID := GetScholarID(c)
	if scholarID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "未授权",
		})
		return
	}

	var req models.AnnotationUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "请求参数错误: " + err.Error(),
		})
		return
	}

	annotation, err := h.service.UpdateAnnotation(c.Request.Context(), &req, scholarID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "标注更新成功",
		"data":    annotation,
	})
}

func (h *AnnotationHandler) GetAnnotation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的标注ID",
		})
		return
	}

	annotation, err := h.service.GetAnnotation(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "标注不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    annotation,
	})
}

func (h *AnnotationHandler) GetAnnotationsByText(c *gin.Context) {
	textIDStr := c.Param("text_id")
	textID, err := uuid.Parse(textIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的文献ID",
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

	annotations, total, err := h.service.GetAnnotationsByText(c.Request.Context(), textID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "获取标注列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"annotations": annotations,
			"pagination":  gin.H{"page": page, "page_size": pageSize, "total": total},
		},
	})
}

func (h *AnnotationHandler) GetAnnotationsByChapter(c *gin.Context) {
	chapterIDStr := c.Param("chapter_id")
	chapterID, err := uuid.Parse(chapterIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的章节ID",
		})
		return
	}

	annotations, err := h.service.GetAnnotationsByChapter(c.Request.Context(), chapterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "获取章节标注失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    annotations,
	})
}

func (h *AnnotationHandler) GetAnnotationVersions(c *gin.Context) {
	annotationIDStr := c.Param("annotation_id")
	annotationID, err := uuid.Parse(annotationIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的标注ID",
		})
		return
	}

	versions, err := h.service.GetAnnotationVersions(c.Request.Context(), annotationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "获取版本历史失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    versions,
	})
}

func (h *AnnotationHandler) GetVersionDiff(c *gin.Context) {
	annotationIDStr := c.Param("annotation_id")
	annotationID, err := uuid.Parse(annotationIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的标注ID",
		})
		return
	}

	oldVersion, _ := strconv.Atoi(c.Query("old_version"))
	newVersion, _ := strconv.Atoi(c.Query("new_version"))

	if oldVersion < 1 || newVersion < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "版本号必须大于0",
		})
		return
	}

	diff, err := h.service.GetVersionDiff(c.Request.Context(), annotationID, oldVersion, newVersion)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    diff,
	})
}

func (h *AnnotationHandler) RestoreVersion(c *gin.Context) {
	scholarID := GetScholarID(c)
	if scholarID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "未授权",
		})
		return
	}

	annotationIDStr := c.Param("annotation_id")
	annotationID, err := uuid.Parse(annotationIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "无效的标注ID",
		})
		return
	}

	versionNumber, _ := strconv.Atoi(c.PostForm("version_number"))
	reason := c.PostForm("reason")

	if versionNumber < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "版本号必须大于0",
		})
		return
	}

	annotation, err := h.service.RestoreVersion(c.Request.Context(), annotationID, versionNumber, scholarID, reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "版本恢复成功",
		"data":    annotation,
	})
}
