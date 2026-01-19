package handler

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// ListFiles 列出容器文件
func (h *Handler) ListFiles(c *gin.Context) {
	containerID := c.Param("id")
	path := c.Query("path")

	files, err := h.ContainerService.ListContainerFiles(c.Request.Context(), containerID, path)
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, files)
}

// GetFileContent 获取文件内容 (用于编辑)
func (h *Handler) GetFileContent(c *gin.Context) {
	containerID := c.Param("id")
	path := c.Query("path")

	if path == "" {
		Error(c, http.StatusBadRequest, "path is required")
		return
	}

	content, err := h.ContainerService.GetContainerFileContent(c.Request.Context(), containerID, path)
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, map[string]string{
		"content": string(content),
	})
}

// SaveFileContent 保存文件内容
func (h *Handler) SaveFileContent(c *gin.Context) {
	containerID := c.Param("id")
	var req struct {
		Path    string `json:"path" binding:"required"`
		Content string `json:"content"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.ContainerService.UploadFileToContainer(c.Request.Context(), containerID, req.Path, []byte(req.Content))
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, nil)
}

// DownloadFile 下载文件
func (h *Handler) DownloadFile(c *gin.Context) {
	containerID := c.Param("id")
	path := c.Query("path")

	if path == "" {
		c.String(http.StatusBadRequest, "path is required")
		return
	}

	content, err := h.ContainerService.GetContainerFileContent(c.Request.Context(), containerID, path)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	filename := filepath.Base(path)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Length", fmt.Sprintf("%d", len(content)))
	c.Writer.Write(content)
}

// UploadFile 上传文件 (Multipart)
func (h *Handler) UploadFile(c *gin.Context) {
	containerID := c.Param("id")
	path := c.Query("path") // 目标目录
	if path == "" {
		path = "/"
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	// 目标全路径
	targetPath := filepath.Join(path, fileHeader.Filename)

	err = h.ContainerService.UploadFileToContainer(c.Request.Context(), containerID, targetPath, content)
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, nil)
}

// DeleteFile 删除文件
func (h *Handler) DeleteFile(c *gin.Context) {
	containerID := c.Param("id")
	path := c.Query("path")

	if path == "" {
		Error(c, http.StatusBadRequest, "path is required")
		return
	}

	err := h.ContainerService.DeleteContainerFile(c.Request.Context(), containerID, path)
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, nil)
}

// CreateDirectory 创建目录
func (h *Handler) CreateDirectory(c *gin.Context) {
	containerID := c.Param("id")
	var req struct {
		Path string `json:"path" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.ContainerService.CreateContainerDir(c.Request.Context(), containerID, req.Path)
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, nil)
}

// RenameFile 重命名文件或目录
func (h *Handler) RenameFile(c *gin.Context) {
	containerID := c.Param("id")
	var req struct {
		OldPath string `json:"oldPath" binding:"required"`
		NewPath string `json:"newPath" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.ContainerService.RenameContainerFile(c.Request.Context(), containerID, req.OldPath, req.NewPath)
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, nil)
}
