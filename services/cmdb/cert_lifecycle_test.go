package cmdb

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestValidateDomains(t *testing.T) {
	got, err := validateDomains([]string{"Example.COM", "a.example.com", "example.com", ""})
	if err != nil {
		t.Fatalf("合法域名不应报错: %v", err)
	}
	if len(got) != 2 || got[0] != "a.example.com" || got[1] != "example.com" {
		t.Fatalf("应去重并排序，实际 %+v", got)
	}
	for _, bad := range []string{"not a domain", "foo", "*.*.com", "-bad.com"} {
		if _, err := validateDomains([]string{bad}); err == nil {
			t.Fatalf("非法域名 %q 应被拒绝", bad)
		}
	}
	if _, err := validateDomains([]string{""}); err == nil {
		t.Fatal("空列表应报错")
	}
}

func TestParseCertExpiry(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	notBefore := time.Now().Add(-time.Hour).Truncate(time.Second)
	notAfter := time.Now().Add(90 * 24 * time.Hour).Truncate(time.Second)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test.example.com"},
		NotBefore: notBefore, NotAfter: notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	gotBefore, gotAfter, err := parseCertExpiry(certPEM)
	if err != nil {
		t.Fatalf("解析证书失败: %v", err)
	}
	if !gotBefore.Equal(notBefore) || !gotAfter.Equal(notAfter) {
		t.Fatalf("有效期解析错误: %v ~ %v", gotBefore, gotAfter)
	}
	if _, _, err := parseCertExpiry([]byte("not pem")); err == nil {
		t.Fatal("非法 PEM 应报错")
	}
}

func TestShellQuote(t *testing.T) {
	path := "/etc/nginx/ssl/my'key.pem"
	got := shellQuote(path)
	if !strings.HasPrefix(got, "'") || !strings.HasSuffix(got, "'") {
		t.Fatalf("路径应以单引号包裹: %s", got)
	}
	if !strings.Contains(got, `'"'"'`) {
		t.Fatalf("内部单引号应转义: %s", got)
	}
}

func TestBuildDeployPreview(t *testing.T) {
	commands, err := BuildDeployPreview(
		"certs/issue-1/cert.pem", "certs/issue-1/key.pem",
		"/etc/nginx/ssl/cert.pem", "/etc/nginx/ssl/key.pem",
		"nginx -s reload", "root", "10.0.0.1", 22,
	)
	if err != nil {
		t.Fatalf("合法预览不应报错: %v", err)
	}
	if len(commands) != 4 {
		t.Fatalf("应有 mkdir/scp/scp/reload 四条命令，实际 %d", len(commands))
	}
	if !strings.Contains(commands[0], "mkdir -p") || !strings.Contains(commands[1], "scp -P 22") || commands[3] != "nginx -s reload" {
		t.Fatalf("命令内容不正确: %+v", commands)
	}
}

func TestBuildDeployPreviewRejectsBadCommand(t *testing.T) {
	if _, err := BuildDeployPreview("a", "b", "/c", "/d", "rm -rf /", "root", "10.0.0.1", 22); err == nil {
		t.Fatal("非白名单重载命令应被拒绝")
	}
	if _, err := BuildDeployPreview("a\n", "b", "/c", "/d", "", "root", "10.0.0.1", 22); err == nil {
		t.Fatal("路径含换行应被拒绝")
	}
	if _, err := BuildDeployPreview("", "b", "/c", "/d", "", "root", "10.0.0.1", 22); err == nil {
		t.Fatal("空路径应被拒绝")
	}
}
