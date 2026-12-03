package database

import (
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/database/api"
	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services/database"
	systemService "github.com/zhany/ops-go/services/system"
)

// DbInstanceController 数据库实例管理
type DbInstanceController struct {
	controllers.BaseController
}

// PageHandler 分页查询数据库实例
func (c *DbInstanceController) PageHandler(ctx *gin.Context) {
	request := api.DbPageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizePage(request.PageNum, request.PageSize)
	service := database.DbInstanceService{}
	result, err := service.List(pageNum, pageSize, database.DbInstanceFilter{
		Name: request.Name, Type: request.Type, Enabled: request.Enabled,
	})
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// AddHandler 新增数据库实例
func (c *DbInstanceController) AddHandler(ctx *gin.Context) {
	request := api.DbInstanceRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：名称、类型与主机地址不能为空")
		return
	}
	userId := c.GetUserId(ctx)
	inst := buildInstance(&request, userId)
	service := database.DbInstanceService{}
	if err := service.Add(inst); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// EditHandler 编辑数据库实例
func (c *DbInstanceController) EditHandler(ctx *gin.Context) {
	request := api.DbInstanceRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：名称、类型与主机地址不能为空")
		return
	}
	if request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少实例ID")
		return
	}
	userId := c.GetUserId(ctx)
	inst := buildInstance(&request, userId)
	inst.ID = request.Id
	service := database.DbInstanceService{}
	if err := service.Edit(inst); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除数据库实例
func (c *DbInstanceController) DeleteHandler(ctx *gin.Context) {
	request := api.DbIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少实例ID")
		return
	}
	service := database.DbInstanceService{}
	if err := service.Delete(request.Id); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// ToggleHandler 启停数据库实例
func (c *DbInstanceController) ToggleHandler(ctx *gin.Context) {
	request := api.DbIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少实例ID")
		return
	}
	service := database.DbInstanceService{}
	if err := service.Toggle(request.Id, request.Enabled); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// TestHandler 测试实例连通性
func (c *DbInstanceController) TestHandler(ctx *gin.Context) {
	request := api.DbIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少实例ID")
		return
	}
	service := database.DbInstanceService{}
	durMs, err := service.TestConnection(request.Id)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, gin.H{"durationMs": durMs})
}

// OptionsHandler 启用中的实例下拉列表
func (c *DbInstanceController) OptionsHandler(ctx *gin.Context) {
	service := database.DbInstanceService{}
	instances, err := service.Options()
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, instances)
}

func buildInstance(request *api.DbInstanceRequest, userId string) *models.OpsDbInstance {
	return &models.OpsDbInstance{
		Name:     request.Name,
		Type:     request.Type,
		Host:     request.Host,
		Port:     request.Port,
		Database: request.Database,
		Username: request.Username,
		Password: request.Password,
		Options:  request.Options,
		Enabled:  request.Enabled,
		Base:     models.Base{Remark: request.Remark, CreateBy: userId, UpdateBy: userId},
	}
}

// DbQueryController SQL 查询与执行历史
type DbQueryController struct {
	controllers.BaseController
}

// ExecuteHandler 执行 SQL / Redis 命令。写操作必须同时满足：请求声明 allowWrite 且用户拥有 database:query:write 权限。
func (c *DbQueryController) ExecuteHandler(ctx *gin.Context) {
	request := api.DbExecuteRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少实例ID或SQL语句")
		return
	}
	var inst models.OpsDbInstance
	if err := models.DB.Where("id = ? AND del_flag = ? AND enabled = ?", request.InstanceId, "0", "1").First(&inst).Error; err != nil {
		c.Failure(ctx, http.StatusBadRequest, "数据库实例不存在或已停用")
		return
	}
	userId := c.GetUserId(ctx)
	canWrite := canWriteQuery(userId)
	service := database.DbQueryService{}
	result, err := service.Execute(ctx.Request.Context(), &inst, request.Sql, request.Database, request.AllowWrite, canWrite, userId)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, result)
}

