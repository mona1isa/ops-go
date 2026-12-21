package configmgmt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/pkg/sftp"
	"github.com/zhany/ops-go/utils"
	"golang.org/x/crypto/ssh"
)

// Remote 远端执行抽象（便于用 fakeRemote 单测）。
type Remote interface {
	// Run 执行单条命令；stdin 非空时经会话标准输入传入；返回合并输出与退出码（非零退出码不算 err）
	Run(ctx context.Context, cmd string, stdin []byte) (output string, exitCode int, err error)
	// List 列出目录下的文件名（basename）
	List(ctx context.Context, dir string) ([]string, error)
	// Remove 删除远端文件
	Remove(ctx context.Context, path string) error
	Close() error
}

type sshRemote struct {
	client *ssh.Client
}

// NewSSHRemote 通过 utils.NewSSHClient 建立 SSH 连接（credentials 为库内密文）。
func NewSSHRemote(ip string, port int, user, credentials string, keyType int) (Remote, error) {
	if port <= 0 {
		port = 22
	}
	client, err := utils.NewSSHClient(&utils.HostInfo{
		Ip:          ip,
		Port:        port,
		User:        user,
		Credentials: credentials,
		Type:        keyType,
	})
	if err != nil {
		return nil, err
	}
	return &sshRemote{client: client}, nil
}

func (r *sshRemote) Run(ctx context.Context, cmd string, stdin []byte) (string, int, error) {
	session, err := r.client.NewSession()
	if err != nil {
		return "", -1, fmt.Errorf("创建SSH会话失败: %w", err)
	}
	defer session.Close()
	if stdin != nil {
		session.Stdin = bytes.NewReader(stdin)
	}
	type result struct {
		out []byte
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, e := session.CombinedOutput(cmd)
		ch <- result{out: out, err: e}
	}()
	select {
	case <-ctx.Done():
		_ = session.Close()
		return "", -1, ctx.Err()
	case res := <-ch:
		if ctx.Err() != nil {
			return string(res.out), -1, ctx.Err()
		}
		if res.err != nil {
			var exitErr *ssh.ExitError
			if errors.As(res.err, &exitErr) {
				return string(res.out), exitErr.ExitStatus(), nil
			}
			return string(res.out), -1, res.err
		}
		return string(res.out), 0, nil
	}
}

func (r *sshRemote) List(ctx context.Context, dir string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	client, err := sftp.NewClient(r.client)
	if err != nil {
		return nil, fmt.Errorf("创建SFTP客户端失败: %w", err)
	}
	defer client.Close()
	entries, err := client.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

func (r *sshRemote) Remove(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	client, err := sftp.NewClient(r.client)
	if err != nil {
		return fmt.Errorf("创建SFTP客户端失败: %w", err)
	}
	defer client.Close()
	if err := client.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (r *sshRemote) Close() error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}
