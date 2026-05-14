package p2p

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

const (
	turnHeaderSize = 20
	turnAllocateRequest  = 0x000003
	turnAllocateResponse = 0x000003
	turnCreatePermission  = 0x000008
	turnChannelBind      = 0x000009
)

type TURNMessageType uint16

const (
	TURNAllocateRequest  TURNMessageType = 0x0003
	TURNAllocateResponse TURNMessageType = 0x0103
	TURNAllocateError    TURNMessageType = 0x0113
	TURNCreatePermissionRequest TURNMessageType = 0x0008
	TURNChannelBindRequest TURNMessageType = 0x0009
)

type TURNAttributeType uint16

const (
	TURNXORPeerAddress   TURNAttributeType = 0x0012
	TURNXORRelayedAddress TURNAttributeType = 0x0010
	TURNLifetime         TURNAttributeType = 0x000D
	TURNReservationToken TURNAttributeType = 0x0015
	TURNData             TURNAttributeType = 0x0013
	TURNRealm            TURNAttributeType = 0x0014
	TURNNonce            TURNAttributeType = 0x0015
	TURNUsername         TURNAttributeType = 0x0006
	TURNMessageIntegrity TURNAttributeType = 0x0008
	TURNErrorCode        TURNAttributeType = 0x0009
)

type TURNMessage struct {
	MessageType    TURNMessageType
	Length         uint16
	TransactionID  [12]byte
	Attributes     []TURNAttribute
}

type TURNAttribute struct {
	Type   TURNAttributeType
	Length uint16
	Value  []byte
}

type TURNConn struct {
	conn         net.Conn
	relayedAddr  *net.UDPAddr
	peerAddr     *net.UDPAddr
	username     string
	password     string
	realm        string
	nonce        string
}

type FallbackManager struct {
	config *Config
}

type directConn struct {
	conn   net.Conn
	peerID string
}

func (c *directConn) Read(b []byte) (n int, err error) {
	return c.conn.Read(b)
}

func (c *directConn) Write(b []byte) (n int, err error) {
	return c.conn.Write(b)
}

func (c *directConn) Close() error {
	return c.conn.Close()
}

func (c *directConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

func (c *directConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

func (c *directConn) SetDeadline(t time.Time) error {
	return c.conn.SetDeadline(t)
}

func (c *directConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

func (c *directConn) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}

func (c *directConn) GetPeerID() string {
	return c.peerID
}

func NewFallbackManager(config *Config) *FallbackManager {
	return &FallbackManager{
		config: config,
	}
}

func (f *FallbackManager) ConnectWithFallback(ctx context.Context, peerID string, addrs []string) (Conn, error) {
	for _, addr := range addrs {
		conn, err := f.connectDirect(ctx, addr)
		if err == nil {
			return conn, nil
		}
	}

	if f.config.TURNConfig != nil {
		conn, err := f.connectViaTURN(ctx, peerID)
		if err == nil {
			return conn, nil
		}
	}

	return nil, fmt.Errorf("all connection attempts failed")
}

func (f *FallbackManager) connectDirect(ctx context.Context, addr string) (Conn, error) {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
	}

	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}

	return &directConn{
		conn:   conn,
		peerID: "",
	}, nil
}

func (f *FallbackManager) connectViaTURN(ctx context.Context, peerID string) (Conn, error) {
	if f.config.TURNConfig == nil {
		return nil, fmt.Errorf("TURN config not available")
	}

	turnConfig := f.config.TURNConfig

	conn, err := net.DialTimeout("tcp", turnConfig.ServerAddr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect to TURN server failed: %w", err)
	}

	turnConn := &TURNConn{
		conn:     conn,
		username: turnConfig.Username,
		password: turnConfig.Password,
	}

	if err := turnConn.allocate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("allocate failed: %w", err)
	}

	return turnConn, nil
}

func (c *TURNConn) allocate() error {
	username := c.username

	realm, nonce, err := c.sendAllocateRequest(username)
	if err != nil {
		return err
	}
	c.realm = realm
	c.nonce = nonce

	if err := c.sendCreatePermission(); err != nil {
		return err
	}

	return nil
}

