package handler

import (
	"context"
	"io"
	"net/http"

	"whale-deck/backend/model"

	"github.com/gin-gonic/gin"
)

// ListImages 获取镜像列表
func (h *Handler) ListImages(c *gin.Context) {
	ctx := context.Background()

	images, err := h.ImageService.ListImages(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list images")
		return
	}

	Success(c, images)
}

// PullImage 拉取镜像
func (h *Handler) PullImage(c *gin.Context) {
	var req model.PullImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	// 如果是流式响应，使用 Server-Sent Events
	if c.Query("stream") == "true" {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Status(http.StatusOK)

		reader, err := h.ImageService.PullImage(ctx, req)
		if err != nil {
			c.SSEvent("error", gin.H{"message": "Failed to pull image: " + err.Error()})
			return
		}

		// 处理拉取进度
		err = h.ImageService.ProcessPullProgress(reader, func(progress map[string]interface{}) {
			c.SSEvent("progress", progress)
			c.Writer.Flush()
		})

		if err != nil {
			c.SSEvent("error", gin.H{"message": "Failed to process pull progress: " + err.Error()})
			return
		}

		c.SSEvent("complete", gin.H{"message": "Image pulled successfully"})
		return
	}

	// 非流式响应
	reader, err := h.ImageService.PullImage(ctx, req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to pull image: "+err.Error())
		return
	}
	defer reader.Close()

	// 等待拉取完成
	_, err = io.ReadAll(reader)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to complete image pull")
		return
	}

	Success(c, gin.H{"message": "Image pulled successfully"})
}

// ImportImage 导入镜像
func (h *Handler) ImportImage(c *gin.Context) {
	var req model.ImportImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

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

	ctx := context.Background()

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
	ctx := context.Background()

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
	ctx := context.Background()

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
