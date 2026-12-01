package cmdb

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/cmdb/api"
	cmdbService "github.com/zhany/ops-go/services/cmdb"
)

// DiscoveryController 资产发现任务管理
type DiscoveryController struct {
	controllers.BaseController
}

// PageHandler 分页查询发现任务
func (c *DiscoveryController) PageHandler(ctx *gin.Context) {
	request := api.DiscoveryPageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizeCmdbPage(request.PageNum, request.PageSize)
	service := cmdbService.DiscoveryService{}
	result, err := service.List(pageNum, pageSize, request.Source, request.Status, request.Keyword)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// CreateHandler 创建发现任务（后台执行，立即返回 taskId）
func (c *DiscoveryController) CreateHandler(ctx *gin.Context) {
	request := api.DiscoveryCreateRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：发现来源与目标配置不能为空")
		return
	}
	service := cmdbService.DiscoveryService{}
	var taskId int
	if err := service.Create(request.Source, request.TargetConfig, c.GetUserId(ctx), &taskId); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, gin.H{"taskId": taskId})
}

// DetailHandler 发现任务详情（配置中的敏感字段已掩码）
func (c *DiscoveryController) DetailHandler(ctx *gin.Context) {
	request := api.DiscoveryIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少任务ID")
		return
	}
	service := cmdbService.DiscoveryService{}
	task, err := service.Detail(request.Id)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, task)
}

// ResultHandler 分页查询任务发现结果
func (c *DiscoveryController) ResultHandler(ctx *gin.Context) {
	request := api.DiscoveryResultPageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizeCmdbPage(request.PageNum, request.PageSize)
	service := cmdbService.DiscoveryService{}
	result, err := service.ResultList(request.Id, pageNum, pageSize, request.Status)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// ImportSelectedHandler 导入选中的发现结果为 CMDB 资产
func (c *DiscoveryController) ImportSelectedHandler(ctx *gin.Context) {
	request := api.DiscoveryImportRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少任务ID或结果")
		return
	}
	service := cmdbService.DiscoveryService{}
	imported, err := service.ImportSelected(request.Id, request.ResultIds, c.GetUserId(ctx))
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, gin.H{"imported": imported})
}

// DeleteHandler 删除发现任务及其结果
func (c *DiscoveryController) DeleteHandler(ctx *gin.Context) {
	request := api.DiscoveryIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少任务ID")
		return
	}
	service := cmdbService.DiscoveryService{}
	if err := service.Delete(request.Id); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}
