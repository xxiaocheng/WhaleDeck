package storage

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"

	json "github.com/bytedance/sonic"

	"whale-deck/backend/model"
	"whale-deck/backend/utils"
)

// ComposeStorage Compose 项目存储
type ComposeStorage struct {
	baseDir string
	mu      sync.RWMutex
}

// NewComposeStorage 创建新的 Compose 项目存储实例
func NewComposeStorage(baseDir string) (*ComposeStorage, error) {
	// 确保基础目录存在
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create compose storage directory: %v", err)
	}

	return &ComposeStorage{
		baseDir: baseDir,
	}, nil
}

// Save 保存 Compose 项目
func (s *ComposeStorage) Save(project *model.ComposeProject) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 更新时间戳
	project.Updated = time.Now()
	if project.Created.IsZero() {
		project.Created = project.Updated
	}

	// 创建项目目录
	projectDir := filepath.Join(s.baseDir, project.Name)
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %v", err)
	}

	// 保存项目元数据
	metaFile := filepath.Join(projectDir, "meta.json")
	data, err := json.MarshalIndent(project, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal project metadata: %v", err)
	}

	if err := ioutil.WriteFile(metaFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write project metadata: %v", err)
	}

	// 保存 docker-compose.yml 文件
	composeFile := filepath.Join(projectDir, "docker-compose.yml")
	if err := ioutil.WriteFile(composeFile, []byte(project.ComposeFile), 0644); err != nil {
		return fmt.Errorf("failed to write compose file: %v", err)
	}

	return nil
}

// Get 获取 Compose 项目
func (s *ComposeStorage) Get(name string) (*model.ComposeProject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 读取项目元数据
	metaFile := filepath.Join(s.baseDir, name, "meta.json")
	data, err := ioutil.ReadFile(metaFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read project metadata: %v", err)
	}

	var project model.ComposeProject
	if err := json.Unmarshal(data, &project); err != nil {
		return nil, fmt.Errorf("failed to unmarshal project metadata: %v", err)
	}

	// 读取 docker-compose.yml 文件
	composeFile := filepath.Join(s.baseDir, name, "docker-compose.yml")
	composeData, err := ioutil.ReadFile(composeFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read compose file: %v", err)
	}
	project.ComposeFile = string(composeData)

	return &project, nil
}

// List 获取所有 Compose 项目
func (s *ComposeStorage) List() ([]*model.ComposeProject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 读取项目目录
	entries, err := ioutil.ReadDir(s.baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read projects directory: %v", err)
	}

	var projects []*model.ComposeProject
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		project, err := s.Get(entry.Name())
		if err != nil {
			// 记录错误但继续处理其他项目
			utils.Logger.Warnf("Failed to read project %s: %v", entry.Name(), err)
			continue
		}
		if project != nil {
			projects = append(projects, project)
		}
	}

	return projects, nil
}

// Delete 删除 Compose 项目
func (s *ComposeStorage) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	projectDir := filepath.Join(s.baseDir, name)
	if err := os.RemoveAll(projectDir); err != nil {
		return fmt.Errorf("failed to delete project directory: %v", err)
	}

	return nil
}

// UpdateStatus 更新 Compose 项目状态
func (s *ComposeStorage) UpdateStatus(name, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	project, err := s.Get(name)
	if err != nil {
		return err
	}
	if project == nil {
		return fmt.Errorf("project not found: %s", name)
	}

	project.Status = status
	project.Updated = time.Now()

	return s.Save(project)
}
