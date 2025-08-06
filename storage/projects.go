package storage

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Project struct {
	Name        string            `json:"name"`
	ComposeFile string            `json:"composeFile"`
	Created     time.Time         `json:"created"`
	Updated     time.Time         `json:"updated"`
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
}

type ProjectStorage struct {
	baseDir string
	mu      sync.RWMutex
}

func NewProjectStorage(baseDir string) (*ProjectStorage, error) {
	// 确保基础目录存在
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create project storage directory: %v", err)
	}

	return &ProjectStorage{
		baseDir: baseDir,
	}, nil
}

func (s *ProjectStorage) Save(project *Project) error {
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

func (s *ProjectStorage) Get(name string) (*Project, error) {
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

	var project Project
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

func (s *ProjectStorage) List() ([]*Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 读取项目目录
	entries, err := ioutil.ReadDir(s.baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read projects directory: %v", err)
	}

	var projects []*Project
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		project, err := s.Get(entry.Name())
		if err != nil {
			// 记录错误但继续处理其他项目
			fmt.Printf("Warning: failed to read project %s: %v\n", entry.Name(), err)
			continue
		}
		if project != nil {
			projects = append(projects, project)
		}
	}

	return projects, nil
}

func (s *ProjectStorage) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	projectDir := filepath.Join(s.baseDir, name)
	if err := os.RemoveAll(projectDir); err != nil {
		return fmt.Errorf("failed to delete project directory: %v", err)
	}

	return nil
}

func (s *ProjectStorage) UpdateStatus(name, status string) error {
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
