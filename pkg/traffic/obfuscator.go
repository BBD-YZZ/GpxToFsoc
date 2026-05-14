package traffic

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"io"
	"math/big"
)

// AESObfuscator AES混淆器
type AESObfuscator struct {
	key []byte
	iv  []byte
}

// NewAESObfuscator 创建AES混淆器
func NewAESObfuscator() (*AESObfuscator, error) {
	obfuscator := &AESObfuscator{}
	key, err := obfuscator.GenerateKey()
	if err != nil {
		return nil, err
	}
	obfuscator.SetKey(key)
	return obfuscator, nil
}

// GenerateKey 生成混淆密钥
func (o *AESObfuscator) GenerateKey() ([]byte, error) {
	// 生成256位密钥
	key := make([]byte, 32)
	_, err := io.ReadFull(rand.Reader, key)
	if err != nil {
		return nil, err
	}
	
	// 生成IV
	o.iv = make([]byte, aes.BlockSize)
	_, err = io.ReadFull(rand.Reader, o.iv)
	if err != nil {
		return nil, err
	}
	
	return key, nil
}

// SetKey 设置混淆密钥
func (o *AESObfuscator) SetKey(key []byte) {
	o.key = key
}

// Obfuscate 混淆流量
func (o *AESObfuscator) Obfuscate(data []byte) []byte {
	block, err := aes.NewCipher(o.key)
	if err != nil {
		return data
	}
	
	// 填充数据
	padded := pkcs7Pad(data, aes.BlockSize)
	
	// 加密
	encrypted := make([]byte, len(padded))
	cbc := cipher.NewCBCEncrypter(block, o.iv)
	cbc.CryptBlocks(encrypted, padded)
	
	// 随机填充
	return o.addRandomPadding(encrypted)
}

// Deobfuscate 解混淆流量
func (o *AESObfuscator) Deobfuscate(data []byte) []byte {
	// 移除随机填充
	data = o.removeRandomPadding(data)
	
	block, err := aes.NewCipher(o.key)
	if err != nil {
		return data
	}
	
	// 解密
	decrypted := make([]byte, len(data))
	cbc := cipher.NewCBCDecrypter(block, o.iv)
	cbc.CryptBlocks(decrypted, data)
	
	// 去填充
	return pkcs7Unpad(decrypted, aes.BlockSize)
}

// addRandomPadding 添加随机填充
func (o *AESObfuscator) addRandomPadding(data []byte) []byte {
	// 生成1-16字节的随机填充
	paddingLen, _ := rand.Int(rand.Reader, big.NewInt(16))
	paddingLen = big.NewInt(paddingLen.Int64() + 1)
	
	padding := make([]byte, paddingLen.Int64())
	_, err := io.ReadFull(rand.Reader, padding)
	if err != nil {
		return data
	}
	
	// 前缀填充长度
	lengthByte := byte(paddingLen.Int64())
	
	// 组合数据
	result := make([]byte, 1+len(padding)+len(data))
	result[0] = lengthByte
	copy(result[1:1+len(padding)], padding)
	copy(result[1+len(padding):], data)
	
	return result
}

// removeRandomPadding 移除随机填充
func (o *AESObfuscator) removeRandomPadding(data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	
	paddingLen := int(data[0])
	if paddingLen < 1 || paddingLen > 16 || len(data) < paddingLen+1 {
		return data
	}
	
	// 移除填充长度和填充数据
	return data[paddingLen+1:]
}

// pkcs7Pad PKCS7填充
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := make([]byte, padding)
	for i := range padText {
		padText[i] = byte(padding)
	}
	return append(data, padText...)
}

// pkcs7Unpad PKCS7去填充
func pkcs7Unpad(data []byte, blockSize int) []byte {
	if len(data) == 0 {
		return data
	}
	
	padding := int(data[len(data)-1])
	if padding < 1 || padding > blockSize {
		return data
	}
	
	return data[:len(data)-padding]
}

// Base64Obfuscator Base64混淆器
type Base64Obfuscator struct {
	salt []byte
}

// NewBase64Obfuscator 创建Base64混淆器
func NewBase64Obfuscator() (*Base64Obfuscator, error) {
	obfuscator := &Base64Obfuscator{}
	key, err := obfuscator.GenerateKey()
	if err != nil {
		return nil, err
	}
	obfuscator.SetKey(key)
	return obfuscator, nil
}

// GenerateKey 生成混淆密钥
func (o *Base64Obfuscator) GenerateKey() ([]byte, error) {
	salt := make([]byte, 8)
	_, err := io.ReadFull(rand.Reader, salt)
	if err != nil {
		return nil, err
	}
	o.salt = salt
	return salt, nil
}

// SetKey 设置混淆密钥
func (o *Base64Obfuscator) SetKey(key []byte) {
	o.salt = key
}

// Obfuscate 混淆流量
func (o *Base64Obfuscator) Obfuscate(data []byte) []byte {
	// 添加盐值
	dataWithSalt := append(o.salt, data...)
	// Base64编码
	return []byte(base64.StdEncoding.EncodeToString(dataWithSalt))
}

// Deobfuscate 解混淆流量
func (o *Base64Obfuscator) Deobfuscate(data []byte) []byte {
	// Base64解码
	decoded, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return data
	}
	
	// 移除盐值
	if len(decoded) > len(o.salt) {
		return decoded[len(o.salt):]
	}
	
	return data
}
