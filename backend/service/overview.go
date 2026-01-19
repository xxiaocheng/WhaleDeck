package service

import (
	"context"
	"encoding/json"
	"time"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
)

// OverviewService 总览服务
type OverviewService struct {
	dockerClient *DockerClient
	imageService *ImageService
}

// NewOverviewService 创建新的总览服务实例
func NewOverviewService(dockerClient *DockerClient, imageService *ImageService) *OverviewService {
	return &OverviewService{
		dockerClient: dockerClient,
		imageService: imageService,
	}
}

// GetSummary 获取总览摘要
func (s *OverviewService) GetSummary(ctx context.Context) (model.OverviewSummary, error) {
	// 获取容器信息
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return model.OverviewSummary{}, err
	}

	// 获取镜像信息
	images, err := s.dockerClient.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return model.OverviewSummary{}, err
	}

	// 计算统计信息
	var containersRunning int
	var projectsMap = make(map[string]bool)
	var projectsRunning = make(map[string]bool)

	for _, container := range containers {
		if container.State == "running" {
			containersRunning++
		}

		// 检查是否属于项目（通过 compose project 标签）
		if projectName, ok := container.Labels["com.docker.compose.project"]; ok {
			projectsMap[projectName] = true
			if container.State == "running" {
				projectsRunning[projectName] = true
			}
		}
	}

	// 计算镜像总大小
	var imagesSize int64
	for _, image := range images {
		imagesSize += image.Size
	}

	// 检查 Docker 状态
	status := "healthy"
	if err := s.dockerClient.Ping(); err != nil {
		status = "unhealthy"
	}

	// 获取可更新镜像数量
	imagesUpdatable := 0
	if s.imageService != nil {
		imagesUpdatable = s.imageService.GetUpdatableImagesCount()
	}

	return model.OverviewSummary{
		Status:            status,
		ProjectsTotal:     len(projectsMap),
		ProjectsRunning:   len(projectsRunning),
		ContainersTotal:   len(containers),
		ContainersRunning: containersRunning,
		ImagesTotal:       len(images),
		ImagesSize:        imagesSize,
		ImagesUpdatable:   imagesUpdatable,
	}, nil
}

// GetSystemStats 获取系统统计信息
func (s *OverviewService) GetSystemStats(ctx context.Context) (model.SystemStats, error) {
	cli := s.dockerClient

	// 列出容器（运行中的更有意义；如需包含停止的，加上 All:true）
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: false})
	if err != nil {
		return model.SystemStats{}, err
	}

	var (
		cpuTotalPercent float64
		memUsedTotal    uint64
		memLimitTotal   uint64
		rxTotal         uint64
		txTotal         uint64
	)

	for _, c := range containers {
		// 每个容器取一帧 stats（包含 PreCPUStats，可算 CPU%）
		stats, err := cli.ContainerStats(ctx, c.ID, false)
		if err != nil {
			continue // 忽略单个容器错误
		}
		func() {
			defer stats.Body.Close()
			var sj container.StatsResponse
			if err := json.NewDecoder(stats.Body).Decode(&sj); err != nil {
				return
			}

			// CPU 百分比（Docker 官方公式）
			cpuTotalPercent += cpuPercent(&sj)

			// 内存占用（排除 cache）
			used, limit := memUsedAndLimit(&sj)
			memUsedTotal += used
			memLimitTotal += limit

			// 网络累计字节
			rxb, txb := netTotals(&sj)
			rxTotal += rxb
			txTotal += txb
		}()
	}

	return model.SystemStats{
		Timestamp:       time.Now(),
		CPUPercentTotal: cpuTotalPercent,
		MemUsedTotal:    memUsedTotal,
		MemLimitTotal:   memLimitTotal,
		NetRxBytesTotal: rxTotal,
		NetTxBytesTotal: txTotal,
		ContainerCount:  len(containers),
	}, nil
}

// ---- 辅助函数 ----

