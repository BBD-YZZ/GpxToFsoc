package proxy

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/pkg/conf"
)

type SOCKS5Proxy struct {
	config     conf.ProxyConfig
	logger     logger.Logger
	controller Controller
	ctx        context.Context
	cancel     context.CancelFunc
}

func NewSOCKS5Proxy(config conf.ProxyConfig, logger logger.Logger, controller Controller) (Proxy, error) {
	ctx, cancel := context.WithCancel(context.Background())
	return &SOCKS5Proxy{
		config:     config,
		logger:     logger,
		controller: controller,
		ctx:        ctx,
		cancel:     cancel,
	}, nil
}

func (p *SOCKS5Proxy) Start() error {
	p.logger.Info("Starting SOCKS5 proxy (waiting for connections from server)", map[string]interface{}{
		"name":        p.config.Name,
		"remote_addr": p.config.RemoteAddr,
	})
	go p.waitForConnection()
	return nil
}

func (p *SOCKS5Proxy) Stop() error {
	p.logger.Info("Stopping SOCKS5 proxy", map[string]interface{}{
		"name": p.config.Name,
	})
	p.cancel()
	return nil
}

func (p *SOCKS5Proxy) Name() string {
	return p.config.Name
}

func (p *SOCKS5Proxy) Type() string {
	return "socks5"
}

func (p *SOCKS5Proxy) waitForConnection() {
	for {
		select {
		case <-p.ctx.Done():
			return
		default:
			p.handleSOCKS5Request()
		}
	}
}

func (p *SOCKS5Proxy) handleSOCKS5Request() {
	// 等待连接就绪
	if err := p.controller.WaitForReady(0); err != nil {
		// 连接未就绪，静默等待并重试
		time.Sleep(1 * time.Second)
		return
	}

	conn, err := p.controller.GetConnection()
	if err != nil {
		p.logger.Debug("Failed to get connection", map[string]interface{}{
			"error": err.Error(),
		})
		time.Sleep(1 * time.Second)
		return
	}
	defer conn.Close()

	p.logger.Debug("Received SOCKS5 request from server", map[string]interface{}{
		"proxy_name": p.config.Name,
	})

	targetAddr, err := p.readTargetAddress(conn)
	if err != nil {
		// EOF 是正常的连接关闭，只记录 Debug 级别
		if err == io.EOF {
			p.logger.Debug("Failed to read target address", nil)
		} else {
			p.logger.Error("Failed to read target address", err, nil)
		}
		return
	}

	p.logger.Debug("Connecting to target", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		p.logger.Debug("Failed to connect to target", map[string]interface{}{
			"target": targetAddr,
			"error":  err.Error(),
		})
		conn.Write([]byte{0x05, 0x05, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
		return
	}
	defer targetConn.Close()

	conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})

	p.logger.Debug("Starting data forwarding", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	p.forwardData(conn, targetConn)
}

func (p *SOCKS5Proxy) readTargetAddress(conn io.Reader) (string, error) {
	// 从服务端读取纯文本格式的目标地址（以换行符结尾）
	reader := bufio.NewReader(conn)
	targetAddr, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(targetAddr), nil
}

func (p *SOCKS5Proxy) writeResponse(conn io.Writer, ver byte, rep byte) {
	resp := []byte{ver, rep, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	conn.Write(resp)
}

// 使用4KB缓冲区降低延迟
const bufferSize = 4 * 1024

func (p *SOCKS5Proxy) forwardData(clientConn io.ReadWriteCloser, targetConn io.ReadWriteCloser) {
	done := make(chan struct{})

	go func() {
		defer close(done)
		buf := make([]byte, bufferSize)
		io.CopyBuffer(targetConn, clientConn, buf)
	}()

	go func() {
		buf := make([]byte, bufferSize)
		io.CopyBuffer(clientConn, targetConn, buf)
		<-done
	}()

	<-done
}

// HandleConnection 处理来自服务端的连接
func (p *SOCKS5Proxy) HandleConnection(stream net.Conn, targetAddr string) {
	defer stream.Close()

	p.logger.Debug("Handling SOCKS5 connection from server", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	// 连接到目标服务器
	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		p.logger.Warn("Failed to connect to target", map[string]interface{}{
			"target": targetAddr,
		})
		// 发送失败响应
		stream.Write([]byte{0x05, 0x05, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
		return
	}
	defer targetConn.Close()

	// 发送成功响应
	stream.Write([]byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})

	p.logger.Debug("Starting data forwarding", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	p.forwardData(stream, targetConn)
}

func decodeSOCKS5AuthMethod(methods []byte) string {
	for _, m := range methods {
		if m == 0x02 {
			return "username_password"
		}
		if m == 0x00 {
			return "no_auth"
		}
	}
	return "unknown"
}

func parseSOCKS5Auth(conn net.Conn, username, password string) error {
	h := make([]byte, 2)
	if _, err := io.ReadFull(conn, h); err != nil {
		return err
	}
	if h[0] != 0x01 {
		return fmt.Errorf("invalid auth version")
	}
	uLen := int(h[1])
	u := make([]byte, uLen)
	if _, err := io.ReadFull(conn, u); err != nil {
		return err
	}
	pLen := make([]byte, 1)
	if _, err := io.ReadFull(conn, pLen); err != nil {
		return err
	}
	p := make([]byte, int(pLen[0]))
	if _, err := io.ReadFull(conn, p); err != nil {
		return err
	}
	ok := string(u) == username && string(p) == password
	if ok {
		conn.Write([]byte{0x01, 0x00})
		return nil
	}
	conn.Write([]byte{0x01, 0x01})
	return fmt.Errorf("auth failed")
}

func parseTargetAddress(conn io.Reader) (string, error) {
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return "", err
	}
	if head[0] != 0x05 || head[1] != 0x01 {
		return "", fmt.Errorf("unsupported socks version or command")
	}

	atyp := head[3]
	switch atyp {
	case 0x01:
		raw := make([]byte, 6)
		if _, err := io.ReadFull(conn, raw); err != nil {
			return "", err
		}
		host := net.IPv4(raw[0], raw[1], raw[2], raw[3]).String()
		port := int(raw[4])<<8 | int(raw[5])
		return fmt.Sprintf("%s:%d", host, port), nil
	case 0x03:
		sz := make([]byte, 1)
		if _, err := io.ReadFull(conn, sz); err != nil {
			return "", err
		}
		d := make([]byte, int(sz[0]))
		if _, err := io.ReadFull(conn, d); err != nil {
			return "", err
		}
		p := make([]byte, 2)
		if _, err := io.ReadFull(conn, p); err != nil {
			return "", err
		}
		port := int(p[0])<<8 | int(p[1])
		return fmt.Sprintf("%s:%d", string(d), port), nil
	default:
		return "", fmt.Errorf("unsupported atyp: %d", atyp)
	}
}
