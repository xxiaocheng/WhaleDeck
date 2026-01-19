package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	json "github.com/bytedance/sonic"

	"whale-deck/backend/model"
	"whale-deck/backend/utils"

	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/registry"
)

// ImageService 镜像服务
type ImageService struct {
	dockerClient     *DockerClient
	containerService *ContainerService // 用于重启容器

	// 异步拉取跟踪
	pullsMu sync.RWMutex
	pulls   map[string]*ImagePullTask

	// 镜像更新检查相关
	updateStatusMu  sync.RWMutex
	updateStatus    map[string]*ImageUpdateStatus // key: imageID
	stopUpdateCheck chan struct{}
	isCheckRunning  bool

	// 镜像更新任务跟踪
	updateTasksMu sync.RWMutex
	updateTasks   map[string]*ImageUpdateTask // key: taskID
}

// NewImageService 创建新的镜像服务实例
func NewImageService(dockerClient *DockerClient) *ImageService {
	service := &ImageService{
		dockerClient:    dockerClient,
		pulls:           make(map[string]*ImagePullTask),
		updateStatus:    make(map[string]*ImageUpdateStatus),
		updateTasks:     make(map[string]*ImageUpdateTask),
		stopUpdateCheck: make(chan struct{}),
	}

	// 加载持久化的更新状态
	service.loadUpdateStatus()

	// 启动定期更新检查
	service.StartPeriodicUpdateCheck(30 * time.Minute) // 每30分钟检查一次

	return service
}

// SetContainerService 设置容器服务（解决循环依赖）
func (s *ImageService) SetContainerService(containerService *ContainerService) {
	s.containerService = containerService
}

// ImagePullTask 表示一个异步镜像拉取任务， 在拉取镜像时使用
type ImagePullTask struct {
	ID        string
	Image     string
	Status    string // pulling | success | failed
	Message   string
	StartedAt time.Time
	UpdatedAt time.Time
}

// ImageUpdateStatus 镜像更新状态， 在检查镜像更新时使用
type ImageUpdateStatus struct {
	ImageID       string    `json:"imageId"`
	RepoTag       string    `json:"repoTag"`
	HasUpdate     bool      `json:"hasUpdate"`
	CurrentDigest string    `json:"currentDigest"`
	LatestDigest  string    `json:"latestDigest"`
	LastChecked   time.Time `json:"lastChecked"`
	CheckError    string    `json:"checkError,omitempty"`
	IsUpdating    bool      `json:"isUpdating,omitempty"` // 是否正在更新中
}