func cpuPercent(sj *container.StatsResponse) float64 {
	// 参考： (cpu_delta / system_delta) * online_cpus * 100
	cpuDelta := float64(sj.CPUStats.CPUUsage.TotalUsage - sj.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(sj.CPUStats.SystemUsage - sj.PreCPUStats.SystemUsage)

	online := sj.CPUStats.OnlineCPUs
	if online == 0 {
		online = uint32(len(sj.CPUStats.CPUUsage.PercpuUsage))
		if online == 0 {
			online = 1
		}
	}
	if cpuDelta > 0 && systemDelta > 0 {
		return (cpuDelta / systemDelta) * float64(online) * 100.0
	}
	return 0
}

func memUsedAndLimit(sj *container.StatsResponse) (used, limit uint64) {
	limit = sj.MemoryStats.Limit
	used = sj.MemoryStats.Usage
	if sj.MemoryStats.Stats != nil {
		if cache, ok := sj.MemoryStats.Stats["cache"]; ok && used >= cache {
			used -= cache // 排除 cache，更贴近真实占用
		}
	}
	return
}

func netTotals(sj *container.StatsResponse) (rx, tx uint64) {
	for _, n := range sj.Networks {
		rx += n.RxBytes
		tx += n.TxBytes
	}
	return
}

func (s *OverviewService) GetSystemInfo(ctx context.Context) (model.SystemInfo, error) {
	// 获取版本信息
	version, err := s.dockerClient.Client.ServerVersion(ctx)
	if err != nil {
		return model.SystemInfo{}, err
	}

	// 获取系统信息
	info, err := s.dockerClient.Client.Info(ctx)
	if err != nil {
		return model.SystemInfo{}, err
	}

	return model.SystemInfo{
		DockerVersion:  version.Version,
		APIVersion:     version.APIVersion,
		GoVersion:      version.GoVersion,
		OS:             info.OperatingSystem,
		Arch:           info.Architecture,
		KernelVersion:  info.KernelVersion,
		CPUs:           info.NCPU,
		TotalMemory:    info.MemTotal,
		ContainerCount: info.Containers,
		RunningCount:   info.ContainersRunning,
		StoppedCount:   info.ContainersStopped,
		ImageCount:     info.Images,
		Registry:       info.IndexServerAddress,
		Driver:         info.Driver,
		Plugins:        info.Plugins.Volume,
	}, nil
}

// GetDiskUsage 获取 Docker 磁盘使用情况 (docker system df)
func (s *OverviewService) GetDiskUsage(ctx context.Context) (model.DiskUsage, error) {
	diskUsage, err := s.dockerClient.DiskUsage(ctx, types.DiskUsageOptions{})
	if err != nil {
		return model.DiskUsage{}, err
	}

	// 计算镜像使用情况
	var imagesCount, imagesActive int
	var imagesSize, imagesReclaimable int64
	for _, img := range diskUsage.Images {
		imagesCount++
		imagesSize += img.Size
		if img.Containers > 0 {
			imagesActive++
		} else {
			imagesReclaimable += img.Size
		}
	}

	// 计算容器使用情况
	var containersCount, containersRunning int
	var containersSize int64
	for _, cont := range diskUsage.Containers {
		containersCount++
		containersSize += cont.SizeRw
		if cont.State == "running" {
			containersRunning++
		}
	}

	// 计算卷使用情况
	var volumesCount, volumesActive int
	var volumesSize, volumesReclaimable int64
	for _, vol := range diskUsage.Volumes {
		volumesCount++
		volumesSize += vol.UsageData.Size
		if vol.UsageData.RefCount > 0 {
			volumesActive++
		} else {
			volumesReclaimable += vol.UsageData.Size
		}
	}

	// 计算构建缓存使用情况
	var buildCacheSize, buildCacheReclaimable int64
	for _, cache := range diskUsage.BuildCache {
		buildCacheSize += cache.Size
		if !cache.InUse {
			buildCacheReclaimable += cache.Size
		}
	}

	return model.DiskUsage{
		Images: model.DiskUsageItem{
			TotalCount:  imagesCount,
			ActiveCount: imagesActive,
			Size:        imagesSize,
			Reclaimable: imagesReclaimable,
		},
		Containers: model.DiskUsageItem{
			TotalCount:  containersCount,
			ActiveCount: containersRunning,
			Size:        containersSize,
			Reclaimable: 0, // 容器都可能包含数据
		},
		Volumes: model.DiskUsageItem{
			TotalCount:  volumesCount,
			ActiveCount: volumesActive,
			Size:        volumesSize,
			Reclaimable: volumesReclaimable,
		},
		BuildCache: model.DiskUsageItem{
			TotalCount:  len(diskUsage.BuildCache),
			ActiveCount: 0,
			Size:        buildCacheSize,
			Reclaimable: buildCacheReclaimable,
		},
	}, nil
}
