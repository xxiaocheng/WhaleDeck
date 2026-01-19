package handler

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"whale-deck/backend/model"
	"whale-deck/backend/service"
	"whale-deck/backend/utils"

	"github.com/gin-gonic/gin"
)

// ListImages 获取镜像列表
func (h *Handler) ListImages(c *gin.Context) {
	ctx := c.Request.Context()

	filter := &service.ListImagesFilter{}
	if name := c.Query("name"); name != "" {
		filter.Names = []string{name}
	}
	if ref := c.Query("reference"); ref != "" {
		if filter.Names == nil {
			filter.Names = []string{}
		}
		filter.Names = append(filter.Names, ref)
	}

	images, err := h.ImageService.ListImages(ctx, filter)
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

// SaveImage 保存镜像
func (h *Handler) SaveImage(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		Error(c, http.StatusBadRequest, "Image ID is required")
		return
	}

	ctx := c.Request.Context()

	// 获取镜像信息用于文件名
	imageInfo, err := h.ImageService.InspectImage(ctx, imageID)
	var filename string
	if err != nil || len(imageInfo.RepoTags) == 0 {
		// 如果获取不到标签，使用 ID
		filename = imageID + "-image.tar"
	} else {
		// 使用第一个标签作为文件名
		tag := imageInfo.RepoTags[0]
		// 替换不合法的文件名字符
		filename = strings.ReplaceAll(strings.ReplaceAll(tag, ":", "-"), "/", "-") + ".tar"
	}

	reader, err := h.ImageService.SaveImage(ctx, imageID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to save image: "+err.Error())
		return
	}
	defer reader.Close()

	// 设置响应头
	c.Header("Content-Type", "application/tar")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Transfer-Encoding", "binary")

	// 记录日志
	utils.Logger.Infof("Saving image %s as %s", imageID, filename)

	// 流式返回文件内容
	_, err = io.Copy(c.Writer, reader)
	if err != nil {
		utils.Logger.Errorf("Failed to stream image save: %v", err)
		Error(c, http.StatusInternalServerError, "Failed to stream image save")
		return
	}
}

// LoadImage 加载镜像（仅支持文件上传）
func (h *Handler) LoadImage(c *gin.Context) {
	ctx := c.Request.Context()

	// 检查文件上传
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		Error(c, http.StatusBadRequest, "File is required for image load")
		return
	}
	defer file.Close()

	// 调用镜像加载服务
	response, err := h.ImageService.LoadImage(ctx, file)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to load image: "+err.Error())
		return
	}
	defer response.Close()

	// 读取加载结果
	result, err := io.ReadAll(response)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to read load result")
		return
	}

	Success(c, gin.H{
		"message":  "Image loaded successfully from file",
		"filename": header.Filename,
		"result":   string(result),
	})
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

// InspectImage 获取镜像详细信息（类似 docker inspect）
func (h *Handler) InspectImage(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		Error(c, http.StatusBadRequest, "Image ID is required")
		return
	}

	ctx := c.Request.Context()

	inspectInfo, err := h.ImageService.InspectImage(ctx, imageID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to inspect image: "+err.Error())
		return
	}

	Success(c, inspectInfo)
}

// TagImage 为镜像添加标签
func (h *Handler) TagImage(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		Error(c, http.StatusBadRequest, "Image ID is required")
		return
	}

	var req model.TagImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()

	if err := h.ImageService.TagImage(ctx, imageID, req.Repo, req.Tag); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to tag image: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Image tagged successfully",
		"tag":     req.Repo + ":" + req.Tag,
	})
}

// GetImageHistory 获取镜像层历史
func (h *Handler) GetImageHistory(c *gin.Context) {
	imageID := c.Param("id")
	if imageID == "" {
		Error(c, http.StatusBadRequest, "Image ID is required")
		return
	}

	ctx := c.Request.Context()

	history, err := h.ImageService.GetImageHistory(ctx, imageID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get image history: "+err.Error())
		return
	}

	Success(c, history)
}

// SearchImages 搜索 Docker Hub 镜像
func (h *Handler) SearchImages(c *gin.Context) {
	term := c.Query("term")
	if term == "" {
		Error(c, http.StatusBadRequest, "Search term is required")
		return
	}

	limit := 25
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	ctx := c.Request.Context()

	results, err := h.ImageService.SearchImages(ctx, term, limit)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to search images: "+err.Error())
		return
	}

	Success(c, results)
}
