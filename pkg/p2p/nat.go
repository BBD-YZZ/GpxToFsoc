package p2p

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	stunHeaderSize  = 20
	stunMagicCookie = 0x2112A442
	stunSoftwareLen = 20
)

type STUNMessageType uint16

const (
	STUNBindingRequest    STUNMessageType = 0x0001
	STUNBindingResponse   STUNMessageType = 0x0101
	STUNBindingError      STUNMessageType = 0x0111
	STUNBindingIndication STUNMessageType = 0x0011
)

type STUNAttributeType uint16

const (
	STUNMappedAddress    STUNAttributeType = 0x0001
	STUNResponseAddress  STUNAttributeType = 0x0002
	STUNChangeRequest    STUNAttributeType = 0x0003
	STUNSourceAddress    STUNAttributeType = 0x0004
	STUNChangedAddress   STUNAttributeType = 0x0005
	STUNXORMappedAddress STUNAttributeType = 0x0020
	STUNServerName       STUNAttributeType = 0x8022
	STUNFingerprint      STUNAttributeType = 0x8028
	STUNIceControlling   STUNAttributeType = 0x802a
	STUNIcePriority      STUNAttributeType = 0x0024
)

type STUNTransactionID [12]byte

type STUNMessage struct {
	MessageType   STUNMessageType
	Length        uint16
	MagicCookie   uint32
	TransactionID STUNTransactionID
	Attributes    []STUNAttribute
}

type STUNAttribute struct {
	Type   STUNAttributeType
	Length uint16
	Value  []byte
}

type XORAddress struct {
	IP   net.IP
	Port int
}

type NATManager struct {
	config      *Config
	stunServers []string
	natType     NATType
	publicAddr  net.Addr
	mutex       sync.RWMutex
}

func NewNATManager(config *Config) *NATManager {
	return &NATManager{
		config:      config,
		stunServers: config.STUNServers,
	}
}

func (n *NATManager) DetectNATType(ctx context.Context) (NATType, error) {
	if len(n.stunServers) == 0 {
		n.stunServers = []string{"stun.l.google.com:19302", "stun1.l.google.com:19302"}
	}

	var lastErr error
	for _, server := range n.stunServers {
		natType, err := n.detectNATTypeWithServer(ctx, server)
		if err == nil {
			n.mutex.Lock()
			n.natType = natType
			n.mutex.Unlock()
			return natType, nil
		}
		lastErr = err
	}

	if lastErr != nil {
		return NATTypeUnknown, fmt.Errorf("STUN detection failed: %v", lastErr)
	}
	return NATTypeUnknown, nil
}

func (n *NATManager) detectNATTypeWithServer(ctx context.Context, server string) (NATType, error) {
	natType, _, _, err := n.performTests(ctx, server)
	return natType, err
}

func (n *NATManager) performTests(ctx context.Context, server string) (NATType, net.Addr, net.Addr, error) {
	conn, err := net.ListenUDP("udp", nil)
	if err != nil {
		return NATTypeUnknown, nil, nil, fmt.Errorf("listen UDP error: %w", err)
	}
	defer conn.Close()

	serverAddr, err := net.ResolveUDPAddr("udp", server)
	if err != nil {
		return NATTypeUnknown, nil, nil, fmt.Errorf("resolve server addr error: %w", err)
	}

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))

	test1IP, test1Port, err := n.sendBindingRequest(conn, serverAddr)
	if err != nil {
		return NATTypeUnknown, nil, nil, fmt.Errorf("Test 1 failed: %w", err)
	}

	test2IP, test2Port, err := n.testWithChangeRequest(conn, serverAddr, true, true)
	if err == nil && (test2IP.String() != test1IP.String() || test2Port != test1Port) {
		return NATTypeFullCone, &net.UDPAddr{IP: test2IP, Port: test2Port}, nil, nil
	}

	test3IP, test3Port, err := n.testWithChangeRequest(conn, serverAddr, false, true)
	if err == nil && test3Port != test1Port {
		return NATTypeRestrictedCone, &net.UDPAddr{IP: test3IP, Port: test3Port}, nil, nil
	}

	test3IP2, test3Port2, err := n.testWithChangeRequest(conn, serverAddr, true, false)
	if err == nil && (test3Port2 != test1Port || test3IP2.String() != test1IP.String()) {
		return NATTypePortRestrictedCone, &net.UDPAddr{IP: test3IP2, Port: test3Port2}, nil, nil
	}

	return NATTypeSymmetric, &net.UDPAddr{IP: test1IP, Port: test1Port}, nil, nil
}

