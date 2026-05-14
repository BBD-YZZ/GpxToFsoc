package traffic

import (
	"crypto/rand"
	"encoding/binary"
	"io"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// StandardAntiAntivirus 标准杀软规避器
type StandardAntiAntivirus struct {
	dynamicSignature []byte
	protocolType     string
	disguiser        ProtocolDisguiser
}

// NewStandardAntiAntivirus 创建标准杀软规避器
func NewStandardAntiAntivirus() (*StandardAntiAntivirus, error) {
	antiAV := &StandardAntiAntivirus{
		disguiser: NewHTTPDisguiser(),
	}
	sig, err := antiAV.GenerateDynamicSignature()
	if err != nil {
		return nil, err
	}
	antiAV.dynamicSignature = sig
	return antiAV, nil
}

// GenerateDynamicSignature 生成动态特征
func (a *StandardAntiAntivirus) GenerateDynamicSignature() ([]byte, error) {
	// 生成16字节的随机签名
	sig := make([]byte, 16)
	_, err := io.ReadFull(rand.Reader, sig)
	if err != nil {
		return nil, err
	}

	// 添加时间戳
	timestamp := time.Now().UnixNano()
	timestampBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(timestampBytes, uint64(timestamp))

	return append(sig, timestampBytes...), nil
}

// SetProtocolType 设置协议类型
func (a *StandardAntiAntivirus) SetProtocolType(protocol string) {
	a.protocolType = protocol
}

// Disguise 伪装流量
func (a *StandardAntiAntivirus) Disguise(data []byte) []byte {
	// 选择协议类型
	protocol := a.protocolType
	if protocol == "" {
		// 随机选择协议
		protocols := a.disguiser.GetSupportedProtocols()
		if len(protocols) > 0 {
			i, _ := rand.Int(rand.Reader, big.NewInt(int64(len(protocols))))
			protocol = protocols[i.Int64()]
		}
	}

	// 伪装为指定协议
	disguised := a.disguiser.DisguiseAs(protocol, data)

	// 添加动态签名
	return append(a.dynamicSignature, disguised...)
}

// Undisguise 解除伪装
func (a *StandardAntiAntivirus) Undisguise(data []byte) []byte {
	// 移除动态签名
	if len(data) > len(a.dynamicSignature) {
		data = data[len(a.dynamicSignature):]
	}

	// 提取数据
	for _, protocol := range a.disguiser.GetSupportedProtocols() {
		extracted := a.disguiser.Extract(protocol, data)
		if len(extracted) > 0 && string(extracted) != string(data) {
			return extracted
		}
	}

	// 直接返回数据，可能没有被伪装
	return data
}

// HTTPDisguiser HTTP协议伪装器
type HTTPDisguiser struct {
	supportedProtocols []string
}

// NewHTTPDisguiser 创建HTTP协议伪装器
func NewHTTPDisguiser() *HTTPDisguiser {
	return &HTTPDisguiser{
		supportedProtocols: []string{"http", "https"},
	}
}

// GetSupportedProtocols 获取支持的协议列表
func (d *HTTPDisguiser) GetSupportedProtocols() []string {
	return d.supportedProtocols
}

// DisguiseAs 伪装为指定协议
func (d *HTTPDisguiser) DisguiseAs(protocol string, data []byte) []byte {
	switch protocol {
	case "http":
		return d.disguiseAsHTTP(data)
	case "https":
		return d.disguiseAsHTTPS(data)
	default:
		return data
	}
}

// Extract 从伪装中提取数据
func (d *HTTPDisguiser) Extract(protocol string, data []byte) []byte {
	switch protocol {
	case "http":
		return d.extractFromHTTP(data)
	case "https":
		return d.extractFromHTTPS(data)
	default:
		return data
	}
}

// disguiseAsHTTP 伪装为HTTP协议
func (d *HTTPDisguiser) disguiseAsHTTP(data []byte) []byte {
	// 构建HTTP请求头
	header := "POST /api HTTP/1.1\r\n"
	header += "Host: example.com\r\n"
	header += "Content-Type: application/json\r\n"
	header += "User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36\r\n"
	header += "Accept: */*\r\n"
	header += "Content-Length: " + strconv.Itoa(len(data)) + "\r\n"
	header += "\r\n"

	return []byte(header + string(data))
}

// extractFromHTTP 从HTTP伪装中提取数据
func (d *HTTPDisguiser) extractFromHTTP(data []byte) []byte {
	// 找到HTTP请求的body部分
	bodyIndex := strings.Index(string(data), "\r\n\r\n")
	if bodyIndex != -1 {
		return data[bodyIndex+4:]
	}
	return data
}

// disguiseAsHTTPS 伪装为HTTPS协议
func (d *HTTPDisguiser) disguiseAsHTTPS(data []byte) []byte {
	// HTTPS握手模拟
	tlsHandshake := []byte{
		0x16,       // Content Type: Handshake
		0x03, 0x03, // TLS Version 1.2
		0x00, 0x20, // Length
		0x01,             // Handshake Type: Client Hello
		0x00, 0x00, 0x1c, // Length
		0x03, 0x03, // TLS Version
	}

	// 随机数
	random := make([]byte, 32)
	io.ReadFull(rand.Reader, random)
	tlsHandshake = append(tlsHandshake, random...)

	// 会话ID
	tlsHandshake = append(tlsHandshake, 0x00) // Length

	// 密码套件
	tlsHandshake = append(tlsHandshake, 0x00, 0x04)             // Length
	tlsHandshake = append(tlsHandshake, 0xc0, 0x2f, 0xc0, 0x30) // ECDHE-RSA-AES128-GCM-SHA256, ECDHE-RSA-AES256-GCM-SHA384

	// 压缩方法
	tlsHandshake = append(tlsHandshake, 0x01, 0x00) // Length, None

	// 扩展
	tlsHandshake = append(tlsHandshake, 0x00, 0x00) // Length

	return append(tlsHandshake, data...)
}

// extractFromHTTPS 从HTTPS伪装中提取数据
func (d *HTTPDisguiser) extractFromHTTPS(data []byte) []byte {
	// 跳过TLS握手部分
	if len(data) > 50 {
		return data[50:]
	}
	return data
}

// TLSDisguiser TLS协议伪装器
type TLSDisguiser struct {
	supportedProtocols []string
}

// NewTLSDisguiser 创建TLS协议伪装器
func NewTLSDisguiser() *TLSDisguiser {
	return &TLSDisguiser{
		supportedProtocols: []string{"tls"},
	}
}

// GetSupportedProtocols 获取支持的协议列表
func (d *TLSDisguiser) GetSupportedProtocols() []string {
	return d.supportedProtocols
}

// DisguiseAs 伪装为指定协议
func (d *TLSDisguiser) DisguiseAs(protocol string, data []byte) []byte {
	if protocol == "tls" {
		return d.disguiseAsTLS(data)
	}
	return data
}

// Extract 从伪装中提取数据
func (d *TLSDisguiser) Extract(protocol string, data []byte) []byte {
	if protocol == "tls" {
		return d.extractFromTLS(data)
	}
	return data
}

// disguiseAsTLS 伪装为TLS协议
func (d *TLSDisguiser) disguiseAsTLS(data []byte) []byte {
	// TLS记录头
	tlsRecord := []byte{
		0x17,       // Content Type: Application Data
		0x03, 0x03, // TLS Version 1.2
	}

	// 长度
	length := make([]byte, 2)
	binary.BigEndian.PutUint16(length, uint16(len(data)))
	tlsRecord = append(tlsRecord, length...)

	return append(tlsRecord, data...)
}

// extractFromTLS 从TLS伪装中提取数据
func (d *TLSDisguiser) extractFromTLS(data []byte) []byte {
	// 跳过TLS记录头
	if len(data) > 5 {
		return data[5:]
	}
	return data
}
