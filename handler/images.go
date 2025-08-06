package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/docker/docker/api/types/image"
	"github.com/gin-gonic/gin"
)

type ImageInfo struct {
	ID       string            `json:"id"`
	RepoTags []string          `json:"repoTags"`
	Created  time.Time         `json:"created"`
	Size     int64             `json:"size"`
	Labels   map[string]string `json:"labels"`
}

type PullImageRequest struct {
	Image      string `json:"image"`
	RegistryID string `json:"registryId,omitempty"`
	Auth       string `json:"auth,omitempty"`
}

type ImportImageRequest struct {
	Source   string   `json:"source"`
	Tag      string   `json:"tag"`
	Platform string   `json:"platform,omitempty"`
	Changes  []string `json:"changes,omitempty"`
}

type ExportImageRequest struct {
	Names []string `json:"names"`
}

func (h *Handler) ListImages(c *gin.Context) {
	ctx := context.Background()

	images, err := h.dockerClient.ImageList(ctx, image.ListOptions{})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list images")
		return
	}

	var result []ImageInfo
	for _, img := range images {
		result = append(result, ImageInfo{
			ID:       img.ID[7:19], // 移除 "sha256:" 前缀，只保留前12位
			RepoTags: img.RepoTags,
			Created:  time.Unix(img.Created, 0),
			Size:     img.Size,
			Labels:   img.Labels,
		})
	}

	h.Success(c, result)
}

func (h *Handler) PullImage(c *gin.Context) {
	var req PullImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	// 构建拉取选项
	options := image.PullOptions{}
	if req.Auth != "" {
		options.RegistryAuth = req.Auth
	}

	// 如果是流式响应，使用 Server-Sent Events
	if c.Query("stream") == "true" {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Status(http.StatusOK)

		reader, err := h.dockerClient.ImagePull(ctx, req.Image, options)
		if err != nil {
			c.SSEvent("error", gin.H{"message": "Failed to pull image: " + err.Error()})
			return
		}
		defer reader.Close()

		// 解析拉取进度并发送事件
		decoder := json.NewDecoder(reader)
		for {
			var progress map[string]interface{}
			if err := decoder.Decode(&progress); err != nil {
				if err == io.EOF {
					break
				}
				c.SSEvent("error", gin.H{"message": "Failed to read progress: " + err.Error()})
				return
			}
			c.SSEvent("progress", progress)
			c.Writer.Flush()
		}

		c.SSEvent("complete", gin.H{"message": "Image pulled successfully"})
		return
	}

	// 非流式响应
	reader, err := h.dockerClient.ImagePull(ctx, req.Image, options)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to pull image: "+err.Error())
		return
	}
	defer reader.Close()

	// 等待拉取完成
	_, err = io.ReadAll(reader)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to complete image pull")
		return
	}

	h.Success(c, gin.H{"message": "Image pulled successfully"})
}

func (h *Handler) ImportImage(c *gin.Context) {
	var req ImportImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	options := image.ImportOptions{
		Tag:      req.Tag,
		Platform: req.Platform,
		Changes:  req.Changes,
	}

	// 导入镜像
	response, err := h.dockerClient.ImageImport(ctx, image.ImportSource{
		Source:     io.NopCloser(nil), // 这里需要根据实际需求提供文件流
		SourceName: req.Source,
	}, "", options)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to import image: "+err.Error())
		return
	}
	defer response.Close()

	// 读取导入结果
	result, err := io.ReadAll(response)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to read import result")
		return
	}

	h.Success(c, gin.H{
		"message": "Image imported successfully",
		"result":  string(result),
	})
}

func (h *Handler) ExportImage(c *gin.Context) {
	var req ExportImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	// 导出镜像
	reader, err := h.dockerClient.ImageSave(ctx, req.Names)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to export image: "+err.Error())
		return
	}
	defer reader.Close()

	// 设置响应头
	c.Header("Content-Type", "application/tar")
	c.Header("Content-Disposition", "attachment; filename=images.tar")

	// 流式返回文件内容
	_, err = io.Copy(c.Writer, reader)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to stream image export")
		return
	}
}

func (h *Handler) DeleteImage(c *gin.Context) {
	imageID := c.Param("id")
	ctx := context.Background()

	force := c.Query("force") == "true"
	noPrune := c.Query("noprune") == "true"

	options := image.RemoveOptions{
		Force:         force,
		PruneChildren: !noPrune,
	}

	deletedImages, err := h.dockerClient.ImageRemove(ctx, imageID, options)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to delete image: "+err.Error())
		return
	}

	h.Success(c, gin.H{
		"message": "Image deleted successfully",
		"deleted": deletedImages,
	})
}

func (h *Handler) UpdateImage(c *gin.Context) {
	imageID := c.Param("id")
	ctx := context.Background()

	// 获取镜像信息
	inspect, _, err := h.dockerClient.ImageInspectWithRaw(ctx, imageID)
	if err != nil {
		h.Error(c, http.StatusNotFound, "Image not found")
		return
	}

	// 获取镜像标签
	if len(inspect.RepoTags) == 0 {
		h.Error(c, http.StatusBadRequest, "Image has no tags to update")
		return
	}

	// 拉取最新版本
	options := image.PullOptions{}
	reader, err := h.dockerClient.ImagePull(ctx, inspect.RepoTags[0], options)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to update image: "+err.Error())
		return
	}
	defer reader.Close()

	// 等待拉取完成
	_, err = io.ReadAll(reader)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to complete image update")
		return
	}

	h.Success(c, gin.H{"message": "Image updated successfully"})
}