// ImageUpdateTask 镜像更新任务， 在更新镜像时使用
type ImageUpdateTask struct {
	ID                string     `json:"id"`
	ImageID           string     `json:"imageId"`
	RepoTag           string     `json:"repoTag"`
	Status            string     `json:"status"`            // updating | success | failed | timeout
	Message           string     `json:"message"`           // 状态消息
	Progress          int        `json:"progress"`          // 进度 0-100

	StartedAt         time.Time  `json:"startedAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
	CompletedAt       *time.Time `json:"completedAt,omitempty"`
}

var (
	// 拉取任务状态（内部使用）
	PullingStatus = "pulling"
	SuccessStatus = "success"
	FailedStatus  = "failed"
	// canceledStatus = "canceled" // 取消

	// 镜像更新任务状态（内部使用）
	UpdatingStatus = "updating"
	TimeoutStatus  = "timeout"
)

// 镜像状态常量（用于前端显示）
const (
	ImageStatusAvailable = "available"  // 可用
	ImageStatusHasUpdate = "has-update" // 有更新
	ImageStatusUpdating  = "updating"   // 更新中
	ImageStatusPulling   = "pulling"    // 拉取中
	ImageStatusFailed    = "failed"     // 失败
)

var TaskIDPrefix = "pull-"

type ListImagesFilter struct {
	Names []string
}

// ListImages 获取镜像列表
func (s *ImageService) ListImages(ctx context.Context, f *ListImagesFilter) ([]model.ImageInfo, error) {
	opts := image.ListOptions{}
	if f != nil && len(f.Names) > 0 {
		fs := filters.NewArgs()
		for _, name := range f.Names {
			if name != "" {
				// 为 reference filter 添加通配符以支持模糊搜索
				if !strings.Contains(name, "*") {
					name = "*" + name + "*"
				}
				fs.Add("reference", name)
			}
		}
		opts.Filters = fs
	}

	images, err := s.dockerClient.ImageList(ctx, opts)
	if err != nil {
		return nil, err
	}

	var result []model.ImageInfo

	// 合并处于拉取中的任务（这些可能尚未出现在 ImageList 中）
	s.pullsMu.RLock()
	for _, task := range s.pulls {
		// 简单的名称过滤
		if f != nil && len(f.Names) > 0 {
			matched := false
			for _, name := range f.Names {
				cleanName := strings.ReplaceAll(name, "*", "")
				if strings.Contains(task.Image, cleanName) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		if task.Status == PullingStatus || task.Status == FailedStatus {
			status := ImageStatusPulling
			if task.Status == FailedStatus {
				status = ImageStatusFailed
			}
			result = append(result, model.ImageInfo{
				ID:       task.ID,
				RepoTags: []string{task.Image},
				Created:  task.StartedAt,
				Size:     0,
				Labels:   map[string]string{},
				Status:   status,
				PullID:   task.ID,
				Message:  task.Message,
			})
		}
	}
	s.pullsMu.RUnlock()

	for _, img := range images {
		imageInfo := model.ImageInfo{
			ID:       img.ID[7:19], // 移除 "sha256:" 前缀，只保留前12位
			RepoTags: img.RepoTags,
			Created:  time.Unix(img.Created, 0),
			Size:     img.Size,
			Labels:   img.Labels,
			Status:   ImageStatusAvailable, // 默认状态
		}

		// 检查是否有更新状态或正在更新
		s.updateStatusMu.RLock()
		if updateStatus, exists := s.updateStatus[img.ID]; exists {
			if updateStatus.IsUpdating {
				imageInfo.Status = ImageStatusUpdating
				// 查找对应的更新任务获取进度
				s.updateTasksMu.RLock()
				for _, task := range s.updateTasks {
					if task.ImageID == img.ID && task.Status == UpdatingStatus {
						imageInfo.Progress = task.Progress
						break
					}
				}
				s.updateTasksMu.RUnlock()
			} else if updateStatus.HasUpdate {
				imageInfo.Status = ImageStatusHasUpdate
			}
		}
		s.updateStatusMu.RUnlock()

		result = append(result, imageInfo)
	}

	return result, nil
}

// SaveImage 保存镜像(导出镜像)
func (s *ImageService) SaveImage(ctx context.Context, imageID string) (io.ReadCloser, error) {
	inspect, err := s.InspectImage(ctx, imageID)
	tags := inspect.RepoTags
	if err != nil || len(tags) == 0 {
		return s.dockerClient.ImageSave(ctx, []string{imageID})
	} else {
		// 尽量先使用tag 来保存，这样load 会直接带有仓库:tag
		utils.LogWithRequestID(ctx).Infof("save image %s with tags %v", imageID, tags)
		return s.dockerClient.ImageSave(ctx, tags)
	}

}

// LoadImage 加载镜像(从文件)
func (s *ImageService) LoadImage(ctx context.Context, source io.Reader) (io.ReadCloser, error) {
	// 使用 ImageLoad API，这样可以保留原始的标签和层信息
	loadResponse, err := s.dockerClient.ImageLoad(ctx, source)
	if err != nil {
		return nil, fmt.Errorf("failed to load image: %w", err)
	}
	return loadResponse.Body, nil
}

// InspectImage 获取镜像详细信息(类似 docker inspect)
func (s *ImageService) InspectImage(ctx context.Context, imageID string) (*model.ImageInspectInfo, error) {
	// 获取镜像详细信息
	inspect, err := s.dockerClient.ImageInspect(ctx, imageID)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect image: %w", err)
	}

	// 转换为我们自定义的格式
	result := &model.ImageInspectInfo{
		ID:            inspect.ID,
		RepoTags:      inspect.RepoTags,
		RepoDigests:   inspect.RepoDigests,
		Parent:        inspect.Parent,
		Comment:       inspect.Comment,
		Created:       inspect.Created,
		DockerVersion: inspect.DockerVersion,
		Author:        inspect.Author,
		Architecture:  inspect.Architecture,
		OS:            inspect.Os,
		Size:          inspect.Size,
		GraphDriver:   inspect.GraphDriver,
		RootFS:        inspect.RootFS,
		Metadata:      inspect.Metadata,
	}

	// 处理 Config
	if inspect.Config != nil {
		result.Config = &model.ImageConfig{
			User:         inspect.Config.User,
			ExposedPorts: inspect.Config.ExposedPorts,
			Env:          inspect.Config.Env,
			Cmd:          inspect.Config.Cmd,
			Healthcheck:  inspect.Config.Healthcheck,
			Volumes:      inspect.Config.Volumes,
			WorkingDir:   inspect.Config.WorkingDir,
			Entrypoint:   inspect.Config.Entrypoint,
			OnBuild:      inspect.Config.OnBuild,
			Labels:       inspect.Config.Labels,
			StopSignal:   inspect.Config.StopSignal,
			Shell:        inspect.Config.Shell,
		}
	}

	return result, nil
}

// DeleteImage 删除镜像
func (s *ImageService) DeleteImage(ctx context.Context, imageID string, force bool, noPrune bool) ([]image.DeleteResponse, error) {
	if strings.HasPrefix(imageID, TaskIDPrefix) {
		s.deleteTask(imageID)
		return nil, nil
	}

	options := image.RemoveOptions{
		Force:         force,
		PruneChildren: !noPrune,
	}

	return s.dockerClient.ImageRemove(ctx, imageID, options)
}

// UpdateImage 更新镜像
func (s *ImageService) UpdateImage(ctx context.Context, imageID string, req model.UpdateImageRequest) (*model.UpdateImageResponse, error) {
	// 获取镜像信息
	inspect, err := s.dockerClient.ImageInspect(ctx, imageID)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect image: %w", err)
	}

	// 检查镜像标签
	if len(inspect.RepoTags) == 0 {
		return nil, errors.New("image has no repo tags")
	}

	repoTag := inspect.RepoTags[0]
	if repoTag == "<none>:<none>" {
		return nil, errors.New("image has no valid repo tag")
	}

	// 检查镜像是否正在更新中
	s.updateStatusMu.RLock()
	if status, exists := s.updateStatus[imageID]; exists && status.IsUpdating {
		s.updateStatusMu.RUnlock()
		return &model.UpdateImageResponse{
			Status:  UpdatingStatus,
			Message: "镜像正在更新中",
		}, nil
	}
	s.updateStatusMu.RUnlock()

	// 创建更新任务
	taskID := utils.NewUUID()
	task := &ImageUpdateTask{
		ID:                taskID,
		ImageID:           imageID,
		RepoTag:           repoTag,
		Status:            UpdatingStatus,
		Message:           "开始更新镜像",
		Progress:          0,
		StartedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// 存储任务
	s.updateTasksMu.Lock()
	s.updateTasks[taskID] = task
	s.updateTasksMu.Unlock()

	// 设置更新状态
	s.updateStatusMu.Lock()
	if status, exists := s.updateStatus[imageID]; exists {
		status.IsUpdating = true
	} else {
		s.updateStatus[imageID] = &ImageUpdateStatus{
			ImageID:    imageID,
			RepoTag:    repoTag,
			HasUpdate:  false,
			IsUpdating: true,
		}
	}
	s.updateStatusMu.Unlock()

	// 在后台执行更新
	go s.performImageUpdate(context.Background(), taskID)

	// 检查是否需要立即返回（超时处理）
	select {
	case <-time.After(10 * time.Second):
		return &model.UpdateImageResponse{
			Status:         TimeoutStatus,
			Message:        "镜像更新超时，已在后台继续更新",
			BackgroundTask: true,
			UpdateID:       taskID,
		}, nil
	case <-s.waitForUpdateCompletion(taskID, 10*time.Second):
		// 在10秒内完成了
		task := s.getUpdateTask(taskID)
		if task != nil {
			return &model.UpdateImageResponse{
				Status:  task.Status,
				Message: task.Message,
			}, nil
		}
	}

	return &model.UpdateImageResponse{
		Status:         UpdatingStatus,
		Message:        "镜像更新中",
		BackgroundTask: true,
		UpdateID:       taskID,
	}, nil
}

// StartAsyncPull 异步镜像拉取，返回 pullId
func (s *ImageService) StartAsyncPull(imageRef string) (string, error) {
	// 创建任务
	pullID := TaskIDPrefix + utils.NewUUID()
	task := &ImagePullTask{
		ID:        pullID,
		Image:     imageRef,
		Status:    PullingStatus,
		StartedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.pullsMu.Lock()
	s.pulls[pullID] = task
	s.pullsMu.Unlock()

	// 后台 goroutine 执行实际拉取
	go func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		rc, err := s.dockerClient.ImagePull(ctx, imageRef, image.PullOptions{})
		if err != nil {
			s.updateTaskFailed(pullID, err.Error())
			return
		}
		defer rc.Close()

		// 简单地读取所有拉取输出，检查错误
		decoder := json.ConfigFastest.NewDecoder(rc)
		for {
			var event map[string]interface{}
			if err := decoder.Decode(&event); err != nil {
				if err == io.EOF {
					break
				}
				s.updateTaskFailed(pullID, err.Error())
				return
			}

			// 检查错误
			if errorMsg, ok := event["error"].(string); ok && errorMsg != "" {
				s.updateTaskFailed(pullID, errorMsg)
				return
			}
			if errorDetail, ok := event["errorDetail"].(map[string]interface{}); ok {
				if msg, ok := errorDetail["message"].(string); ok && msg != "" {
					s.updateTaskFailed(pullID, msg)
					return
				}
			}
		}

		s.updateTaskSuccess(pullID)
	}()

	return pullID, nil
}

// GetPullTask 获取任务状态
func (s *ImageService) GetPullTask(pullID string) (ImagePullTask, bool) {
	s.pullsMu.RLock()
	defer s.pullsMu.RUnlock()
	t, ok := s.pulls[pullID]
	if !ok {
		return ImagePullTask{}, false
	}
	return *t, true
}

func (s *ImageService) updateTaskFailed(pullID string, msg string) {
	s.pullsMu.Lock()
	if t, ok := s.pulls[pullID]; ok {
		t.Status = FailedStatus
		t.Message = msg
		t.UpdatedAt = time.Now()
	}
	s.pullsMu.Unlock()
}

func (s *ImageService) updateTaskSuccess(pullID string) {
	s.pullsMu.Lock()
	if t, ok := s.pulls[pullID]; ok {
		t.Status = SuccessStatus
		t.UpdatedAt = time.Now()
	}
	s.pullsMu.Unlock()
}

func (s *ImageService) deleteTask(pullID string) {
	s.pullsMu.Lock()
	delete(s.pulls, pullID)
	s.pullsMu.Unlock()
}

// StartPeriodicUpdateCheck 启动定期更新检查
func (s *ImageService) StartPeriodicUpdateCheck(interval time.Duration) {
	s.updateStatusMu.Lock()
	if s.isCheckRunning {
		s.updateStatusMu.Unlock()
		return
	}
	s.isCheckRunning = true
	s.updateStatusMu.Unlock()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// 立即执行一次检查
		s.checkAllImagesUpdate()

		for {
			select {
			case <-ticker.C:
				s.checkAllImagesUpdate()
			case <-s.stopUpdateCheck:
				s.updateStatusMu.Lock()
				s.isCheckRunning = false
				s.updateStatusMu.Unlock()
				return
			}
		}
	}()
}

// StopPeriodicUpdateCheck 停止定期更新检查
func (s *ImageService) StopPeriodicUpdateCheck() {
	select {
	case s.stopUpdateCheck <- struct{}{}:
	default:
	}
}

// checkAllImagesUpdate 检查所有镜像的更新状态
func (s *ImageService) checkAllImagesUpdate() {
	utils.Logger.Info("start check all images update")

	// 使用较短的超时时间来获取镜像列表
	listCtx, listCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer listCancel()

	images, err := s.dockerClient.ImageList(listCtx, image.ListOptions{})
	if err != nil {
		utils.Logger.Errorf("Failed to list images for update check: %v", err)
		return
	}

	// 使用 WaitGroup 来等待所有检查完成
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 5) // 限制并发数量为5

	for _, img := range images {
		// 只检查有标签的镜像
		if len(img.RepoTags) == 0 {
			continue
		}

		for _, repoTag := range img.RepoTags {
			if repoTag == "<none>:<none>" {
				// 跳过没有标签的镜像
				continue
			}

			wg.Add(1)
			go func(imageID, repoTag string) {
				defer wg.Done()
				semaphore <- struct{}{}        // 获取信号量
				defer func() { <-semaphore }() // 释放信号量

				// 为每个镜像检查创建独立的上下文，避免共享上下文导致的取消问题
				checkCtx, checkCancel := context.WithTimeout(context.Background(), 1*time.Minute)
				defer checkCancel()

				hasUpdate, currentDigest, latestDigest, err := s.CheckImageUpdate(checkCtx, imageID, repoTag)

				s.updateStatusMu.Lock()
				status := &ImageUpdateStatus{
					ImageID:       imageID,
					RepoTag:       repoTag,
					HasUpdate:     hasUpdate,
					CurrentDigest: currentDigest,
					LatestDigest:  latestDigest,
					LastChecked:   time.Now(),
				}

				if err != nil {
					status.CheckError = err.Error()
					utils.Logger.Warnf("Failed to check image update for %s (%s): %v", repoTag, imageID, err)
				} else {
					utils.Logger.Infof("Checked image update for %s (%s): hasUpdate=%v", repoTag, imageID, hasUpdate)
				}

				s.updateStatus[imageID] = status
				s.updateStatusMu.Unlock()
			}(img.ID, repoTag)
		}
	}

	// 等待所有检查完成，但设置最大等待时间
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		utils.Logger.Info("All image update checks completed")
	case <-time.After(10 * time.Minute):
		utils.Logger.Warn("Image update check timeout, some checks may still be running")
	}

	// 保存更新状态到文件
	s.saveUpdateStatus()
}

// CheckImageUpdate 检查指定镜像是否有更新
func (s *ImageService) CheckImageUpdate(ctx context.Context, imageID, repoTag string) (bool, string, string, error) {
	// 获取本地镜像信息
	localInspect, err := s.dockerClient.ImageInspect(ctx, imageID)
	if err != nil {
		return false, "", "", fmt.Errorf("failed to inspect local image: %w", err)
	}

	// 解析镜像名称和标签
	parts := strings.Split(repoTag, ":")
	if len(parts) != 2 {
		return false, "", "", fmt.Errorf("invalid repo tag format: %s", repoTag)
	}

	imageName := parts[0]
	tag := parts[1]

	// 获取远程镜像的 manifest 信息
	remoteDigest, err := s.getRemoteImageDigest(ctx, imageName, tag)
	if err != nil {
		return false, "", "", fmt.Errorf("failed to get remote image digest: %w", err)
	}

	// 比较本地和远程的 digest
	var localDigest string
	if len(localInspect.RepoDigests) > 0 {
		// 从 RepoDigests 中提取 digest
		for _, repoDigest := range localInspect.RepoDigests {
			if strings.Contains(repoDigest, imageName) {
				parts := strings.Split(repoDigest, "@")
				if len(parts) == 2 {
					localDigest = parts[1]
					break
				}
			}
		}
	}

	// 如果没有找到 digest，使用镜像 ID 作为替代
	if localDigest == "" {
		localDigest = localInspect.ID
	}

	// 注意：这里不再直接更新 map，而是返回结果
	return localDigest != remoteDigest, localDigest, remoteDigest, nil
}

// getRemoteImageDigest 获取远程镜像的 digest
func (s *ImageService) getRemoteImageDigest(ctx context.Context, imageName, tag string) (string, error) {
	// 构建完整的镜像引用
	imageRef := fmt.Sprintf("%s:%s", imageName, tag)

	// 尝试获取远程镜像的分发信息
	distribution, err := s.dockerClient.DistributionInspect(ctx, imageRef, "")
	if err != nil {
		// 如果 DistributionInspect 失败，尝试通过 ImagePull 的方式检查
		return s.getDigestViaPull(ctx, imageRef)
	}

	return string(distribution.Descriptor.Digest), nil
}

// getDigestViaPull 通过模拟拉取操作获取远程镜像的 digest
func (s *ImageService) getDigestViaPull(ctx context.Context, imageRef string) (string, error) {
	// 创建一个临时的上下文，如果失败不要影响主流程
	pullCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 尝试拉取镜像的 manifest 信息（不实际下载）
	reader, err := s.dockerClient.ImagePull(pullCtx, imageRef, image.PullOptions{})
	if err != nil {
		// 如果拉取也失败，返回一个基于镜像名称和时间的伪 digest
		// 这样至少可以检测到镜像的存在性变化
		return s.generateFallbackDigest(imageRef), nil
	}
	defer reader.Close()

	// 解析拉取响应，寻找 digest 信息
	decoder := json.ConfigFastest.NewDecoder(reader)
	for {
		var event map[string]interface{}
		if err := decoder.Decode(&event); err != nil {
			if err == io.EOF {
				break
			}
			continue
		}

		// 查找包含 digest 信息的事件
		if status, ok := event["status"].(string); ok {
			if strings.Contains(status, "Digest:") {
				// 提取 digest
				parts := strings.Split(status, "Digest: ")
				if len(parts) > 1 {
					digest := strings.TrimSpace(parts[1])
					return digest, nil
				}
			}
		}

		// 检查是否有错误
		if errorMsg, ok := event["error"].(string); ok {
			return "", fmt.Errorf("pull error: %s", errorMsg)
		}
	}

	// 如果没有找到 digest，返回 fallback
	return s.generateFallbackDigest(imageRef), nil
}

// generateFallbackDigest 生成一个基于镜像引用的 fallback digest
func (s *ImageService) generateFallbackDigest(imageRef string) string {
	// 使用当前日期作为版本标识，这样可以检测到"每天的变化"
	date := time.Now().Format("2006-01-02")
	content := fmt.Sprintf("%s@%s", imageRef, date)

	// 简单的哈希作为 fallback
	sum := 0
	for _, b := range []byte(content) {
		sum += int(b)
	}

	return fmt.Sprintf("sha256:fallback%x", sum)
}

// GetImageUpdateStatus 获取镜像更新状态
func (s *ImageService) GetImageUpdateStatus(imageID string) (*ImageUpdateStatus, bool) {
	s.updateStatusMu.RLock()
	defer s.updateStatusMu.RUnlock()

	status, exists := s.updateStatus[imageID]
	if !exists {
		return nil, false
	}

	// 返回副本以避免并发问题
	return &ImageUpdateStatus{
		ImageID:       status.ImageID,
		RepoTag:       status.RepoTag,
		HasUpdate:     status.HasUpdate,
		CurrentDigest: status.CurrentDigest,
		LatestDigest:  status.LatestDigest,
		LastChecked:   status.LastChecked,
		CheckError:    status.CheckError,
	}, true
}

// ForceCheckImageUpdate 强制检查单个镜像的更新状态
func (s *ImageService) ForceCheckImageUpdate(ctx context.Context, imageID string) (*ImageUpdateStatus, error) {
	// 获取镜像信息
	inspect, err := s.dockerClient.ImageInspect(ctx, imageID)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect image: %w", err)
	}

	if len(inspect.RepoTags) == 0 {
		return nil, fmt.Errorf("image has no repo tags")
	}

	// 使用第一个标签进行检查
	repoTag := inspect.RepoTags[0]
	if repoTag == "<none>:<none>" {
		return nil, fmt.Errorf("image has no valid repo tag")
	}

	hasUpdate, currentDigest, latestDigest, err := s.CheckImageUpdate(ctx, imageID, repoTag)

	status := &ImageUpdateStatus{
		ImageID:       imageID,
		RepoTag:       repoTag,
		HasUpdate:     hasUpdate,
		CurrentDigest: currentDigest,
		LatestDigest:  latestDigest,
		LastChecked:   time.Now(),
	}

	if err != nil {
		status.CheckError = err.Error()
	}

	// 更新状态
	s.updateStatusMu.Lock()
	s.updateStatus[imageID] = status
	s.updateStatusMu.Unlock()

	// 保存更新状态
	s.saveUpdateStatus()

	return status, err
}

// 获取可更新镜像数量
func (s *ImageService) GetUpdatableImagesCount() int {
	s.updateStatusMu.RLock()
	defer s.updateStatusMu.RUnlock()

	count := 0
	for _, status := range s.updateStatus {
		if status.HasUpdate {
			count++
		}
	}
	return count
}

// performImageUpdate 执行实际的镜像更新
func (s *ImageService) performImageUpdate(ctx context.Context, taskID string) {
	task := s.getUpdateTask(taskID)
	if task == nil {
		return
	}

	defer func() {
		// 清理更新状态
		s.updateStatusMu.Lock()
		if status, exists := s.updateStatus[task.ImageID]; exists {
			status.IsUpdating = false
			if task.Status == SuccessStatus {
				status.HasUpdate = false // 更新成功后，标记为没有更新
			}
		}
		s.updateStatusMu.Unlock()
		// 保存状态
		s.saveUpdateStatus()
	}()

	// 更新任务状态
	s.updateTaskStatus(taskID, UpdatingStatus, "正在拉取最新镜像", 10)

	// 拉取最新镜像
	options := image.PullOptions{}
	reader, err := s.dockerClient.ImagePull(ctx, task.RepoTag, options)
	if err != nil {
		s.updateTaskStatus(taskID, FailedStatus, fmt.Sprintf("拉取镜像失败: %v", err), 0)
		return
	}
	defer reader.Close()

	// 解析拉取进度
	decoder := json.ConfigFastest.NewDecoder(reader)
	for {
		var event map[string]interface{}
		if err := decoder.Decode(&event); err != nil {
			if err == io.EOF {
				break
			}
			continue
		}

		// 检查错误
		if errorMsg, ok := event["error"].(string); ok {
			s.updateTaskStatus(taskID, FailedStatus, fmt.Sprintf("拉取镜像失败: %s", errorMsg), 0)
			return
		}

		// 更新进度（简化版，实际可以更精确地计算）
		if status, ok := event["status"].(string); ok {
			if strings.Contains(status, "Downloading") {
				s.updateImageTaskProgress(taskID, 30)
			} else if strings.Contains(status, "Extracting") {
				s.updateImageTaskProgress(taskID, 60)
			} else if strings.Contains(status, "Pull complete") {
				s.updateImageTaskProgress(taskID, 80)
			}
		}
	}

	s.updateTaskStatus(taskID, UpdatingStatus, "镜像拉取完成", 90)

	// 重建容器 (Recreate)
	err = s.recreateContainersUsingImage(ctx, task.ImageID, task.RepoTag)
	if err != nil {
		s.updateTaskStatus(taskID, FailedStatus, fmt.Sprintf("重建容器失败: %v", err), 90)
		return
	}

	// 完成
	now := time.Now()
	s.updateTasksMu.Lock()
	if t, exists := s.updateTasks[taskID]; exists {
		t.Status = SuccessStatus
		t.Message = "镜像更新成功"
		t.Progress = 100
		t.UpdatedAt = now
		t.CompletedAt = &now
	}
	s.updateTasksMu.Unlock()
}

// recreateContainersUsingImage 重建使用指定镜像的容器
func (s *ImageService) recreateContainersUsingImage(ctx context.Context, imageID, repoTag string) error {
	if s.containerService == nil {
		utils.Logger.Warn("容器服务未设置，跳过容器重建")
		return nil
	}

	utils.Logger.Infof("开始重建使用镜像 %s (%s) 的容器", repoTag, imageID)

	// 获取所有容器
	containers, err := s.containerService.ListContainers(ctx, &ListContainersFilter{Statuses: []string{"running"}})
	if err != nil {
		return fmt.Errorf("获取容器列表失败: %w", err)
	}

	var containersToRestart []string

	// 找到使用该镜像的运行中的容器
	for _, container := range containers {
		// 检查容器使用的镜像是否匹配
		if container.Image == repoTag || strings.Contains(container.Image, imageID[:12]) {
			// 只重建运行中的容器
			if container.State == "running" {
				containersToRestart = append(containersToRestart, container.ID)
				utils.Logger.Infof("找到需要重建的容器: %s (%s)", container.Name, container.ID)
			}
		}
	}

	if len(containersToRestart) == 0 {
		utils.Logger.Info("没有找到需要重建的容器")
		return nil
	}

	// 重建容器
	var errors []string
	for _, containerID := range containersToRestart {
		// 使用 RecreateContainer 代替 Restart
		// 传入 repoTag 作为新镜像，确保使用最新的镜像 ID
		if err := s.containerService.RecreateContainer(ctx, containerID, repoTag); err != nil {
			errorMsg := fmt.Sprintf("重建容器 %s 失败: %v", containerID, err)
			utils.Logger.Error(errorMsg)
			errors = append(errors, errorMsg)
		} else {
			utils.Logger.Infof("成功重建容器: %s", containerID)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("部分容器重建失败: %s", strings.Join(errors, "; "))
	}

	utils.Logger.Infof("成功重建了 %d 个容器", len(containersToRestart))
	return nil
}

// waitForUpdateCompletion 等待更新完成
func (s *ImageService) waitForUpdateCompletion(taskID string, timeout time.Duration) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		timeoutTimer := time.NewTimer(timeout)
		defer timeoutTimer.Stop()

		for {
			select {
			case <-timeoutTimer.C:
				return
			case <-ticker.C:
				task := s.getUpdateTask(taskID)
				if task != nil && (task.Status == SuccessStatus || task.Status == FailedStatus) {
					return
				}
			}
		}
	}()
	return done
}

// getUpdateTask 获取更新任务
func (s *ImageService) getUpdateTask(taskID string) *ImageUpdateTask {
	s.updateTasksMu.RLock()
	defer s.updateTasksMu.RUnlock()
	task, exists := s.updateTasks[taskID]
	if !exists {
		return nil
	}
	// 返回副本
	return &ImageUpdateTask{
		ID:                task.ID,
		ImageID:           task.ImageID,
		RepoTag:           task.RepoTag,
		Status:            task.Status,
		Message:           task.Message,
		Progress:          task.Progress,
		StartedAt:         task.StartedAt,
		UpdatedAt:         task.UpdatedAt,
		CompletedAt:       task.CompletedAt,
	}
}

// updateTaskStatus 更新任务状态
func (s *ImageService) updateTaskStatus(taskID, status, message string, progress int) {
	s.updateTasksMu.Lock()
	defer s.updateTasksMu.Unlock()
	if task, exists := s.updateTasks[taskID]; exists {
		task.Status = status
		task.Message = message
		if progress > 0 {
			task.Progress = progress
		}
		task.UpdatedAt = time.Now()
		if status == SuccessStatus || status == FailedStatus {
			now := time.Now()
			task.CompletedAt = &now
		}
	}
}

// updateImageTaskProgress 更新镜像更新任务进度
func (s *ImageService) updateImageTaskProgress(taskID string, progress int) {
	s.updateTasksMu.Lock()
	defer s.updateTasksMu.Unlock()
	if task, exists := s.updateTasks[taskID]; exists {
		if progress > task.Progress {
			task.Progress = progress
		}
		task.UpdatedAt = time.Now()
	}
}

// GetUpdateTask 获取更新任务（供外部调用）
func (s *ImageService) GetUpdateTask(taskID string) (*ImageUpdateTask, bool) {
	task := s.getUpdateTask(taskID)
	return task, task != nil
}

// TagImage 为镜像添加标签
func (s *ImageService) TagImage(ctx context.Context, imageID, repo, tag string) error {
	// 构建完整的标签引用
	tagRef := fmt.Sprintf("%s:%s", repo, tag)
	return s.dockerClient.ImageTag(ctx, imageID, tagRef)
}

// GetImageHistory 获取镜像层历史
func (s *ImageService) GetImageHistory(ctx context.Context, imageID string) ([]model.ImageHistoryItem, error) {
	history, err := s.dockerClient.ImageHistory(ctx, imageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get image history: %w", err)
	}

	var result []model.ImageHistoryItem
	for _, h := range history {
		item := model.ImageHistoryItem{
			ID:        h.ID,
			CreatedAt: time.Unix(h.Created, 0),
			CreatedBy: h.CreatedBy,
			Size:      h.Size,
			Comment:   h.Comment,
			Tags:      h.Tags,
		}
		result = append(result, item)
	}

	return result, nil
}

// SearchImages 在 Docker Hub 搜索镜像
func (s *ImageService) SearchImages(ctx context.Context, term string, limit int) ([]model.SearchResult, error) {
	searchResults, err := s.dockerClient.ImageSearch(ctx, term, registry.SearchOptions{
		Limit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to search images: %w", err)
	}

	var result []model.SearchResult
	for _, r := range searchResults {
		result = append(result, model.SearchResult{
			Name:        r.Name,
			Description: r.Description,
			StarCount:   r.StarCount,
			IsOfficial:  r.IsOfficial,
			IsAutomated: r.IsAutomated,
		})
	}

	return result, nil
}

// PruneImages 清理悬空镜像
func (s *ImageService) PruneImages(ctx context.Context) (image.PruneReport, error) {
	return s.dockerClient.ImagesPrune(ctx, filters.Args{})
}
// loadUpdateStatus 从文件加载镜像更新状态
func (s *ImageService) loadUpdateStatus() {
	file := filepath.Join("data", "image_status.json")
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return
	}

	data, err := os.ReadFile(file)
	if err != nil {
		utils.Logger.Errorf("Failed to read image status file: %v", err)
		return
	}

	var statuses map[string]*ImageUpdateStatus
	if err := json.Unmarshal(data, &statuses); err != nil {
		utils.Logger.Errorf("Failed to unmarshal image status: %v", err)
		return
	}

	s.updateStatusMu.Lock()
	defer s.updateStatusMu.Unlock()

	// 重置 IsUpdating 状态并加载
	for k, v := range statuses {
		v.IsUpdating = false
		s.updateStatus[k] = v
	}
}

// saveUpdateStatus 保存镜像更新状态到文件
func (s *ImageService) saveUpdateStatus() {
	s.updateStatusMu.RLock()
	defer s.updateStatusMu.RUnlock()

	// 确保 data 目录存在
	if err := os.MkdirAll("data", 0755); err != nil {
		utils.Logger.Errorf("Failed to create data dir: %v", err)
		return
	}

	file := filepath.Join("data", "image_status.json")
	data, err := json.MarshalIndent(s.updateStatus, "", "  ")
	if err != nil {
		utils.Logger.Errorf("Failed to marshal image status: %v", err)
		return
	}

	if err := os.WriteFile(file, data, 0644); err != nil {
		utils.Logger.Errorf("Failed to save image status: %v", err)
	}
}

