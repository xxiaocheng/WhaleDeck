package handler

import (
	"context"
	"net/http"

	"whale-deck/backend/model"

	"github.com/gin-gonic/gin"
)

// ListComposes 获取 Compose 项目列表
func (h *Handler) ListComposes(c *gin.Context) {
	ctx := context.Background()

	composes, err := h.ComposeService.ListComposes(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list compose projects")
		return
	}

	Success(c, composes)
}

// GetCompose 获取 Compose 项目详情
func (h *Handler) GetCompose(c *gin.Context) {
	projectName := c.Param("name")
	ctx := context.Background()

	project, containers, err := h.ComposeService.GetCompose(ctx, projectName)
	if err != nil {
		Error(c, http.StatusNotFound, "Compose project not found")
		return
	}

	Success(c, gin.H{
		"project":    project,
		"containers": containers,
	})
}

// GetComposeFile 获取 Compose 文件内容
func (h *Handler) GetComposeFile(c *gin.Context) {
	projectName := c.Param("name")

	foundFile, composeContent, err := h.ComposeService.GetComposeFile(projectName)
	if err != nil {
		Error(c, http.StatusNotFound, "Compose file not found for project")
		return
	}

	Success(c, gin.H{
		"file":    foundFile,
		"content": composeContent,
	})
}

// CreateCompose 创建 Compose 项目
func (h *Handler) CreateCompose(c *gin.Context) {
	var req model.CreateComposeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.ComposeService.CreateCompose(req); err != nil {
		if err.Error() == "project already exists" {
			Error(c, http.StatusConflict, "Project already exists")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to create project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project created and started successfully",
	})
}

// StartCompose 启动 Compose 项目
func (h *Handler) StartCompose(c *gin.Context) {
	projectName := c.Param("name")

	if err := h.ComposeService.StartCompose(projectName); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to start project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project started successfully",
	})
}

// StopCompose 停止 Compose 项目
func (h *Handler) StopCompose(c *gin.Context) {
	projectName := c.Param("name")
	ctx := context.Background()

	if err := h.ComposeService.StopCompose(ctx, projectName); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to stop project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project stopped successfully",
	})
}

// DeleteCompose 删除 Compose 项目
func (h *Handler) DeleteCompose(c *gin.Context) {
	projectName := c.Param("name")
	ctx := context.Background()

	if err := h.ComposeService.DeleteCompose(ctx, projectName); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to delete project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project deleted successfully",
	})
}
