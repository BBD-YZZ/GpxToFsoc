package p2p

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

// STUN服务器地址
var stunServers = []string{
	"stun.l.google.com:19302",
	"stun1.l.google.com:19302",
	"stun2.l.google.com:19302",
	"stun3.l.google.com:19302",
	"stun4.l.google.com:19302",
}

// STUN消息类型
const (
	STUNMessageTypeBindingRequest  = 0x0001
	STUNMessageTypeBindingResponse = 0x0101
)

// STUN属性类型
const (
	STUNAttributeTypeMappedAddress = 0x0001
)

// STUN消息结构
type STUNMessage struct {
	Type   uint16
	Length uint16
	Magic  uint32
	Cookie uint32
	Attrs  map[uint16][]byte
}

// GetPublicAddress 使用STUN获取公网地址
func GetPublicAddress() (string, error) {
	for _, server := range stunServers {
		addr, err := getPublicAddressFromServer(server)
		if err == nil {
			return addr, nil
		}
	}

	return "", fmt.Errorf("failed to get public address from all STUN servers")
}

// getPublicAddressFromServer 从单个STUN服务器获取公网地址
func getPublicAddressFromServer(server string) (string, error) {
	// 解析服务器地址
	udpAddr, err := net.ResolveUDPAddr("udp", server)
	if err != nil {
		return "", err
	}

	// 创建UDP连接
	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	// 设置超时
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	// 生成STUN请求
	request := createSTUNBindingRequest()

	// 发送请求
	_, err = conn.Write(request)
	if err != nil {
		return "", err
	}

	// 接收响应
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return "", err
	}

	// 解析响应
	msg, err := parseSTUNMessage(buf[:n])
	if err != nil {
		return "", err
	}

	// 检查消息类型
	if msg.Type != STUNMessageTypeBindingResponse {
		return "", fmt.Errorf("unexpected STUN message type: %d", msg.Type)
	}

	// 获取映射地址
	mappedAddr, ok := msg.Attrs[STUNAttributeTypeMappedAddress]
	if !ok {
		return "", fmt.Errorf("mapped address attribute not found")
	}

	// 解析映射地址
	addr, err := parseMappedAddress(mappedAddr)
	if err != nil {
		return "", err
	}

	return addr, nil
}

// createSTUNBindingRequest 创建STUN绑定请求
func createSTUNBindingRequest() []byte {
	// STUN消息格式：
	// 2字节：消息类型
	// 2字节：消息长度
	// 4字节：魔术Cookie (0x2112A442)
	// 12字节：事务ID
	// 可选属性

	// 魔术Cookie
	magicCookie := uint32(0x2112A442)

	// 事务ID (随机生成)
	transactionID := make([]byte, 12)
	for i := range transactionID {
		transactionID[i] = byte(i)
	}

	// 计算消息长度
	length := uint16(0) // 无属性

	// 构建消息
	msg := make([]byte, 20) // 2+2+4+12

	// 写入消息类型
	binary.BigEndian.PutUint16(msg[0:2], STUNMessageTypeBindingRequest)

	// 写入消息长度
	binary.BigEndian.PutUint16(msg[2:4], length)

	// 写入魔术Cookie
	binary.BigEndian.PutUint32(msg[4:8], magicCookie)

	// 写入事务ID
	copy(msg[8:20], transactionID)

	return msg
}

// parseSTUNMessage 解析STUN消息
func parseSTUNMessage(data []byte) (*STUNMessage, error) {
	if len(data) < 20 {
		return nil, fmt.Errorf("STUN message too short")
	}

	// 解析消息类型
	msgType := binary.BigEndian.Uint16(data[0:2])

	// 解析消息长度
	length := binary.BigEndian.Uint16(data[2:4])

	// 解析魔术Cookie
	magicCookie := binary.BigEndian.Uint32(data[4:8])

	// 检查魔术Cookie
	if magicCookie != 0x2112A442 {
		return nil, fmt.Errorf("invalid STUN magic cookie")
	}

	// 解析事务ID (暂时未使用)
	// transactionID := data[8:20]

	// 解析属性
	attrs := make(map[uint16][]byte)
	pos := 20

	for pos < len(data) && len(data)-pos >= 4 {
		// 解析属性类型
		attrType := binary.BigEndian.Uint16(data[pos : pos+2])

		// 解析属性长度
		attrLength := binary.BigEndian.Uint16(data[pos+2 : pos+4])

		// 解析属性值
		attrValue := data[pos+4 : pos+4+int(attrLength)]

		// 保存属性
		attrs[attrType] = attrValue

		// 移动到下一个属性 (4字节头部 + 属性长度，按4字节对齐)
		pos += 4 + int(attrLength)
		pos = (pos + 3) &^ 3 // 4字节对齐
	}

	return &STUNMessage{
		Type:   msgType,
		Length: length,
		Magic:  magicCookie,
		Cookie: 0, // 未使用
		Attrs:  attrs,
	}, nil
}

// parseMappedAddress 解析映射地址属性
func parseMappedAddress(data []byte) (string, error) {
	if len(data) < 4 {
		return "", fmt.Errorf("mapped address too short")
	}

	// 解析地址族
	family := data[1]
	if family != 1 && family != 2 {
		return "", fmt.Errorf("unsupported address family: %d", family)
	}

	// 解析端口
	port := binary.BigEndian.Uint16(data[2:4])

	// 解析IP地址
	var ip net.IP
	if family == 1 { // IPv4
		if len(data) < 8 {
			return "", fmt.Errorf("IPv4 address too short")
		}
		ip = net.IPv4(data[4], data[5], data[6], data[7])
	} else { // IPv6
		if len(data) < 20 {
			return "", fmt.Errorf("IPv6 address too short")
		}
		ip = net.IP(data[4:20])
	}

	// 构建地址字符串
	return fmt.Sprintf("%s:%d", ip.String(), port), nil
}
