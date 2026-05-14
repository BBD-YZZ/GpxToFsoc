package proto

import (
	"encoding/json"
)

const (
	MessageTypeAuth           = "auth"
	MessageTypeAuthResp      = "auth_resp"
	MessageTypeHeartbeat     = "heartbeat"
	MessageTypeHeartbeatResp = "heartbeat_resp"
	MessageTypeRegisterProxy = "register_proxy"
	MessageTypeRegisterProxyResp = "register_proxy_resp"
)

type Message struct {
	Type string `json:"type"`
}

type MessageInterface interface {
	ToJSON() ([]byte, error)
}

type AuthRequest struct {
	Type     string `json:"type"`
	Token    string `json:"token"`
	ClientID string `json:"client_id"`
}

type AuthResponse struct {
	Type    string `json:"type"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type HeartbeatRequest struct {
	Type string `json:"type"`
}

type HeartbeatResponse struct {
	Type string `json:"type"`
}

type RegisterProxyRequest struct {
	Type  string       `json:"type"`
	Proxy ProxyConfig  `json:"proxy"`
}

type RegisterProxyResponse struct {
	Type    string `json:"type"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type ProxyConfig struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	RemoteAddr  string            `json:"remote_addr"`
	LocalAddr   string            `json:"local_addr,omitempty"`
	Auth        *ProxyAuth        `json:"auth,omitempty"`
	AllowCIDRs  []string          `json:"allow_cidrs"`
	IdleTimeout int64             `json:"idle_timeout"`
}

type ProxyAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func ParseMessage(data []byte) (any, error) {
	var msg struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	switch msg.Type {
	case MessageTypeAuth:
		var req AuthRequest
		if err := json.Unmarshal(data, &req); err != nil {
			return nil, err
		}
		return req, nil
	case MessageTypeAuthResp:
		var resp AuthResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, err
		}
		return resp, nil
	case MessageTypeHeartbeat:
		var req HeartbeatRequest
		if err := json.Unmarshal(data, &req); err != nil {
			return nil, err
		}
		return req, nil
	case MessageTypeHeartbeatResp:
		var resp HeartbeatResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, err
		}
		return resp, nil
	case MessageTypeRegisterProxy:
		var req RegisterProxyRequest
		if err := json.Unmarshal(data, &req); err != nil {
			return nil, err
		}
		return req, nil
	case MessageTypeRegisterProxyResp:
		var resp RegisterProxyResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, err
		}
		return resp, nil
	default:
		return nil, nil
	}
}

func (m AuthRequest) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

func (m AuthResponse) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

func (m HeartbeatRequest) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

func (m HeartbeatResponse) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

func (m RegisterProxyRequest) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

func (m RegisterProxyResponse) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}