func (c *TURNConn) sendAllocateRequest(username string) (string, string, error) {
	txID := generateTURNTransactionID()

	msg := buildTURNMessage(TURNAllocateRequest, txID, []TURNAttribute{
		{Type: TURNUsername, Length: uint16(len(username)), Value: []byte(username)},
	})

	if _, err := c.conn.Write(msg); err != nil {
		return "", "", err
	}

	resp := make([]byte, 1024)
	c.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	n, err := c.conn.Read(resp)
	if err != nil {
		return "", "", err
	}

	realm, nonce := parseAllocateResponse(resp[:n])
	if realm == "" || nonce == "" {
		return "", "", fmt.Errorf("invalid allocate response")
	}

	return realm, nonce, nil
}

func (c *TURNConn) sendCreatePermission() error {
	txID := generateTURNTransactionID()

	attrs := []TURNAttribute{
		{Type: TURNUsername, Length: uint16(len(c.username)), Value: []byte(c.username)},
		{Type: TURNNonce, Length: uint16(len(c.nonce)), Value: []byte(c.nonce)},
		{Type: TURNRealm, Length: uint16(len(c.realm)), Value: []byte(c.realm)},
	}

	integrity := c.calculateMessageIntegrity(attrs)
	attrs = append(attrs, TURNAttribute{
		Type:   TURNMessageIntegrity,
		Length: 24,
		Value:  integrity,
	})

	msg := buildTURNMessage(TURNCreatePermissionRequest, txID, attrs)

	if _, err := c.conn.Write(msg); err != nil {
		return err
	}

	resp := make([]byte, 1024)
	c.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, err := c.conn.Read(resp)
	if err != nil {
		return err
	}

	return nil
}

func (c *TURNConn) calculateMessageIntegrity(attrs []TURNAttribute) []byte {
	var data []byte
	for _, attr := range attrs {
		data = append(data, byte(attr.Type>>8), byte(attr.Type&0xFF))
		data = append(data, byte(attr.Length>>8), byte(attr.Length&0xFF))
		data = append(data, attr.Value...)
	}

	key := c.username + ":" + c.realm + ":" + c.password
	h := hmac.New(md5.New, []byte(key))
	h.Write(data)
	return h.Sum(nil)
}

func generateTURNTransactionID() [12]byte {
	var txID [12]byte
	for i := range txID {
		txID[i] = byte(time.Now().UnixNano() >> uint((i%8)*8) & 0xFF)
	}
	return txID
}

func buildTURNMessage(msgType TURNMessageType, txID [12]byte, attrs []TURNAttribute) []byte {
	var attrLen int
	for _, attr := range attrs {
		attrLen += 4 + int(attr.Length)
		if attr.Length%4 != 0 {
			attrLen += 4 - int(attr.Length)%4
		}
	}

	msg := make([]byte, turnHeaderSize+attrLen)
	binary.BigEndian.PutUint16(msg[0:2], uint16(msgType))
	binary.BigEndian.PutUint16(msg[2:4], uint16(attrLen))
	copy(msg[4:16], txID[:])

	offset := turnHeaderSize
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

func parseAllocateResponse(data []byte) (string, string) {
	if len(data) < turnHeaderSize {
		return "", ""
	}

	realm := ""
	nonce := ""

	offset := turnHeaderSize
	for offset+4 <= len(data) {
		attrType := TURNAttributeType(binary.BigEndian.Uint16(data[offset : offset+2]))
		attrLen := binary.BigEndian.Uint16(data[offset+2 : offset+4])
		offset += 4

		if offset+int(attrLen) > len(data) {
			break
		}

		attrValue := data[offset : offset+int(attrLen)]

		switch attrType {
		case TURNRealm:
			realm = string(attrValue)
		case TURNNonce:
			nonce = string(attrValue)
		}

		offset += int(attrLen)
		pad := (4 - int(attrLen)%4) % 4
		offset += pad
	}

	return realm, nonce
}

func (c *TURNConn) Read(b []byte) (n int, err error) {
	return c.conn.Read(b)
}

func (c *TURNConn) Write(b []byte) (n int, err error) {
	return c.conn.Write(b)
}

func (c *TURNConn) Close() error {
	return c.conn.Close()
}

func (c *TURNConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

func (c *TURNConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

func (c *TURNConn) SetDeadline(t time.Time) error {
	return c.conn.SetDeadline(t)
}

func (c *TURNConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

func (c *TURNConn) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}

func (c *TURNConn) GetPeerID() string {
	return ""
}
