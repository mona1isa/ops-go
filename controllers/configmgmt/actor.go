package configmgmt

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	configService "github.com/zhany/ops-go/services/configmgmt"
)

// loadActor 从 gin.Context 的 userId/userName 构造操作人身份（忽略请求体身份字段）。
func loadActor(ctx *gin.Context) (*configService.Actor, error) {
	base := controllers.BaseController{}
	userId, err := strconv.Atoi(base.GetUserId(ctx))
	if err != nil || userId <= 0 {
		return nil, &configService.BizError{Code: http.StatusUnauthorized, Msg: "无法识别当前用户，请重新登录"}
	}
	return &configService.Actor{
		UserId:       userId,
		UserName:     base.GetUserName(ctx),
		IsSuperAdmin: userId == controllers.AdminUserId,
	}, nil
}

// writeErr 按服务层业务错误映射 HTTP 状态码（400/403/409/500）与中文提示。
func writeErr(ctx *gin.Context, base *controllers.BaseController, err error) {
	code, msg := configService.StatusOf(err)
	base.Failure(ctx, code, msg)
}

// bindJSON 绑定请求体；空请求体（如带 {} 的 options/status 接口）视为零值。
func bindJSON(ctx *gin.Context, base *controllers.BaseController, dst any) bool {
	if err := ctx.ShouldBindJSON(dst); err != nil && !errors.Is(err, io.EOF) {
		base.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return false
	}
	return true
}
