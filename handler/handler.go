package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/whale-deck/whale-deck/docker"
	"github.com/whale-deck/whale-deck/storage"
)

type Handler struct {
	dockerClient   *docker.Client
	upgrader       websocket.Upgrader
	projectStorage *storage.ProjectStorage
}

func NewHandler(dockerClient *docker.Client) *Handler {
	projectStorage, err := storage.NewProjectStorage("data/projects")
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize project storage: %v", err))
	}

	return &Handler{
		dockerClient: dockerClient,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源
			},
		},
		projectStorage: projectStorage,
	}
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (h *Handler) Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

func (h *Handler) Error(c *gin.Context, code int, message string) {
	c.JSON(code, Response{
		Code:    -1,
		Message: message,
	})
}
