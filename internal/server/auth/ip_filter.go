package auth

import (
	"net"
	"strings"
)

// IPFilter IP过滤器
type IPFilter struct {
	whitelist []*net.IPNet
	blacklist []*net.IPNet
}

// NewIPFilter 创建新的IP过滤器
func NewIPFilter(whitelist, blacklist []string) *IPFilter {
	filter := &IPFilter{
		whitelist: make([]*net.IPNet, 0),
		blacklist: make([]*net.IPNet, 0),
	}
	
	// 加载白名单
	for _, cidr := range whitelist {
		if _, ipNet, err := net.ParseCIDR(cidr); err == nil {
			filter.whitelist = append(filter.whitelist, ipNet)
		}
	}
	
	// 加载黑名单
	for _, cidr := range blacklist {
		if _, ipNet, err := net.ParseCIDR(cidr); err == nil {
			filter.blacklist = append(filter.blacklist, ipNet)
		}
	}
	
	return filter
}

// CheckIP 检查IP是否允许
func (f *IPFilter) CheckIP(ip string) bool {
	// 提取IP地址（去除端口）
	ipAddr := ip
	if strings.Contains(ip, ":") {
		if addr, _, err := net.SplitHostPort(ip); err == nil {
			ipAddr = addr
		}
	}
	
	// 解析IP地址
	ipObj := net.ParseIP(ipAddr)
	if ipObj == nil {
		return false
	}
	
	// 检查黑名单
	for _, ipNet := range f.blacklist {
		if ipNet.Contains(ipObj) {
			return false
		}
	}
	
	// 如果有白名单，则检查是否在白名单中
	if len(f.whitelist) > 0 {
		for _, ipNet := range f.whitelist {
			if ipNet.Contains(ipObj) {
				return true
			}
		}
		return false
	}
	
	// 没有白名单时，默认允许
	return true
}
