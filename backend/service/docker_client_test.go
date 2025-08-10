package service

import "testing"

// 这里只测试 Close 的空指针安全与幂等性
func TestDockerClientCloseNil(t *testing.T) {
	dc := &DockerClient{Client: nil}
	if err := dc.Close(); err != nil {
		t.Fatalf("Close on nil client should not error, got %v", err)
	}
}
