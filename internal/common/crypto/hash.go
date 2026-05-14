package crypto

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
)

// SHA256Hasher SHA256哈希器
type SHA256Hasher struct{}

// NewSHA256Hasher 创建SHA256哈希器
func NewSHA256Hasher() *SHA256Hasher {
	return &SHA256Hasher{}
}

// Hash 计算哈希值
func (s *SHA256Hasher) Hash(data []byte) []byte {
	hashed := sha256.Sum256(data)
	return hashed[:]
}

// Verify 验证哈希值
func (s *SHA256Hasher) Verify(data []byte, hash []byte) bool {
	computed := s.Hash(data)
	return string(computed) == string(hash)
}

// SHA512Hasher SHA512哈希器
type SHA512Hasher struct{}

// NewSHA512Hasher 创建SHA512哈希器
func NewSHA512Hasher() *SHA512Hasher {
	return &SHA512Hasher{}
}

// Hash 计算哈希值
func (s *SHA512Hasher) Hash(data []byte) []byte {
	hashed := sha512.Sum512(data)
	return hashed[:]
}

// Verify 验证哈希值
func (s *SHA512Hasher) Verify(data []byte, hash []byte) bool {
	computed := s.Hash(data)
	return string(computed) == string(hash)
}

// MD5Hasher MD5哈希器
type MD5Hasher struct{}

// NewMD5Hasher 创建MD5哈希器
func NewMD5Hasher() *MD5Hasher {
	return &MD5Hasher{}
}

// Hash 计算哈希值
func (m *MD5Hasher) Hash(data []byte) []byte {
	hashed := md5.Sum(data)
	return hashed[:]
}

// Verify 验证哈希值
func (m *MD5Hasher) Verify(data []byte, hash []byte) bool {
	computed := m.Hash(data)
	return string(computed) == string(hash)
}

// SHA1Hasher SHA1哈希器
type SHA1Hasher struct{}

// NewSHA1Hasher 创建SHA1哈希器
func NewSHA1Hasher() *SHA1Hasher {
	return &SHA1Hasher{}
}

// Hash 计算哈希值
func (s *SHA1Hasher) Hash(data []byte) []byte {
	hashed := sha1.Sum(data)
	return hashed[:]
}

// Verify 验证哈希值
func (s *SHA1Hasher) Verify(data []byte, hash []byte) bool {
	computed := s.Hash(data)
	return string(computed) == string(hash)
}

// HashToString 将哈希值转换为十六进制字符串
func HashToString(hash []byte) string {
	return hex.EncodeToString(hash)
}

// HashFromString 从十六进制字符串转换为哈希值
func HashFromString(hashStr string) ([]byte, error) {
	return hex.DecodeString(hashStr)
}

// ComputeSHA256 计算SHA256哈希值
func ComputeSHA256(data []byte) []byte {
	hasher := sha256.Sum256(data)
	return hasher[:]
}

// ComputeSHA512 计算SHA512哈希值
func ComputeSHA512(data []byte) []byte {
	hasher := sha512.Sum512(data)
	return hasher[:]
}

// ComputeMD5 计算MD5哈希值
func ComputeMD5(data []byte) []byte {
	hasher := md5.Sum(data)
	return hasher[:]
}

// ComputeSHA1 计算SHA1哈希值
func ComputeSHA1(data []byte) []byte {
	hasher := sha1.Sum(data)
	return hasher[:]
}
