package traffic

import (
	"net"
)

// StandardTrafficProcessor 标准流量处理器
type StandardTrafficProcessor struct {
	obfuscator    Obfuscator
	antiAntivirus AntiAntivirus
}

// NewStandardTrafficProcessor 创建标准流量处理器
func NewStandardTrafficProcessor() (*StandardTrafficProcessor, error) {
	// 创建AES混淆器
	obfuscator, err := NewAESObfuscator()
	if err != nil {
		return nil, err
	}
	
	// 创建杀软规避器
	antiAntivirus, err := NewStandardAntiAntivirus()
	if err != nil {
		return nil, err
	}
	
	return &StandardTrafficProcessor{
		obfuscator:    obfuscator,
		antiAntivirus: antiAntivirus,
	}, nil
}

// Process 处理流量
func (p *StandardTrafficProcessor) Process(conn net.Conn) net.Conn {
	// 创建混淆连接
	return NewObfuscatedConn(conn, p.obfuscator, p.antiAntivirus)
}

// GetObfuscator 获取混淆器
func (p *StandardTrafficProcessor) GetObfuscator() Obfuscator {
	return p.obfuscator
}

// GetAntiAntivirus 获取杀软规避器
func (p *StandardTrafficProcessor) GetAntiAntivirus() AntiAntivirus {
	return p.antiAntivirus
}

// Close 关闭处理器
func (p *StandardTrafficProcessor) Close() error {
	// 清理资源
	return nil
}

// SimpleTrafficProcessor 简单流量处理器
type SimpleTrafficProcessor struct {
	obfuscator    Obfuscator
	antiAntivirus AntiAntivirus
}

// NewSimpleTrafficProcessor 创建简单流量处理器
func NewSimpleTrafficProcessor() (*SimpleTrafficProcessor, error) {
	// 创建Base64混淆器
	obfuscator, err := NewBase64Obfuscator()
	if err != nil {
		return nil, err
	}
	
	// 创建杀软规避器
	antiAntivirus, err := NewStandardAntiAntivirus()
	if err != nil {
		return nil, err
	}
	
	return &SimpleTrafficProcessor{
		obfuscator:    obfuscator,
		antiAntivirus: antiAntivirus,
	}, nil
}

// Process 处理流量
func (p *SimpleTrafficProcessor) Process(conn net.Conn) net.Conn {
	// 创建混淆连接
	return NewObfuscatedConn(conn, p.obfuscator, p.antiAntivirus)
}

// GetObfuscator 获取混淆器
func (p *SimpleTrafficProcessor) GetObfuscator() Obfuscator {
	return p.obfuscator
}

// GetAntiAntivirus 获取杀软规避器
func (p *SimpleTrafficProcessor) GetAntiAntivirus() AntiAntivirus {
	return p.antiAntivirus
}

// Close 关闭处理器
func (p *SimpleTrafficProcessor) Close() error {
	// 清理资源
	return nil
}
