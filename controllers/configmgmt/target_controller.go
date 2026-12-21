package configmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	configService "github.com/zhany/ops-go/services/configmgmt"
)

// TargetController 目标主机/分组下拉
type TargetController struct {
	controllers.BaseController
}

// OptionsHandler 当前用户可见的启用主机与分组
func (c *TargetController) OptionsHandler(ctx *gin.Context) {
	req := api.TargetOptionsRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.TargetService{}
	resp, err := svc.Options(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}
