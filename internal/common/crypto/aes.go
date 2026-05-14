package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

// AESEncryptor AES加密器
type AESEncryptor struct {
	key []byte
	iv  []byte
}

// NewAESEncryptor 创建AES加密器
func NewAESEncryptor(key []byte) (*AESEncryptor, error) {
	// 验证密钥长度
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, errors.New("AES key must be 16, 24, or 32 bytes long")
	}
	
	// 生成IV
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	
	return &AESEncryptor{
		key: key,
		iv:  iv,
	}, nil
}

// NewAESEncryptorWithIV 创建带指定IV的AES加密器
func NewAESEncryptorWithIV(key, iv []byte) (*AESEncryptor, error) {
	// 验证密钥长度
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, errors.New("AES key must be 16, 24, or 32 bytes long")
	}
	
	// 验证IV长度
	if len(iv) != aes.BlockSize {
		return nil, errors.New("AES IV must be 16 bytes long")
	}
	
	return &AESEncryptor{
		key: key,
		iv:  iv,
	}, nil
}

// Encrypt 加密数据
func (a *AESEncryptor) Encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, err
	}
	
	// 使用PKCS7填充
	padded := pkcs7Pad(plaintext, aes.BlockSize)
	
	// 使用CBC模式
	ciphertext := make([]byte, len(padded))
	mode := cipher.NewCBCEncrypter(block, a.iv)
	mode.CryptBlocks(ciphertext, padded)
	
	return ciphertext, nil
}

// Decrypt 解密数据
func (a *AESEncryptor) Decrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < aes.BlockSize {
		return nil, errors.New("ciphertext too short")
	}
	
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, errors.New("ciphertext is not a multiple of block size")
	}
	
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, err
	}
	
	// 使用CBC模式
	plaintext := make([]byte, len(ciphertext))
	mode := cipher.NewCBCDecrypter(block, a.iv)
	mode.CryptBlocks(plaintext, ciphertext)
	
	// 去除PKCS7填充
	result, err := pkcs7Unpad(plaintext, aes.BlockSize)
	if err != nil {
		return nil, err
	}
	
	return result, nil
}

// GetKey 获取密钥
func (a *AESEncryptor) GetKey() []byte {
	return a.key
}

// GetIV 获取IV
func (a *AESEncryptor) GetIV() []byte {
	return a.iv
}

// GenerateAESKey 生成AES密钥
func GenerateAESKey(bits int) ([]byte, error) {
	var keyLen int
	switch bits {
	case 128:
		keyLen = 16
	case 192:
		keyLen = 24
	case 256:
		keyLen = 32
	default:
		return nil, errors.New("AES key size must be 128, 192, or 256 bits")
	}
	
	key := make([]byte, keyLen)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	
	return key, nil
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
func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}
	
	padding := int(data[len(data)-1])
	if padding < 1 || padding > blockSize {
		return data, nil
	}
	
	if len(data) < padding {
		return data, nil
	}
	
	return data[:len(data)-padding], nil
}
