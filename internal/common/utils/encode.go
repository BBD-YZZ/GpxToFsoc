package utils

import (
	"encoding/base64"
	"encoding/hex"
)

// Base64Encode Base64编码
func Base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// Base64Decode Base64解码
func Base64Decode(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

// Base64URLEncode Base64 URL编码
func Base64URLEncode(data []byte) string {
	return base64.URLEncoding.EncodeToString(data)
}

// Base64URLDecode Base64 URL解码
func Base64URLDecode(s string) ([]byte, error) {
	return base64.URLEncoding.DecodeString(s)
}

// HexEncode Hex编码
func HexEncode(data []byte) string {
	return hex.EncodeToString(data)
}

// HexDecode Hex解码
func HexDecode(s string) ([]byte, error) {
	return hex.DecodeString(s)
}
