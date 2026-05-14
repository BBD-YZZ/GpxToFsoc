package traffic

import (
	"bytes"
	"net"
	"testing"
	"time"
)

// MockConn 模拟网络连接
type MockConn struct {
	data []byte
}

// Read 读取数据
func (m *MockConn) Read(b []byte) (n int, err error) {
	copy(b, m.data)
	return len(m.data), nil
}

// Write 写入数据
func (m *MockConn) Write(b []byte) (n int, err error) {
	m.data = b
	return len(b), nil
}

// Close 关闭连接
func (m *MockConn) Close() error {
	return nil
}

// LocalAddr 获取本地地址
func (m *MockConn) LocalAddr() net.Addr {
	return nil
}

// RemoteAddr 获取远程地址
func (m *MockConn) RemoteAddr() net.Addr {
	return nil
}

// SetDeadline 设置截止时间
func (m *MockConn) SetDeadline(t time.Time) error {
	return nil
}

// SetReadDeadline 设置读取截止时间
func (m *MockConn) SetReadDeadline(t time.Time) error {
	return nil
}

// SetWriteDeadline 设置写入截止时间
func (m *MockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

// TestObfuscator 测试混淆器
func TestObfuscator(t *testing.T) {
	// 测试AES混淆器
	aesObfuscator, err := NewAESObfuscator()
	if err != nil {
		t.Fatalf("Failed to create AES obfuscator: %v", err)
	}

	testData := []byte("test data")
	obfuscated := aesObfuscator.Obfuscate(testData)
	deobfuscated := aesObfuscator.Deobfuscate(obfuscated)

	if !bytes.Equal(deobfuscated, testData) {
		t.Errorf("AES obfuscator failed: expected %v, got %v", testData, deobfuscated)
	}

	// 测试Base64混淆器
	base64Obfuscator, err := NewBase64Obfuscator()
	if err != nil {
		t.Fatalf("Failed to create Base64 obfuscator: %v", err)
	}

	obfuscated = base64Obfuscator.Obfuscate(testData)
	deobfuscated = base64Obfuscator.Deobfuscate(obfuscated)

	if !bytes.Equal(deobfuscated, testData) {
		t.Errorf("Base64 obfuscator failed: expected %v, got %v", testData, deobfuscated)
	}
}

// TestAntiAntivirus 测试杀软规避器
func TestAntiAntivirus(t *testing.T) {
	// 测试标准杀软规避器
	antiAV, err := NewStandardAntiAntivirus()
	if err != nil {
		t.Fatalf("Failed to create anti-antivirus: %v", err)
	}

	testData := []byte("test data")
	// 测试动态签名生成
	sig, err := antiAV.GenerateDynamicSignature()
	if err != nil {
		t.Errorf("Failed to generate dynamic signature: %v", err)
	}
	if len(sig) != 24 {
		t.Errorf("Dynamic signature length should be 24, got %d", len(sig))
	}

	// 测试协议设置
	antiAV.SetProtocolType("http")

	// 测试伪装和解伪装
	disguised := antiAV.Disguise(testData)
	undisguised := antiAV.Undisguise(disguised)

	// 由于协议伪装可能会添加额外的头部，我们只检查数据是否包含原始内容
	if !bytes.Contains(undisguised, testData) {
		t.Errorf("Undisguised data should contain original data: %v", testData)
	}
}

// TestTrafficProcessor 测试流量处理器
func TestTrafficProcessor(t *testing.T) {
	// 测试标准流量处理器
	processor, err := NewStandardTrafficProcessor()
	if err != nil {
		t.Fatalf("Failed to create traffic processor: %v", err)
	}

	// 测试流量处理
	testData := []byte("test data")

	// 测试写入和读取
	mockConn := &MockConn{data: make([]byte, 0)}

	// 处理连接
	processedConn := processor.Process(mockConn)

	// 写入数据
	n, err := processedConn.Write(testData)
	if err != nil || n != len(testData) {
		t.Errorf("Write failed: n=%d, err=%v", n, err)
	}

	// 保存写入的数据（用于读取测试）
	writtenData := mockConn.data

	// 重新设置mockConn的data为写入的数据（用于读取测试）
	mockConn.data = writtenData

	// 读取数据
	readBuffer := make([]byte, 1024)
	n, err = processedConn.Read(readBuffer)
	if err != nil {
		t.Errorf("Read failed: %v", err)
	}

	readData := readBuffer[:n]
	// 由于协议伪装可能会添加额外的头部，我们只检查数据是否包含原始内容
	if !bytes.Contains(readData, testData) {
		t.Errorf("Read data should contain original data: %v", testData)
	}
}

// TestObfuscatedConn 测试混淆连接
func TestObfuscatedConn(t *testing.T) {
	// 创建混淆器和杀软规避器
	obfuscator, err := NewAESObfuscator()
	if err != nil {
		t.Fatalf("Failed to create obfuscator: %v", err)
	}

	antiAV, err := NewStandardAntiAntivirus()
	if err != nil {
		t.Fatalf("Failed to create anti-antivirus: %v", err)
	}

	// 测试数据
	testData := []byte("test data")

	// 测试写入和读取
	mockConn := &MockConn{data: make([]byte, 0)}

	// 创建混淆连接
	obfuscatedConn := NewObfuscatedConn(mockConn, obfuscator, antiAV)

	// 写入数据
	n, err := obfuscatedConn.Write(testData)
	if err != nil || n != len(testData) {
		t.Errorf("Write failed: n=%d, err=%v", n, err)
	}

	// 保存写入的数据（用于读取测试）
	writtenData := mockConn.data

	// 重新设置mockConn的data为写入的数据（用于读取测试）
	mockConn.data = writtenData

	// 读取数据
	readBuffer := make([]byte, 1024)
	n, err = obfuscatedConn.Read(readBuffer)
	if err != nil {
		t.Errorf("Read failed: %v", err)
	}

	readData := readBuffer[:n]
	// 由于协议伪装可能会添加额外的头部，我们只检查数据是否包含原始内容
	if !bytes.Contains(readData, testData) {
		t.Errorf("Read data should contain original data: %v", testData)
	}
}
