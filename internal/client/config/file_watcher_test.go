package config

import (
	"os"
	"testing"
	"time"
)

func TestNewFileWatcher(t *testing.T) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("", "test-config")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	// 测试创建文件监听器
	watcher, err := NewFileWatcher(tempFile.Name())
	if err != nil {
		t.Fatalf("NewFileWatcher should not return error: %v", err)
	}
	if watcher == nil {
		t.Fatal("NewFileWatcher should return non-nil watcher")
	}

	// 测试创建不存在文件的监听器
	_, err = NewFileWatcher("non-existent-file")
	if err == nil {
		t.Fatal("NewFileWatcher should return error for non-existent file")
	}
}

func TestFileWatcherStartStop(t *testing.T) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("", "test-config")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	watcher, err := NewFileWatcher(tempFile.Name())
	if err != nil {
		t.Fatalf("NewFileWatcher should not return error: %v", err)
	}

	// 测试启动监听器
	err = watcher.Start()
	if err != nil {
		t.Fatalf("Start should not return error: %v", err)
	}

	// 测试重复启动
	err = watcher.Start()
	if err == nil {
		t.Fatal("Start should return error when watcher is already running")
	}

	// 测试停止监听器
	err = watcher.Stop()
	if err != nil {
		t.Fatalf("Stop should not return error: %v", err)
	}

	// 测试重复停止
	err = watcher.Stop()
	if err == nil {
		t.Fatal("Stop should return error when watcher is not running")
	}
}

func TestFileWatcherOnChange(t *testing.T) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("", "test-config")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	watcher, err := NewFileWatcher(tempFile.Name())
	if err != nil {
		t.Fatalf("NewFileWatcher should not return error: %v", err)
	}

	// 设置回调函数
	changed := false
	watcher.OnChange(func() {
		changed = true
	})

	// 启动监听器
	err = watcher.Start()
	if err != nil {
		t.Fatalf("Start should not return error: %v", err)
	}
	defer watcher.Stop()

	// 等待一段时间
	time.Sleep(500 * time.Millisecond)

	// 修改文件
	_, err = tempFile.WriteString("test content")
	if err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tempFile.Sync()

	// 等待监听器检测到变化
	time.Sleep(2 * time.Second)

	// 检查是否检测到变化
	if !changed {
		t.Error("File watcher should detect file change")
	}
}
