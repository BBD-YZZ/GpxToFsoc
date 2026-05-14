package crypto

// Encryptor 加密器接口
type Encryptor interface {
	// Encrypt 加密数据
	Encrypt(plaintext []byte) ([]byte, error)

	// Decrypt 解密数据
	Decrypt(ciphertext []byte) ([]byte, error)

	// GetKey 获取密钥
	GetKey() []byte
}

// Hasher 哈希器接口
type Hasher interface {
	// Hash 计算哈希值
	Hash(data []byte) []byte

	// Verify 验证哈希值
	Verify(data []byte, hash []byte) bool
}

// Signer 签名器接口
type Signer interface {
	// Sign 对数据进行签名
	Sign(data []byte) ([]byte, error)

	// Verify 验证签名
	Verify(data []byte, signature []byte) bool

	// GetPublicKey 获取公钥
	GetPublicKey() []byte
}

// KeyGenerator 密钥生成器接口
type KeyGenerator interface {
	// GenerateKey 生成密钥
	GenerateKey() ([]byte, error)

	// GenerateKeyPair 生成密钥对
	GenerateKeyPair() (privateKey []byte, publicKey []byte, err error)
}
