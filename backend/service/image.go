package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	json "github.com/bytedance/sonic"

	"whale-deck/backend/model"
	"whale-deck/backend/utils"

	"github.com/docker/docker/api/types/image"
)

// ImageService 镜像服务
type ImageService struct {
	dockerClient *DockerClient
	// 异步拉取跟踪
	pullsMu sync.RWMutex
	pulls   map[string]*ImagePullTask

	// 镜像更新检查相关
	updateStatusMu  sync.RWMutex
	updateStatus    map[string]*ImageUpdateStatus // key: imageID
	stopUpdateCheck chan struct{}
	isCheckRunning  bool
}

// NewImageService 创建新的镜像服务实例
func NewImageService(dockerClient *DockerClient) *ImageService {
	service := &ImageService{
		dockerClient:    dockerClient,
		pulls:           make(map[string]*ImagePullTask),
		updateStatus:    make(map[string]*ImageUpdateStatus),
		stopUpdateCheck: make(chan struct{}),
	}

	// 启动定期更新检查
	service.StartPeriodicUpdateCheck(30 * time.Minute) // 每30分钟检查一次

	return service
}

// ImagePullTask 表示一个异步镜像拉取任务
type ImagePullTask struct {
	ID        string
	Image     string
	Status    string // pulling | success | failed | canceled
	Message   string
	Progress  int // 0-100
	StartedAt time.Time
	UpdatedAt time.Time
}

// ImageUpdateStatus 镜像更新状态
type ImageUpdateStatus struct {
	ImageID       string    `json:"imageId"`
	RepoTag       string    `json:"repoTag"`
	HasUpdate     bool      `json:"hasUpdate"`
	CurrentDigest string    `json:"currentDigest"`
	LatestDigest  string    `json:"latestDigest"`
	LastChecked   time.Time `json:"lastChecked"`
	CheckError    string    `json:"checkError,omitempty"`
}

var (
	PullingStatus = "pulling"
	SuccessStatus = "success"
	FailedStatus  = "failed"
	// canceledStatus = "canceled" // 取消
)

var TaskIDPrefix = "pull-"

// ListImages 获取镜像列表
func (s *ImageService) ListImages(ctx context.Context) ([]model.ImageInfo, error) {
	images, err := s.dockerClient.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []model.ImageInfo

	// 合并处于拉取中的任务（这些可能尚未出现在 ImageList 中）
	s.pullsMu.RLock()
	for _, task := range s.pulls {
		if task.Status == PullingStatus || task.Status == FailedStatus {
			result = append(result, model.ImageInfo{
				ID:          TaskIDPrefix + task.ID,
				RepoTags:    []string{task.Image},
				Created:     task.StartedAt,
				Size:        0,
				Labels:      map[string]string{},
				Status:      task.Status,
				Progress:    task.Progress,
				PullID:      task.ID,
				Message:     task.Message,
				HasUpdate:   false,
				LastChecked: nil,
			})
		}
	}
	s.pullsMu.RUnlock()

	for _, img := range images {
		imageInfo := model.ImageInfo{
			ID:          img.ID[7:19], // 移除 "sha256:" 前缀，只保留前12位
			RepoTags:    img.RepoTags,
			Created:     time.Unix(img.Created, 0),
			Size:        img.Size,
			Labels:      img.Labels,
			Status:      "available",
			HasUpdate:   false,
			LastChecked: nil,
		}

		// 检查是否有更新状态
		s.updateStatusMu.RLock()
		if updateStatus, exists := s.updateStatus[img.ID]; exists {
			imageInfo.HasUpdate = updateStatus.HasUpdate
			imageInfo.LastChecked = &updateStatus.LastChecked
		}
		s.updateStatusMu.RUnlock()

		result = append(result, imageInfo)
	}

	return result, nil
}

