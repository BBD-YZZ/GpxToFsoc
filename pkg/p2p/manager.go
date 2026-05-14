package p2p

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	protocolVersion     = 1
	handshakeTimeout    = 30 * time.Second
	handshakeHeaderSize = 8
)

type handshakeMessageType uint8

const (
	handshakeHello          handshakeMessageType = 0x01
	handshakeHelloAck       handshakeMessageType = 0x02
	handshakeKeyExchange    handshakeMessageType = 0x03
	handshakeKeyExchangeAck handshakeMessageType = 0x04
	handshakeEstablished    handshakeMessageType = 0x05
	handshakeError          handshakeMessageType = 0xFF
)

type handshakeHeader struct {
	Version       uint8
	MessageType   handshakeMessageType
	PayloadLength uint16
	Checksum      uint32
}

type peerInfo struct {
	conn         Conn
	addr         net.Addr
	lastActive   time.Time
	encryptedKey []byte
}

type p2pConn struct {
	conn    net.Conn
	peerID  string
	manager *P2PManager
}

func (c *p2pConn) Read(b []byte) (n int, err error) {
	return c.conn.Read(b)
}

func (c *p2pConn) Write(b []byte) (n int, err error) {
	return c.conn.Write(b)
}

func (c *p2pConn) Close() error {
	return c.conn.Close()
}

