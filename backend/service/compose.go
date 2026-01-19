package service

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"time"

	"whale-deck/backend/model"
	"whale-deck/backend/storage"
	"whale-deck/backend/utils"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"gopkg.in/yaml.v3"
)

// ComposeService Compose 项目服务
type ComposeService struct {
	dockerClient   *DockerClient
	composeStorage *storage.ComposeStorage
}

// NewComposeService 创建新的 Compose 项目服务实例
func NewComposeService(dockerClient *DockerClient, composeStorage *storage.ComposeStorage) *ComposeService {
	return &ComposeService{
		dockerClient:   dockerClient,
		composeStorage: composeStorage,
	}
}

// ListComposes 获取 Compose 项目列表
func (s *ComposeService) ListComposes(ctx context.Context) ([]model.ComposeInfo, error) {
	// 获取所有容器
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %v", err)
	}

	// 获取所有存储的项目
	storedProjects, err := s.composeStorage.List()
	if err != nil {
		return nil, fmt.Errorf("failed to list stored projects: %v", err)
	}

	// 创建项目映射，同时记录哪些是存储的项目
	projects := make(map[string]*model.ComposeInfo)
	storedProjectNames := make(map[string]bool) // 跟踪已存储的项目
	for _, sp := range storedProjects {
		projects[sp.Name] = &model.ComposeInfo{
			Name:        sp.Name,
			Status:      sp.Status,
			Message:     sp.Message,
			CreatedAt:   sp.Created,
			UpdatedAt:   sp.Updated,
			ComposeFile: sp.ComposeFile,
			Labels:      sp.Labels,
		}
		storedProjectNames[sp.Name] = true
	}

	// 更新容器状态
	for _, container := range containers {
		if projectName, ok := container.Labels["com.docker.compose.project"]; ok {
			if projects[projectName] == nil {
				// 如果找到了一个未存储的项目，创建一个新的记录
				projects[projectName] = &model.ComposeInfo{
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
			}
		}
	}

	// 转换为切片并更新存储
	var result []model.ComposeInfo
	for name, project := range projects {
		// 如果状态是正在创建/拉取中，不要被运行状态覆盖，除非有错误
		isTransient := project.Status == "creating" || project.Status == "pulling" || project.Status == "starting" || project.Status == "stopping"

		// 只有非过渡状态才根据容器情况自动更新状态
		if !isTransient {
			oldStatus := project.Status
			if project.RunningCount > 0 {
				project.Status = "running"
			} else {
				project.Status = "stopped"
			}

			// 只有存储的项目且状态改变时才更新存储
			if project.Status != oldStatus && storedProjectNames[name] {
				if err := s.composeStorage.UpdateStatus(name, project.Status); err != nil {
					utils.Logger.Warnf("Failed to update project status: %v", err)
				}
			}
		}

		result = append(result, *project)
	}

	// 按名称排序，确保返回结果顺序稳定
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result, nil
}

// GetCompose 获取 Compose 项目详情
func (s *ComposeService) GetCompose(ctx context.Context, projectName string) (*model.ComposeInfo, []types.Container, error) {
	// 获取项目的所有容器
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list containers: %v", err)
	}

	var projectContainers []types.Container
	for _, container := range containers {
		if container.Labels["com.docker.compose.project"] == projectName {
			projectContainers = append(projectContainers, container)
		}
	}

	if len(projectContainers) == 0 {
		return nil, nil, fmt.Errorf("project not found")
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

	project := &model.ComposeInfo{
		Name:           projectName,
		Status:         status,
		ContainerCount: len(projectContainers),
		RunningCount:   runningCount,
		CreatedAt:      time.Unix(projectContainers[0].Created, 0),
	}

	// 尝试从存储中获取项目数据（如果是 WhaleDeck 管理的项目）
	storedProject, err := s.composeStorage.Get(projectName)
	if err == nil && storedProject != nil {
		project.ComposeFile = storedProject.ComposeFile
		project.EnvContent = storedProject.EnvContent
		project.Labels = storedProject.Labels
		project.CreatedAt = storedProject.Created
		project.UpdatedAt = storedProject.Updated
	}

	return project, projectContainers, nil
}

// GetComposeFile 获取 Compose 文件内容
func (s *ComposeService) GetComposeFile(projectName string) (string, string, error) {
	// 从存储中获取项目
	project, err := s.composeStorage.Get(projectName)
	if err != nil {
		return "", "", fmt.Errorf("failed to get project: %v", err)
	}
	if project == nil {
		return "", "", fmt.Errorf("project not found")
	}

	projectDir := s.getProjectDir(projectName)
	filePath := filepath.Join(projectDir, "docker-compose.yml")

	return filePath, project.ComposeFile, nil
}

