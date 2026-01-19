package service

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"whale-deck/backend/model"
	"whale-deck/backend/utils"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/go-connections/nat"
)

// ContainerService 容器服务
type ContainerService struct {
	dockerClient *DockerClient
}

// NewContainerService 创建新的容器服务实例
func NewContainerService(dockerClient *DockerClient) *ContainerService {
	return &ContainerService{
		dockerClient: dockerClient,
	}
}

// 运行状态可用值（Docker daemon 标准值）：
// "created", "restarting", "running", "removing", "paused", "exited", "dead"
type ListContainersFilter struct {
	IDs      []string // 支持部分ID前缀；为空则不按ID过滤
	Names    []string // 容器名称（支持正则或包含）；为空则不按名称过滤
	Statuses []string // 运行状态；为空则不按状态过滤
}

// ListContainers 获取容器列表
func (s *ContainerService) ListContainers(ctx context.Context, f *ListContainersFilter) ([]model.ContainerInfo, error) {
	opts := container.ListOptions{All: true}
	// 有过滤条件才加 Filters；否则保持“无过滤=全量”
	if f != nil && (len(f.IDs) > 0 || len(f.Names) > 0 || len(f.Statuses) > 0) {
		fs := filters.NewArgs()
		for _, id := range f.IDs {
			id = strings.TrimSpace(id)
			if id != "" {
				fs.Add("id", id) // 支持前缀
			}
		}
		for _, name := range f.Names {
			name = strings.TrimSpace(name)
			if name != "" {
				fs.Add("name", name)
			}
		}
		for _, st := range f.Statuses {
			st = strings.TrimSpace(strings.ToLower(st))
			if st != "" {
				fs.Add("status", st)
			}
		}
		opts.Filters = fs
	}
	containers, err := s.dockerClient.ContainerList(ctx, opts)
	if err != nil {
		return nil, err
	}

	var result []model.ContainerInfo
	for _, container := range containers {
		name := ""
		if len(container.Names) > 0 {
			name = container.Names[0][1:] // 移除前缀 "/"
		}

		image := container.Image
		if strings.HasPrefix(image, "sha256:") {
			image = image[7:19]
		}
		// 处理端口映射
		portMappings := s.handlePortMapping(container.Ports)
		result = append(result, model.ContainerInfo{
			ID:      container.ID[:12],
			Name:    name,
			Image:   image,
			Status:  container.Status,
			State:   container.State,
			Created: time.Unix(container.Created, 0),
			Ports:   portMappings,
			Labels:  container.Labels,
			Mounts:  container.Mounts,
			Command: container.Command,
		})
	}

	return result, nil
}

// GetContainer 获取容器详情
func (s *ContainerService) GetContainer(ctx context.Context, containerID string) (model.ContainerDetail, error) {
	containerInfo, err := s.ListContainers(ctx, &ListContainersFilter{IDs: []string{containerID}})
	if err != nil {
		return model.ContainerDetail{}, err
	}
	if len(containerInfo) == 0 {
		return model.ContainerDetail{}, fmt.Errorf("container not found")
	}

	inspect, err := s.dockerClient.ContainerInspect(ctx, containerID)
	if err != nil {
		return model.ContainerDetail{}, err
	}

	return model.ContainerDetail{
		ContainerInfo:   containerInfo[0],
		HostConfig:      *inspect.HostConfig,
		NetworkSettings: *inspect.NetworkSettings,
		Config:          *inspect.Config,
		State:           *inspect.State,
	}, nil
}

func (s *ContainerService) handlePortMapping(ports []container.Port) []model.PortMapping {
	if len(ports) == 0 {
		return []model.PortMapping{}
	}
	var portMappings []model.PortMapping
	for _, port := range ports {
		mapping := model.PortMapping{
			HostIP:        port.IP,
			Protocol:      port.Type,
			ContainerPort: strconv.FormatUint(uint64(port.PrivatePort), 10),
		}
		if port.PublicPort > 0 {
			mapping.HostPort = strconv.FormatUint(uint64(port.PublicPort), 10)
		}
		portMappings = append(portMappings, mapping)
	}
	return portMappings
}

