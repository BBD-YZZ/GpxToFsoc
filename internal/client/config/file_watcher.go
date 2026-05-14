package config

import (
	"fmt"
	"os"
	"time"
)

// fileWatcher 文件监听器实现
type fileWatcher struct {
	filePath string
	lastMod  time.Time
	callback func()
	stop     chan struct{}
	running  bool
}

// NewFileWatcher 创建文件监听器
func NewFileWatcher(filePath string) (Watcher, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}

	// 获取文件的初始修改时间
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %v", err)
	}

	return &fileWatcher{
		filePath: filePath,
		lastMod:  info.ModTime(),
		callback: func() {},
		stop:     make(chan struct{}),
		running:  false,
	}, nil
}

// Start 启动文件监听器
func (fw *fileWatcher) Start() error {
	if fw.running {
		return fmt.Errorf("watcher is already running")
	}

	fw.running = true

	// 启动监控协程
	go fw.watch()

	return nil
}

// Stop 停止文件监听器
func (fw *fileWatcher) Stop() error {
	if !fw.running {
		return fmt.Errorf("watcher is not running")
	}

	fw.running = false
	close(fw.stop)

	return nil
}

// OnChange 设置变化回调
func (fw *fileWatcher) OnChange(callback func()) {
	fw.callback = callback
}

// watch 监控文件变化
func (fw *fileWatcher) watch() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-fw.stop:
			return
		case <-ticker.C:
			if fw.checkFileChange() {
				fw.callback()
			}
		}
	}
}

// checkFileChange 检查文件是否变化
func (fw *fileWatcher) checkFileChange() bool {
	// 检查文件是否存在
	if _, err := os.Stat(fw.filePath); os.IsNotExist(err) {
		// 文件不存在，视为变化
		return true
	}

	// 获取文件的当前修改时间
	info, err := os.Stat(fw.filePath)
	if err != nil {
		// 获取文件信息失败，视为变化
		return true
	}

	// 比较修改时间
	if info.ModTime().After(fw.lastMod) {
		// 文件已修改
		fw.lastMod = info.ModTime()
		return true
	}

	// 文件未变化
	return false
}