func (c *p2pConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

func (c *p2pConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

func (c *p2pConn) SetDeadline(t time.Time) error {
	return c.conn.SetDeadline(t)
}

func (c *p2pConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

func (c *p2pConn) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}

func (c *p2pConn) GetPeerID() string {
	return c.peerID
}

type P2PManager struct {
	listener   net.Listener
	config     *Config
	natManager *NATManager
	peerID     string
	peers      map[string]*peerInfo
	peerMutex  sync.RWMutex
	connChan   chan Conn
	ctx        context.Context
	cancel     context.CancelFunc
}

func NewP2PManager(config *Config) (*P2PManager, error) {
	peerID, err := generatePeerID()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &P2PManager{
		config:     config,
		natManager: NewNATManager(config),
		connChan:   make(chan Conn, 100),
		peers:      make(map[string]*peerInfo),
		peerID:     peerID,
		ctx:        ctx,
		cancel:     cancel,
	}, nil
}

func (p *P2PManager) Start(ctx context.Context) error {
	listener, err := net.Listen("tcp", p.config.ListenAddr)
	if err != nil {
		return fmt.Errorf("listen error: %w", err)
	}

	p.listener = listener
	go p.acceptLoop()

	return nil
}

func (p *P2PManager) Stop(ctx context.Context) error {
	p.cancel()
	if p.listener != nil {
		return p.listener.Close()
	}
	return nil
}

func (p *P2PManager) Connect(peerID string, addr string) (Conn, error) {
	p.peerMutex.RLock()
	if peer, ok := p.peers[peerID]; ok {
		p.peerMutex.RUnlock()
		return peer.conn, nil
	}
	p.peerMutex.RUnlock()

	dialer := &net.Dialer{
		Timeout: p.config.ConnectTimeout,
	}

	conn, err := dialer.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial error: %w", err)
	}

	if err := p.performHandshake(conn, peerID, true); err != nil {
		conn.Close()
		return nil, fmt.Errorf("handshake error: %w", err)
	}

	p2pConn := &p2pConn{
		conn:    conn,
		peerID:  peerID,
		manager: p,
	}

	p.peerMutex.Lock()
	p.peers[peerID] = &peerInfo{
		conn:         p2pConn,
		addr:         conn.RemoteAddr(),
		lastActive:   time.Now(),
		encryptedKey: nil,
	}
	p.peerMutex.Unlock()

	return p2pConn, nil
}

func (p *P2PManager) Accept() (Conn, error) {
	select {
	case conn := <-p.connChan:
		return conn, nil
	case <-p.ctx.Done():
		return nil, p.ctx.Err()
	}
}

func (p *P2PManager) GetPeerID() string {
	return p.peerID
}

func (p *P2PManager) GetAddr() net.Addr {
	if p.listener != nil {
		return p.listener.Addr()
	}
	return nil
}

func (p *P2PManager) performHandshake(conn net.Conn, peerID string, isInitiator bool) error {
	if isInitiator {
		hello, err := p.createHelloMessage()
		if err != nil {
			return err
		}

		if err := conn.SetWriteDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		if _, err := conn.Write(hello); err != nil {
			return err
		}

		resp := make([]byte, 1024)
		if err := conn.SetReadDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		n, err := conn.Read(resp)
		if err != nil {
			return err
		}

		if err := p.parseHelloAck(resp[:n]); err != nil {
			return err
		}

		keyExchange, err := p.createKeyExchangeMessage()
		if err != nil {
			return err
		}

		if err := conn.SetWriteDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		if _, err := conn.Write(keyExchange); err != nil {
			return err
		}

		resp2 := make([]byte, 1024)
		if err := conn.SetReadDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		n2, err := conn.Read(resp2)
		if err != nil {
			return err
		}

		if err := p.parseKeyExchangeAck(resp2[:n2]); err != nil {
			return err
		}

		established, err := p.createEstablishedMessage()
		if err != nil {
			return err
		}
		if err := conn.SetWriteDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		if _, err := conn.Write(established); err != nil {
			return err
		}
	} else {
		resp := make([]byte, 1024)
		if err := conn.SetReadDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		n, err := conn.Read(resp)
		if err != nil {
			return err
		}

		if err := p.parseHello(resp[:n]); err != nil {
			return err
		}

		helloAck, err := p.createHelloAckMessage()
		if err != nil {
			return err
		}

		if err := conn.SetWriteDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		if _, err := conn.Write(helloAck); err != nil {
			return err
		}

		resp2 := make([]byte, 1024)
		if err := conn.SetReadDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		n2, err := conn.Read(resp2)
		if err != nil {
			return err
		}

		if err := p.parseKeyExchange(resp2[:n2]); err != nil {
			return err
		}

		keyExchangeAck, err := p.createKeyExchangeAckMessage()
		if err != nil {
			return err
		}

		if err := conn.SetWriteDeadline(time.Now().Add(handshakeTimeout)); err != nil {
			return err
		}
		if _, err := conn.Write(keyExchangeAck); err != nil {
			return err
		}
	}

	return nil
}

func (p *P2PManager) createHelloMessage() ([]byte, error) {
	payload := make([]byte, 32)
	if _, err := rand.Read(payload); err != nil {
		return nil, err
	}

	return p.buildHandshakeMessage(handshakeHello, payload)
}

func (p *P2PManager) parseHello(data []byte) error {
	msg, err := p.parseHandshakeMessage(data)
	if err != nil {
		return err
	}
	if msg.MessageType != handshakeHello {
		return fmt.Errorf("unexpected message type: expected Hello, got %d", msg.MessageType)
	}
	return nil
}

func (p *P2PManager) createHelloAckMessage() ([]byte, error) {
	payload := make([]byte, 32)
	if _, err := rand.Read(payload); err != nil {
		return nil, err
	}

	return p.buildHandshakeMessage(handshakeHelloAck, payload)
}

func (p *P2PManager) parseHelloAck(data []byte) error {
	msg, err := p.parseHandshakeMessage(data)
	if err != nil {
		return err
	}
	if msg.MessageType != handshakeHelloAck {
		return fmt.Errorf("unexpected message type: expected HelloAck, got %d", msg.MessageType)
	}
	return nil
}

func (p *P2PManager) createKeyExchangeMessage() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	return p.buildHandshakeMessage(handshakeKeyExchange, key)
}

