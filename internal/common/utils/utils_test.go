package utils

import (
	"net"
	"runtime"
	"testing"
)

// TestGenerateRandomString 测试生成随机字符串
func TestGenerateRandomString(t *testing.T) {
	s, err := GenerateRandomString(16)
	if err != nil {
		t.Fatalf("GenerateRandomString failed: %v", err)
	}
	if len(s) != 32 {
		t.Fatalf("Expected length 32, got %d", len(s))
	}
}

// TestContains 测试字符串包含检查
func TestContains(t *testing.T) {
	slice := []string{"a", "b", "c"}
	if !Contains(slice, "b") {
		t.Fatalf("Expected to find 'b' in slice")
	}
	if Contains(slice, "d") {
		t.Fatalf("Expected not to find 'd' in slice")
	}
}

// TestTrimPrefix 测试去除前缀
func TestTrimPrefix(t *testing.T) {
	s := "/path/to/file"
	result := TrimPrefix(s, "/path")
	if result != "/to/file" {
		t.Fatalf("Expected '/to/file', got '%s'", result)
	}
}

// TestTrimSuffix 测试去除后缀
func TestTrimSuffix(t *testing.T) {
	s := "file.txt"
	result := TrimSuffix(s, ".txt")
	if result != "file" {
		t.Fatalf("Expected 'file', got '%s'", result)
	}
}

// TestJoinString 测试连接字符串
func TestJoinString(t *testing.T) {
	items := []string{"a", "b", "c"}
	result := JoinString(items, ",")
	if result != "a,b,c" {
		t.Fatalf("Expected 'a,b,c', got '%s'", result)
	}
}

// TestSplitString 测试分割字符串
func TestSplitString(t *testing.T) {
	s := "a,b,c"
	result := SplitString(s, ",")
	if len(result) != 3 {
		t.Fatalf("Expected 3 items, got %d", len(result))
	}
}

// TestParseDuration 测试解析时间
func TestParseDuration(t *testing.T) {
	d, err := ParseDuration("1h")
	if err != nil {
		t.Fatalf("ParseDuration failed: %v", err)
	}
	if d != 3600000000000 {
		t.Fatalf("Expected 3600000000, got %d", d)
	}
}

// TestNewError 测试创建错误
func TestNewError(t *testing.T) {
	err := NewError(404, "Not Found")
	if err.Code() != 404 {
		t.Fatalf("Expected code 404, got %d", err.Code())
	}
	if err.Message() != "Not Found" {
		t.Fatalf("Expected message 'Not Found', got '%s'", err.Message())
	}
}

// TestWrap 测试包装错误
func TestWrap(t *testing.T) {
	baseErr := NewError(500, "Internal Error")
	wrappedErr := Wrap(baseErr, "Failed to process")
	if wrappedErr == nil {
		t.Fatalf("Wrapped error should not be nil")
	}
}

// TestExists 测试文件存在性
func TestExists(t *testing.T) {
	if Exists("nonexistent.txt") {
		t.Fatalf("File should not exist")
	}
}

// TestIsFile 测试是否是文件
func TestIsFile(t *testing.T) {
	if IsFile("nonexistent.txt") {
		t.Fatalf("Should not be a file")
	}
}

// TestGetExt 测试获取文件扩展名
func TestGetExt(t *testing.T) {
	ext := GetExt("file.txt")
	if ext != ".txt" {
		t.Fatalf("Expected '.txt', got '%s'", ext)
	}
}

// TestGetFileName 测试获取文件名
func TestGetFileName(t *testing.T) {
	name := GetFileName("/path/to/file.txt")
	if name != "file" {
		t.Fatalf("Expected 'file', got '%s'", name)
	}
}

// TestJoinPath 测试连接路径
func TestJoinPath(t *testing.T) {
	path := JoinPath("a", "b", "c")
	expectedPath := "a/b/c"
	if runtime.GOOS == "windows" {
		expectedPath = "a\\b\\c"
	}
	if path != expectedPath {
		t.Fatalf("Expected '%s', got '%s'", expectedPath, path)
	}
}

// TestParseIP 测试解析IP
func TestParseIP(t *testing.T) {
	ip := ParseIP("127.0.0.1")
	if ip == nil {
		t.Fatalf("Failed to parse IP")
	}
	if ip.String() != "127.0.0.1" {
		t.Fatalf("Expected '127.0.0.1', got '%s'", ip.String())
	}
}

// TestParseCIDR 测试解析CIDR
func TestParseCIDR(t *testing.T) {
	ipNet, err := ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatalf("ParseCIDR failed: %v", err)
	}
	if ipNet == nil {
		t.Fatalf("IPNet should not be nil")
	}
}

// TestIsIPInCIDR 测试IP是否在CIDR范围内
func TestIsIPInCIDR(t *testing.T) {
	ip := net.ParseIP("192.168.1.100")
	inRange, err := IsIPInCIDR(ip, "192.168.1.0/24")
	if err != nil {
		t.Fatalf("IsIPInCIDR failed: %v", err)
	}
	if !inRange {
		t.Fatalf("IP should be in CIDR range")
	}
}

// TestBase64Encode 测试Base64编码
func TestBase64Encode(t *testing.T) {
	data := []byte("hello")
	encoded := Base64Encode(data)
	if encoded != "aGVsbG8=" {
		t.Fatalf("Expected 'aGVsbG8=', got '%s'", encoded)
	}
}

// TestBase64Decode 测试Base64解码
func TestBase64Decode(t *testing.T) {
	encoded := "aGVsbG8="
	decoded, err := Base64Decode(encoded)
	if err != nil {
		t.Fatalf("Base64Decode failed: %v", err)
	}
	if string(decoded) != "hello" {
		t.Fatalf("Expected 'hello', got '%s'", string(decoded))
	}
}

// TestHexEncode 测试Hex编码
func TestHexEncode(t *testing.T) {
	data := []byte{0x48, 0x65, 0x6c, 0x6c, 0x6f}
	encoded := HexEncode(data)
	if encoded != "48656c6c6f" {
		t.Fatalf("Expected '48656c6c6f', got '%s'", encoded)
	}
}

// TestHexDecode 测试Hex解码
func TestHexDecode(t *testing.T) {
	encoded := "48656c6c6f"
	decoded, err := HexDecode(encoded)
	if err != nil {
		t.Fatalf("HexDecode failed: %v", err)
	}
	if string(decoded) != "Hello" {
		t.Fatalf("Expected 'Hello', got '%s'", string(decoded))
	}
}
