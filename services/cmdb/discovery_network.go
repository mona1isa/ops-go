package cmdb

import (
	"encoding/binary"
	"errors"
	"net"
	"sort"
	"sync"
	"time"

	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services/instance"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

// probePorts 常用服务端口，用于推测资产类型
var probePorts = []int{22, 80, 443, 3306, 5432, 6379, 161, 3389}

// DiscoveryFinding 统一发现结果（各探测器共用）
type DiscoveryFinding struct {
	Ip        string
	ModelType string
	Name      string
	Detail    map[string]any
}

// DiscoverNetwork 网段主机发现：ICMP Echo（无权限则降级 TCP 端口探测）+ 常用端口扫描。
func DiscoverNetwork(ipRanges []string) ([]DiscoveryFinding, error) {
	ips := []string{}
	seen := map[string]bool{}
	for _, ipRange := range ipRanges {
		for _, ip := range instance.ParseIPRange(ipRange) {
			if !seen[ip] {
				seen[ip] = true
				ips = append(ips, ip)
			}
		}
	}
	if len(ips) == 0 {
		return nil, errors.New("未解析到有效的 IP 网段")
	}
	if len(ips) > 256 {
		ips = ips[:256]
	}

	icmpOK := icmpAvailable()
	findings := make([]DiscoveryFinding, 0, len(ips))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 50)
	for _, ip := range ips {
		wg.Add(1)
		go func(ipAddr string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			alive := true
			if icmpOK {
				alive = pingIP(ipAddr, 2*time.Second)
			}
			// ICMP 不可用或无响应时，以端口探测为准
			openPorts := []int{}
			for _, port := range probePorts {
				if ok, _ := instance.CheckPort(ipAddr, port, time.Second); ok {
					openPorts = append(openPorts, port)
				}
			}
			if !alive && len(openPorts) == 0 {
				return
			}
			modelType := guessModelType(openPorts)
			detail := map[string]any{"openPorts": openPorts}
			if !icmpOK {
				detail["icmpUnavailable"] = true
			}
			mu.Lock()
			findings = append(findings, DiscoveryFinding{
				Ip: ipAddr, ModelType: modelType, Name: "host-" + ipAddr, Detail: detail,
			})
			mu.Unlock()
		}(ip)
	}
	wg.Wait()
	sort.Slice(findings, func(i, j int) bool { return findings[i].Ip < findings[j].Ip })

	if !icmpOK {
		return findings, errors.New("ICMP 不可用（无 raw socket 权限），已降级为 TCP 端口探测")
	}
	return findings, nil
}

// guessModelType 根据开放端口推测资产模型类型（纯函数）
func guessModelType(openPorts []int) string {
	has := func(port int) bool {
		for _, p := range openPorts {
			if p == port {
				return true
			}
		}
		return false
	}
	switch {
	case has(3306) || has(5432) || has(6379):
		return models.CmdbModelDatabase
	case has(22) || has(3389) || has(80) || has(443):
		return models.CmdbModelServer
	case has(161):
		return models.CmdbModelNetwork
	default:
		return models.CmdbModelServer
	}
}

// icmpAvailable 尝试创建 ICMP socket，判断是否有 raw socket 权限
func icmpAvailable() bool {
	conn, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// pingIP 发送一次 ICMP Echo 请求并等待响应
func pingIP(ip string, timeout time.Duration) bool {
	conn, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return false
	}
	defer conn.Close()
	msg := icmp.Message{
		Type: ipv4.ICMPTypeEcho, Code: 0,
		Body: &icmp.Echo{ID: echoID(), Seq: 1, Data: []byte("ops-go-discovery")},
	}
	wire, err := msg.Marshal(nil)
	if err != nil {
		return false
	}
	deadline := time.Now().Add(timeout)
	if err := conn.SetDeadline(deadline); err != nil {
		return false
	}
	if _, err := conn.WriteTo(wire, &net.IPAddr{IP: net.ParseIP(ip)}); err != nil {
		return false
	}
	buf := make([]byte, 1500)
	n, _, err := conn.ReadFrom(buf)
	if err != nil {
		return false
	}
	parsed, err := icmp.ParseMessage(1, buf[:n])
	if err != nil {
		return false
	}
	return parsed.Type == ipv4.ICMPTypeEchoReply
}

func echoID() int {
	return int(binary.BigEndian.Uint16([]byte{0x12, 0x34}))
}
