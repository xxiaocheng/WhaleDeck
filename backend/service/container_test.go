package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
)

func TestProcessLogLine(t *testing.T) {
	svc := &ContainerService{}

	makeHeader := func(stream byte, length int) []byte {
		h := make([]byte, 8)
		h[0] = stream
		h[4] = byte(length >> 24)
		h[5] = byte(length >> 16)
		h[6] = byte(length >> 8)
		h[7] = byte(length)
		return h
	}

	// stdout
	header := makeHeader(1, 5)
	line, err := svc.ProcessLogLine(header, []byte("hello"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "hello" {
		t.Fatalf("unexpected line: %q", line)
	}

	// stderr adds prefix
	header = makeHeader(2, 3)
	line, err = svc.ProcessLogLine(header, []byte("err"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "[ERROR] err" {
		t.Fatalf("unexpected line: %q", line)
	}

	// invalid header length
	line, err = svc.ProcessLogLine([]byte{1, 2}, []byte("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "" {
		t.Fatalf("expected empty line for invalid header, got %q", line)
	}

	// content shorter than declared -> empty
	header = makeHeader(1, 10)
	line, err = svc.ProcessLogLine(header, []byte("short"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "" {
		t.Fatalf("expected empty line for short content, got %q", line)
	}
}

func TestCalculateCPUPercent(t *testing.T) {
	svc := &ContainerService{}

	// Pre != 0 to avoid early return
	stats := &container.StatsResponse{
		CPUStats: container.CPUStats{
			CPUUsage:    container.CPUUsage{TotalUsage: 3_000_000_000, PercpuUsage: []uint64{1, 1}},
			SystemUsage: 2_000_000_000,
			OnlineCPUs:  2,
		},
		PreCPUStats: container.CPUStats{
			CPUUsage:    container.CPUUsage{TotalUsage: 1_000_000_000, PercpuUsage: []uint64{1, 1}},
			SystemUsage: 1_000_000_000,
		},
	}

	// (3e9-1e9)/(2e9-1e9) * 2 * 100 = 400
	got := svc.CalculateCPUPercent(stats)
	if got < 399.9 || got > 400.1 {
		t.Fatalf("expected ~400, got %f", got)
	}

	// Nil or zero pre -> 0
	if p := svc.CalculateCPUPercent(nil); p != 0 {
		t.Fatalf("expected 0 for nil stats, got %f", p)
	}
}

func TestCalculateMemoryUsedBytes(t *testing.T) {
	svc := &ContainerService{}

	stats := &container.StatsResponse{}
	stats.MemoryStats.Usage = 1000
	if stats.MemoryStats.Stats == nil {
		stats.MemoryStats.Stats = make(map[string]uint64)
	}
	stats.MemoryStats.Stats["cache"] = 400

	got := svc.CalculateMemoryUsedBytes(stats)
	if got != 600 {
		t.Fatalf("expected 600, got %d", got)
	}

	if svc.CalculateMemoryUsedBytes(nil) != 0 {
		t.Fatalf("expected 0 for nil stats")
	}
}

func TestNetworkRates(t *testing.T) {
	svc := &ContainerService{}

	prev := &container.StatsResponse{}
	curr := &container.StatsResponse{}
	// 通过 JSON 反序列化填充，避免直接依赖具体 NetworkStats 类型名
	_ = json.Unmarshal([]byte(`{"networks":{"eth0":{"rx_bytes":1000,"tx_bytes":2000}}}`), prev)
	_ = json.Unmarshal([]byte(`{"networks":{"eth0":{"rx_bytes":3000,"tx_bytes":4000}}}`), curr)
	rx, tx := svc.NetworkRates(prev, curr, 2*time.Second)
	if rx != 1000 { // (3000-1000)/2
		t.Fatalf("unexpected rx: %f", rx)
	}
	if tx != 1000 { // (4000-2000)/2
		t.Fatalf("unexpected tx: %f", tx)
	}

	// invalid dt
	rx, tx = svc.NetworkRates(prev, curr, 0)
	if rx != 0 || tx != 0 {
		t.Fatalf("expected 0 rates for invalid dt, got %f %f", rx, tx)
	}
}
