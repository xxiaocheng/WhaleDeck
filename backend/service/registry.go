package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	json "github.com/bytedance/sonic"

	"whale-deck/backend/config"
	"whale-deck/backend/model"
	"whale-deck/backend/utils"
)

var DefaultRegistries = []model.Registry{
	{
		ID:        "1",
		Name:      "Docker Hub",
		URL:       "https://registry-1.docker.io",
		Username:  "",
		Password:  "",
		IsDefault: true,
		Created:   time.Now(),
		Updated:   time.Now(),
	},
}

// RegistryService 镜像源服务
type RegistryService struct {
	registriesFile string
}

// NewRegistryService 创建新的镜像源服务实例
func NewRegistryService() *RegistryService {
	cfg := config.Get()
	return &RegistryService{
		registriesFile: cfg.RegistriesFile,
	}
}

// ListRegistries 获取镜像源列表
func (s *RegistryService) ListRegistries() ([]model.Registry, error) {
	registries, err := s.loadRegistries()
	if err != nil {
		return nil, err
	}

	// 移除密码字段
	var result []model.Registry
	for _, registry := range registries {
		registry.Password = "" // 不返回密码
		result = append(result, registry)
	}

	return result, nil
}

// CreateRegistry 创建镜像源
func (s *RegistryService) CreateRegistry(req model.CreateRegistryRequest) (model.Registry, error) {
	registries, err := s.loadRegistries()
	if err != nil {
		registries = []model.Registry{}
	}

	// 如果设置为默认，取消其他默认设置
	if req.IsDefault {
		for i := range registries {
			registries[i].IsDefault = false
		}
	}

	// 创建新的镜像源
	newRegistry := model.Registry{
		ID:        strconv.FormatInt(time.Now().UnixNano(), 10),
		Name:      req.Name,
		URL:       req.URL,
		Username:  req.Username,
		Password:  req.Password,
		IsDefault: req.IsDefault,
		Created:   time.Now(),
		Updated:   time.Now(),
	}

	registries = append(registries, newRegistry)

	if err := s.saveRegistries(registries); err != nil {
		return model.Registry{}, err
	}

	// 返回时不包含密码
	newRegistry.Password = ""
	return newRegistry, nil
}

// UpdateRegistry 更新镜像源
func (s *RegistryService) UpdateRegistry(registryID string, req model.UpdateRegistryRequest) (model.Registry, error) {
	registries, err := s.loadRegistries()
	if err != nil {
		return model.Registry{}, err
	}

	// 查找要更新的镜像源
	var foundIndex = -1
	for i, registry := range registries {
		if registry.ID == registryID {
			foundIndex = i
			break
		}
	}

	if foundIndex == -1 {
		return model.Registry{}, fmt.Errorf("registry not found")
	}

	// 如果设置为默认，取消其他默认设置
	if req.IsDefault != nil && *req.IsDefault {
		for i := range registries {
			registries[i].IsDefault = false
		}
	}

	// 更新字段
	registry := &registries[foundIndex]
	if req.Name != "" {
		registry.Name = req.Name
	}
	if req.URL != "" {
		registry.URL = req.URL
	}
	if req.Username != "" {
		registry.Username = req.Username
	}
	if req.Password != "" {
		registry.Password = req.Password
	}
	if req.IsDefault != nil && *req.IsDefault {
		registry.IsDefault = *req.IsDefault
	}
	registry.Updated = time.Now()

	if err := s.saveRegistries(registries); err != nil {
		return model.Registry{}, err
	}

	// 返回时不包含密码
	registry.Password = ""
	return *registry, nil
}

// DeleteRegistry 删除镜像源
func (s *RegistryService) DeleteRegistry(registryID string) error {
	registries, err := s.loadRegistries()
	if err != nil {
		return err
	}

	// 查找并删除镜像源
	var newRegistries []model.Registry
	var found bool
	for _, registry := range registries {
		if registry.ID != registryID {
			newRegistries = append(newRegistries, registry)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("registry not found")
	}

	return s.saveRegistries(newRegistries)
}

// loadRegistries 加载镜像源列表
func (s *RegistryService) loadRegistries() ([]model.Registry, error) {
	// 确保目录存在
	utils.CreateDir(filepath.Dir(s.registriesFile))

	// 如果文件不存在，返回默认的 Docker Hub 配置
	if _, err := os.Stat(s.registriesFile); os.IsNotExist(err) {
		defaultRegistries := DefaultRegistries
		s.saveRegistries(defaultRegistries)
		return defaultRegistries, nil
	}

	data, err := utils.ReadFileBytes(s.registriesFile)
	if err != nil {
		return nil, err
	}

	var registries []model.Registry
	if err := json.Unmarshal(data, &registries); err != nil {
		return nil, err
	}

	return registries, nil
}

// saveRegistries 保存镜像源列表
func (s *RegistryService) saveRegistries(registries []model.Registry) error {
	// 确保目录存在
	utils.CreateDir(filepath.Dir(s.registriesFile))

	data, err := json.MarshalIndent(registries, "", "  ")
	if err != nil {
		return err
	}

	return utils.WriteStringToFile(s.registriesFile, data)
}

// GetDefaultRegistry 获取默认镜像源
func (s *RegistryService) GetDefaultRegistry() model.Registry {
	registries, err := s.loadRegistries()
	if err != nil {
		return DefaultRegistries[0]
	}

	for _, registry := range registries {
		if registry.IsDefault {
			return registry
		}
	}

	return DefaultRegistries[0]
}
