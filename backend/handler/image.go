package handler

import (
	"io"
	"net/http"
	"time"

	"whale-deck/backend/model"
	"whale-deck/backend/service"

	"github.com/gin-gonic/gin"
)

// ListImages 获取镜像列表
func (h *Handler) ListImages(c *gin.Context) {
	ctx := c.Request.Context()

	images, err := h.ImageService.ListImages(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list images")
		return
	}

	Success(c, images)
}

// PullImage 异步拉取镜像
func (h *Handler) PullImage(c *gin.Context) {
	var req model.PullImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Image == "" {
		Error(c, http.StatusBadRequest, "Image is required")
		return
	}

	pullID, err := h.ImageService.StartAsyncPull(req.Image)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to start image pull: "+err.Error())
		return
	}

	Success(c, gin.H{"pullId": pullID})
}

// GetImagePullProgress 通过 pullId 主动查询一次进度（HTTP 轮询备用）
func (h *Handler) GetImagePullProgress(c *gin.Context) {
	pullID := c.Param("pullId")
	task, ok := h.ImageService.GetPullTask(pullID)
	if !ok {
		Error(c, http.StatusNotFound, "Pull task not found")
		return
	}
	Success(c, gin.H{
		"id":       task.ID,
		"image":    task.Image,
		"status":   task.Status,
		"progress": task.Progress,
		"message":  task.Message,
		"updated":  task.UpdatedAt.Format(time.RFC3339Nano),
	})
}

// StreamImagePullProgress 通过 WebSocket 推送进度
func (h *Handler) StreamImagePullProgress(c *gin.Context) {
	pullID := c.Param("pullId")
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// 简单轮询任务状态并推送，直到完成/失败
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		task, ok := h.ImageService.GetPullTask(pullID)
		if !ok {
			_ = conn.WriteJSON(gin.H{"type": "error", "message": "Pull task not found"})
			return
		}

		_ = conn.WriteJSON(gin.H{
			"type":     "progress",
			"id":       task.ID,
			"image":    task.Image,
			"status":   task.Status,
			"progress": task.Progress,
			"message":  task.Message,
		})

		if task.Status != service.PullingStatus {
			_ = conn.WriteJSON(gin.H{"type": "end"})
			return
		}
	}
}

// ImportImage 导入镜像
func (h *Handler) ImportImage(c *gin.Context) {
	var req model.ImportImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()

	response, err := h.ImageService.ImportImage(ctx, req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to import image: "+err.Error())
		return
	}
	defer response.Close()

	// 读取导入结果
	result, err := io.ReadAll(response)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to read import result")
		return
	}

	Success(c, gin.H{
		"message": "Image imported successfully",
		"result":  string(result),
	})
}

// ExportImage 导出镜像
func (h *Handler) ExportImage(c *gin.Context) {
	var req model.ExportImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()

	reader, err := h.ImageService.ExportImage(ctx, req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to export image: "+err.Error())
		return
	}
	defer reader.Close()

	// 设置响应头
	c.Header("Content-Type", "application/tar")
	c.Header("Content-Disposition", "attachment; filename=images.tar")

	// 流式返回文件内容
	_, err = io.Copy(c.Writer, reader)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to stream image export")
		return
	}
}

// DeleteImage 删除镜像
func (h *Handler) DeleteImage(c *gin.Context) {
	imageID := c.Param("id")
	ctx := c.Request.Context()

	force := c.Query("force") == "true"
	noPrune := c.Query("noprune") == "true"

	deletedImages, err := h.ImageService.DeleteImage(ctx, imageID, force, noPrune)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to delete image: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Image deleted successfully",
		"deleted": deletedImages,
	})
}

// UpdateImage 更新镜像
func (h *Handler) UpdateImage(c *gin.Context) {
	imageID := c.Param("id")
	ctx := c.Request.Context()

	reader, err := h.ImageService.UpdateImage(ctx, imageID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to update image: "+err.Error())
		return
	}
	defer reader.Close()

	// 等待更新完成
	_, err = io.ReadAll(reader)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to complete image update")
		return
	}

	Success(c, gin.H{"message": "Image updated successfully"})
}

// CheckImageUpdate 检查镜像更新状态
func (h *Handler) CheckImageUpdate(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		Error(c, http.StatusBadRequest, "Image ID is required")
		return
	}

	ctx := c.Request.Context()

	// 强制检查镜像更新
	updateStatus, err := h.ImageService.ForceCheckImageUpdate(ctx, imageID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to check image update: "+err.Error())
		return
	}

	Success(c, updateStatus)
}

// GetImageUpdateStatus 获取镜像更新状态
func (h *Handler) GetImageUpdateStatus(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		Error(c, http.StatusBadRequest, "Image ID is required")
		return
	}

	updateStatus, exists := h.ImageService.GetImageUpdateStatus(imageID)
	if !exists {
		Error(c, http.StatusNotFound, "Image update status not found")
		return
	}

	Success(c, updateStatus)
}

func (h *Handler) GetUpdatableImagesCount(c *gin.Context) {
	count := h.ImageService.GetUpdatableImagesCount()
	Success(c, gin.H{"count": count})
}
