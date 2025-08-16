package handler

import (
	"io"
	"net/http"
	"time"

	"whale-deck/backend/model"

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
		"id":      task.ID,
		"image":   task.Image,
		"status":  task.Status,
		"message": task.Message,
		"updated": task.UpdatedAt.Format(time.RFC3339Nano),
	})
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

	// 解析请求体
	var req model.UpdateImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	response, err := h.ImageService.UpdateImage(ctx, imageID, req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to update image: "+err.Error())
		return
	}

	Success(c, response)
}

// GetUpdateTask 获取镜像更新任务状态
func (h *Handler) GetUpdateTask(c *gin.Context) {
	taskID := c.Param("taskId")
	if taskID == "" {
		Error(c, http.StatusBadRequest, "Task ID is required")
		return
	}

	task, exists := h.ImageService.GetUpdateTask(taskID)
	if !exists {
		Error(c, http.StatusNotFound, "Update task not found")
		return
	}

	Success(c, task)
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