// getProjectDir 获取项目目录 (返回绝对路径)
func (s *ComposeService) getProjectDir(projectName string) string {
	relPath := filepath.Join("data/projects", projectName)
	absPath, err := filepath.Abs(relPath)
	if err != nil {
		// 如果获取绝对路径失败，返回相对路径
		return relPath
	}
	return absPath
}

// CreateCompose 创建 Compose 项目
func (s *ComposeService) CreateCompose(req model.CreateComposeRequest) error {
	// 验证 compose 文件格式
	var compose model.ComposeFile
	if err := yaml.Unmarshal([]byte(req.ComposeFile), &compose); err != nil {
		return fmt.Errorf("invalid compose file format: %v", err)
	}

	// 检查项目是否已存在
	existingProject, err := s.composeStorage.Get(req.Name)
	if err != nil {
		return fmt.Errorf("failed to check project existence: %v", err)
	}
	if existingProject != nil {
		return fmt.Errorf("project already exists")
	}

	// 创建项目记录
	project := &model.ComposeProject{
		Name:        req.Name,
		ComposeFile: req.ComposeFile,
		EnvContent:  req.EnvContent,
		Created:     time.Now(),
		Updated:     time.Now(),
		Status:      "creating",
		Labels:      make(map[string]string),
	}

	// 保存项目记录（会创建目录和 docker-compose.yml 文件）
	if err := s.composeStorage.Save(project); err != nil {
		return fmt.Errorf("failed to save project: %v", err)
	}

	// 获取项目目录
	projectDir := s.getProjectDir(req.Name)
	projectName := req.Name

	// 在后台 goroutine 中执行 docker compose up（避免 API 超时）
	go func() {
		utils.Logger.Infof("Starting compose project %s in background", projectName)

		// 1. 拉取镜像
		s.composeStorage.UpdateStatusWithMessage(projectName, "pulling", "Pulling images...")
		if output, err := s.runComposeCommand(projectDir, projectName, "pull"); err != nil {
			utils.Logger.Warnf("Failed to pull images for project %s: %s", projectName, string(output))
			// 拉取失败不一定要终止，尝试继续启动
		}

		// 2. 启动容器
		s.composeStorage.UpdateStatusWithMessage(projectName, "creating", "Creating containers...")
		output, err := s.runComposeCommand(projectDir, projectName, "up", "-d")
		if err != nil {
			// 更新项目状态为错误
			utils.Logger.Errorf("Failed to start compose project %s: %s", projectName, string(output))
			errorMsg := string(output)
			if len(errorMsg) > 100 {
				errorMsg = errorMsg[:100] + "..." // 截断错误信息
			}
			s.composeStorage.UpdateStatusWithMessage(projectName, "error", errorMsg)
			return
		}

		// 更新项目状态为运行中
		utils.Logger.Infof("Compose project %s started successfully", projectName)
		s.composeStorage.UpdateStatusWithMessage(projectName, "running", "Project is running")
	}()

	return nil
}

// StartCompose 启动 Compose 项目
func (s *ComposeService) StartCompose(projectName string) error {
	// 获取项目信息
	project, err := s.composeStorage.Get(projectName)
	if err != nil {
		return fmt.Errorf("failed to get project: %v", err)
	}
	if project == nil {
		return fmt.Errorf("project not found")
	}

	// 更新项目状态为启动中
	project.Status = "starting"
	if err := s.composeStorage.Save(project); err != nil {
		utils.Logger.Warnf("Failed to update project status: %v", err)
	}

	// 在后台执行启动
	go func() {
		// 获取项目目录
		projectDir := s.getProjectDir(projectName)
		pName := projectName // 捕获变量

		// 执行 docker compose up
		output, err := s.runComposeCommand(projectDir, pName, "up", "-d")
		if err != nil {
			// 重新获取项目以避免并发更新冲突
			if p, e := s.composeStorage.Get(pName); e == nil && p != nil {
				p.Status = "error"
				// 限制错误消息长度
				errMsg := string(output)
				if len(errMsg) > 200 {
					errMsg = errMsg[:200] + "..."
				}
				p.Message = errMsg
				s.composeStorage.Save(p)
			}
			utils.Logger.Errorf("Failed to start project %s: %s", pName, string(output))
			return
		}

		// 更新项目状态为运行中
		if p, e := s.composeStorage.Get(pName); e == nil && p != nil {
			p.Status = "running"
			p.Message = ""
			p.Updated = time.Now()
			s.composeStorage.Save(p)
		}
	}()

	return nil
}

