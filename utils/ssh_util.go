package utils

import (
	"fmt"
	"golang.org/x/crypto/ssh"
	"log"
	"net"
	"strconv"
	"time"
)

type HostInfo struct {
	Ip          string
	Port        int
	User        string
	Credentials string
	Type        int
}

// NewSSHClient 创建并返回一个已认证的 SSH 客户端。
// 复用 TestConnect 的认证逻辑：解密凭证（密码/密钥）、10 秒连接超时、忽略主机密钥校验。
func NewSSHClient(info *HostInfo) (*ssh.Client, error) {
	// 解密凭证（密码和密钥都可能加密存储）
	credentials, err := DecryptKey(info.Credentials)
	if err != nil {
		log.Printf("解密凭证失败: %v", err)
		return nil, fmt.Errorf("解密凭证失败: %w", err)
	}

	// 配置 SSH 客户端
	var authMethods []ssh.AuthMethod
	if info.Type == 2 {
		// 密钥认证
		signer, err := ssh.ParsePrivateKey([]byte(credentials))
		if err != nil {
			return nil, fmt.Errorf("解析 SSH 密钥失败: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	} else {
		// 密码认证
		authMethods = append(authMethods, ssh.Password(credentials))
	}

	config := &ssh.ClientConfig{
		User:            info.User,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // 忽略主机密钥验证（测试用）
		Timeout:         10 * time.Second,            // 设置连接超时
	}

	// 组合主机地址
	port := info.Port
	if port == 0 {
		port = 22
	}
	addr := net.JoinHostPort(info.Ip, strconv.Itoa(port))

	// 建立TCP连接
	conn, err := net.DialTimeout("tcp", addr, config.Timeout)
	if err != nil {
		return nil, fmt.Errorf("TCP 连接失败: %w", err)
	}

	// 建立SSH连接
	sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, config)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("SSH 连接失败: %w", err)
	}

	// 初始化SSH 客户端
	client := ssh.NewClient(sshConn, chans, reqs)
	return client, nil
}

// TestConnect 测试SSH连通性
func TestConnect(info *HostInfo) error {
	client, err := NewSSHClient(info)
	if err != nil {
		return err
	}
	defer client.Close()
	fmt.Println("SSH 连接成功")
	return nil
}