// CreateContainer 创建容器
func (s *ContainerService) CreateContainer(ctx context.Context, req model.CreateContainerRequest) (container.CreateResponse, error) {
	// 构建端口映射
	portBindings := nat.PortMap{}
	exposedPorts := nat.PortSet{}

	for hostPort, containerPort := range req.Ports {
		port, err := nat.NewPort("tcp", containerPort)
		if err != nil {
			return container.CreateResponse{}, err
		}
		exposedPorts[port] = struct{}{}
		portBindings[port] = []nat.PortBinding{
			{
				HostIP:   "0.0.0.0",
				HostPort: hostPort,
			},
		}
	}

	// 构建重启策略
	var restartPolicy container.RestartPolicy
	switch req.RestartPolicy {
	case "always":
		restartPolicy = container.RestartPolicy{Name: "always"}
	case "unless-stopped":
		restartPolicy = container.RestartPolicy{Name: "unless-stopped"}
	case "on-failure":
		restartPolicy = container.RestartPolicy{Name: "on-failure", MaximumRetryCount: 3}
	default:
		restartPolicy = container.RestartPolicy{Name: "no"}
	}

	// 创建容器配置
	cmd, err := utils.ParseCommand(req.Command)
	if err != nil {
		return container.CreateResponse{}, err
	}
	config := &container.Config{
		Image:        req.Image,
		Env:          req.Environment,
		WorkingDir:   req.WorkingDir,
		Cmd:          cmd,
		ExposedPorts: exposedPorts,
		Labels:       req.Labels,
	}

	hostConfig := &container.HostConfig{
		PortBindings:  portBindings,
		RestartPolicy: restartPolicy,
		Binds:         req.Volumes,
	}
	resp, err := s.dockerClient.ContainerCreate(ctx, config, hostConfig, nil, nil, req.Name)
	if err != nil {
		return resp, err
	}

	// 如果req.RunNow为true，则不仅创建，还有立刻启动
	if req.RunNow {
		err = s.dockerClient.ContainerStart(ctx, resp.ID, container.StartOptions{})
		if err != nil {
			utils.Logger.WithContext(ctx).Errorf("Failed to start container %s: %v", resp.ID, err)
			return resp, err
		}
	}
	return resp, nil
}

// UpdateContainer 更新容器
func (s *ContainerService) UpdateContainer(ctx context.Context, containerID string, updateConfig container.UpdateConfig) (container.ContainerUpdateOKBody, error) {
	return s.dockerClient.ContainerUpdate(ctx, containerID, updateConfig)
}

// StartContainer 启动容器
func (s *ContainerService) StartContainer(ctx context.Context, containerID string) error {
	return s.dockerClient.ContainerStart(ctx, containerID, container.StartOptions{})
}

// StopContainer 停止容器
func (s *ContainerService) StopContainer(ctx context.Context, containerID string, timeout int) error {
	stopOptions := container.StopOptions{Timeout: &timeout}
	return s.dockerClient.ContainerStop(ctx, containerID, stopOptions)
}

// RestartContainer 重启容器
func (s *ContainerService) RestartContainer(ctx context.Context, containerID string, timeout int) error {
	return s.dockerClient.ContainerRestart(ctx, containerID, container.StopOptions{Timeout: &timeout})
}

