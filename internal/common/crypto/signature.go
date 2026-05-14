package crypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
)

// DigitalSigner 数字签名器
type DigitalSigner struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	hash       crypto.Hash
}

// NewDigitalSigner 创建数字签名器
func NewDigitalSigner(bits int) (*DigitalSigner, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, err
	}

	return &DigitalSigner{
		privateKey: privateKey,
		publicKey:  &privateKey.PublicKey,
		hash:       crypto.SHA256,
	}, nil
}

// NewDigitalSignerFromPEM 从PEM格式创建数字签名器
func NewDigitalSignerFromPEM(privateKeyPEM, publicKeyPEM []byte) (*DigitalSigner, error) {
	// 解析私钥
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing private key")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	// 解析公钥
	pubBlock, _ := pem.Decode(publicKeyPEM)
	if pubBlock == nil {
		return nil, errors.New("failed to parse PEM block containing public key")
	}

	pubKey, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
	if err != nil {
		return nil, err
	}

	rsaPublicKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
	}

	return &DigitalSigner{
		privateKey: privateKey,
		publicKey:  rsaPublicKey,
		hash:       crypto.SHA256,
	}, nil
}

// Sign 对数据进行签名
func (d *DigitalSigner) Sign(data []byte) ([]byte, error) {
	if d.privateKey == nil {
		return nil, errors.New("private key not set")
	}

	hashed := d.hash.New()
	hashed.Write(data)
	hashBytes := hashed.Sum(nil)

	signature, err := rsa.SignPKCS1v15(rand.Reader, d.privateKey, d.hash, hashBytes)
	if err != nil {
		return nil, err
	}

	return signature, nil
}

// Verify 验证签名
func (d *DigitalSigner) Verify(data []byte, signature []byte) bool {
	if d.publicKey == nil {
		return false
	}

	hashed := d.hash.New()
	hashed.Write(data)
	hashBytes := hashed.Sum(nil)

	err := rsa.VerifyPKCS1v15(d.publicKey, d.hash, hashBytes, signature)
	return err == nil
}

// GetPublicKey 获取公钥
func (d *DigitalSigner) GetPublicKey() []byte {
	if d.publicKey == nil {
		return nil
	}

	publicKeyBytes, err := x509.MarshalPKIXPublicKey(d.publicKey)
	if err != nil {
		return nil
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	return publicKeyPEM
}

// GetPrivateKeyPEM 获取私钥PEM格式
func (d *DigitalSigner) GetPrivateKeyPEM() []byte {
	if d.privateKey == nil {
		return nil
	}

	privateKeyBytes := x509.MarshalPKCS1PrivateKey(d.privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	return privateKeyPEM
}

// SetHashAlgorithm 设置哈希算法
func (d *DigitalSigner) SetHashAlgorithm(hash crypto.Hash) {
	d.hash = hash
}

// GetHashAlgorithm 获取哈希算法
func (d *DigitalSigner) GetHashAlgorithm() crypto.Hash {
	return d.hash
}

// GenerateSignatureKeyPair 生成签名密钥对
func GenerateSignatureKeyPair(bits int) (privateKey []byte, publicKey []byte, err error) {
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
