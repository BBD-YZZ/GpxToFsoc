package crypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
)

// RSAEncryptor RSA加密器
type RSAEncryptor struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

// NewRSAEncryptor 创建RSA加密器
func NewRSAEncryptor(bits int) (*RSAEncryptor, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, err
}
	
	return &RSAEncryptor{
		privateKey: privateKey,
		publicKey:  &privateKey.PublicKey,
	}, nil
}

// NewRSAEncryptorFromPEM 从PEM格式创建RSA加密器
func NewRSAEncryptorFromPEM(privateKeyPEM, publicKeyPEM []byte) (*RSAEncryptor, error) {
	// 解析私钥
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing private key")
}
	
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %v", err)
}
	
	// 解析公钥
	pubBlock, _ := pem.Decode(publicKeyPEM)
	if pubBlock == nil {
		return nil, errors.New("failed to parse PEM block containing public key")
}
	
	pubKey, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %v", err)
}
	
	rsaPublicKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
}
	
	return &RSAEncryptor{
		privateKey: privateKey,
		publicKey:  rsaPublicKey,
	}, nil
}

// Encrypt 加密数据
func (r *RSAEncryptor) Encrypt(plaintext []byte) ([]byte, error) {
	if r.publicKey == nil {
		return nil, errors.New("public key not set")
}
	
	return rsa.EncryptOAEP(
		sha256.New(),
		rand.Reader,
		r.publicKey,
		plaintext,
		nil,
	)
}

// Decrypt 解密数据
func (r *RSAEncryptor) Decrypt(ciphertext []byte) ([]byte, error) {
	if r.privateKey == nil {
		return nil, errors.New("private key not set")
}
	
	return rsa.DecryptOAEP(
		sha256.New(),
		rand.Reader,
		r.privateKey,
		ciphertext,
		nil,
	)
}

// GetKey 获取密钥
func (r *RSAEncryptor) GetKey() []byte {
	return nil
}

// GetPrivateKeyPEM 获取私钥PEM格式
func (r *RSAEncryptor) GetPrivateKeyPEM() []byte {
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(r.privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})
	return privateKeyPEM
}

// GetPublicKeyPEM 获取公钥PEM格式
func (r *RSAEncryptor) GetPublicKeyPEM() []byte {
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(r.publicKey)
	if err != nil {
		return nil
}
	
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})
	return publicKeyPEM
}

// GetPublicKey 获取公钥
func (r *RSAEncryptor) GetPublicKey() []byte {
	return r.GetPublicKeyPEM()
}

// Sign 对数据进行签名
func (r *RSAEncryptor) Sign(data []byte) ([]byte, error) {
	if r.privateKey == nil {
		return nil, errors.New("private key not set")
}
	
	hashed := sha256.Sum256(data)
	signature, err := rsa.SignPKCS1v15(rand.Reader, r.privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return nil, err
}
	
	return signature, nil
}

// Verify 验证签名
func (r *RSAEncryptor) Verify(data []byte, signature []byte) bool {
	if r.publicKey == nil {
		return false
}
	
	hashed := sha256.Sum256(data)
	err := rsa.VerifyPKCS1v15(r.publicKey, crypto.SHA256, hashed[:], signature)
	return err == nil
}

// GenerateRSAKeyPair 生成RSA密钥对
func GenerateRSAKeyPair(bits int) (privateKey []byte, publicKey []byte, err error) {
	privateKeyObj, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, err
}
	
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKeyObj)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
})
	
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKeyObj.PublicKey)
	if err != nil {
		return nil, nil, err
}
	
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
})
	
	return privateKeyPEM, publicKeyPEM, nil
}