// RecreateContainer 重建容器 (Rename-Swap 策略，带回滚机制)
func (s *ContainerService) RecreateContainer(ctx context.Context, containerID string, newImage string) error {
	// 1. 获取容器详细信息
	inspect, err := s.dockerClient.ContainerInspect(ctx, containerID)
	if err != nil {
		return fmt.Errorf("inspect container failed: %w", err)
	}

	containerName := inspect.Name
	if strings.HasPrefix(containerName, "/") {
		containerName = containerName[1:]
	}

	// 生成备份名称
	backupName := fmt.Sprintf("%s_%s", containerName, utils.NewUUID()[:8])
	utils.Logger.Infof("Starting safe recreate for %s, backup name: %s", containerName, backupName)

	// 定义回滚函数
	restoreOld := func() error {
		utils.Logger.Warnf("Rolling back: restoring old container %s...", containerID)
		// 重命名回原名
		if err := s.dockerClient.ContainerRename(ctx, containerID, containerName); err != nil {
			return fmt.Errorf("rollback rename failed: %w", err)
		}
		// 尝试启动
		if err := s.dockerClient.ContainerStart(ctx, containerID, container.StartOptions{}); err != nil {
			return fmt.Errorf("rollback start failed: %w", err)
		}
		utils.Logger.Info("Rollback successful: old container restored")
		return nil
	}

	// 2. Rename Old to Backup
	if err := s.dockerClient.ContainerRename(ctx, containerID, backupName); err != nil {
		return fmt.Errorf("rename to backup failed: %w", err)
	}

	// 3. Stop Old (Backup)
	timeout := 10
	stopOptions := container.StopOptions{Timeout: &timeout}
	if err := s.dockerClient.ContainerStop(ctx, containerID, stopOptions); err != nil {
		// Stop 失败，尝试回滚重命名
		_ = s.dockerClient.ContainerRename(ctx, containerID, containerName)
		return fmt.Errorf("stop backup container failed: %w", err)
	}

	// 4. Create New
	config := inspect.Config
	hostConfig := inspect.HostConfig
	networkingConfig := &network.NetworkingConfig{
		EndpointsConfig: inspect.NetworkSettings.Networks,
	}

	// 强制使用新镜像 (如果提供了)
	if newImage != "" {
		config.Image = newImage
	}

	// 注意：ContainerCreate 需要 Platform，这里传 nil 默认
	created, err := s.dockerClient.ContainerCreate(ctx, config, hostConfig, networkingConfig, nil, containerName)
	if err != nil {
		// 创建失败，执行回滚
		if restoreErr := restoreOld(); restoreErr != nil {
			return fmt.Errorf("create failed: %v; ROLLBACK FAILED: %v", err, restoreErr)
		}
		return fmt.Errorf("create new container failed: %w", err)
	}

	// 5. Start New
	if err := s.dockerClient.ContainerStart(ctx, created.ID, container.StartOptions{}); err != nil {
		// 启动失败，执行回滚
		utils.Logger.Errorf("Start new container %s failed: %v", created.ID, err)

		// 删除刚刚创建的失败容器
		_ = s.dockerClient.ContainerRemove(ctx, created.ID, container.RemoveOptions{Force: true})

		// 恢复旧容器
		if restoreErr := restoreOld(); restoreErr != nil {
			return fmt.Errorf("start failed: %v; ROLLBACK FAILED: %v", err, restoreErr)
		}
		return fmt.Errorf("start new container failed: %w", err)
	}

	// 6. Success -> Remove Old (Backup)
	// 此时新容器已经成功运行，我们可以安全地删除旧容器
	removeOptions := container.RemoveOptions{Force: true}
	if err := s.dockerClient.ContainerRemove(ctx, containerID, removeOptions); err != nil {
		// 仅记录警告，不返回错误，因为更新已经成功
		utils.Logger.Warnf("Failed to remove backup container %s (%s): %v", backupName, containerID, err)
	}

	utils.Logger.Infof("Container recreated safely: %s (new) replacing %s (old)", created.ID, containerID)
	return nil
}

// DeleteContainer 删除容器
func (s *ContainerService) DeleteContainer(ctx context.Context, containerID string, force bool) error {
	options := container.RemoveOptions{
		RemoveVolumes: true,
		Force:         force,
	}
	return s.dockerClient.ContainerRemove(ctx, containerID, options)
}

// GetContainerLogs 获取容器日志
func (s *ContainerService) GetContainerLogs(ctx context.Context, containerID string, tail string, follow bool) (io.ReadCloser, error) {
	options := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       tail,
		Follow:     follow,
		Timestamps: true,
	}
	return s.dockerClient.ContainerLogs(ctx, containerID, options)
}

