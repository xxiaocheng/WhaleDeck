package service

import (
	"os"
	"path/filepath"
	"testing"

	"whale-deck/backend/config"
	"whale-deck/backend/model"
)

func withTempRegistries(t *testing.T) (string, func()) {
	t.Helper()
	dir := t.TempDir()
	// 强制覆盖全局配置中的 RegistriesFile
	cfg := config.Get()
	cfg.BaseDataDir = dir
	cfg.RegistriesFile = filepath.Join(dir, "registries.json")
	// 清理函数
	return cfg.RegistriesFile, func() {
		_ = os.RemoveAll(dir)
	}
}

func TestRegistryCRUDAndDefaultMaskPassword(t *testing.T) {
	_, cleanup := withTempRegistries(t)
	defer cleanup()

	svc := NewRegistryService()

	// 初次读取应返回默认 Docker Hub，且密码被清空
	regs, err := svc.ListRegistries()
	if err != nil {
		t.Fatalf("ListRegistries error: %v", err)
	}
	if len(regs) != 1 || regs[0].Name != "Docker Hub" || regs[0].Password != "" || !regs[0].IsDefault {
		t.Fatalf("unexpected default registry: %+v", regs)
	}

	// 创建自定义 registry，设为默认
	created, err := svc.CreateRegistry(model.CreateRegistryRequest{
		Name:      "MyReg",
		URL:       "https://example.com",
		Username:  "u",
		Password:  "p-secret",
		IsDefault: true,
	})
	if err != nil {
		t.Fatalf("CreateRegistry error: %v", err)
	}
	if created.Password != "" {
		t.Fatalf("returned password should be masked, got %q", created.Password)
	}

	// 再次 List：应包含两个条目，且只有新建的是默认
	regs, err = svc.ListRegistries()
	if err != nil {
		t.Fatalf("ListRegistries error: %v", err)
	}
	if len(regs) != 2 {
		t.Fatalf("expected 2 registries, got %d", len(regs))
	}
	var defaults int
	for _, r := range regs {
		if r.IsDefault {
			defaults++
		}
		if r.Password != "" {
			t.Fatalf("password must be hidden in list, got %q", r.Password)
		}
	}
	if defaults != 1 {
		t.Fatalf("expected exactly 1 default, got %d", defaults)
	}

	// 更新新建的 registry 名称与默认标记
	newName := "MyReg2"
	setDefault := true
	updated, err := svc.UpdateRegistry(created.ID, model.UpdateRegistryRequest{Name: newName, IsDefault: &setDefault})
	if err != nil {
		t.Fatalf("UpdateRegistry error: %v", err)
	}
	if updated.Name != newName || updated.Password != "" || !updated.IsDefault {
		t.Fatalf("unexpected updated: %+v", updated)
	}

	// 删除并验证
	if err := svc.DeleteRegistry(created.ID); err != nil {
		t.Fatalf("DeleteRegistry error: %v", err)
	}
	regs, err = svc.ListRegistries()
	if err != nil {
		t.Fatalf("ListRegistries error: %v", err)
	}
	// 仍至少有默认 Docker Hub
	if len(regs) < 1 {
		t.Fatalf("expected at least 1 registry after deletion")
	}
}