// StopCompose 停止 Compose 项目
func (s *ComposeService) StopCompose(ctx context.Context, projectName string) error {
	// 获取项目信息
	project, err := s.composeStorage.Get(projectName)
	if err != nil {
		return fmt.Errorf("failed to get project: %v", err)
	}
	if project == nil {
		return fmt.Errorf("project not found")
	}

	// 更新项目状态为停止中
	project.Status = "stopping"
	if err := s.composeStorage.Save(project); err != nil {
		utils.Logger.Warnf("Failed to update project status: %v", err)
	}

	// 获取项目目录
	projectDir := s.getProjectDir(projectName)

	// 后台执行停止
	go func() {
		pName := projectName
		// 执行 docker compose down
		output, err := s.runComposeCommand(projectDir, pName, "down")
		if err != nil {
			// 如果 compose 命令失败，尝试通过容器标签停止
			if stopErr := s.stopComposeContainers(ctx, pName); stopErr != nil {
				// 更新项目状态为错误
				if p, e := s.composeStorage.Get(pName); e == nil && p != nil {
					p.Status = "error"
					p.Message = string(output)
					s.composeStorage.Save(p)
				}
				utils.Logger.Errorf("Failed to stop project %s: %v", pName, err)
				return
			}
		}

		// 更新项目状态为已停止
		if p, e := s.composeStorage.Get(pName); e == nil && p != nil {
			p.Status = "stopped"
			p.Message = ""
			p.Updated = time.Now()
			s.composeStorage.Save(p)
		}
	}()

	return nil
}

// DeleteCompose 删除 Compose 项目
func (s *ComposeService) DeleteCompose(ctx context.Context, projectName string) error {
	// 获取项目信息
	project, err := s.composeStorage.Get(projectName)
	if err != nil {
		return fmt.Errorf("failed to get project: %v", err)
	}
	if project == nil {
		return fmt.Errorf("project not found")
	}

	// 更新项目状态为删除中
	project.Status = "deleting"
	if err := s.composeStorage.Save(project); err != nil {
		utils.Logger.Warnf("Failed to update project status: %v", err)
	}

	// 获取项目目录
	projectDir := filepath.Join("data/projects", projectName)

	// 执行 docker compose down --volumes --remove-orphans
	output, err := s.runComposeCommand(projectDir, projectName, "down", "--volumes", "--remove-orphans")
	if err != nil {
		// 如果 compose 命令失败，尝试通过容器标签删除
		if deleteErr := s.deleteComposeContainers(ctx, projectName); deleteErr != nil {
			return fmt.Errorf("failed to delete project: %s", string(output))
		}
	}

	// 删除项目记录
	if err := s.composeStorage.Delete(projectName); err != nil {
		return fmt.Errorf("failed to delete project record: %v", err)
	}

	return nil
}

// runComposeCommand 运行 docker compose 命令的辅助函数
func (s *ComposeService) runComposeCommand(projectDir, projectName string, args ...string) ([]byte, error) {
	composeFile := filepath.Join(projectDir, "docker-compose.yml")

	// 构建命令参数
	cmdArgs := []string{"compose", "-f", composeFile, "-p", projectName}
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.Command("docker", cmdArgs...)
	cmd.Dir = projectDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		// 如果新命令失败，尝试旧的 docker-compose 命令
		cmdArgs = []string{"-f", composeFile, "-p", projectName}
		cmdArgs = append(cmdArgs, args...)

		cmd = exec.Command("docker-compose", cmdArgs...)
		cmd.Dir = projectDir
		return cmd.CombinedOutput()
	}

	return output, nil
}

// stopComposeContainers 通过容器标签停止容器
func (s *ComposeService) stopComposeContainers(ctx context.Context, projectName string) error {
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return fmt.Errorf("failed to list containers: %v", err)
	}

	var stoppedCount int
	for _, cont := range containers {
		if cont.Labels["com.docker.compose.project"] == projectName {
			timeout := 10
			if err := s.dockerClient.ContainerStop(ctx, cont.ID, container.StopOptions{Timeout: &timeout}); err == nil {
				stoppedCount++
			}
		}
	}

	if stoppedCount == 0 {
		return fmt.Errorf("no containers found for project %s", projectName)
	}

	return nil
}

// deleteComposeContainers 通过容器标签删除容器
func (s *ComposeService) deleteComposeContainers(ctx context.Context, projectName string) error {
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return fmt.Errorf("failed to list containers: %v", err)
	}

	var deletedCount int
	for _, cont := range containers {
		if cont.Labels["com.docker.compose.project"] == projectName {
			// 停止容器
			timeout := 10
			s.dockerClient.ContainerStop(ctx, cont.ID, container.StopOptions{Timeout: &timeout})
			// 删除容器
			if err := s.dockerClient.ContainerRemove(ctx, cont.ID, container.RemoveOptions{
				RemoveVolumes: true,
				Force:         true,
			}); err == nil {
				deletedCount++
			}
		}
	}

	// 清理相关网络
	networks, _ := s.dockerClient.NetworkList(ctx, network.ListOptions{})
	for _, net := range networks {
		if net.Name == projectName+"_default" || net.Labels["com.docker.compose.project"] == projectName {
			s.dockerClient.NetworkRemove(ctx, net.ID)
		}
	}

	if deletedCount == 0 {
		return fmt.Errorf("no containers found for project %s", projectName)
	}

	return nil
}

