package cmdb

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/cmdb/api"
	cmdbService "github.com/zhany/ops-go/services/cmdb"
)

// CertLifecycleController 证书生命周期：ACME 签发 + SSH 部署
type CertLifecycleController struct {
	controllers.BaseController
}

// IssueCreateHandler 创建 ACME 签发任务（后台执行）
func (c *CertLifecycleController) IssueCreateHandler(ctx *gin.Context) {
	request := api.CertIssueCreateRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：域名与 DNS provider 不能为空")
		return
	}
	service := cmdbService.CertAcmeService{}
	var taskId int
	if err := service.Create(request.Domains, request.Provider, request.Email, c.GetUserId(ctx), &taskId); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, gin.H{"taskId": taskId})
}

// IssuePageHandler 签发任务分页
func (c *CertLifecycleController) IssuePageHandler(ctx *gin.Context) {
	request := api.CertIssuePageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizeCmdbPage(request.PageNum, request.PageSize)
	service := cmdbService.CertAcmeService{}
	result, err := service.List(pageNum, pageSize)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// IssueDetailHandler 签发任务详情（仅路径，不含证书/私钥内容）
func (c *CertLifecycleController) IssueDetailHandler(ctx *gin.Context) {
	request := api.CertIssueIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少任务ID")
		return
	}
	service := cmdbService.CertAcmeService{}
	task, err := service.Detail(request.Id)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, task)
}

// IssueRenewHandler 手动触发续期（剩余有效期 ≤30 天才执行）
func (c *CertLifecycleController) IssueRenewHandler(ctx *gin.Context) {
	request := api.CertIssueIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少任务ID")
		return
	}
	service := cmdbService.CertAcmeService{}
	if err := service.RenewIfNeeded(request.Id); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// DeployPreviewHandler 创建部署预览任务（只生成命令，不执行）
func (c *CertLifecycleController) DeployPreviewHandler(ctx *gin.Context) {
	request := api.CertDeployPreviewRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少资产、目标主机或证书路径")
		return
	}
	service := cmdbService.CertDeployService{}
	var taskId int
	if err := service.Preview(request.AssetId, request.InstanceId, request.CertPath, request.KeyPath,
		request.RemoteCertPath, request.RemoteKeyPath, request.ReloadCommand, c.GetUserId(ctx), &taskId); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, gin.H{"taskId": taskId})
}

// DeployConfirmHandler 确认后执行上传与重载
func (c *CertLifecycleController) DeployConfirmHandler(ctx *gin.Context) {
	request := api.CertDeployConfirmRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少任务ID")
		return
	}
	service := cmdbService.CertDeployService{}
	if err := service.Confirm(request.Id); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// DeployPageHandler 部署任务分页
func (c *CertLifecycleController) DeployPageHandler(ctx *gin.Context) {
	request := api.CertDeployPageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizeCmdbPage(request.PageNum, request.PageSize)
	service := cmdbService.CertDeployService{}
	result, err := service.List(pageNum, pageSize)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// DeployDetailHandler 部署任务详情（预览命令，不含密钥内容）
func (c *CertLifecycleController) DeployDetailHandler(ctx *gin.Context) {
	request := api.CertIssueIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少任务ID")
		return
	}
	service := cmdbService.CertDeployService{}
	task, err := service.Detail(request.Id)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, task)
}
