package middleware

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/zhany/ops-go/models"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type CustomClaims struct {
	UserID   string `json:"userId"`
	Token    string `json:"token"`
	Username string `json:"username"`
	DeptId   string `json:"deptId"`
	Scope    string `json:"scope"`
	jwt.StandardClaims
}

var issuer = os.Getenv("JWT_ISSUER")
var secret = os.Getenv("JWT_SECRET")

const (
	// TokenTTL 滑动窗口有效期：每次续期后 token 再延长 1 小时
	TokenTTL = 1 * time.Hour
	// TokenMaxLifetime 绝对上限：自首次签发起最多 8 小时，到期必须重新登录
	TokenMaxLifetime = 8 * time.Hour
	// RefreshedTokenHeader 后端续期后通过该响应头下发新 JWT，前端自动替换 cookie
	RefreshedTokenHeader = "X-Refreshed-Token"
)

// PublicPaths 公开访问路径（无需认证和权限校验）
// 注意：此变量在 casbin.go 中被复用
var PublicPaths = []string{
	"/api/captcha/generate",
	"/api/user/login",
	"/api/user/login/mfa",
	"/api/user/logout",
	"/api/instance/terminal",
}

// AuthenticatedOnlyPaths 只需登录、不做 Casbin 策略校验的路径
// 这些接口本身已按当前登录用户身份过滤数据，不会越权返回其他用户的数据
var AuthenticatedOnlyPaths = []string{
	"/api/instance/myGroupTree",
	// 个人自助接口：只作用于当前登录用户，不依赖角色菜单授权
	"/api/user/mfa/status",
	"/api/user/mfa/bind/start",
	"/api/user/mfa/bind/confirm",
	"/api/user/mfa/unbind",
	"/api/user/updatePassword",
	"/api/user/updatePersonalInfo",
}

// IsPublicPath 检查路径是否为公开路径（无需认证）
func IsPublicPath(path string) bool {
	for _, p := range PublicPaths {
		if match, _ := filepath.Match(p, path); match {
			return true
		}
	}
	return false
}

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		currentPath := ctx.Request.URL.Path
		if IsPublicPath(currentPath) {
			ctx.Next()
			return
		}
		authorization := ctx.GetHeader("Authorization")
		if authorization == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  "Authorization header is missing",
			})
			return
		}

		token, err := ValidateToken(authorization)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  "Invalid Token",
			})
			return
		}
		// 滑动续期：剩余有效期不足一半时无感延长；超过绝对上限则拒绝
		if err := MaybeRenewToken(ctx, token); err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  err.Error(),
			})
			return
		}
		// 设置用户信息
		ctx.Set("userId", token.UserID)
		ctx.Set("deptId", token.DeptId)
		ctx.Set("userName", token.Username)
		ctx.Next()
	}
}

// GenerateJWT 生成JWT
func GenerateJWT(expirationTime int64, token, userId, deptId, username string) (string, error) {
	claims := CustomClaims{
		Token:    token,
		UserID:   userId,
		DeptId:   deptId,
		Username: username,
		Scope:    "read write",
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime,
			IssuedAt:  time.Now().Unix(),
			Issuer:    issuer,
			Subject:   userId,
		},
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := jwtToken.SignedString([]byte(secret))
	if err != nil {
		errInfo := fmt.Sprintf("生成Token失败：%v", err.Error())
		return "", errors.New(errInfo)
	}
	return tokenString, nil
}

// GenerateRenewedJWT 滑动续期时重新签发 JWT：沿用原随机 token 串与首次签发时间，
// 只延长 ExpiresAt。保留 IssuedAt 是绝对上限(8h)生效的关键。
func GenerateRenewedJWT(claims *CustomClaims, expiresAt int64) (string, error) {
	newClaims := CustomClaims{
		Token:    claims.Token,
		UserID:   claims.UserID,
		DeptId:   claims.DeptId,
		Username: claims.Username,
		Scope:    claims.Scope,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expiresAt,
			IssuedAt:  claims.IssuedAt, // 保留首次签发时间
			Issuer:    issuer,
			Subject:   claims.Subject,
		},
	}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaims)
	return jwtToken.SignedString([]byte(secret))
}