// UpdateCompose 更新 Compose 项目
func (s *ComposeService) UpdateCompose(projectName string, req model.UpdateComposeRequest) error {
	// 获取项目信息
	project, err := s.composeStorage.Get(projectName)
	if err != nil {
		return fmt.Errorf("failed to get project: %v", err)
	}
	if project == nil {
		return fmt.Errorf("project not found")
	}

	// 验证新的 compose 文件格式
	var compose model.ComposeFile
	if err := yaml.Unmarshal([]byte(req.ComposeFile), &compose); err != nil {
		return fmt.Errorf("invalid compose file format: %v", err)
	}

	// 更新项目的 compose 文件
	project.ComposeFile = req.ComposeFile
	project.EnvContent = req.EnvContent
	project.Updated = time.Now()

	// 保存项目记录 (会自动写入 compose 文件和 .env 文件)
	if err := s.composeStorage.Save(project); err != nil {
		return fmt.Errorf("failed to save project: %v", err)
	}

	// 如果需要重新创建，执行 docker compose up -d --force-recreate
	if req.Recreate {
		// 更新状态
		project.Status = "starting"
		s.composeStorage.Save(project)

		go func() {
			pName := projectName
			projectDir := s.getProjectDir(pName) // Re-fetch or use variable? Safe to use helper.

			args := []string{"up", "-d", "--force-recreate"}
			output, err := s.runComposeCommand(projectDir, pName, args...)
			if err != nil {
				if p, e := s.composeStorage.Get(pName); e == nil && p != nil {
					p.Status = "error"
					p.Message = string(output)
					s.composeStorage.Save(p)
				}
				utils.Logger.Errorf("Failed to recreate project %s: %s", pName, string(output))
				return
			}

			// Success
			if p, e := s.composeStorage.Get(pName); e == nil && p != nil {
				p.Status = "running"
				p.Message = ""
				s.composeStorage.Save(p)
			}
		}()
	}

	return nil
}

// ScaleCompose 扩展 Compose 服务副本数
func (s *ComposeService) ScaleCompose(projectName string, req model.ScaleComposeRequest) error {
	// 获取项目信息
	project, err := s.composeStorage.Get(projectName)
	if err != nil {
		return fmt.Errorf("failed to get project: %v", err)
	}
	if project == nil {
		return fmt.Errorf("project not found")
	}

	// 获取项目目录
	projectDir := filepath.Join("data/projects", projectName)

	// 执行 docker compose up -d --scale service=replicas
	scaleArg := fmt.Sprintf("%s=%d", req.Service, req.Replicas)
	output, err := s.runComposeCommand(projectDir, projectName, "up", "-d", "--scale", scaleArg)
	if err != nil {
		return fmt.Errorf("failed to scale service: %s", string(output))
	}

	// 更新项目时间
	project.Updated = time.Now()
	if err := s.composeStorage.Save(project); err != nil {
		utils.Logger.Warnf("Failed to update project: %v", err)
	}

	return nil
}

// GetComposeLogs 获取 Compose 项目日志
func (s *ComposeService) GetComposeLogs(ctx context.Context, projectName, tail string) ([]model.ComposeLogEntry, error) {
	// 获取项目的所有容器
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %v", err)
	}

	var projectContainers []string
	containerServiceMap := make(map[string]string)
	for _, cont := range containers {
		if cont.Labels["com.docker.compose.project"] == projectName {
			projectContainers = append(projectContainers, cont.ID)
			serviceName := cont.Labels["com.docker.compose.service"]
			containerServiceMap[cont.ID] = serviceName
		}
	}

	if len(projectContainers) == 0 {
		return nil, fmt.Errorf("project not found")
	}

	var logs []model.ComposeLogEntry

	// 获取每个容器的日志
	for _, containerID := range projectContainers {
		serviceName := containerServiceMap[containerID]

		logsReader, err := s.dockerClient.ContainerLogs(ctx, containerID, container.LogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Tail:       tail,
			Timestamps: true,
		})
		if err != nil {
			continue
		}

		// 读取日志内容
		buf := make([]byte, 32*1024)
		for {
			n, err := logsReader.Read(buf)
			if n > 0 {
				// Docker 日志格式：8 字节头 + 内容
				content := buf[:n]
				if len(content) > 8 {
					logLine := string(content[8:])
					logs = append(logs, model.ComposeLogEntry{
						Service:   serviceName,
						Container: containerID[:12],
						Log:       logLine,
					})
				}
			}
			if err != nil {
				break
			}
		}
		logsReader.Close()
	}

	return logs, nil
}
