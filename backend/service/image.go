package service

import (
	"context"
	"errors"
	"io"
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
}

// NewImageService 创建新的镜像服务实例
func NewImageService(dockerClient *DockerClient) *ImageService {
	return &ImageService{
		dockerClient: dockerClient,
		pulls:        make(map[string]*ImagePullTask),
	}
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

var (
	PullingStatus = "pulling"
	SuccessStatus = "success"
	FailedStatus  = "failed"
	// canceledStatus = "canceled" // 取消
)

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
				ID:       "-",
				RepoTags: []string{task.Image},
				Created:  task.StartedAt,
				Size:     0,
				Labels:   map[string]string{},
				Status:   task.Status,
				Progress: task.Progress,
				PullID:   task.ID,
				Message:  task.Message,
			})
		}
	}
	s.pullsMu.RUnlock()

	for _, img := range images {
		result = append(result, model.ImageInfo{
			ID:       img.ID[7:19], // 移除 "sha256:" 前缀，只保留前12位
			RepoTags: img.RepoTags,
			Created:  time.Unix(img.Created, 0),
			Size:     img.Size,
			Labels:   img.Labels,
		})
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
