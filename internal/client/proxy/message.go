package proxy

import (
	"encoding/json"
	"fmt"
	"io"
)

// sendMessage 发送消息到服务端
func sendMessage(conn io.ReadWriteCloser, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	// 发送消息长度
	length := len(data)
	lengthBytes := make([]byte, 4)
	lengthBytes[0] = byte(length >> 24)
	lengthBytes[1] = byte(length >> 16)
	lengthBytes[2] = byte(length >> 8)
	lengthBytes[3] = byte(length)

	if _, err := conn.Write(lengthBytes); err != nil {
		return fmt.Errorf("failed to write message length: %v", err)
	}

	// 发送消息内容
	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("failed to write message content: %v", err)
	}

	return nil
}

// receiveMessage 从服务端接收消息
func receiveMessage(conn io.ReadWriteCloser) (map[string]interface{}, error) {
	// 读取消息长度
	lengthBytes := make([]byte, 4)
	if _, err := conn.Read(lengthBytes); err != nil {
		return nil, fmt.Errorf("failed to read message length: %v", err)
	}

	length := int(lengthBytes[0])<<24 | int(lengthBytes[1])<<16 | int(lengthBytes[2])<<8 | int(lengthBytes[3])

	// 读取消息内容
	data := make([]byte, length)
	if _, err := conn.Read(data); err != nil {
		return nil, fmt.Errorf("failed to read message content: %v", err)
	}

	// 解析消息
	var message map[string]interface{}
	if err := json.Unmarshal(data, &message); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %v", err)
	}

	return message, nil
}
