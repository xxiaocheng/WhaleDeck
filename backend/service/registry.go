package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"whale-deck/backend/model"

	"golang.org/x/crypto/bcrypt"
)

const (
	registriesFile = "/tmp/whale-deck/registries.json"
	encryptionKey  = "whale-deck-secret-key-32-bytes!!" // 实际应用中应该从环境变量获取
)

// RegistryService 镜像源服务
type RegistryService struct{}

// NewRegistryService 创建新的镜像源服务实例
func NewRegistryService() *RegistryService {
	return &RegistryService{}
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

	// 加密密码
	encryptedPassword, err := s.encryptPassword(req.Password)
	if err != nil {
		return model.Registry{}, err
	}

	// 创建新的镜像源
	newRegistry := model.Registry{
		ID:        strconv.FormatInt(time.Now().UnixNano(), 10),
		Name:      req.Name,
		URL:       req.URL,
		Username:  req.Username,
		Password:  encryptedPassword,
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
		encryptedPassword, err := s.encryptPassword(req.Password)
		if err != nil {
			return model.Registry{}, err
		}
		registry.Password = encryptedPassword
	}
	if req.IsDefault != nil {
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
	os.MkdirAll(filepath.Dir(registriesFile), 0755)

	// 如果文件不存在，返回默认的 Docker Hub 配置
	if _, err := os.Stat(registriesFile); os.IsNotExist(err) {
		defaultRegistries := []model.Registry{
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
		s.saveRegistries(defaultRegistries)
		return defaultRegistries, nil
	}

	data, err := os.ReadFile(registriesFile)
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
	os.MkdirAll(filepath.Dir(registriesFile), 0755)

	data, err := json.MarshalIndent(registries, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(registriesFile, data, 0644)
}

// encryptPassword 加密密码
func (s *RegistryService) encryptPassword(password string) (string, error) {
	// 使用 bcrypt 进行简单的哈希（实际项目中可能需要更复杂的加密）
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	// 使用 AES 进行额外加密
	block, err := aes.NewCipher([]byte(encryptionKey))
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, hashedPassword, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decryptPassword 解密密码
func (s *RegistryService) decryptPassword(encryptedPassword string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encryptedPassword)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher([]byte(encryptionKey))
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", io.ErrUnexpectedEOF
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
