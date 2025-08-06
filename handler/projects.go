package handler

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/gin-gonic/gin"
	"github.com/whale-deck/whale-deck/storage"
	"gopkg.in/yaml.v3"
)

type ProjectInfo struct {
	Name           string            `json:"name"`
	Status         string            `json:"status"`
	ContainerCount int               `json:"containerCount"`
	RunningCount   int               `json:"runningCount"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	ComposeFile    string            `json:"composeFile,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
}

type CreateProjectRequest struct {
	Name        string `json:"name"`
	ComposeFile string `json:"composeFile"`
}

type ComposeService struct {
	Image       string            `yaml:"image,omitempty"`
	Build       interface{}       `yaml:"build,omitempty"`
	Ports       []string          `yaml:"ports,omitempty"`
	Environment []string          `yaml:"environment,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
	Depends_on  []string          `yaml:"depends_on,omitempty"`
	Networks    []string          `yaml:"networks,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty"`
}

type ComposeFile struct {
	Version  string                    `yaml:"version"`
	Services map[string]ComposeService `yaml:"services"`
	Networks map[string]interface{}    `yaml:"networks,omitempty"`
	Volumes  map[string]interface{}    `yaml:"volumes,omitempty"`
}

func (h *Handler) ListProjects(c *gin.Context) {
	ctx := context.Background()

	// 获取所有容器
	containers, err := h.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list containers")
		return
	}

	// 获取所有存储的项目
	storedProjects, err := h.projectStorage.List()
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list stored projects")
		return
	}

	// 创建项目映射
	projects := make(map[string]*ProjectInfo)
	for _, sp := range storedProjects {
		projects[sp.Name] = &ProjectInfo{
			Name:        sp.Name,
			Status:      sp.Status,
			CreatedAt:   sp.Created,
			UpdatedAt:   sp.Updated,
			ComposeFile: sp.ComposeFile,
			Labels:      sp.Labels,
		}
	}

	// 更新容器状态
	for _, container := range containers {
		if projectName, ok := container.Labels["com.docker.compose.project"]; ok {
			if projects[projectName] == nil {
				// 如果找到了一个未存储的项目，创建一个新的记录
				projects[projectName] = &ProjectInfo{
					Name:      projectName,
					Status:    "stopped",
					CreatedAt: time.Unix(container.Created, 0),
					UpdatedAt: time.Now(),
					Labels:    container.Labels,
				}
			}

			project := projects[projectName]
			project.ContainerCount++

			if container.State == "running" {
				project.RunningCount++
				project.Status = "running"
			}
		}
	}

	// 转换为切片并更新存储
	var result []ProjectInfo
	for name, project := range projects {
		if project.RunningCount > 0 {
			project.Status = "running"
		} else {
			project.Status = "stopped"
		}

		// 更新存储中的项目状态
		if err := h.projectStorage.UpdateStatus(name, project.Status); err != nil {
			// 记录错误但继续处理
			fmt.Printf("Warning: failed to update project status: %v\n", err)
		}

		result = append(result, *project)
	}

	h.Success(c, result)
}

func (h *Handler) GetProject(c *gin.Context) {
	projectName := c.Param("name")
	ctx := context.Background()

	// 获取项目的所有容器
	containers, err := h.dockerClient.ContainerList(ctx, container.ListOptions{
		All: true,
	})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list containers")
		return
	}

	var projectContainers []types.Container
	for _, container := range containers {
		if container.Labels["com.docker.compose.project"] == projectName {
			projectContainers = append(projectContainers, container)
		}
	}

	if len(projectContainers) == 0 {
		h.Error(c, http.StatusNotFound, "Project not found")
		return
	}

	// 计算项目状态
	runningCount := 0
	for _, container := range projectContainers {
		if container.State == "running" {
			runningCount++
		}
	}

	status := "stopped"
	if runningCount > 0 {
		status = "running"
	}

	project := ProjectInfo{
		Name:           projectName,
		Status:         status,
		ContainerCount: len(projectContainers),
		RunningCount:   runningCount,
		CreatedAt:      time.Unix(projectContainers[0].Created, 0),
	}

	h.Success(c, gin.H{
		"project":    project,
		"containers": projectContainers,
	})
}

func (h *Handler) GetProjectCompose(c *gin.Context) {
	projectName := c.Param("name")

	// 尝试在工作目录中查找 compose 文件
	workDir := "/tmp/compose-projects/" + projectName
	composeFiles := []string{
		filepath.Join(workDir, "docker-compose.yml"),
		filepath.Join(workDir, "docker-compose.yaml"),
		filepath.Join(workDir, "compose.yml"),
		filepath.Join(workDir, "compose.yaml"),
	}

	var composeContent string
	var foundFile string

	for _, file := range composeFiles {
		if content, err := os.ReadFile(file); err == nil {
			composeContent = string(content)
			foundFile = file
			break
		}
	}

	if composeContent == "" {
		h.Error(c, http.StatusNotFound, "Compose file not found for project")
		return
	}

	h.Success(c, gin.H{
		"file":    foundFile,
		"content": composeContent,
	})
}

func (h *Handler) CreateProject(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	// 验证 compose 文件格式
	var compose ComposeFile
	if err := yaml.Unmarshal([]byte(req.ComposeFile), &compose); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid compose file format")
		return
	}

	// 检查项目是否已存在
	existingProject, err := h.projectStorage.Get(req.Name)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to check project existence")
		return
	}
	if existingProject != nil {
		h.Error(c, http.StatusConflict, "Project already exists")
		return
	}

	// 创建项目记录
	project := &storage.Project{
		Name:        req.Name,
		ComposeFile: req.ComposeFile,
		Created:     time.Now(),
		Updated:     time.Now(),
		Status:      "creating",
		Labels:      make(map[string]string),
	}

	// 保存项目记录
	if err := h.projectStorage.Save(project); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to save project")
		return
	}

	// 获取项目目录
	projectDir := filepath.Join("data/projects", req.Name)

	// 启动项目
	cmd := exec.Command("docker", "compose", "-f", filepath.Join(projectDir, "docker-compose.yml"), "-p", req.Name, "up", "-d")
	cmd.Dir = projectDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		// 尝试使用 docker-compose 命令
		cmd = exec.Command("docker-compose", "-f", filepath.Join(projectDir, "docker-compose.yml"), "-p", req.Name, "up", "-d")
		cmd.Dir = projectDir
		output, err = cmd.CombinedOutput()
		if err != nil {
			// 更新项目状态为错误
			project.Status = "error"
			h.projectStorage.Save(project)
			h.Error(c, http.StatusInternalServerError, "Failed to start project: "+string(output))
			return
		}
	}

	// 更新项目状态为运行中
	project.Status = "running"
	if err := h.projectStorage.Save(project); err != nil {
		// 记录错误但不中断操作
		fmt.Printf("Warning: failed to update project status: %v\n", err)
	}

	h.Success(c, gin.H{
		"message": "Project created and started successfully",
		"output":  string(output),
	})
}

func (h *Handler) StartProject(c *gin.Context) {
	projectName := c.Param("name")

	// 获取项目信息
	project, err := h.projectStorage.Get(projectName)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to get project")
		return
	}
	if project == nil {
		h.Error(c, http.StatusNotFound, "Project not found")
		return
	}

	// 获取项目目录
	projectDir := filepath.Join("data/projects", projectName)
	composeFile := filepath.Join(projectDir, "docker-compose.yml")

	// 更新项目状态为启动中
	project.Status = "starting"
	if err := h.projectStorage.Save(project); err != nil {
		// 记录错误但继续操作
		fmt.Printf("Warning: failed to update project status: %v\n", err)
	}

	// 执行 docker compose up
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", projectName, "up", "-d")
	cmd.Dir = projectDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		// 如果新命令失败，尝试旧的 docker-compose 命令
		cmd = exec.Command("docker-compose", "-f", composeFile, "-p", projectName, "up", "-d")
		cmd.Dir = projectDir
		output, err = cmd.CombinedOutput()
		if err != nil {
			// 更新项目状态为错误
			project.Status = "error"
			h.projectStorage.Save(project)
			h.Error(c, http.StatusInternalServerError, "Failed to start project: "+string(output))
			return
		}
	}

	// 更新项目状态为运行中
	project.Status = "running"
	project.Updated = time.Now()
	if err := h.projectStorage.Save(project); err != nil {
		// 记录错误但不中断操作
		fmt.Printf("Warning: failed to update project status: %v\n", err)
	}

	h.Success(c, gin.H{
		"message": "Project started successfully",
		"output":  string(output),
	})
}

func (h *Handler) StopProject(c *gin.Context) {
	projectName := c.Param("name")

	// 获取项目信息
	project, err := h.projectStorage.Get(projectName)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to get project")
		return
	}
	if project == nil {
		h.Error(c, http.StatusNotFound, "Project not found")
		return
	}

	// 更新项目状态为停止中
	project.Status = "stopping"
	if err := h.projectStorage.Save(project); err != nil {
		// 记录错误但继续操作
		fmt.Printf("Warning: failed to update project status: %v\n", err)
	}

	// 获取项目目录
	projectDir := filepath.Join("data/projects", projectName)
	composeFile := filepath.Join(projectDir, "docker-compose.yml")

	// 执行 docker compose down
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", projectName, "down")
	cmd.Dir = projectDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		// 如果新命令失败，尝试旧的 docker-compose 命令
		cmd = exec.Command("docker-compose", "-f", composeFile, "-p", projectName, "down")
		cmd.Dir = projectDir
		output, err = cmd.CombinedOutput()
		if err != nil {
			// 如果 compose 命令失败，尝试通过容器标签停止
			ctx := context.Background()
			containers, err := h.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
			if err != nil {
				// 更新项目状态为错误
				project.Status = "error"
				h.projectStorage.Save(project)
				h.Error(c, http.StatusInternalServerError, "Failed to list containers")
				return
			}

			var stoppedCount int
			for _, cont := range containers {
				if cont.Labels["com.docker.compose.project"] == projectName {
					timeout := 10
					if err := h.dockerClient.ContainerStop(ctx, cont.ID, container.StopOptions{Timeout: &timeout}); err == nil {
						stoppedCount++
					}
				}
			}

			if stoppedCount == 0 {
				// 没有找到容器，可能已经停止
				project.Status = "stopped"
				project.Updated = time.Now()
				h.projectStorage.Save(project)
				h.Success(c, gin.H{
					"message": "Project already stopped",
				})
				return
			}
		}
	}

	// 更新项目状态为已停止
	project.Status = "stopped"
	project.Updated = time.Now()
	if err := h.projectStorage.Save(project); err != nil {
		// 记录错误但不中断操作
		fmt.Printf("Warning: failed to update project status: %v\n", err)
	}

	h.Success(c, gin.H{
		"message": "Project stopped successfully",
		"output":  string(output),
	})
}

func (h *Handler) DeleteProject(c *gin.Context) {
	projectName := c.Param("name")

	// 获取项目信息
	project, err := h.projectStorage.Get(projectName)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to get project")
		return
	}
	if project == nil {
		h.Error(c, http.StatusNotFound, "Project not found")
		return
	}

	// 更新项目状态为删除中
	project.Status = "deleting"
	if err := h.projectStorage.Save(project); err != nil {
		// 记录错误但继续操作
		fmt.Printf("Warning: failed to update project status: %v\n", err)
	}

	// 获取项目目录
	projectDir := filepath.Join("data/projects", projectName)
	composeFile := filepath.Join(projectDir, "docker-compose.yml")

	// 执行 docker compose down --volumes --remove-orphans
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", projectName, "down", "--volumes", "--remove-orphans")
	cmd.Dir = projectDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		// 如果新命令失败，尝试旧的 docker-compose 命令
		cmd = exec.Command("docker-compose", "-f", composeFile, "-p", projectName, "down", "--volumes", "--remove-orphans")
		cmd.Dir = projectDir
		output, err = cmd.CombinedOutput()
		if err != nil {
			// 如果 compose 命令失败，尝试通过容器标签删除
			ctx := context.Background()
			containers, err := h.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
			if err != nil {
				h.Error(c, http.StatusInternalServerError, "Failed to list containers")
				return
			}

			var deletedCount int
			for _, cont := range containers {
				if cont.Labels["com.docker.compose.project"] == projectName {
					// 停止容器
					timeout := 10
					h.dockerClient.ContainerStop(ctx, cont.ID, container.StopOptions{Timeout: &timeout})
					// 删除容器
					if err := h.dockerClient.ContainerRemove(ctx, cont.ID, container.RemoveOptions{
						RemoveVolumes: true,
						Force:         true,
					}); err == nil {
						deletedCount++
					}
				}
			}

			// 清理相关网络
			networks, _ := h.dockerClient.NetworkList(ctx, network.ListOptions{})
			for _, net := range networks {
				if strings.Contains(net.Name, projectName) {
					h.dockerClient.NetworkRemove(ctx, net.ID)
				}
			}

			if deletedCount == 0 {
				// 没有找到容器，继续删除项目记录
				fmt.Printf("Warning: no containers found for project %s\n", projectName)
			}
		}
	}

	// 删除项目记录
	if err := h.projectStorage.Delete(projectName); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to delete project record")
		return
	}

	h.Success(c, gin.H{
		"message": "Project deleted successfully",
		"output":  string(output),
	})
}
