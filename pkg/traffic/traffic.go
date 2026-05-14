package traffic

import (
	"net"
)

// TrafficProcessor 流量处理器接口
type TrafficProcessor interface {
	// Process 处理流量
	Process(conn net.Conn) net.Conn
	
	// GetObfuscator 获取混淆器
	GetObfuscator() Obfuscator
	
	// GetAntiAntivirus 获取杀软规避器
	GetAntiAntivirus() AntiAntivirus
	
	// Close 关闭处理器
	Close() error
}

// Obfuscator 流量混淆接口
type Obfuscator interface {
	// Obfuscate 混淆流量
	Obfuscate(data []byte) []byte
	
	// Deobfuscate 解混淆流量
	Deobfuscate(data []byte) []byte
	
	// GenerateKey 生成混淆密钥
	GenerateKey() ([]byte, error)
	
	// SetKey 设置混淆密钥
	SetKey(key []byte)
}

// AntiAntivirus 杀软规避接口
type AntiAntivirus interface {
	// Disguise 伪装流量
	Disguise(data []byte) []byte
	
	// Undisguise 解除伪装
	Undisguise(data []byte) []byte
	
	// GenerateDynamicSignature 生成动态特征
	GenerateDynamicSignature() ([]byte, error)
	
	// SetProtocolType 设置协议类型
	SetProtocolType(protocol string)
}

// ProtocolDisguiser 协议伪装接口
type ProtocolDisguiser interface {
	// DisguiseAs 伪装为指定协议
	DisguiseAs(protocol string, data []byte) []byte
	
	// Extract 从伪装中提取数据
	Extract(protocol string, data []byte) []byte
	
	// GetSupportedProtocols 获取支持的协议列表
	GetSupportedProtocols() []string
}

// ObfuscatedConn 混淆连接
type ObfuscatedConn struct {
	net.Conn
	obfuscator     Obfuscator
	antiAntivirus  AntiAntivirus
	readBuffer     []byte
	writeBuffer    []byte
}

// Read 读取数据
func (c *ObfuscatedConn) Read(b []byte) (n int, err error) {
	// 读取原始数据
	n, err = c.Conn.Read(c.readBuffer)
	if err != nil {
		return 0, err
	}
	
	// 解混淆
	deobfuscated := c.obfuscator.Deobfuscate(c.readBuffer[:n])
	
	// 解除伪装
	undisguised := c.antiAntivirus.Undisguise(deobfuscated)
	
	// 复制到输出缓冲区
	copy(b, undisguised)
	return len(undisguised), nil
}

// Write 写入数据
func (c *ObfuscatedConn) Write(b []byte) (n int, err error) {
	// 伪装
	disguised := c.antiAntivirus.Disguise(b)
	
	// 混淆
	obfuscated := c.obfuscator.Obfuscate(disguised)
	
	// 写入
	n, err = c.Conn.Write(obfuscated)
	return len(b), err
}

// Close 关闭连接
func (c *ObfuscatedConn) Close() error {
	return c.Conn.Close()
}

// NewObfuscatedConn 创建混淆连接
func NewObfuscatedConn(conn net.Conn, obfuscator Obfuscator, antiAntivirus AntiAntivirus) *ObfuscatedConn {
	return &ObfuscatedConn{
		Conn:          conn,
		obfuscator:    obfuscator,
		antiAntivirus: antiAntivirus,
		readBuffer:    make([]byte, 4096),
		writeBuffer:   make([]byte, 4096),
	}
}