// GetContainerStats 获取容器统计信息
func (s *ContainerService) GetContainerStats(ctx context.Context, containerID string) (container.StatsResponse, error) {
	stats, err := s.dockerClient.ContainerStats(ctx, containerID, false)
	if err != nil {
		return container.StatsResponse{}, err
	}
	defer stats.Body.Close()

	var containerStats container.StatsResponse
	if err := json.NewDecoder(stats.Body).Decode(&containerStats); err != nil {
		return container.StatsResponse{}, err
	}

	return containerStats, nil
}

// CreateExec 创建 exec 实例
// CreateExec 选择一个可用的 shell，并返回“交互用”的 exec ID。
// 策略：对每个候选 shell 先做一次“探测”启动（shell -c exit），
// 成功则再创建真正交互用的 exec（只含 shell 本体，TTY + Attach 三件套）。
func (s *ContainerService) CreateExec(ctx context.Context, containerID string, shells []string) (container.ExecCreateResponse, error) {
	for _, shell := range shells {
		// 1) 探测：shell -c exit   -> 立即退出、验证该 shell 是否存在可执行
		utils.Logger.WithContext(ctx).Infof("Creating exec instance for shell: %s", shell)
		probeCfg := container.ExecOptions{
			Tty:          true,
			AttachStdout: true,
			AttachStderr: true,
			AttachStdin:  false, // 探测不需要 stdin
			Cmd:          []string{shell, "-c", "exit"},
			Env:          []string{"TERM=xterm-256color"},
		}
		probeID, err := s.dockerClient.ContainerExecCreate(ctx, containerID, probeCfg)
		if err != nil {
			// 创建探测 exec 都失败，换下一个 shell
			continue
		}
		// 启动探测 exec（不必 Attach 数据流，直接 Start 然后 Inspect exit code）
		_ = s.dockerClient.ContainerExecStart(ctx, probeID.ID, container.ExecStartOptions{Tty: true})
		// 立刻 Inspect 看退出码
		running, exitCode, err := s.InspectExec(ctx, probeID.ID)
		if err != nil {
			// Inspect 失败也当作这个 shell 不可用
			continue
		}
		if running {
			// 理论上 'exit' 会马上退出；如果还在跑，稍等片刻再看
			// 这里简单等一小会儿（可选）
			time.Sleep(50 * time.Millisecond)
			_, exitCode, _ = s.InspectExec(ctx, probeID.ID)
		}
		if exitCode != 0 {
			// 127/126 等 -> 命令不存在 / 无法执行，尝试下一个 shell
			continue
		}

		// 2) 探测通过：创建真正的“交互” exec（只运行 shell）
		realCfg := container.ExecOptions{
			Tty:          true,
			AttachStdin:  true,
			AttachStdout: true,
			AttachStderr: true,
			Cmd:          []string{shell},
			Env:          []string{"TERM=xterm-256color"},
		}
		realID, err := s.dockerClient.ContainerExecCreate(ctx, containerID, realCfg)
		if err != nil {
			// 理论上不会失败；失败就继续尝试下一个 shell
			continue
		}
		return realID, nil
	}

	return container.ExecCreateResponse{}, fmt.Errorf("no valid shell found in container; tried: %v", shells)
}

// AttachExec 连接到 exec 实例
func (s *ContainerService) AttachExec(ctx context.Context, execID string) (types.HijackedResponse, error) {
	execStartConfig := container.ExecStartOptions{
		Tty: true,
	}
	return s.dockerClient.ContainerExecAttach(ctx, execID, execStartConfig)
}

// StartExec 启动 exec 实例
func (s *ContainerService) StartExec(ctx context.Context, execID string) error {
	execStartConfig := container.ExecStartOptions{
		Tty: true,
	}
	return s.dockerClient.ContainerExecStart(ctx, execID, execStartConfig)
}

// ResizeExec 调整 exec 实例终端大小
func (s *ContainerService) ResizeExec(ctx context.Context, execID string, height, width uint) error {
	return s.dockerClient.ContainerExecResize(ctx, execID, container.ResizeOptions{
		Height: height,
		Width:  width,
	})
}

