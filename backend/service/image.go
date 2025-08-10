package service

import (
	"context"
	"errors"
	"io"
	"time"

	json "github.com/bytedance/sonic"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/image"
)

// ImageService 镜像服务
type ImageService struct {
	dockerClient *DockerClient
}

// NewImageService 创建新的镜像服务实例
func NewImageService(dockerClient *DockerClient) *ImageService {
	return &ImageService{
		dockerClient: dockerClient,
	}
}

// ListImages 获取镜像列表
func (s *ImageService) ListImages(ctx context.Context) ([]model.ImageInfo, error) {
	images, err := s.dockerClient.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []model.ImageInfo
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

// PullImage 拉取镜像
func (s *ImageService) PullImage(ctx context.Context, req model.PullImageRequest) (io.ReadCloser, error) {
	options := image.PullOptions{}
	if req.Auth != "" {
		options.RegistryAuth = req.Auth
	}

	return s.dockerClient.ImagePull(ctx, req.Image, options)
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
	inspect, _, err := s.dockerClient.ImageInspectWithRaw(ctx, imageID)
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

// ProcessPullProgress 处理拉取进度的辅助函数
func (s *ImageService) ProcessPullProgress(reader io.ReadCloser, progressCallback func(map[string]interface{})) error {

	defer reader.Close()

	dec := json.ConfigFastest.NewDecoder(reader)
	for {
		var progress map[string]any
		if err := dec.Decode(&progress); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		if progressCallback != nil {
			progressCallback(progress)
		}
	}
	return nil
}
