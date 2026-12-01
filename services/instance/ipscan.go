package instance

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// ParseIPRange 把 CIDR / 范围 / 单个 IP 统一解析为 IP 列表（上限 256 个）。
func ParseIPRange(ipRange string) []string {
	ipRange = strings.TrimSpace(ipRange)
	if strings.Contains(ipRange, "/") {
		return ParseCIDR(ipRange)
	}
	if strings.Contains(ipRange, "-") {
		return ParseRange(ipRange)
	}
	if net.ParseIP(ipRange) != nil {
		return []string{ipRange}
	}
	return nil
}

// ParseCIDR 解析 CIDR 网段，移除网络地址与广播地址。
func ParseCIDR(cidr string) []string {
	var ips []string
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return ips
	}
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); incrementIP(ip) {
		ips = append(ips, ip.String())
	}
	if len(ips) > 2 {
		ips = ips[1 : len(ips)-1]
	}
	if len(ips) > 256 {
		ips = ips[:256]
	}
	return ips
}

// ParseRange 解析 192.168.1.1-100 形式的 IP 范围。
func ParseRange(ipRange string) []string {
	var ips []string
	parts := strings.Split(ipRange, "-")
	if len(parts) != 2 {
		return ips
	}
	baseIP := strings.TrimSpace(parts[0])
	endNum, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return ips
	}
	ipParts := strings.Split(baseIP, ".")
	if len(ipParts) != 4 {
		return ips
	}
	startNum, err := strconv.Atoi(ipParts[3])
	if err != nil {
		return ips
	}
	prefix := strings.Join(ipParts[:3], ".")
	for i := startNum; i <= endNum && i <= 255; i++ {
		ips = append(ips, fmt.Sprintf("%s.%d", prefix, i))
	}
	return ips
}

func incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// CheckPort 探测 TCP 端口是否开放。
func CheckPort(ip string, port int, timeout time.Duration) (bool, error) {
	address := net.JoinHostPort(ip, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false, err
	}
	conn.Close()
	return true, nil
}
