package middleware

import (
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

func setupRenewTest(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	issuer = "ops-go-test"
	secret = "test-secret"

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&models.SysUserToken{}); err != nil {
		t.Fatalf("迁移测试表失败: %v", err)
	}
	models.DB = db
}

// signClaims 用指定 claims 签发 JWT（可自定义 IssuedAt）
func signClaims(claims *CustomClaims) (string, error) {
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return jwtToken.SignedString([]byte(secret))
}

func newTestClaims(tokenStr string, issuedAt, expiresAt time.Time) *CustomClaims {
	return &CustomClaims{
		Token:    tokenStr,
		UserID:   "1",
		DeptId:   "1",
		Username: "tester",
		Scope:    "read write",
		StandardClaims: jwt.StandardClaims{
			IssuedAt:  issuedAt.Unix(),
			ExpiresAt: expiresAt.Unix(),
			Issuer:    issuer,
			Subject:   "1",
		},
	}
}

func TestMaybeRenewTokenNoRenewWhenFresh(t *testing.T) {
	setupRenewTest(t)
	now := time.Now()
	tokenStr := "fresh-token"
	expireAt := now.Add(TokenTTL) // 剩余 1 小时 > 30 分钟阈值

	models.DB.Create(&models.SysUserToken{UserId: 1, Token: tokenStr, ExpireAt: expireAt})

	jwtStr, err := signClaims(newTestClaims(tokenStr, now, expireAt))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateToken(jwtStr)
	if err != nil {
		t.Fatalf("校验 token 失败: %v", err)
	}

	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	if err := MaybeRenewToken(ctx, claims); err != nil {
		t.Fatal(err)
	}
	if got := w.Header().Get(RefreshedTokenHeader); got != "" {
		t.Errorf("剩余有效期充足时不应续期，实际下发了新 token")
	}

	var record models.SysUserToken
	models.DB.Where("token = ?", tokenStr).First(&record)
	if !record.ExpireAt.Equal(expireAt) {
		t.Errorf("ExpireAt 不应变化: got %v, want %v", record.ExpireAt, expireAt)
	}
}

func TestMaybeRenewTokenRenewsWhenExpiring(t *testing.T) {
	setupRenewTest(t)
	now := time.Now()
	tokenStr := "expiring-token"
	oldExpire := now.Add(10 * time.Minute) // 剩余 10 分钟 < 30 分钟阈值

	models.DB.Create(&models.SysUserToken{UserId: 1, Token: tokenStr, ExpireAt: oldExpire})

	jwtStr, err := signClaims(newTestClaims(tokenStr, now.Add(-50*time.Minute), oldExpire))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateToken(jwtStr)
	if err != nil {
		t.Fatal(err)
	}
	originalIssuedAt := claims.IssuedAt

	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	if err := MaybeRenewToken(ctx, claims); err != nil {
		t.Fatal(err)
	}
	newJWT := w.Header().Get(RefreshedTokenHeader)
	if newJWT == "" {
		t.Fatal("剩余有效期不足时应下发新 token")
	}

	newClaims, err := ValidateToken(newJWT)
	if err != nil {
		t.Fatalf("新 token 校验失败: %v", err)
	}
	if newClaims.IssuedAt != originalIssuedAt {
		t.Errorf("续期不应重置 IssuedAt: got %d, want %d", newClaims.IssuedAt, originalIssuedAt)
	}
	if newClaims.Token != tokenStr {
		t.Errorf("续期不应更换随机 token 串: got %s, want %s", newClaims.Token, tokenStr)
	}

	var record models.SysUserToken
	models.DB.Where("token = ?", tokenStr).First(&record)
	if !record.ExpireAt.After(oldExpire) {
		t.Errorf("数据库 ExpireAt 应延长: got %v, want > %v", record.ExpireAt, oldExpire)
	}
}

func TestMaybeRenewTokenMaxLifetime(t *testing.T) {
	setupRenewTest(t)
	now := time.Now()
	tokenStr := "old-token"
	// 首次签发在 9 小时前，token 本身尚未过期（模拟持续续期到上限）
	issuedAt := now.Add(-9 * time.Hour)
	expireAt := now.Add(10 * time.Minute)

	models.DB.Create(&models.SysUserToken{UserId: 1, Token: tokenStr, ExpireAt: expireAt})

	jwtStr, err := signClaims(newTestClaims(tokenStr, issuedAt, expireAt))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateToken(jwtStr)
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	err = MaybeRenewToken(ctx, claims)
	if err == nil {
		t.Fatal("超过 8 小时绝对上限应返回错误")
	}
	if got := w.Header().Get(RefreshedTokenHeader); got != "" {
		t.Errorf("超过上限不应下发新 token")
	}
}

func TestMaybeRenewTokenConcurrentOnlyOnce(t *testing.T) {
	setupRenewTest(t)
	now := time.Now()
	tokenStr := "concurrent-token"
	oldExpire := now.Add(10 * time.Minute)

	models.DB.Create(&models.SysUserToken{UserId: 1, Token: tokenStr, ExpireAt: oldExpire})

	jwtStr, err := signClaims(newTestClaims(tokenStr, now.Add(-50*time.Minute), oldExpire))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateToken(jwtStr)
	if err != nil {
		t.Fatal(err)
	}

	renewCount := 0
	for i := 0; i < 5; i++ {
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		if err := MaybeRenewToken(ctx, claims); err != nil {
			t.Fatal(err)
		}
		if w.Header().Get(RefreshedTokenHeader) != "" {
			renewCount++
		}
	}
	if renewCount != 1 {
		t.Errorf("并发/连续续期应只生效一次，实际 %d 次", renewCount)
	}
}

func TestAuthenticatedOnlyPathsIncludeSelfService(t *testing.T) {
	for _, p := range []string{
		"/api/user/mfa/status",
		"/api/user/mfa/bind/start",
		"/api/user/mfa/bind/confirm",
		"/api/user/mfa/unbind",
		"/api/user/updatePassword",
		"/api/user/updatePersonalInfo",
	} {
		found := false
		for _, allowed := range AuthenticatedOnlyPaths {
			if allowed == p {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("个人自助接口 %s 应位于 AuthenticatedOnlyPaths，否则非超管角色会 403", p)
		}
	}
}

// TestGenerateJWTDoesNotLeakSecret 回归验证：JWT payload 中绝不能出现签名密钥本身
func TestGenerateJWTDoesNotLeakSecret(t *testing.T) {
	setupRenewTest(t)
	tokenStr := "random-token"
	expiresAt := time.Now().Add(TokenTTL)
	models.DB.Create(&models.SysUserToken{UserId: 1, Token: tokenStr, ExpireAt: expiresAt})

	jwtStr, err := GenerateJWT(expiresAt.Unix(), tokenStr, "1", "1", "tester")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(jwtStr, ".")
	if len(parts) != 3 {
		t.Fatal("JWT 格式异常")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), secret) {
		t.Fatalf("JWT payload 泄露签名密钥: %s", payload)
	}

	claims, err := ValidateToken(jwtStr)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := GenerateRenewedJWT(claims, time.Now().Add(TokenTTL).Unix())
	if err != nil {
		t.Fatal(err)
	}
	renewedParts := strings.Split(renewed, ".")
	renewedPayload, err := base64.RawURLEncoding.DecodeString(renewedParts[1])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(renewedPayload), secret) {
		t.Fatalf("续期 JWT payload 泄露签名密钥: %s", renewedPayload)
	}
}