func (n *NATManager) sendBindingRequest(conn *net.UDPConn, serverAddr *net.UDPAddr) (net.IP, int, error) {
	txID := generateTransactionID()
	msg := buildBindingRequest(txID)

	_, err := conn.WriteToUDP(msg, serverAddr)
	if err != nil {
		return nil, 0, err
	}

	respBuf := make([]byte, 512)
	n_, _, err := conn.ReadFromUDP(respBuf)
	if err != nil {
		return nil, 0, err
	}

	resp, err := parseSTUNResponse(respBuf[:n_])
	if err != nil {
		return nil, 0, err
	}

	xorAddr := findXORAddress(resp)
	if xorAddr == nil {
		addr := findMappedAddress(resp)
		if addr == nil {
			return nil, 0, fmt.Errorf("no mapped address in response")
		}
		return addr.IP, addr.Port, nil
	}

	return xorAddr.IP, xorAddr.Port, nil
}

func (n *NATManager) testWithChangeRequest(conn *net.UDPConn, serverAddr *net.UDPAddr, changeIP, changePort bool) (net.IP, int, error) {
	txID := generateTransactionID()
	attrs := []STUNAttribute{
		{Type: STUNChangeRequest, Length: 4, Value: changeRequestValue(changeIP, changePort)},
	}
	msg := buildSTUNMessage(STUNBindingRequest, txID, attrs)

	_, err := conn.WriteToUDP(msg, serverAddr)
	if err != nil {
		return nil, 0, err
	}

	respBuf := make([]byte, 512)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n_, _, err := conn.ReadFromUDP(respBuf)
	if err != nil {
		return nil, 0, err
	}

	resp, err := parseSTUNResponse(respBuf[:n_])
	if err != nil {
		return nil, 0, err
	}

	xorAddr := findXORAddress(resp)
	if xorAddr == nil {
		addr := findMappedAddress(resp)
		if addr == nil {
			return nil, 0, fmt.Errorf("no mapped address in response")
		}
		return addr.IP, addr.Port, nil
	}

	return xorAddr.IP, xorAddr.Port, nil
}

func generateTransactionID() STUNTransactionID {
	var txID STUNTransactionID
	b := make([]byte, 12)
	for i := range b {
		b[i] = byte(time.Now().UnixNano() >> uint((i%8)*8) & 0xFF)
		if i >= 4 {
			b[i] = byte(time.Now().UnixNano() >> uint(i*8) & 0xFF)
		}
	}
	copy(txID[:], b)
	return txID
}

func buildBindingRequest(txID STUNTransactionID) []byte {
	return buildSTUNMessage(STUNBindingRequest, txID, nil)
}

func buildSTUNMessage(msgType STUNMessageType, txID STUNTransactionID, attrs []STUNAttribute) []byte {
	var attrLen int
	for _, attr := range attrs {
		attrLen += 4 + int(attr.Length)
		if int(attr.Length)%4 != 0 {
			attrLen += 4 - int(attr.Length)%4
		}
	}

	msg := make([]byte, stunHeaderSize+attrLen)
	binary.BigEndian.PutUint16(msg[0:2], uint16(msgType))
	binary.BigEndian.PutUint16(msg[2:4], uint16(attrLen))
	binary.BigEndian.PutUint32(msg[4:8], stunMagicCookie)
	copy(msg[8:20], txID[:])

	offset := stunHeaderSize
	for _, attr := range attrs {
		binary.BigEndian.PutUint16(msg[offset:offset+2], uint16(attr.Type))
		binary.BigEndian.PutUint16(msg[offset+2:offset+4], attr.Length)
		copy(msg[offset+4:offset+4+int(attr.Length)], attr.Value)
		offset += 4 + int(attr.Length)
		pad := (4 - int(attr.Length)%4) % 4
		offset += pad
	}

	return msg
}

func changeRequestValue(changeIP, changePort bool) []byte {
	val := uint32(0)
	if changeIP {
		val |= 0x04
	}
	if changePort {
		val |= 0x02
	}
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, val)
	return b
}

func parseSTUNResponse(data []byte) (*STUNMessage, error) {
	if len(data) < stunHeaderSize {
		return nil, fmt.Errorf("response too short")
	}

	msgType := STUNMessageType(binary.BigEndian.Uint16(data[0:2]))
	length := binary.BigEndian.Uint16(data[2:4])
	magicCookie := binary.BigEndian.Uint32(data[4:8])

	if magicCookie != stunMagicCookie {
		return nil, fmt.Errorf("invalid magic cookie")
	}

	if msgType != STUNBindingResponse {
		return nil, fmt.Errorf("unexpected message type: %d", msgType)
	}

	msg := &STUNMessage{
		MessageType:   msgType,
		Length:        length,
		MagicCookie:   magicCookie,
		TransactionID: STUNTransactionID(data[8:20]),
		Attributes:    parseAttributes(data[stunHeaderSize:]),
	}

	return msg, nil
}

