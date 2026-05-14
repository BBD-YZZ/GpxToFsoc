package conf

// TLSConfig TLS配置
type TLSConfig struct {
	Enable             bool   `json:"enable" yaml:"enable" ini:"enable" toml:"enable"`
	CertFile           string `json:"cert_file" yaml:"cert_file" ini:"cert_file" toml:"cert_file"`
	KeyFile            string `json:"key_file" yaml:"key_file" ini:"key_file" toml:"key_file"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify" yaml:"insecure_skip_verify" ini:"insecure_skip_verify" toml:"insecure_skip_verify"`
}