// InspectExec 获取 exec 状态（以通用布尔/整数返回，避免依赖具体 SDK 结构体名差异）
func (s *ContainerService) InspectExec(ctx context.Context, execID string) (bool, int, error) {
	inspect, err := s.dockerClient.ContainerExecInspect(ctx, execID)
	if err != nil {
		return false, 0, err
	}
	// 通过 JSON 编解码拿到常见字段，规避不同版本类型名
	payload, err := json.Marshal(inspect)
	if err != nil {
		return false, 0, err
	}
	var parsed struct {
		Running  bool `json:"Running"`
		ExitCode int  `json:"ExitCode"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return false, 0, err
	}
	return parsed.Running, parsed.ExitCode, nil
}

// ProcessLogLine 处理Docker日志流中的8字节头部
func (s *ContainerService) ProcessLogLine(header []byte, content []byte) (string, error) {
	if len(header) != 8 {
		return "", nil
	}

	// 第一个字节表示流类型：1 = stdout, 2 = stderr
	streamType := header[0]
	// 接下来4个字节是内容长度（大端序）
	contentLength := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])

	if contentLength > len(content) {
		return "", nil
	}

	prefix := ""
	if streamType == 2 {
		prefix = "[ERROR] "
	}

	return prefix + string(content[:contentLength]), nil
}

// CalculateCPUPercent 计算 CPU 使用率（0~100*nCPU）
func (s *ContainerService) CalculateCPUPercent(stats *container.StatsResponse) float64 {
	// 需要 pre 与 curr 的 delta
	if stats == nil || stats.PreCPUStats.CPUUsage.TotalUsage == 0 {
		return 0.0
	}
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)

	onlineCPUs := stats.CPUStats.OnlineCPUs
	if onlineCPUs == 0 {
		onlineCPUs = uint32(len(stats.CPUStats.CPUUsage.PercpuUsage))
		if onlineCPUs == 0 {
			onlineCPUs = 1
		}
	}

	if cpuDelta > 0 && systemDelta > 0 {
		return (cpuDelta / systemDelta) * float64(onlineCPUs) * 100.0
	}
	return 0.0
}

// CalculateMemoryUsedBytes 返回“已用内存（字节数）”，默认排除 cache
func (s *ContainerService) CalculateMemoryUsedBytes(stats *container.StatsResponse) uint64 {
	if stats == nil {
		return 0
	}
	used := stats.MemoryStats.Usage
	// 排除 cache（若字段存在）
	if stats.MemoryStats.Stats != nil {
		if cache, ok := stats.MemoryStats.Stats["cache"]; ok && used >= cache {
			used -= cache
		}
	}
	return used
}

// NetworkRates 统计网络上下行速率（bytes/sec）
// 需要上一帧 prev 与当前帧 curr 以及实际采样间隔 dt
func (s *ContainerService) NetworkRates(prev, curr *container.StatsResponse, dt time.Duration) (rxBps, txBps float64) {
	if prev == nil || curr == nil || dt <= 0 {
		return 0, 0
	}
	sum := func(st *container.StatsResponse) (rx, tx uint64) {
		if st.Networks != nil {
			for _, ns := range st.Networks {
				rx += ns.RxBytes
				tx += ns.TxBytes
			}
		}
		return
	}

	prevRx, prevTx := sum(prev)
	currRx, currTx := sum(curr)

	dsec := dt.Seconds()
	if dsec <= 0 {
		return 0, 0
	}
	if currRx >= prevRx {
		rxBps = float64(currRx-prevRx) / dsec
	}
	if currTx >= prevTx {
		txBps = float64(currTx-prevTx) / dsec
	}
	return
}

// PruneContainers 清理已停止的容器
func (s *ContainerService) PruneContainers(ctx context.Context) (container.PruneReport, error) {
	return s.dockerClient.ContainersPrune(ctx, filters.Args{})
}

// ListContainerFiles 列出容器内文件列表
func (s *ContainerService) ListContainerFiles(ctx context.Context, containerID string, path string) ([]model.FileInfo, error) {
	if path == "" {
		path = "/"
	}

	// 1. 创建 exec 实例
	// 使用 ls -AlF，并通过 TERM=dumb 避免颜色代码
	// -A: 显示隐藏文件（不含 . 和 ..）
	// -l: 详细信息
	// -F: 类型标识
	cmd := []string{"ls", "-AlF", path}
	execConfig := container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          true, // 使用 Tty 以简化流解析
		Env:          []string{"TERM=dumb"},
	}

	execIDResp, err := s.dockerClient.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return nil, fmt.Errorf("create exec failed: %w", err)
	}

	// 2. 启动并读取输出
	resp, err := s.dockerClient.ContainerExecAttach(ctx, execIDResp.ID, container.ExecStartOptions{Tty: true})
	if err != nil {
		return nil, fmt.Errorf("exec attach failed: %w", err)
	}
	defer resp.Close()

	outputBytes, err := io.ReadAll(resp.Reader)
	if err != nil {
		return nil, fmt.Errorf("read exec output failed: %w", err)
	}
	output := string(outputBytes)

	// 检查 ExitCode
	inspect, err := s.dockerClient.ContainerExecInspect(ctx, execIDResp.ID)
	if err == nil && inspect.ExitCode != 0 {
		return nil, fmt.Errorf("ls failed: %s", output)
	}

	// 3. 解析输出
	return parseLsOutput(output)
}

func parseLsOutput(output string) ([]model.FileInfo, error) {
	var files []model.FileInfo
	lines := strings.Split(output, "\n")
	now := time.Now()
	currentYear := now.Year()

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "total ") {
			continue
		}

		// 典型格式:
		// drwxr-xr-x    2 root     root          4096 Jan 18 10:00 directory/
		// -rw-r--r--    1 root     root          1234 Jan 18  2023 file.txt
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}

		// 解析权限 (Index 0)
		perms := fields[0]
		isDir := perms[0] == 'd'

		// 解析大小 (Index 4)
		size, _ := strconv.ParseInt(fields[4], 10, 64)

		// 解析时间 (Index 5, 6, 7)
		month := fields[5]
		day := fields[6]
		timeOrYear := fields[7]

		var modTime time.Time
		// 尝试解析 "Jan 2 15:04" (当前年份)
		t, err := time.Parse("Jan 2 15:04", fmt.Sprintf("%s %s %s", month, day, timeOrYear))
		if err == nil {
			modTime = t.AddDate(currentYear, 0, 0)
			if modTime.After(now.Add(24 * time.Hour)) {
				modTime = modTime.AddDate(-1, 0, 0)
			}
		} else {
			// 尝试解析 "Jan 2 2006" (往年)
			t, err := time.Parse("Jan 2 2006", fmt.Sprintf("%s %s %s", month, day, timeOrYear))
			if err == nil {
				modTime = t
			}
		}

		// 解析文件名 (Index 8+)
		name := strings.Join(fields[8:], " ")

		// 去除 -F 添加的后缀
		if isDir && strings.HasSuffix(name, "/") {
			name = name[:len(name)-1]
		} else if strings.HasSuffix(name, "*") || strings.HasSuffix(name, "@") || strings.HasSuffix(name, "=") || strings.HasSuffix(name, "|") {
			name = name[:len(name)-1]
		}

		files = append(files, model.FileInfo{
			Name:    name,
			Size:    size,
			Mode:    perms,
			ModTime: modTime,
			IsDir:   isDir,
		})
	}
	return files, nil
}

// GetContainerFileContent 获取文件内容
func (s *ContainerService) GetContainerFileContent(ctx context.Context, containerID string, path string) ([]byte, error) {
	reader, _, err := s.dockerClient.CopyFromContainer(ctx, containerID, path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	tr := tar.NewReader(reader)
	header, err := tr.Next()
	if err != nil {
		return nil, fmt.Errorf("read tar header failed: %w", err)
	}

	if header.Typeflag == tar.TypeDir {
		return nil, fmt.Errorf("path is a directory")
	}

	// 限制文件大小为 1MB
	if header.Size > 1024*1024 {
		return nil, fmt.Errorf("file is too large to edit (max 1MB)")
	}

	content, err := io.ReadAll(tr)
	if err != nil {
		return nil, fmt.Errorf("read tar content failed: %w", err)
	}

	return content, nil
}

// UploadFileToContainer 上传文件到容器
func (s *ContainerService) UploadFileToContainer(ctx context.Context, containerID string, path string, content []byte) error {
	dir := filepath.Dir(path)
	filename := filepath.Base(path)

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	header := &tar.Header{
		Name:    filename,
		Size:    int64(len(content)),
		Mode:    0644,
		ModTime: time.Now(),
	}

	if err := tw.WriteHeader(header); err != nil {
		return fmt.Errorf("tar write header failed: %w", err)
	}

	if _, err := tw.Write(content); err != nil {
		return fmt.Errorf("tar write content failed: %w", err)
	}

	if err := tw.Close(); err != nil {
		return fmt.Errorf("tar close failed: %w", err)
	}

	return s.dockerClient.CopyToContainer(ctx, containerID, dir, &buf, container.CopyToContainerOptions{
		AllowOverwriteDirWithFile: true,
	})
}

// CreateContainerDir 创建目录
func (s *ContainerService) CreateContainerDir(ctx context.Context, containerID string, path string) error {
	cmd := []string{"mkdir", "-p", path}
	execConfig := container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	}

	execIDResp, err := s.dockerClient.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return fmt.Errorf("create exec failed: %w", err)
	}

	resp, err := s.dockerClient.ContainerExecAttach(ctx, execIDResp.ID, container.ExecStartOptions{})
	if err != nil {
		return fmt.Errorf("exec attach failed: %w", err)
	}
	defer resp.Close()

	// Wait for completion
	inspect, err := s.dockerClient.ContainerExecInspect(ctx, execIDResp.ID)
	// We might need to wait loop or read stream till EOF to ensure it finished?
	// ContainerExecAttach stream read is necessary to wait for process exit usually.
	_, _ = io.ReadAll(resp.Reader) // Drain output

	inspect, err = s.dockerClient.ContainerExecInspect(ctx, execIDResp.ID)
	if err == nil && inspect.ExitCode != 0 {
		return fmt.Errorf("mkdir failed with exit code %d", inspect.ExitCode)
	}
	return nil
}

// DeleteContainerFile 删除文件或目录
func (s *ContainerService) DeleteContainerFile(ctx context.Context, containerID string, path string) error {
	cmd := []string{"rm", "-rf", path}
	execConfig := container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	}

	execIDResp, err := s.dockerClient.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return fmt.Errorf("create exec failed: %w", err)
	}

	resp, err := s.dockerClient.ContainerExecAttach(ctx, execIDResp.ID, container.ExecStartOptions{})
	if err != nil {
		return fmt.Errorf("exec attach failed: %w", err)
	}
	defer resp.Close()

	_, _ = io.ReadAll(resp.Reader)

	inspect, err := s.dockerClient.ContainerExecInspect(ctx, execIDResp.ID)
	if err == nil && inspect.ExitCode != 0 {
		return fmt.Errorf("rm failed with exit code %d", inspect.ExitCode)
	}
	return nil
}

// RenameContainerFile 重命名文件或目录
func (s *ContainerService) RenameContainerFile(ctx context.Context, containerID string, oldPath string, newPath string) error {
	cmd := []string{"mv", oldPath, newPath}
	execConfig := container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	}

	execIDResp, err := s.dockerClient.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return fmt.Errorf("create exec failed: %w", err)
	}

	resp, err := s.dockerClient.ContainerExecAttach(ctx, execIDResp.ID, container.ExecStartOptions{})
	if err != nil {
		return fmt.Errorf("exec attach failed: %w", err)
	}
	defer resp.Close()

	_, _ = io.ReadAll(resp.Reader)

	inspect, err := s.dockerClient.ContainerExecInspect(ctx, execIDResp.ID)
	if err == nil && inspect.ExitCode != 0 {
		return fmt.Errorf("mv failed with exit code %d", inspect.ExitCode)
	}
	return nil
}