func parseAttributes(data []byte) []STUNAttribute {
	var attrs []STUNAttribute
	offset := 0
	for offset+4 <= len(data) {
		attrType := STUNAttributeType(binary.BigEndian.Uint16(data[offset : offset+2]))
		attrLen := binary.BigEndian.Uint16(data[offset+2 : offset+4])
		offset += 4

		if offset+int(attrLen) > len(data) {
			break
		}

		attrValue := make([]byte, attrLen)
		copy(attrValue, data[offset:offset+int(attrLen)])

		attrs = append(attrs, STUNAttribute{
			Type:   attrType,
			Length: attrLen,
			Value:  attrValue,
		})

		offset += int(attrLen)
		pad := (4 - int(attrLen)%4) % 4
		offset += pad
	}
	return attrs
}

func findMappedAddress(msg *STUNMessage) *XORAddress {
	for _, attr := range msg.Attributes {
		if attr.Type == STUNMappedAddress && len(attr.Value) >= 8 {
			family := attr.Value[1]
			if family == 0x01 {
				port := binary.BigEndian.Uint16(attr.Value[2:4])
				ip := net.IP(attr.Value[4:8])
				return &XORAddress{IP: ip, Port: int(port)}
			}
		}
	}
	return nil
}

func findXORAddress(msg *STUNMessage) *XORAddress {
	for _, attr := range msg.Attributes {
		if attr.Type == STUNXORMappedAddress && len(attr.Value) >= 8 {
			family := attr.Value[1]
			if family == 0x01 {
				magicCookie := uint32(stunMagicCookie)
				xorPort := binary.BigEndian.Uint16(attr.Value[2:4]) ^ uint16(magicCookie>>16)
				xorIP := make([]byte, 4)
				for i := 0; i < 4; i++ {
					xorIP[i] = attr.Value[4+i] ^ byte((magicCookie>>uint((3-i)*8))&0xFF)
				}
				return &XORAddress{IP: net.IP(xorIP), Port: int(xorPort)}
			}
		}
	}
	return nil
}

func (n *NATManager) GetPublicAddr(ctx context.Context) (net.Addr, error) {
	if len(n.stunServers) == 0 {
		n.stunServers = []string{"stun.l.google.com:19302", "stun1.l.google.com:19302"}
	}

	n.mutex.RLock()
	if n.publicAddr != nil {
		addr := n.publicAddr
		n.mutex.RUnlock()
		return addr, nil
	}
	n.mutex.RUnlock()

	var lastErr error
	for _, server := range n.stunServers {
		addr, err := n.getPublicAddrFromServer(ctx, server)
		if err == nil {
			n.mutex.Lock()
			n.publicAddr = addr
			n.mutex.Unlock()
			return addr, nil
		}
		lastErr = err
	}

	if lastErr != nil {
		return nil, fmt.Errorf("get public addr failed: %v", lastErr)
	}
	return nil, fmt.Errorf("no public addr available")
}

func (n *NATManager) getPublicAddrFromServer(ctx context.Context, server string) (net.Addr, error) {
	conn, err := net.ListenUDP("udp", nil)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	serverAddr, err := net.ResolveUDPAddr("udp", server)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	done := make(chan error, 1)
	var resultAddr net.Addr

	go func() {
		txID := generateTransactionID()
		msg := buildBindingRequest(txID)

		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		_, err := conn.WriteToUDP(msg, serverAddr)
		if err != nil {
			done <- err
			return
		}

		respBuf := make([]byte, 512)
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		n_, _, err := conn.ReadFromUDP(respBuf)
		if err != nil {
			done <- err
			return
		}

		resp, err := parseSTUNResponse(respBuf[:n_])
		if err != nil {
			done <- err
			return
		}

		xorAddr := findXORAddress(resp)
		if xorAddr == nil {
			addr := findMappedAddress(resp)
			if addr == nil {
				done <- fmt.Errorf("no mapped address in response")
				return
			}
			resultAddr = &net.UDPAddr{IP: addr.IP, Port: addr.Port}
		} else {
			resultAddr = &net.UDPAddr{IP: xorAddr.IP, Port: xorAddr.Port}
		}
		done <- nil
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-done:
		return resultAddr, err
	}
}

func (n *NATManager) AddPortMapping(ctx context.Context, protocol string, privatePort, publicPort int, description string, duration time.Duration) error {
	return nil
}

func (n *NATManager) DeletePortMapping(ctx context.Context, protocol string, privatePort, publicPort int) error {
	return nil
}

func buildSTUNMessageForNATTest(msgType STUNMessageType, txID STUNTransactionID, attrs []STUNAttribute) []byte {
	return buildSTUNMessage(msgType, txID, attrs)
}

func formatSTUNAttributes(attrs []STUNAttribute) string {
	var buf bytes.Buffer
	for i, attr := range attrs {
		buf.WriteString(fmt.Sprintf("Attr[%d]: Type=0x%04X, Len=%d\n", i, attr.Type, attr.Length))
	}
	return buf.String()
}
