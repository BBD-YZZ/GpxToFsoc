package p2p

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

const (
	holePunchingTimeout = 30 * time.Second
	relayBufferSize     = 65536
)

type holePunchMessage struct {
	Type      uint8
	SessionID uint64
	Timestamp int64
}

const (
	holePunchSync    = 0x01
	holePunchSynAck  = 0x02
	holePunchAck     = 0x03
	holePunchNATInfo = 0x04
)

func (pm *P2PManager) AttemptNATTraversal(targetClientID string, p2pInfo P2PInfo) (*P2PConnection, error) {
	pm.logger.Info("Attempting NAT traversal", map[string]interface{}{
		"target_client_id": targetClientID,
		"local_addrs":      p2pInfo.LocalAddrs,
		"public_addrs":     p2pInfo.PublicAddrs,
		"relay_addr":       p2pInfo.RelayAddr,
	})

	for _, localAddr := range p2pInfo.LocalAddrs {
		conn, err := pm.tryConnect(fmt.Sprintf("%s:12345", localAddr))
		if err == nil {
			pm.logger.Info("Direct connection to local address succeeded", map[string]interface{}{
				"target_client_id": targetClientID,
				"local_addr":       localAddr,
			})
			return conn, nil
		}
	}

	for _, publicAddr := range p2pInfo.PublicAddrs {
		conn, err := pm.tryConnect(publicAddr)
		if err == nil {
			pm.logger.Info("Direct connection to public address succeeded", map[string]interface{}{
				"target_client_id": targetClientID,
				"public_addr":      publicAddr,
			})
			return conn, nil
		}
	}

	conn, err := pm.attemptHolePunching(targetClientID, p2pInfo)
	if err == nil {
		pm.logger.Info("Hole punching succeeded", map[string]interface{}{
			"target_client_id": targetClientID,
		})
		return conn, nil
	}

	pm.logger.Info("NAT traversal failed, falling back to relay", map[string]interface{}{
		"target_client_id": targetClientID,
	})
	return pm.createRelayConnection(targetClientID, p2pInfo)
}

func (pm *P2PManager) tryConnect(addr string) (*P2PConnection, error) {
	netAddr, err := net.ResolveTCPAddr("tcp", addr)
	if err != nil {
		return nil, err
	}

	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.Dial("tcp", netAddr.String())
	if err != nil {
		return nil, err
	}

	tcpConn, ok := conn.(*net.TCPConn)
	if !ok {
		conn.Close()
		return nil, fmt.Errorf("unexpected connection type")
	}

	p2pConn := NewP2PConnection("", ConnectionStatusConnected)
	p2pConn.localAddr = tcpConn.LocalAddr()
	p2pConn.remoteAddr = tcpConn.RemoteAddr()

	return p2pConn, nil
}

func (pm *P2PManager) attemptHolePunching(targetClientID string, p2pInfo P2PInfo) (*P2PConnection, error) {
	sessionID := uint64(time.Now().UnixNano())

	localAddr, err := pm.getLocalNATInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get local NAT info: %w", err)
	}

	publicAddr, err := pm.getPublicNATInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get public NAT info: %w", err)
	}

	clientA, err := pm.initiateHolePunching(sessionID, localAddr, publicAddr, p2pInfo)
	if err != nil {
		return nil, fmt.Errorf("hole punching failed: %w", err)
	}

	return clientA, nil
}

func (pm *P2PManager) getLocalNATInfo() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() && ipNet.IP.To4() != nil {
			return ipNet.IP.String(), nil
		}
	}

	return "", fmt.Errorf("no valid local address found")
}

func (pm *P2PManager) getPublicNATInfo() (string, error) {
	conn, err := net.Dial("udp", "stun.l.google.com:19302")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	req := pm.buildSTUNBindingRequest()
	if _, err := conn.Write(req); err != nil {
		return "", err
	}

	resp := make([]byte, 512)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := conn.Read(resp)
	if err != nil {
		return "", err
	}

	mappedAddr, err := pm.parseSTUNResponse(resp[:n])
	if err != nil {
		return "", err
	}

	return mappedAddr, nil
}

func (pm *P2PManager) buildSTUNBindingRequest() []byte {
	txID := make([]byte, 12)
	for i := range txID {
		txID[i] = byte(time.Now().UnixNano() >> uint((i%8)*8) & 0xFF)
	}

	msg := make([]byte, 20)
	binary.BigEndian.PutUint16(msg[0:2], 0x0001)
	binary.BigEndian.PutUint16(msg[2:4], 0)
	binary.BigEndian.PutUint32(msg[4:8], 0x2112A442)
	copy(msg[8:20], txID)

	return msg
}

