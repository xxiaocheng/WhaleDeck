package handler

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type Registry struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Username  string    `json:"username"`
	Password  string    `json:"password,omitempty"` // 在返回时不包含密码
	IsDefault bool      `json:"isDefault"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
}

type CreateRegistryRequest struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	IsDefault bool   `json:"isDefault"`
}

type UpdateRegistryRequest struct {
	Name      string `json:"name,omitempty"`
	URL       string `json:"url,omitempty"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	IsDefault *bool  `json:"isDefault,omitempty"`
}

const (
	registriesFile = "/tmp/whale-deck/registries.json"
	encryptionKey  = "whale-deck-secret-key-32-bytes!!" // 实际应用中应该从环境变量获取
)

func (h *Handler) ListRegistries(c *gin.Context) {
	registries, err := h.loadRegistries()
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to load registries")
		return
	}

	// 移除密码字段
	var result []Registry
	for _, registry := range registries {
		registry.Password = "" // 不返回密码
		result = append(result, registry)
	}

	h.Success(c, result)
}

func (h *Handler) CreateRegistry(c *gin.Context) {
	var req CreateRegistryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	registries, err := h.loadRegistries()
	if err != nil {
		registries = []Registry{}
	}

	// 如果设置为默认，取消其他默认设置
	if req.IsDefault {
		for i := range registries {
			registries[i].IsDefault = false
		}
	}

	// 加密密码
	encryptedPassword, err := h.encryptPassword(req.Password)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to encrypt password")
		return
	}

	// 创建新的镜像源
	newRegistry := Registry{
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

	if err := h.saveRegistries(registries); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to save registry")
		return
	}

	// 返回时不包含密码
	newRegistry.Password = ""
	h.Success(c, newRegistry)
}

func (h *Handler) UpdateRegistry(c *gin.Context) {
	registryID := c.Param("id")

	var req UpdateRegistryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	registries, err := h.loadRegistries()
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to load registries")
		return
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
		h.Error(c, http.StatusNotFound, "Registry not found")
		return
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
		encryptedPassword, err := h.encryptPassword(req.Password)
		if err != nil {
			h.Error(c, http.StatusInternalServerError, "Failed to encrypt password")
			return
		}
		registry.Password = encryptedPassword
	}
	if req.IsDefault != nil {
		registry.IsDefault = *req.IsDefault
	}
	registry.Updated = time.Now()

	if err := h.saveRegistries(registries); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to update registry")
		return
	}

	// 返回时不包含密码
	registry.Password = ""
	h.Success(c, *registry)
}

func (h *Handler) DeleteRegistry(c *gin.Context) {
	registryID := c.Param("id")

	registries, err := h.loadRegistries()
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to load registries")
		return
	}

	// 查找并删除镜像源
	var newRegistries []Registry
	var found bool
	for _, registry := range registries {
		if registry.ID != registryID {
			newRegistries = append(newRegistries, registry)
		} else {
			found = true
		}
	}

	if !found {
		h.Error(c, http.StatusNotFound, "Registry not found")
		return
	}

	if err := h.saveRegistries(newRegistries); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to delete registry")
		return
	}

	h.Success(c, gin.H{"message": "Registry deleted successfully"})
}

func (h *Handler) loadRegistries() ([]Registry, error) {
	// 确保目录存在
	os.MkdirAll(filepath.Dir(registriesFile), 0755)

	// 如果文件不存在，返回默认的 Docker Hub 配置
	if _, err := os.Stat(registriesFile); os.IsNotExist(err) {
		defaultRegistries := []Registry{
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
		h.saveRegistries(defaultRegistries)
		return defaultRegistries, nil
	}

	data, err := os.ReadFile(registriesFile)
	if err != nil {
		return nil, err
	}

	var registries []Registry
	if err := json.Unmarshal(data, &registries); err != nil {
		return nil, err
	}

	return registries, nil
}

func (h *Handler) saveRegistries(registries []Registry) error {
	// 确保目录存在
	os.MkdirAll(filepath.Dir(registriesFile), 0755)

	data, err := json.MarshalIndent(registries, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(registriesFile, data, 0644)
}

func (h *Handler) encryptPassword(password string) (string, error) {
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

func (h *Handler) decryptPassword(encryptedPassword string) (string, error) {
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