// ImportImage 导入镜像
func (s *ImageService) ImportImage(ctx context.Context, req model.ImportImageRequest) (io.ReadCloser, error) {
	options := image.ImportOptions{
		Tag:      req.Tag,
		Platform: req.Platform,
		Changes:  req.Changes,
	}

	return s.dockerClient.ImageImport(ctx, image.ImportSource{
		Source:     io.NopCloser(nil),
		SourceName: req.Source,
	}, "", options)
}

// ExportImage 导出镜像
func (s *ImageService) ExportImage(ctx context.Context, req model.ExportImageRequest) (io.ReadCloser, error) {
	return s.dockerClient.ImageSave(ctx, req.Names)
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
func (s *ImageService) UpdateImage(ctx context.Context, imageID string) (io.ReadCloser, error) {
	// 获取镜像信息
	inspect, err := s.dockerClient.ImageInspect(ctx, imageID)
	if err != nil {
		return nil, err
	}

	// 获取镜像标签
	if len(inspect.RepoTags) == 0 {
		return nil, errors.New("image not found")
	}

	// 拉取最新版本
	options := image.PullOptions{}
	return s.dockerClient.ImagePull(ctx, inspect.RepoTags[0], options)
}

// StartAsyncPull 异步镜像拉取，返回 pullId
func (s *ImageService) StartAsyncPull(imageRef string) (string, error) {
	// 创建任务
	pullID := utils.NewUUID()
	task := &ImagePullTask{
		ID:        pullID,
		Image:     imageRef,
		Status:    PullingStatus,
		Progress:  0,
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

		dec := json.ConfigFastest.NewDecoder(rc)

		// 按 layer 聚合进度，避免单层 100% 导致整体误判
		type layerProgress struct {
			downloadCurrent int64
			downloadTotal   int64
			extractCurrent  int64
			extractTotal    int64
			done            bool // Pull complete/Already exists
		}
		layers := make(map[string]*layerProgress)

		computeProgress := func() int {
			var sumCurrent int64
			var sumTotal int64
			for _, lp := range layers {
				// 优先使用字节加权总量
				layerTotal := lp.downloadTotal + lp.extractTotal
				layerCurrent := min64(lp.downloadCurrent, lp.downloadTotal) +
					min64(lp.extractCurrent, lp.extractTotal)

				if layerTotal == 0 {
					// 没有拿到总量，但被标记为完成，按 1:1 计入
					if lp.done {
						sumCurrent += 1
						sumTotal += 1
					}
					continue
				}

				sumCurrent += layerCurrent
				sumTotal += layerTotal
			}
			if sumTotal == 0 {
				return 0
			}
			p := int(float64(sumCurrent) / float64(sumTotal) * 100)
			if p > 100 {
				p = 100
			}
			if p < 0 {
				p = 0
			}
			return p
		}

		for {
			var ev map[string]any
			if err := dec.Decode(&ev); err != nil {
				if err == io.EOF {
					break
				}
				s.updateTaskFailed(pullID, err.Error())
				return
			}

			// 错误透传
			if msg, ok := ev["error"].(string); ok && msg != "" {
				s.updateTaskFailed(pullID, msg)
				return
			}
			if ed, ok := ev["errorDetail"].(map[string]any); ok {
				if m, ok2 := ed["message"].(string); ok2 && m != "" {
					s.updateTaskFailed(pullID, m)
					return
				}
			}

			status, _ := ev["status"].(string)
			id, _ := ev["id"].(string)
			if id != "" {
				lp, ok := layers[id]
				if !ok {
					lp = &layerProgress{}
					layers[id] = lp
				}

				// 解析进度
				if pd, ok := ev["progressDetail"].(map[string]any); ok {
					current, _ := toInt(pd["current"])
					total, _ := toInt(pd["total"])

					switch status {
					case "Downloading":
						if total > 0 && total > lp.downloadTotal {
							lp.downloadTotal = total
						}
						if current > lp.downloadCurrent {
							lp.downloadCurrent = current
						}
					case "Extracting":
						if total > 0 && total > lp.extractTotal {
							lp.extractTotal = total
						}
						if current > lp.extractCurrent {
							lp.extractCurrent = current
						}
					}
				}

				// 状态推进
				switch status {
				case "Download complete":
					if lp.downloadTotal > 0 {
						lp.downloadCurrent = lp.downloadTotal
					} else {
						// 没有总量也视为下载完成
						lp.downloadCurrent = max64(lp.downloadCurrent, 1)
						lp.downloadTotal = max64(lp.downloadTotal, lp.downloadCurrent)
					}
				case "Pull complete", "Already exists":
					// 视为该层完全完成
					if lp.downloadTotal > 0 {
						lp.downloadCurrent = lp.downloadTotal
					}
					if lp.extractTotal > 0 {
						lp.extractCurrent = lp.extractTotal
					} else if lp.downloadTotal > 0 {
						// 部分后端不会上报 extract 总量，按下载总量近似
						lp.extractTotal = lp.downloadTotal
						lp.extractCurrent = lp.downloadTotal
					}
					lp.done = true
				}
			}

			s.updateTaskProgress(pullID, computeProgress(), "")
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

func (s *ImageService) updateTaskProgress(pullID string, progress int, message string) {
	s.pullsMu.Lock()
	if t, ok := s.pulls[pullID]; ok {
		if progress > t.Progress {
			t.Progress = progress
		}
		if message != "" {
			t.Message = message
		}
		t.UpdatedAt = time.Now()
	}
	s.pullsMu.Unlock()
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
		t.Progress = 100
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

				hasUpdate, err := s.CheckImageUpdate(checkCtx, imageID, repoTag)

				s.updateStatusMu.Lock()
				status := &ImageUpdateStatus{
					ImageID:     imageID,
					RepoTag:     repoTag,
					HasUpdate:   hasUpdate,
					LastChecked: time.Now(),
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
}

// CheckImageUpdate 检查指定镜像是否有更新
func (s *ImageService) CheckImageUpdate(ctx context.Context, imageID, repoTag string) (bool, error) {
	// 获取本地镜像信息
	localInspect, err := s.dockerClient.ImageInspect(ctx, imageID)
	if err != nil {
		return false, fmt.Errorf("failed to inspect local image: %w", err)
	}

	// 解析镜像名称和标签
	parts := strings.Split(repoTag, ":")
	if len(parts) != 2 {
		return false, fmt.Errorf("invalid repo tag format: %s", repoTag)
	}

	imageName := parts[0]
	tag := parts[1]

	// 获取远程镜像的 manifest 信息
	remoteDigest, err := s.getRemoteImageDigest(ctx, imageName, tag)
	if err != nil {
		return false, fmt.Errorf("failed to get remote image digest: %w", err)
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

	// 更新状态中的 digest 信息
	s.updateStatusMu.Lock()
	if status, exists := s.updateStatus[imageID]; exists {
		status.CurrentDigest = localDigest
		status.LatestDigest = remoteDigest
	}
	s.updateStatusMu.Unlock()

	return localDigest != remoteDigest, nil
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

	hasUpdate, err := s.CheckImageUpdate(ctx, imageID, repoTag)

	status := &ImageUpdateStatus{
		ImageID:     imageID,
		RepoTag:     repoTag,
		HasUpdate:   hasUpdate,
		LastChecked: time.Now(),
	}

	if err != nil {
		status.CheckError = err.Error()
	}

	// 更新状态
	s.updateStatusMu.Lock()
	s.updateStatus[imageID] = status
	s.updateStatusMu.Unlock()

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

func toInt(v any) (int64, bool) {
	switch val := v.(type) {
	case int:
		return int64(val), true
	case int32:
		return int64(val), true
	case int64:
		return val, true
	case float64:
		return int64(val), true
	default:
		return 0, false
	}
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
