package crypto

import (
	"bytes"
	"testing"
)

// TestAESEncryptor 测试AES加密器
func TestAESEncryptor(t *testing.T) {
	// 生成256位密钥
	key, err := GenerateAESKey(256)
	if err != nil {
		t.Fatalf("Failed to generate AES key: %v", err)
	}
	
	// 创建AES加密器
	encryptor, err := NewAESEncryptor(key)
	if err != nil {
		t.Fatalf("Failed to create AES encryptor: %v", err)
	}
	
	// 测试加密解密
	plaintext := []byte("test data for AES encryption")
	ciphertext, err := encryptor.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Failed to encrypt: %v", err)
	}
	
	decrypted, err := encryptor.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Failed to decrypt: %v", err)
	}
	
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("Decrypted data mismatch: expected %v, got %v", plaintext, decrypted)
	}
}

// TestAESKeyGeneration 测试AES密钥生成
func TestAESKeyGeneration(t *testing.T) {
	// 测试128位密钥
	key128, err := GenerateAESKey(128)
	if err != nil {
		t.Fatalf("Failed to generate 128-bit AES key: %v", err)
	}
	if len(key128) != 16 {
		t.Errorf("128-bit AES key should be 16 bytes, got %d", len(key128))
	}
	
	// 测试192位密钥
	key192, err := GenerateAESKey(192)
	if err != nil {
		t.Fatalf("Failed to generate 192-bit AES key: %v", err)
	}
	if len(key192) != 24 {
		t.Errorf("192-bit AES key should be 24 bytes, got %d", len(key192))
	}
	
	// 测试256位密钥
	key256, err := GenerateAESKey(256)
	if err != nil {
		t.Fatalf("Failed to generate 256-bit AES key: %v", err)
	}
	if len(key256) != 32 {
		t.Errorf("256-bit AES key should be 32 bytes, got %d", len(key256))
	}
}

// TestRSAEncryptor 测试RSA加密器
func TestRSAEncryptor(t *testing.T) {
	// 创建RSA加密器
	encryptor, err := NewRSAEncryptor(2048)
	if err != nil {
		t.Fatalf("Failed to create RSA encryptor: %v", err)
	}
	
	// 测试加密解密
	plaintext := []byte("test data for RSA encryption")
	ciphertext, err := encryptor.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Failed to encrypt: %v", err)
	}
	
	decrypted, err := encryptor.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Failed to decrypt: %v", err)
	}
	
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("Decrypted data mismatch: expected %v, got %v", plaintext, decrypted)
	}
}

// TestRSAKeyPairGeneration 测试RSA密钥对生成
func TestRSAKeyPairGeneration(t *testing.T) {
	privateKey, publicKey, err := GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("Failed to generate RSA key pair: %v", err)
	}
	
	if len(privateKey) == 0 {
		t.Error("Private key should not be empty")
	}
	
	if len(publicKey) == 0 {
		t.Error("Public key should not be empty")
	}
}

// TestSHA256Hasher 测试SHA256哈希器
func TestSHA256Hasher(t *testing.T) {
	hasher := NewSHA256Hasher()
	
	data := []byte("test data for SHA256 hashing")
	hash := hasher.Hash(data)
	
	// 测试哈希值长度
	if len(hash) != 32 {
		t.Errorf("SHA256 hash should be 32 bytes, got %d", len(hash))
	}
	
	// 测试验证
	if !hasher.Verify(data, hash) {
		t.Error("Hash verification failed")
	}
}

// TestSHA512Hasher 测试SHA512哈希器
func TestSHA512Hasher(t *testing.T) {
	hasher := NewSHA512Hasher()
	
	data := []byte("test data for SHA512 hashing")
	hash := hasher.Hash(data)
	
	// 测试哈希值长度
	if len(hash) != 64 {
		t.Errorf("SHA512 hash should be 64 bytes, got %d", len(hash))
	}
	
	// 测试验证
	if !hasher.Verify(data, hash) {
		t.Error("Hash verification failed")
	}
}

// TestMD5Hasher 测试MD5哈希器
func TestMD5Hasher(t *testing.T) {
	hasher := NewMD5Hasher()
	
	data := []byte("test data for MD5 hashing")
	hash := hasher.Hash(data)
	
	// 测试哈希值长度
	if len(hash) != 16 {
		t.Errorf("MD5 hash should be 16 bytes, got %d", len(hash))
	}
	
	// 测试验证
	if !hasher.Verify(data, hash) {
		t.Error("Hash verification failed")
	}
}

// TestDigitalSigner 测试数字签名器
func TestDigitalSigner(t *testing.T) {
	// 创建数字签名器
	signer, err := NewDigitalSigner(2048)
	if err != nil {
		t.Fatalf("Failed to create digital signer: %v", err)
	}
	
	// 测试签名和验证
	data := []byte("test data for digital signature")
	signature, err := signer.Sign(data)
	if err != nil {
		t.Fatalf("Failed to sign: %v", err)
	}
	
	if !signer.Verify(data, signature) {
		t.Error("Signature verification failed")
	}
	
	// 测试错误数据验证
	wrongData := []byte("wrong data")
	if signer.Verify(wrongData, signature) {
		t.Error("Signature verification should fail for wrong data")
	}
}

// TestHashFunctions 测试哈希函数
func TestHashFunctions(t *testing.T) {
	data := []byte("test data for hash functions")
	
	// 测试SHA256
	sha256Hash := ComputeSHA256(data)
	if len(sha256Hash) != 32 {
		t.Errorf("SHA256 hash should be 32 bytes, got %d", len(sha256Hash))
	}
	
	// 测试SHA512
	sha512Hash := ComputeSHA512(data)
	if len(sha512Hash) != 64 {
		t.Errorf("SHA512 hash should be 64 bytes, got %d", len(sha512Hash))
	}
	
	// 测试MD5
	md5Hash := ComputeMD5(data)
	if len(md5Hash) != 16 {
		t.Errorf("MD5 hash should be 16 bytes, got %d", len(md5Hash))
	}
	
	// 测试SHA1
	sha1Hash := ComputeSHA1(data)
	if len(sha1Hash) != 20 {
		t.Errorf("SHA1 hash should be 20 bytes, got %d", len(sha1Hash))
	}
}

// TestHashStringConversion 测试哈希字符串转换
func TestHashStringConversion(t *testing.T) {
	hash := ComputeSHA256([]byte("test data"))
	
	// 转换为字符串
	hashStr := HashToString(hash)
	if len(hashStr) != 64 {
		t.Errorf("Hash string should be 64 characters, got %d", len(hashStr))
	}
	
	// 从字符串转换回来
	hashFromStr, err := HashFromString(hashStr)
	if err != nil {
		t.Fatalf("Failed to convert hash from string: %v", err)
	}
	
	if !bytes.Equal(hashFromStr, hash) {
		t.Errorf("Hash from string mismatch: expected %v, got %v", hash, hashFromStr)
	}
}
