package handler

import (
	"net/http"

	"whale-deck/backend/model"

	"github.com/gin-gonic/gin"
)

// ListRegistries 获取镜像源列表
func (h *Handler) ListRegistries(c *gin.Context) {
	registries, err := h.RegistryService.ListRegistries()
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to load registries")
		return
	}

	Success(c, registries)
}

// CreateRegistry 创建镜像源
func (h *Handler) CreateRegistry(c *gin.Context) {
	var req model.CreateRegistryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	newRegistry, err := h.RegistryService.CreateRegistry(req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to create registry")
		return
	}

	Success(c, newRegistry)
}

// UpdateRegistry 更新镜像源
func (h *Handler) UpdateRegistry(c *gin.Context) {
	registryID := c.Param("id")

	var req model.UpdateRegistryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	updatedRegistry, err := h.RegistryService.UpdateRegistry(registryID, req)
	if err != nil {
		if err.Error() == "registry not found" {
			Error(c, http.StatusNotFound, "Registry not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to update registry")
		return
	}

	Success(c, updatedRegistry)
}

// DeleteRegistry 删除镜像源
func (h *Handler) DeleteRegistry(c *gin.Context) {
	registryID := c.Param("id")

	if err := h.RegistryService.DeleteRegistry(registryID); err != nil {
		if err.Error() == "registry not found" {
			Error(c, http.StatusNotFound, "Registry not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to delete registry")
		return
	}

	Success(c, gin.H{"message": "Registry deleted successfully"})
}
