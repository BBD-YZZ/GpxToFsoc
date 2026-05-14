package transport

import (
	"testing"
	"time"
)

func TestTLSTransport(t *testing.T) {
	// 创建默认配置
	config := DefaultConfig()
	config.TLS.Enable = false // 禁用TLS以便测试

	// 创建TLS传输层
	trans, err := NewTLSTransport(config)
	if err != nil {
		t.Fatalf("failed to create TLS transport: %v", err)
	}

	// 测试监听
	listener, err := trans.Listen(":0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()

	// 启动服务器
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				break
			}
			go func(c Conn) {
				defer c.Close()
				// 读取数据
				buf := make([]byte, 1024)
				_, err := c.Read(buf)
				if err != nil {
					return
				}
				// 发送响应
				c.Write([]byte("pong"))
			}(conn)
		}
	}()

	// 测试拨号
	addr := listener.Addr().String()
	conn, err := trans.Dial(addr)
	if err != nil {
		t.Fatalf("failed to dial: %v", err)
	}
	defer conn.Close()

	// 发送数据
	n, err := conn.Write([]byte("ping"))
	if err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	if n != 4 {
		t.Errorf("expected to write 4 bytes, wrote %d", n)
	}

	// 读取响应
	buf := make([]byte, 1024)
	n, err = conn.Read(buf)
	if err != nil {
		t.Fatalf("failed to read: %v", err)
	}
	if string(buf[:n]) != "pong" {
		t.Errorf("expected 'pong', got '%s'", string(buf[:n]))
	}

	// 测试地址获取
	localAddr := conn.LocalAddr()
	if localAddr == nil {
		t.Error("local address should not be nil")
	}

	remoteAddr := conn.RemoteAddr()
	if remoteAddr == nil {
		t.Error("remote address should not be nil")
	}

	// 测试超时设置
	err = conn.SetDeadline(time.Now().Add(1 * time.Second))
	if err != nil {
		t.Fatalf("failed to set deadline: %v", err)
	}

	err = conn.SetReadDeadline(time.Now().Add(1 * time.Second))
	if err != nil {
		t.Fatalf("failed to set read deadline: %v", err)
	}

	err = conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
	if err != nil {
		t.Fatalf("failed to set write deadline: %v", err)
	}
}

func TestConnManager(t *testing.T) {
	// 创建默认配置
	config := DefaultConfig()
	config.TLS.Enable = false // 禁用TLS以便测试

	// 创建TLS传输层
	trans, err := NewTLSTransport(config)
	if err != nil {
		t.Fatalf("failed to create TLS transport: %v", err)
	}

	// 创建连接管理器
	cm := NewConnManager(trans, config)
	defer cm.Close()

	// 测试监听
	listener, err := trans.Listen(":0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()

	// 启动服务器
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				break
			}
			go func(c Conn) {
				defer c.Close()
				// 读取数据
				buf := make([]byte, 1024)
				for {
					_, err := c.Read(buf)
					if err != nil {
						break
					}
					// 发送响应
					c.Write([]byte("pong"))
				}
			}(conn)
		}
	}()

	// 测试获取连接
	addr := listener.Addr().String()
	conn1, err := cm.GetConn(addr)
	if err != nil {
		t.Fatalf("failed to get connection: %v", err)
	}

	// 测试再次获取连接（应该返回相同的连接）
	conn2, err := cm.GetConn(addr)
	if err != nil {
		t.Fatalf("failed to get connection: %v", err)
	}

	if conn1 != conn2 {
		t.Error("expected same connection")
	}

	// 测试关闭连接
	err = cm.CloseConn(addr)
	if err != nil {
		t.Fatalf("failed to close connection: %v", err)
	}

	// 测试再次获取连接（应该创建新连接）
	conn3, err := cm.GetConn(addr)
	if err != nil {
		t.Fatalf("failed to get connection: %v", err)
	}
	defer conn3.Close()

	if conn1 == conn3 {
		t.Error("expected different connection")
	}
}