// LogPageHandler 分页查询执行历史
func (c *DbQueryController) LogPageHandler(ctx *gin.Context) {
	request := api.DbLogPageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizePage(request.PageNum, request.PageSize)
	service := database.DbQueryService{}
	result, err := service.PageLog(pageNum, pageSize, database.QueryRecordFilter{
		InstanceId: request.InstanceId, Success: request.Success, Keyword: strings.TrimSpace(request.Keyword),
	})
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// canWriteQuery 判断当前用户是否拥有写操作权限。超管（id=1）直接放行，与 Casbin 中间件一致。
func canWriteQuery(userId string) bool {
	if userId == "1" {
		return true
	}
	for _, perm := range systemService.GetUserPerms(userId) {
		if strings.TrimSpace(perm) == "database:query:write" {
			return true
		}
	}
	return false
}

func normalizePage(pageNum, pageSize int) (int, int) {
	if pageNum <= 0 {
		pageNum = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return pageNum, pageSize
}

// DbBackupController 数据库备份管理
type DbBackupController struct {
	controllers.BaseController
}

// PolicyPageHandler 分页查询备份策略
func (c *DbBackupController) PolicyPageHandler(ctx *gin.Context) {
	request := api.BackupPolicyPageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizePage(request.PageNum, request.PageSize)
	service := database.BackupService{}
	result, err := service.PolicyList(pageNum, pageSize, database.BackupPolicyFilter{
		InstanceId: request.InstanceId, Enabled: request.Enabled,
	})
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// PolicyAddHandler 新增备份策略
func (c *DbBackupController) PolicyAddHandler(ctx *gin.Context) {
	request := api.BackupPolicyRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：实例、间隔与保留天数不能为空")
		return
	}
	policy := buildPolicy(&request, c.GetUserId(ctx))
	service := database.BackupService{}
	if err := service.PolicyAdd(policy); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// PolicyEditHandler 编辑备份策略
func (c *DbBackupController) PolicyEditHandler(ctx *gin.Context) {
	request := api.BackupPolicyRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少策略ID")
		return
	}
	policy := buildPolicy(&request, c.GetUserId(ctx))
	policy.ID = request.Id
	service := database.BackupService{}
	if err := service.PolicyEdit(policy); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// PolicyDeleteHandler 删除备份策略
func (c *DbBackupController) PolicyDeleteHandler(ctx *gin.Context) {
	request := api.BackupPolicyIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少策略ID")
		return
	}
	service := database.BackupService{}
	if err := service.PolicyDelete(request.Id); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// PolicyToggleHandler 启停备份策略
func (c *DbBackupController) PolicyToggleHandler(ctx *gin.Context) {
	request := api.BackupPolicyIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少策略ID")
		return
	}
	service := database.BackupService{}
	if err := service.PolicyToggle(request.Id, request.Enabled); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// RunHandler 立即执行备份
func (c *DbBackupController) RunHandler(ctx *gin.Context) {
	request := api.BackupRunRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少实例ID")
		return
	}
	service := database.BackupService{}
	if err := service.RunBackup(request.InstanceId, c.GetUserId(ctx)); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// RecordPageHandler 分页查询备份记录
func (c *DbBackupController) RecordPageHandler(ctx *gin.Context) {
	request := api.BackupRecordPageRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	pageNum, pageSize := normalizePage(request.PageNum, request.PageSize)
	service := database.BackupService{}
	result, err := service.RecordList(pageNum, pageSize, request.InstanceId)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// RecordDeleteHandler 删除备份记录及文件
func (c *DbBackupController) RecordDeleteHandler(ctx *gin.Context) {
	request := api.BackupRecordIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少记录ID")
		return
	}
	service := database.BackupService{}
	if err := service.RecordDelete(request.Id); err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.JustSuccess(ctx)
}

// RestorePreviewHandler 恢复预览（不执行恢复）
func (c *DbBackupController) RestorePreviewHandler(ctx *gin.Context) {
	request := api.BackupRecordIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少记录ID")
		return
	}
	service := database.BackupService{}
	content, err := service.RestorePreview(request.Id)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, gin.H{"content": content})
}

// DownloadHandler 下载备份文件
func (c *DbBackupController) DownloadHandler(ctx *gin.Context) {
	request := api.BackupRecordIdRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil || request.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少记录ID")
		return
	}
	service := database.BackupService{}
	path, name, err := service.RecordPath(request.Id)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.Header("Content-Type", "application/gzip")
	ctx.Header("Content-Disposition", "attachment; filename="+filepath.Base(name))
	ctx.File(path)
}

func buildPolicy(request *api.BackupPolicyRequest, userId string) *models.OpsDbBackupPolicy {
	return &models.OpsDbBackupPolicy{
		InstanceId: request.InstanceId, IntervalSec: request.IntervalSec,
		RetainDays: request.RetainDays, Enabled: request.Enabled,
		Base: models.Base{Remark: request.Remark, CreateBy: userId, UpdateBy: userId},
	}
}

// DbMonitorController 数据库监控面板
type DbMonitorController struct {
	controllers.BaseController
}

// CurrentHandler 查询各实例最新指标
func (c *DbMonitorController) CurrentHandler(ctx *gin.Context) {
	request := api.MetricCurrentRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	service := database.NewDbMonitorService()
	metrics, err := service.Current(request.InstanceId)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, metrics)
}

// HistoryHandler 查询指标历史趋势
func (c *DbMonitorController) HistoryHandler(ctx *gin.Context) {
	request := api.MetricHistoryRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		c.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}
	filter := database.MetricFilter{InstanceId: request.InstanceId, Limit: request.Limit}
	if request.StartAt > 0 {
		filter.StartAt = time.Unix(request.StartAt, 0)
	}
	if request.EndAt > 0 {
		filter.EndAt = time.Unix(request.EndAt, 0)
	}
	service := database.NewDbMonitorService()
	metrics, err := service.History(filter)
	if err != nil {
		c.Failure(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	c.Success(ctx, metrics)
}
