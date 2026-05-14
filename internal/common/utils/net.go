package utils

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"syscall"
)

// GetLocalIP 获取本地IP地址
func GetLocalIP() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()
	
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

// IsPortOpen 检查端口是否开放
func IsPortOpen(host string, port int) bool {
	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", address, 1e9)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// GetAvailablePort 获取可用端口
func GetAvailablePort() (int, error) {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}
	
	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// IsNetworkError 检查是否是网络错误
func IsNetworkError(err error) bool {
	if err == nil {
		return false
	}
	
	if netErr, ok := err.(net.Error); ok {
		if netErr.Timeout() {
			return true
		}
		if netErr.Temporary() {
			return true
		}
	}
	
	return false
}

// IsConnectionRefused 检查是否是连接被拒绝
func IsConnectionRefused(err error) bool {
	if err == nil {
		return false
	}
	
	if opErr, ok := err.(*net.OpError); ok {
		if syscallErr, ok := opErr.Err.(*os.SyscallError); ok {
			return syscallErr.Err == syscall.ECONNREFUSED
		}
	}
	
	return false
}

// IsTimeout 检查是否是超时错误
func IsTimeout(err error) bool {
	if err == nil {
		return false
	}
	
	if netErr, ok := err.(net.Error); ok {
		return netErr.Timeout()
	}
	
	return false
}

// JoinHostPort 连接主机和端口
func JoinHostPort(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}

// SplitHostPort 分割主机和端口
func SplitHostPort(addr string) (host string, port int, err error) {
	hostStr, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return "", 0, err
	}
	
	portInt, err := strconv.Atoi(portStr)
	if err != nil {
		return hostStr, 0, err
	}
	
	return hostStr, portInt, nil
}

// ParseIP 解析IP地址
func ParseIP(s string) net.IP {
	return net.ParseIP(s)
}

// ParseCIDR 解析CIDR
func ParseCIDR(s string) (*net.IPNet, error) {
	_, ipNet, err := net.ParseCIDR(s)
	return ipNet, err
}

// IsIPInCIDR 检查IP是否在CIDR范围内
func IsIPInCIDR(ip net.IP, cidr string) (bool, error) {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return false, err
	}
	return ipNet.Contains(ip), nil
}
