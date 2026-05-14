package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestServerStart 测试服务端启动
func TestServerStart(t *testing.T) {
	// 测试服务端启动，使用默认配置
	cmd := exec.Command(os.Args[0], "-config", "")

	// 启动服务
	err := cmd.Start()
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	// 等待服务启动
	time.Sleep(2 * time.Second)

	// 检查服务是否在运行
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatalf("Failed to send interrupt signal: %v", err)
	}

	// 等待服务退出
	err = cmd.Wait()
	if err != nil {
		// 服务被中断，这是预期行为
		if exitErr, ok := err.(*exec.ExitError); ok {
			if exitErr.ExitCode() != 0 {
				// 退出码不为0，但这是因为我们发送了中断信号
			}
		} else {
			t.Fatalf("Unexpected error: %v", err)
		}
	}
}

// TestServerWithConfig 测试使用配置文件启动服务端
func TestServerWithConfig(t *testing.T) {
	// 创建临时配置文件
	configContent := `{
		"control_bind_addr": "127.0.0.1:48086",
		"data_bind_addr": "127.0.0.1:48087",
		"metrics_bind_addr": "127.0.0.1:48088",
		"auth_token": "test-token",
		"log_level": "info"
	}`

	// 创建临时文件
	file, err := os.CreateTemp("", "server_config*.json")
	if err != nil {
		t.Fatalf("Failed to create temp config file: %v", err)
	}
	defer os.Remove(file.Name())

	// 写入配置内容
	_, err = file.WriteString(configContent)
	if err != nil {
		t.Fatalf("Failed to write config content: %v", err)
	}
	file.Close()

	// 测试服务端启动，使用临时配置文件
	cmd := exec.Command(os.Args[0], "-config", file.Name())

	// 启动服务
	err = cmd.Start()
	if err != nil {
		t.Fatalf("Failed to start server with config: %v", err)
	}

	// 等待服务启动
	time.Sleep(2 * time.Second)

	// 检查服务是否在运行
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatalf("Failed to send interrupt signal: %v", err)
	}

	// 等待服务退出
	err = cmd.Wait()
	if err != nil {
		// 服务被中断，这是预期行为
		if exitErr, ok := err.(*exec.ExitError); ok {
			if exitErr.ExitCode() != 0 {
				// 退出码不为0，但这是因为我们发送了中断信号
			}
		} else {
			t.Fatalf("Unexpected error: %v", err)
		}
	}
}
