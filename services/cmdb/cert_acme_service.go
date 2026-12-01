package cmdb

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/challenge"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/providers/dns/alidns"
	"github.com/go-acme/lego/v4/providers/dns/cloudflare"
	"github.com/go-acme/lego/v4/registration"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// acmeUser 实现 lego 的 registration.User 接口
type acmeUser struct {
	Email        string
	Registration *registration.Resource
	Key          *ecdsa.PrivateKey
}

func (u *acmeUser) GetEmail() string                        { return u.Email }
func (u *acmeUser) GetRegistration() *registration.Resource { return u.Registration }
func (u *acmeUser) GetPrivateKey() crypto.PrivateKey         { return u.Key }

var domainPattern = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)

// validateDomains 校验域名列表（纯函数）
func validateDomains(domains []string) ([]string, error) {
	seen := map[string]bool{}
	result := make([]string, 0, len(domains))
	for _, raw := range domains {
		domain := strings.ToLower(strings.TrimSpace(raw))
		if domain == "" {
			continue
		}
		if !domainPattern.MatchString(domain) {
			return nil, fmt.Errorf("域名不合法: %s", domain)
		}
		if seen[domain] {
			continue
		}
		seen[domain] = true
		result = append(result, domain)
	}
	if len(result) == 0 {
		return nil, errors.New("请至少填写一个合法域名")
	}
	if len(result) > 20 {
		return nil, errors.New("单次最多签发 20 个域名")
	}
	sort.Strings(result)
	return result, nil
}

// parseCertExpiry 从 PEM 证书解析生效与到期时间（纯函数）
func parseCertExpiry(certPEM []byte) (notBefore, notAfter time.Time, err error) {
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return time.Time{}, time.Time{}, errors.New("证书 PEM 格式错误")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return cert.NotBefore, cert.NotAfter, nil
}

// CertAcmeService ACME 证书签发服务
type CertAcmeService struct{}

// Create 创建签发任务并异步执行
func (s *CertAcmeService) Create(domainsText, provider, email, userId string, taskId *int) error {
	raw := strings.Split(domainsText, ",")
	domains, err := validateDomains(raw)
	if err != nil {
		return err
	}
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider != "cloudflare" && provider != "aliyun" {
		return errors.New("DNS provider 仅支持 cloudflare / aliyun")
	}
	if err := checkProviderEnv(provider); err != nil {
		return err
	}
	task := &models.OpsCertIssueTask{
		Domains: strings.Join(domains, ","), Provider: provider, Email: strings.TrimSpace(email),
		Status: models.CertIssuePending,
		Base:   models.Base{CreateBy: userId, UpdateBy: userId},
	}
	if err := models.DB.Create(task).Error; err != nil {
		return errors.New("创建证书签发任务失败")
	}
	*taskId = task.ID
	go s.run(task, domains)
	return nil
}

func checkProviderEnv(provider string) error {
	keys := []string{"CLOUDFLARE_DNS_API_TOKEN"}
	if provider == "aliyun" {
		keys = []string{"ALICLOUD_ACCESS_KEY", "ALICLOUD_SECRET_KEY"}
	}
	for _, key := range keys {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			return fmt.Errorf("缺少环境变量 %s，无法使用 %s DNS provider", key, provider)
		}
	}
	return nil
}

// run 后台执行签发
func (s *CertAcmeService) run(task *models.OpsCertIssueTask, domains []string) {
	models.DB.Model(task).Update("status", models.CertIssueIssuing)
	resource, err := s.obtain(domains, task.Provider, task.Email)
	if err != nil {
		models.DB.Model(task).Updates(map[string]interface{}{
			"status": models.CertIssueFailed, "error": truncateCertText(err.Error(), 1000),
		})
		log.Printf("ACME 签发失败 task=%d: %v", task.ID, err)
		return
	}

	dir := filepath.Join(certDataDir(), fmt.Sprintf("issue-%d", task.ID))
	if err := os.MkdirAll(dir, 0700); err != nil {
		s.failTask(task, "创建证书目录失败: "+err.Error())
		return
	}
	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certPath, resource.Certificate, 0600); err != nil {
		s.failTask(task, "写入证书失败: "+err.Error())
		return
	}
	if err := os.WriteFile(keyPath, resource.PrivateKey, 0600); err != nil {
		s.failTask(task, "写入私钥失败: "+err.Error())
		return
	}
	notBefore, notAfter, err := parseCertExpiry(resource.Certificate)
	if err != nil {
		s.failTask(task, "解析证书有效期失败: "+err.Error())
		return
	}

	updates := map[string]interface{}{
		"status": models.CertIssueSuccess, "cert_path": certPath, "key_path": keyPath,
		"not_before": notBefore.Unix(), "expired_at": notAfter.Unix(), "error": "",
	}
	if err := models.DB.Model(task).Updates(updates).Error; err != nil {
		log.Printf("更新证书签发任务失败 task=%d: %v", task.ID, err)
	}
}