func (pm *P2PManager) parseSTUNResponse(data []byte) (string, error) {
	if len(data) < 20 {
		return "", fmt.Errorf("response too short")
	}

	if binary.BigEndian.Uint32(data[4:8]) != 0x2112A442 {
		return "", fmt.Errorf("invalid STUN response")
	}

	msgType := binary.BigEndian.Uint16(data[0:2])
	if msgType != 0x0101 {
		return "", fmt.Errorf("not a binding response")
	}

	attrLen := int(binary.BigEndian.Uint16(data[2:4]))
	offset := 20

	for offset < len(data) && offset < 20+attrLen {
		attrType := binary.BigEndian.Uint16(data[offset : offset+2])
		attrLenVal := binary.BigEndian.Uint16(data[offset+2 : offset+4])
		offset += 4

		if attrType == 0x0020 && attrLenVal == 8 {
			xorPort := binary.BigEndian.Uint16(data[offset+2:offset+4]) ^ 0x2112
			xorIP := make([]byte, 4)
			magicCookie := uint32(0x2112A442)
			for i := 0; i < 4; i++ {
				xorIP[i] = data[offset+4+i] ^ byte((magicCookie>>uint((3-i)*8))&0xFF)
			}
			return fmt.Sprintf("%s:%d", net.IP(xorIP).String(), xorPort), nil
		}

		if attrType == 0x0001 && attrLenVal == 8 {
			port := binary.BigEndian.Uint16(data[offset+2 : offset+4])
			ip := net.IP(data[offset+4 : offset+8])
			return fmt.Sprintf("%s:%d", ip.String(), port), nil
		}

		offset += int(attrLenVal)
		if attrLenVal%4 != 0 {
			offset += 4 - int(attrLenVal%4)
		}
	}

	return "", fmt.Errorf("no mapped address found")
}

func (pm *P2PManager) initiateHolePunching(sessionID uint64, localAddr, publicAddr string, p2pInfo P2PInfo) (*P2PConnection, error) {
	type result struct {
		conn *P2PConnection
		addr string
		err  error
	}

	resultChan := make(chan result, 2)

	go func() {
		for _, addr := range p2pInfo.LocalAddrs {
			conn, err := pm.tryConnect(fmt.Sprintf("%s:12345", addr))
			if err == nil {
				resultChan <- result{conn: conn, addr: addr}
				return
			}
		}
		resultChan <- result{err: fmt.Errorf("all local addresses failed")}
	}()

	go func() {
		for _, addr := range p2pInfo.PublicAddrs {
			conn, err := pm.tryConnect(addr)
			if err == nil {
				resultChan <- result{conn: conn, addr: addr}
				return
			}
		}
		resultChan <- result{err: fmt.Errorf("all public addresses failed")}
	}()

	for i := 0; i < 2; i++ {
		select {
		case r := <-resultChan:
			if r.err == nil && r.conn != nil {
				return r.conn, nil
			}
		case <-pm.ctx.Done():
			return nil, pm.ctx.Err()
		}
	}

	return nil, fmt.Errorf("hole punching failed")
}

func (pm *P2PManager) createRelayConnection(targetClientID string, p2pInfo P2PInfo) (*P2PConnection, error) {
	conn, err := pm.controller.GetConnection()
	if err != nil {
		return nil, fmt.Errorf("failed to get server connection: %w", err)
	}

	p2pConn := NewP2PConnection(targetClientID, ConnectionStatusConnected)

	if p2pInfo.RelayAddr != "" {
		relayAddr, err := net.ResolveTCPAddr("tcp", p2pInfo.RelayAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve relay address: %w", err)
		}
		p2pConn.remoteAddr = relayAddr
	}

	pm.logger.Info("Relay connection created", map[string]interface{}{
		"target_client_id": targetClientID,
		"relay_addr":       p2pInfo.RelayAddr,
	})

	go pm.relayHandler(conn, targetClientID)

	return p2pConn, nil
}

func (pm *P2PManager) relayHandler(conn interface{}, targetClientID string) {
	pm.mu.Lock()
	if pm.connections == nil {
		pm.connections = make(map[string]*P2PConnection)
	}

	p2pConn, ok := pm.connections[targetClientID]
	if !ok {
		p2pConn = NewP2PConnection(targetClientID, ConnectionStatusConnected)
		pm.connections[targetClientID] = p2pConn
	}
	pm.mu.Unlock()

	buf := make([]byte, relayBufferSize)
	for {
		select {
		case <-pm.ctx.Done():
			return
		default:
			n, err := conn.(interface {
				Read([]byte) (int, error)
			}).Read(buf)
			if err != nil {
				pm.logger.Error("Relay read error", err, map[string]interface{}{
					"target_client_id": targetClientID,
				})
				return
			}

			pm.logger.Debug("Relayed data", map[string]interface{}{
				"target_client_id": targetClientID,
				"bytes":            n,
			})
		}
	}
}
