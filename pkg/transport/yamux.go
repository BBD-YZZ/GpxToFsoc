package transport

import (
	"net"
	"time"

	"github.com/hashicorp/yamux"
)

// YamuxTransport Yamux传输层实现
type YamuxTransport struct {
	trans  Transport
	config *YamuxConfig
}

// YamuxConfig Yamux配置
type YamuxConfig struct {
	// 心跳间隔
	KeepAliveInterval time.Duration
	// 连接写入超时
	ConnectionWriteTimeout time.Duration
	// 流关闭超时
	StreamCloseTimeout time.Duration
}

// DefaultYamuxConfig 默认Yamux配置
func DefaultYamuxConfig() *YamuxConfig {
	return &YamuxConfig{
		KeepAliveInterval:      10 * time.Second,
		ConnectionWriteTimeout: 10 * time.Second,
		StreamCloseTimeout:     5 * time.Second,
	}
}

// NewYamuxTransport 创建Yamux传输层
func NewYamuxTransport(trans Transport, config *YamuxConfig) *YamuxTransport {
	if config == nil {
		config = DefaultYamuxConfig()
	}

	return &YamuxTransport{
		trans:  trans,
		config: config,
	}
}

// Dial 建立Yamux连接
func (t *YamuxTransport) Dial(addr string) (Conn, error) {
	// 建立底层连接
	conn, err := t.trans.Dial(addr)
	if err != nil {
		return nil, err
	}

	// 配置Yamux
	yamuxConfig := &yamux.Config{
		KeepAliveInterval:      t.config.KeepAliveInterval,
		ConnectionWriteTimeout: t.config.ConnectionWriteTimeout,
		StreamCloseTimeout:     t.config.StreamCloseTimeout,
	}

	// 创建Yamux客户端
	session, err := yamux.Client(conn, yamuxConfig)
	if err != nil {
		conn.Close()
		return nil, err
	}

	// 创建一个流作为主连接
	stream, err := session.Open()
	if err != nil {
		session.Close()
		return nil, err
	}

	return &yamuxConn{
		Conn:    stream,
		session: session,
		conn:    conn,
	}, nil
}

// Listen 监听Yamux连接
func (t *YamuxTransport) Listen(addr string) (Listener, error) {
	// 建立底层监听器
	listener, err := t.trans.Listen(addr)
	if err != nil {
		return nil, err
	}

	return &yamuxListener{
		Listener: listener,
		config:   t.config,
	}, nil
}

// Close 关闭传输层
func (t *YamuxTransport) Close() error {
	// 无资源需要关闭
	return nil
}

// yamuxConn Yamux连接实现
type yamuxConn struct {
	net.Conn
	session *yamux.Session
	conn    Conn
}

// Close 关闭连接
func (c *yamuxConn) Close() error {
	// 关闭会话
	if err := c.session.Close(); err != nil {
		return err
	}

	// 关闭底层连接
	return c.conn.Close()
}

// LocalAddr 获取本地地址
func (c *yamuxConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

// RemoteAddr 获取远程地址
func (c *yamuxConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

// yamuxListener Yamux监听器实现
type yamuxListener struct {
	Listener
	config *YamuxConfig
}

// Accept 接受连接
func (l *yamuxListener) Accept() (Conn, error) {
	// 接受底层连接
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}

	// 配置Yamux
	yamuxConfig := &yamux.Config{
		KeepAliveInterval:      l.config.KeepAliveInterval,
		ConnectionWriteTimeout: l.config.ConnectionWriteTimeout,
		StreamCloseTimeout:     l.config.StreamCloseTimeout,
	}

	// 创建Yamux服务端
	session, err := yamux.Server(conn, yamuxConfig)
	if err != nil {
		conn.Close()
		return nil, err
	}

	// 接受一个流作为主连接
	stream, err := session.Accept()
	if err != nil {
		session.Close()
		return nil, err
	}

	return &yamuxConn{
		Conn:    stream,
		session: session,
		conn:    conn,
	}, nil
}