func (s *CertAcmeService) failTask(task *models.OpsCertIssueTask, msg string) {
	models.DB.Model(task).Updates(map[string]interface{}{
		"status": models.CertIssueFailed, "error": truncateCertText(msg, 1000),
	})
}

// obtain 使用 lego 通过 DNS-01 挑战签发证书
func (s *CertAcmeService) obtain(domains []string, provider, email string) (*certificate.Resource, error) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	user := &acmeUser{Email: email, Key: privateKey}
	config := lego.NewConfig(user)
	if dir := strings.TrimSpace(os.Getenv("ACME_DIRECTORY_URL")); dir != "" {
		config.CADirURL = dir
	}
	config.Certificate.KeyType = certcrypto.EC256
	client, err := lego.NewClient(config)
	if err != nil {
		return nil, err
	}
	var dnsProvider challenge.Provider
	switch provider {
	case "cloudflare":
		dnsProvider, err = cloudflare.NewDNSProvider()
	case "aliyun":
		dnsProvider, err = alidns.NewDNSProvider()
	default:
		return nil, errors.New("不支持的 DNS provider")
	}
	if err != nil {
		return nil, fmt.Errorf("初始化 DNS provider 失败: %w", err)
	}
	if err := client.Challenge.SetDNS01Provider(dnsProvider); err != nil {
		return nil, err
	}
	if _, err := client.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true}); err != nil {
		return nil, fmt.Errorf("ACME 注册失败: %w", err)
	}
	return client.Certificate.Obtain(certificate.ObtainRequest{
		Domains: domains, Bundle: true,
	})
}

// List 分页查询签发任务
func (s *CertAcmeService) List(pageNum, pageSize int) (models.PageResult[models.OpsCertIssueTask], error) {
	result, err := models.Paginate[models.OpsCertIssueTask](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		return db.Where("del_flag = ?", "0").Order("id desc")
	})
	if err != nil {
		return result, errors.New("查询证书签发任务失败")
	}
	return result, nil
}

// Detail 签发任务详情
func (s *CertAcmeService) Detail(id int) (*models.OpsCertIssueTask, error) {
	var task models.OpsCertIssueTask
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&task).Error; err != nil {
		return nil, errors.New("证书签发任务不存在")
	}
	return &task, nil
}

// RenewIfNeeded 剩余有效期 ≤30 天时重新签发（供定时任务或手动触发）
func (s *CertAcmeService) RenewIfNeeded(taskId int) error {
	task, err := s.Detail(taskId)
	if err != nil {
		return err
	}
	if task.Status != models.CertIssueSuccess {
		return errors.New("仅已签发成功的任务可以续期")
	}
	if task.ExpiredAt > 0 && time.Until(time.Unix(task.ExpiredAt, 0)).Hours()/24 > 30 {
		return nil
	}
	domains, err := validateDomains(strings.Split(task.Domains, ","))
	if err != nil {
		return err
	}
	if err := checkProviderEnv(task.Provider); err != nil {
		return err
	}
	go s.run(task, domains)
	return nil
}

func certDataDir() string {
	if dir := strings.TrimSpace(os.Getenv("CERT_DATA_DIR")); dir != "" {
		return dir
	}
	return "certs"
}

func truncateCertText(text string, max int) string {
	text = strings.NewReplacer("\n", " ", "\r", " ").Replace(text)
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max])
}