func (p *P2PManager) parseKeyExchange(data []byte) error {
	msg, err := p.parseHandshakeMessage(data)
	if err != nil {
		return err
	}
	if msg.MessageType != handshakeKeyExchange {
		return fmt.Errorf("unexpected message type: expected KeyExchange, got %d", msg.MessageType)
	}
	return nil
}

func (p *P2PManager) createKeyExchangeAckMessage() ([]byte, error) {
	ack := []byte("OK")
	return p.buildHandshakeMessage(handshakeKeyExchangeAck, ack)
}

func (p *P2PManager) parseKeyExchangeAck(data []byte) error {
	msg, err := p.parseHandshakeMessage(data)
	if err != nil {
		return err
	}
	if msg.MessageType != handshakeKeyExchangeAck {
		return fmt.Errorf("unexpected message type: expected KeyExchangeAck, got %d", msg.MessageType)
	}
	return nil
}

func (p *P2PManager) createEstablishedMessage() ([]byte, error) {
	return p.buildHandshakeMessage(handshakeEstablished, []byte(p.peerID))
}

func (p *P2PManager) buildHandshakeMessage(msgType handshakeMessageType, payload []byte) ([]byte, error) {
	headerSize := handshakeHeaderSize
	msg := make([]byte, headerSize+len(payload))

	msg[0] = protocolVersion
	msg[1] = byte(msgType)
	binary.BigEndian.PutUint16(msg[2:4], uint16(len(payload)))

	checksum := crc32Checksum(payload)
	binary.BigEndian.PutUint32(msg[4:8], checksum)

	copy(msg[headerSize:], payload)

	return msg, nil
}

func (p *P2PManager) parseHandshakeMessage(data []byte) (*handshakeHeader, error) {
	if len(data) < handshakeHeaderSize {
		return nil, errors.New("message too short")
	}

	version := data[0]
	if version != protocolVersion {
		return nil, fmt.Errorf("unsupported protocol version: %d", version)
	}

	msgType := handshakeMessageType(data[1])
	payloadLength := binary.BigEndian.Uint16(data[2:4])
	checksum := binary.BigEndian.Uint32(data[4:8])

	if len(data) < handshakeHeaderSize+int(payloadLength) {
		return nil, errors.New("invalid payload length")
	}

	payload := data[handshakeHeaderSize : handshakeHeaderSize+payloadLength]

	if crc32Checksum(payload) != checksum {
		return nil, errors.New("checksum mismatch")
	}

	return &handshakeHeader{
		Version:       version,
		MessageType:   msgType,
		PayloadLength: payloadLength,
		Checksum:      checksum,
	}, nil
}

func crc32Checksum(data []byte) uint32 {
	var crc uint32
	for _, b := range data {
		crc ^= uint32(b)
		for i := 0; i < 8; i++ {
			if crc&1 != 0 {
				crc = (crc >> 1) ^ 0xEDB88320
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

func generatePeerID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (p *P2PManager) acceptLoop() {
	for {
		conn, err := p.listener.Accept()
		if err != nil {
			select {
			case <-p.ctx.Done():
				return
			default:
				continue
			}
		}

		go p.handleIncomingConnection(conn)
	}
}

func (p *P2PManager) handleIncomingConnection(conn net.Conn) {
	defer conn.Close()

	if err := p.performHandshake(conn, "", false); err != nil {
		return
	}

	peerID := fmt.Sprintf("peer-%d", time.Now().UnixNano())

	p2pConn := &p2pConn{
		conn:    conn,
		peerID:  peerID,
		manager: p,
	}

	p.peerMutex.Lock()
	p.peers[peerID] = &peerInfo{
		conn:         p2pConn,
		addr:         conn.RemoteAddr(),
		lastActive:   time.Now(),
		encryptedKey: nil,
	}
	p.peerMutex.Unlock()

	select {
	case p.connChan <- p2pConn:
	case <-p.ctx.Done():
		return
	}
}
