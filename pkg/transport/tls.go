package transport

import (
	"crypto/tls"
	"fmt"
	"net"
	"time"
)

// TLSTransport TLS传输层实现
type TLSTransport struct {
	config    *Config
	tlsConfig *tls.Config
}

// NewTLSTransport 创建TLS传输层
func NewTLSTransport(config *Config) (*TLSTransport, error) {
	if config == nil {
		config = DefaultConfig()
	}

	tlsConfig := &tls.Config{}

	if config.TLS.Enable {
		if config.TLS.CertFile != "" && config.TLS.KeyFile != "" {
			cert, err := tls.LoadX509KeyPair(config.TLS.CertFile, config.TLS.KeyFile)
			if err != nil {
				return nil, fmt.Errorf("load cert file error: %v", err)
			}
			tlsConfig.Certificates = []tls.Certificate{cert}
		}

		tlsConfig.InsecureSkipVerify = config.TLS.InsecureSkipVerify
	}

	return &TLSTransport{
		config:    config,
		tlsConfig: tlsConfig,
	}, nil
}

// Dial 建立TLS连接
func (t *TLSTransport) Dial(addr string) (Conn, error) {
	var conn net.Conn
	var err error

	if t.config.TLS.Enable {
		conn, err = tls.Dial("tcp", addr, t.tlsConfig)
	} else {
		conn, err = net.Dial("tcp", addr)
	}

	if err != nil {
		return nil, err
	}

	return &tlsConn{
		Conn:   conn,
		config: t.config,
	}, nil
}

// Listen 监听TLS连接
func (t *TLSTransport) Listen(addr string) (Listener, error) {
	var listener net.Listener
	var err error

	if t.config.TLS.Enable {
		listener, err = tls.Listen("tcp", addr, t.tlsConfig)
	} else {
		listener, err = net.Listen("tcp", addr)
	}

	if err != nil {
		return nil, err
	}

	return &tlsListener{
		Listener: listener,
		config:   t.config,
	}, nil
}

// Close 关闭传输层
func (t *TLSTransport) Close() error {
	// 无资源需要关闭
	return nil
}

// tlsConn TLS连接实现
type tlsConn struct {
	net.Conn
	config *Config
}

// SetDeadline 设置超时时间
func (c *tlsConn) SetDeadline(t time.Time) error {
	return c.Conn.SetDeadline(t)
}

// SetReadDeadline 设置读取超时时间
func (c *tlsConn) SetReadDeadline(t time.Time) error {
	return c.Conn.SetReadDeadline(t)
}

// SetWriteDeadline 设置写入超时时间
func (c *tlsConn) SetWriteDeadline(t time.Time) error {
	return c.Conn.SetWriteDeadline(t)
}

// tlsListener TLS监听器实现
type tlsListener struct {
	net.Listener
	config *Config
}

// Accept 接受连接
func (l *tlsListener) Accept() (Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}

	return &tlsConn{
		Conn:   conn,
		config: l.config,
	}, nil
}
