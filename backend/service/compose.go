package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

	// 创建项目映射
	projects := make(map[string]*model.ComposeInfo)
	for _, sp := range storedProjects {
		projects[sp.Name] = &model.ComposeInfo{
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
				project.Status = "running"
			}
		}
	}

	// 转换为切片并更新存储
	var result []model.ComposeInfo
	for name, project := range projects {
		if project.RunningCount > 0 {
			project.Status = "running"
		} else {
			project.Status = "stopped"
		}

		// 更新存储中的项目状态
		if err := s.composeStorage.UpdateStatus(name, project.Status); err != nil {
			// 记录错误但继续处理
			utils.Logger.Warnf("Failed to update project status: %v", err)
		}

		result = append(result, *project)
	}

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

	return project, projectContainers, nil
}

// GetComposeFile 获取 Compose 文件内容
func (s *ComposeService) GetComposeFile(projectName string) (string, string, error) {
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
		return "", "", fmt.Errorf("compose file not found for project")
	}

	return foundFile, composeContent, nil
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
		Created:     time.Now(),
		Updated:     time.Now(),
		Status:      "creating",
		Labels:      make(map[string]string),
	}

	// 保存项目记录
	if err := s.composeStorage.Save(project); err != nil {
		return fmt.Errorf("failed to save project: %v", err)
	}

	// 获取项目目录
	projectDir := filepath.Join("data/projects", req.Name)

	// 启动项目
	output, err := s.runComposeCommand(projectDir, req.Name, "up", "-d")
	if err != nil {
		// 更新项目状态为错误
		project.Status = "error"
		s.composeStorage.Save(project)
		return fmt.Errorf("failed to start project: %s", string(output))
	}

	// 更新项目状态为运行中
	project.Status = "running"
	if err := s.composeStorage.Save(project); err != nil {
		// 记录错误但不中断操作
		utils.Logger.Warnf("Failed to update project status: %v", err)
	}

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

	// 获取项目目录
	projectDir := filepath.Join("data/projects", projectName)

	// 执行 docker compose up
	output, err := s.runComposeCommand(projectDir, projectName, "up", "-d")
	if err != nil {
		// 更新项目状态为错误
		project.Status = "error"
		s.composeStorage.Save(project)
		return fmt.Errorf("failed to start project: %s", string(output))
	}

	// 更新项目状态为运行中
	project.Status = "running"
	project.Updated = time.Now()
	if err := s.composeStorage.Save(project); err != nil {
		utils.Logger.Warnf("Failed to update project status: %v", err)
	}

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
	projectDir := filepath.Join("data/projects", projectName)

	// 执行 docker compose down
	output, err := s.runComposeCommand(projectDir, projectName, "down")
	if err != nil {
		// 如果 compose 命令失败，尝试通过容器标签停止
		if stopErr := s.stopComposeContainers(ctx, projectName); stopErr != nil {
			// 更新项目状态为错误
			project.Status = "error"
			s.composeStorage.Save(project)
			return fmt.Errorf("failed to stop project: %s", string(output))
		}
	}

	// 更新项目状态为已停止
	project.Status = "stopped"
	project.Updated = time.Now()
	if err := s.composeStorage.Save(project); err != nil {
		utils.Logger.Warnf("Failed to update project status: %v", err)
	}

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