// MaybeRenewToken 检查并执行滑动续期。
// - 若超过绝对上限(8h)，返回错误强制重新登录；
// - 若剩余有效期不足 TokenTTL 的一半，则重签 JWT 并通过响应头下发，同时条件更新数据库 ExpireAt。
func MaybeRenewToken(ctx *gin.Context, claims *CustomClaims) error {
	now := time.Now()

	// 绝对上限：用 JWT 首次签发时间判定，续期不会重置它
	if claims.IssuedAt > 0 && now.Sub(time.Unix(claims.IssuedAt, 0)) >= TokenMaxLifetime {
		return errors.New("登录会话已超过最大有效期，请重新登录")
	}

	// 读取数据库中的过期时间（JWT 与 DB 双重过期需一起续）
	var record models.SysUserToken
	if err := models.DB.Where("token = ?", claims.Token).First(&record).Error; err != nil {
		// 记录不存在由 ValidateToken/CheckToken 负责拒绝，这里不重复处理
		return nil
	}
	if now.After(record.ExpireAt) {
		return nil // 已过期交由后续校验拒绝
	}

	// 剩余有效期充足则无需续期
	if record.ExpireAt.Sub(now) > TokenTTL/2 {
		return nil
	}

	// 条件更新 ExpireAt（乐观锁）：只有 ExpireAt 仍是刚才读到的值才更新，
	// 避免多个并发请求各自生成不同 JWT 导致前端 cookie 被旧 token 覆盖。
	newExpire := now.Add(TokenTTL)
	result := models.DB.Model(&models.SysUserToken{}).
		Where("token = ? AND expire_at = ?", claims.Token, record.ExpireAt).
		Update("expire_at", newExpire)
	if result.Error != nil {
		log.Printf("续期更新数据库失败: %v", result.Error)
		return nil // 续期失败不影响当前请求
	}
	if result.RowsAffected == 0 {
		return nil // 已被其他请求续期
	}

	newJWT, err := GenerateRenewedJWT(claims, newExpire.Unix())
	if err != nil {
		log.Printf("续期生成JWT失败: %v", err)
		return nil
	}
	ctx.Header(RefreshedTokenHeader, newJWT)
	return nil
}

// ValidateToken 验证JWT
func ValidateToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			errInfo := fmt.Sprintf("unexpected signing method: %v", token.Header["alg"])
			return nil, errors.New(errInfo)
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		if claims.Issuer != issuer {
			return nil, errors.New("无效的签发者")
		}
		// 校验用户token
		userToken := claims.Token
		if !CheckToken(userToken) {
			return nil, errors.New("token无效或已过期")
		}
		return claims, nil
	}
	return nil, errors.New("无效的token")
}

// CheckToken 校验用户token
func CheckToken(userToken string) bool {
	sysUserToken := models.SysUserToken{}
	if err := models.DB.Model(models.SysUserToken{}).Where("token = ?", userToken).First(&sysUserToken).Error; err != nil {
		log.Println("用户token 不存在", err)
		return false
	}
	if time.Now().After(sysUserToken.ExpireAt) {
		log.Println("用户token 已过期")
		return false
	}
	return true
}

// InvalidateToken 使Token失效
func InvalidateToken(tokenString string) error {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			errInfo := fmt.Sprintf("unexpected signing method: %v", token.Header["alg"])
			return nil, errors.New(errInfo)
		}
		return []byte(secret), nil
	})
	if err != nil {
		return err
	}
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		if claims.Issuer != issuer {
			return errors.New("无效的签发者")
		}
		userToken := models.SysUserToken{
			Token: claims.Token,
		}
		models.DB.Delete(&models.SysUserToken{}, userToken)
		return nil
	}
	return nil
}
