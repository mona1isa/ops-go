package ticket

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"unicode/utf8"

	api "github.com/zhany/ops-go/controllers/ticket/api"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// TicketTypeService 工单类型管理
type TicketTypeService struct{}

// typeCodePattern 自定义类型编码：小写字母开头，字母数字下划线，长度 2~32
var typeCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)

// ValidTypeCode 校验工单类型编码格式
func ValidTypeCode(code string) bool {
	return typeCodePattern.MatchString(code)
}

// Page 分页查询工单类型
func (s *TicketTypeService) Page(pageNum, pageSize int, keyword, enabled string) (models.PageResult[api.TicketTypeRow], error) {
	if enabled != "" && !IsEnabledFlag(enabled) {
		return models.PageResult[api.TicketTypeRow]{}, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	pageNum, pageSize = NormalizePage(pageNum, pageSize)
	kw := strings.ToLower(strings.TrimSpace(keyword))
	result, err := models.Paginate[models.OpsTicketType](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if enabled != "" {
			db = db.Where("enabled = ?", enabled)
		}
		if kw != "" {
			db = db.Where("(LOWER(name) LIKE ? OR LOWER(code) LIKE ?)", "%"+kw+"%", "%"+kw+"%")
		}
		return db.Order("sort asc, id asc")
	})
	if err != nil {
		log.Println("查询工单类型失败：", err)
		return models.PageResult[api.TicketTypeRow]{}, errors.New("查询工单类型失败")
	}
	flowNames, err := loadFlowNames(collectTypeFlowIds(result.Data))
	if err != nil {
		log.Println("查询工单类型关联流程失败：", err)
		return models.PageResult[api.TicketTypeRow]{}, errors.New("查询工单类型失败")
	}
	out := models.PageResult[api.TicketTypeRow]{}
	out.PageNum = result.PageNum
	out.PageSize = result.PageSize
	out.Total = result.Total
	out.TotalPage = result.TotalPage
	out.Data = make([]api.TicketTypeRow, 0, len(result.Data))
	for i := range result.Data {
		out.Data = append(out.Data, toTypeRow(&result.Data[i], flowNames))
	}
	return out, nil
}

// Add 新增工单类型
func (s *TicketTypeService) Add(req *api.TicketTypeRequest) (int, error) {
	row, err := normalizeTypeRequest(req, nil)
	if err != nil {
		return 0, err
	}
	var codeCount int64
	if err := models.DB.Model(&models.OpsTicketType{}).Where("code = ?", row.Code).Count(&codeCount).Error; err != nil {
		return 0, errors.New("检查类型编码失败")
	}
	if codeCount > 0 {
		return 0, badRequest("类型编码已存在")
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsTicketType{}).Where("name = ? AND del_flag = ?", row.Name, "0").Count(&nameCount).Error; err != nil {
		return 0, errors.New("检查类型名称失败")
	}
	if nameCount > 0 {
		return 0, badRequest("类型名称已存在")
	}
	row.DelFlag = "0"
	if err := models.DB.Create(row).Error; err != nil {
		log.Println("新增工单类型失败：", err)
		return 0, errors.New("新增工单类型失败")
	}
	return row.ID, nil
}

// Edit 编辑工单类型（内置类型 code 不可改）
func (s *TicketTypeService) Edit(req *api.TicketTypeRequest) error {
	if req.Id <= 0 {
		return badRequest("参数不合法：缺少类型ID")
	}
	var existing models.OpsTicketType
	if err := models.DB.Where("id = ? AND del_flag = ?", req.Id, "0").First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("工单类型不存在")
		}
		return errors.New("查询工单类型失败")
	}
	row, err := normalizeTypeRequest(req, &existing)
	if err != nil {
		return err
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsTicketType{}).Where("name = ? AND del_flag = ? AND id <> ?", row.Name, "0", req.Id).Count(&nameCount).Error; err != nil {
		return errors.New("检查类型名称失败")
	}
	if nameCount > 0 {
		return badRequest("类型名称已存在")
	}
	updates := map[string]any{
		"code":               row.Code,
		"name":               row.Name,
		"description":        row.Description,
		"icon":               row.Icon,
		"need_execute":       row.NeedExecute,
		"allow_self_approve": row.AllowSelfApprove,
		"executor":           row.Executor,
		"exec_config":        row.ExecConfig,
		"sla_hours":          row.SlaHours,
		"flow_id":            row.FlowId,
		"sort":               row.Sort,
		"enabled":            row.Enabled,
		"remark":             row.Remark,
	}
	if err := models.DB.Model(&models.OpsTicketType{}).Where("id = ? AND del_flag = ?", req.Id, "0").Updates(updates).Error; err != nil {
		log.Println("编辑工单类型失败：", err)
		return errors.New("编辑工单类型失败")
	}
	return nil
}

// Delete 删除工单类型（内置类型、已被工单引用的类型不可删）
func (s *TicketTypeService) Delete(id int) error {
	if id <= 0 {
		return badRequest("参数不合法：缺少类型ID")
	}
	var existing models.OpsTicketType
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("工单类型不存在")
		}
		return errors.New("查询工单类型失败")
	}
	if existing.Builtin == "1" {
		return badRequest("内置工单类型不可删除")
	}
	var ticketCount int64
	if err := models.DB.Model(&models.OpsTicket{}).Where("type_id = ? AND del_flag = ?", id, "0").Count(&ticketCount).Error; err != nil {
		return errors.New("检查类型引用失败")
	}
	if ticketCount > 0 {
		return badRequest("该类型下已有工单，不可删除，可停用")
	}
	if err := models.DB.Model(&models.OpsTicketType{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		log.Println("删除工单类型失败：", err)
		return errors.New("删除工单类型失败")
	}
	return nil
}

// Toggle 启停工单类型
func (s *TicketTypeService) Toggle(id int, enabled string) error {
	if id <= 0 {
		return badRequest("参数不合法：缺少类型ID")
	}
	if !IsEnabledFlag(enabled) {
		return badRequest("enabled 仅支持 '1' 或 '0'")
	}
	var existing models.OpsTicketType
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("工单类型不存在")
		}
		return errors.New("查询工单类型失败")
	}
	if err := models.DB.Model(&models.OpsTicketType{}).Where("id = ?", id).
		Update("enabled", enabled).Error; err != nil {
		log.Println("启停工单类型失败：", err)
		return errors.New("启停工单类型失败")
	}
	return nil
}

// Options 启用中的工单类型下拉列表（按 sort,id 升序）
func (s *TicketTypeService) Options() ([]api.TicketTypeOption, error) {
	var types []models.OpsTicketType
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").
		Order("sort asc, id asc").Find(&types).Error; err != nil {
		log.Println("查询工单类型下拉失败：", err)
		return nil, errors.New("查询工单类型下拉失败")
	}
	flowNames, err := loadFlowNames(collectTypeFlowIds(types))
	if err != nil {
		log.Println("查询工单类型下拉关联流程失败：", err)
		return nil, errors.New("查询工单类型下拉失败")
	}
	out := make([]api.TicketTypeOption, 0, len(types))
	for i := range types {
		t := &types[i]
		out = append(out, api.TicketTypeOption{
			Id:               t.ID,
			Code:             t.Code,
			Name:             t.Name,
			NeedExecute:      t.NeedExecute,
			AllowSelfApprove: t.AllowSelfApprove,
			SlaHours:         t.SlaHours,
			FlowId:           t.FlowId,
			FlowName:         flowNames[t.FlowId],
		})
	}
	return out, nil
}

// normalizeTypeRequest 校验并归一化类型入参；existing 非空表示编辑
func normalizeTypeRequest(req *api.TicketTypeRequest, existing *models.OpsTicketType) (*models.OpsTicketType, error) {
	row := &models.OpsTicketType{
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Icon:        strings.TrimSpace(req.Icon),
		Executor:    strings.TrimSpace(req.Executor),
		ExecConfig:  strings.TrimSpace(req.ExecConfig),
		SlaHours:    req.SlaHours,
		FlowId:      req.FlowId,
		Sort:        req.Sort,
	}
	row.Remark = strings.TrimSpace(req.Remark)
	// 编辑时未传或传空备注不覆盖已有备注，避免前端回填缺失时误清空
	if existing != nil && row.Remark == "" {
		row.Remark = existing.Remark
	}
	if row.Name == "" {
		return nil, badRequest("类型名称不能为空")
	}
	if utf8.RuneCountInString(row.Name) > 64 {
		return nil, badRequest("类型名称不能超过 64 个字符")
	}
	if utf8.RuneCountInString(row.Description) > 500 {
		return nil, badRequest("类型说明不能超过 500 个字符")
	}
	if utf8.RuneCountInString(row.Icon) > 64 {
		return nil, badRequest("图标不能超过 64 个字符")
	}
	if utf8.RuneCountInString(row.Remark) > 500 {
		return nil, badRequest("备注不能超过 500 个字符")
	}

	code := strings.TrimSpace(req.Code)
	// 类型编码创建后不可修改（内置与自定义类型一致，按设计 4.2）
	if existing != nil {
		if code != "" && code != existing.Code {
			return nil, badRequest("类型编码创建后不可修改")
		}
		code = existing.Code
	}
	if code == "" {
		return nil, badRequest("类型编码不能为空")
	}
	if !ValidTypeCode(code) {
		return nil, badRequest("类型编码格式不合法：需小写字母开头，仅含小写字母、数字、下划线，长度 2~32")
	}
	row.Code = code

	// 标志列：新增缺省用默认值；编辑缺省保留原值
	needExecute := strings.TrimSpace(req.NeedExecute)
	allowSelfApprove := strings.TrimSpace(req.AllowSelfApprove)
	enabled := strings.TrimSpace(req.Enabled)
	executor := row.Executor
	if existing == nil {
		if needExecute == "" {
			needExecute = "1"
		}
		if allowSelfApprove == "" {
			allowSelfApprove = "0"
		}
		if enabled == "" {
			enabled = "1"
		}
		if executor == "" {
			executor = ExecutorNone
		}
		if row.Sort <= 0 {
			row.Sort = 1
		}
	} else {
		if needExecute == "" {
			needExecute = existing.NeedExecute
		}
		if allowSelfApprove == "" {
			allowSelfApprove = existing.AllowSelfApprove
		}
		if enabled == "" {
			enabled = existing.Enabled
		}
		if executor == "" {
			executor = existing.Executor
		}
	}
	if !IsEnabledFlag(needExecute) {
		return nil, badRequest("needExecute 仅支持 '1' 或 '0'")
	}
	if !IsEnabledFlag(allowSelfApprove) {
		return nil, badRequest("allowSelfApprove 仅支持 '1' 或 '0'")
	}
	if !IsEnabledFlag(enabled) {
		return nil, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	if !IsExecutor(executor) {
		return nil, badRequest("执行器不合法，可选值：none/instance_auth/task/sql/cert_deploy")
	}
	row.NeedExecute = needExecute
	row.AllowSelfApprove = allowSelfApprove
	row.Enabled = enabled
	row.Executor = executor

	if row.ExecConfig != "" && !isJSONObject(row.ExecConfig) {
		return nil, badRequest("执行器参数必须是合法的 JSON 对象")
	}
	if row.SlaHours < 0 {
		return nil, badRequest("SLA 时长不能为负数")
	}
	if row.SlaHours > MaxSlaHours {
		return nil, badRequest(fmt.Sprintf("SLA 时长不能超过 %d 小时", MaxSlaHours))
	}
	if row.Sort < 0 {
		return nil, badRequest("排序不能为负数")
	}
	if row.FlowId <= 0 {
		return nil, badRequest("请选择审批流程")
	}
	var flowCount int64
	if err := models.DB.Model(&models.OpsTicketFlow{}).Where("id = ? AND del_flag = ?", row.FlowId, "0").Count(&flowCount).Error; err != nil {
		return nil, errors.New("检查审批流程失败")
	}
	if flowCount == 0 {
		return nil, badRequest("审批流程不存在")
	}
	return row, nil
}

// isJSONObject 是否合法 JSON 对象字符串
func isJSONObject(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || !strings.HasPrefix(trimmed, "{") {
		return false
	}
	var obj map[string]any
	return json.Unmarshal([]byte(trimmed), &obj) == nil
}

func collectTypeFlowIds(types []models.OpsTicketType) []int {
	ids := make([]int, 0)
	for i := range types {
		if types[i].FlowId > 0 {
			ids = append(ids, types[i].FlowId)
		}
	}
	return ids
}

// loadFlowNames 查询未删除流程的 id→name 映射
func loadFlowNames(flowIds []int) (map[int]string, error) {
	out := map[int]string{}
	if len(flowIds) == 0 {
		return out, nil
	}
	var flows []models.OpsTicketFlow
	if err := models.DB.Where("id IN ? AND del_flag = ?", flowIds, "0").Find(&flows).Error; err != nil {
		return out, err
	}
	for i := range flows {
		out[flows[i].ID] = flows[i].Name
	}
	return out, nil
}

func toTypeRow(t *models.OpsTicketType, flowNames map[int]string) api.TicketTypeRow {
	return api.TicketTypeRow{
		Id:               t.ID,
		Code:             t.Code,
		Name:             t.Name,
		Description:      t.Description,
		Icon:             t.Icon,
		NeedExecute:      t.NeedExecute,
		AllowSelfApprove: t.AllowSelfApprove,
		Executor:         t.Executor,
		ExecConfig:       t.ExecConfig,
		SlaHours:         t.SlaHours,
		FlowId:           t.FlowId,
		FlowName:         flowNames[t.FlowId],
		Sort:             t.Sort,
		Enabled:          t.Enabled,
		Builtin:          t.Builtin,
		Remark:           t.Remark,
		CreatedAt:        t.CreatedAt,
		UpdatedAt:        t.UpdatedAt,
	}
}

// ---- 启动种子：内置流程/类型 + 依赖 Base.created_at 的索引 ----

// InitTicketBaseData 启动时幂等写入默认审批流程与 4 个内置工单类型，并补齐复合索引。
// 必须在 main.go 中 SyncRolePolicies 之前调用（与菜单种子一起）。
func InitTicketBaseData() {
	if models.DB == nil {
		log.Println("跳过工单基础数据初始化：数据库未就绪")
		return
	}
	if err := ensureTicketIndexes(); err != nil {
		log.Println("补齐工单模块索引失败：", err)
	}
	flowId, err := ensureDefaultTicketFlow()
	if err != nil {
		log.Println("初始化默认审批流程失败：", err)
		return
	}
	if err := ensureBuiltinTicketTypes(flowId); err != nil {
		log.Println("初始化内置工单类型失败：", err)
	}
}

// ensureTicketIndexes 补齐包含 Base.created_at 的索引。
// GORM 不支持给嵌入的 Base 字段打索引标签，这里通过 Migrator 检查列集合 + 可移植 SQL 创建/重建。
// 线上存量库可能已存在同名但只有单列的旧索引（idx_record_ticket / idx_comment_ticket），
// 检测到列集合不一致时先删旧索引再建复合索引，保持 "idx_record_ticket(ticket_id, created_at)"
// 与 "idx_comment_ticket(ticket_id, created_at)" 的最终形态；重复启动幂等。
func ensureTicketIndexes() error {
	defs := []struct {
		model   any
		name    string
		table   string
		columns []string
	}{
		{&models.OpsTicket{}, "idx_ticket_created", models.TableOpsTicket, []string{"created_at"}},
		{&models.OpsTicketRecord{}, "idx_record_ticket", models.TableOpsTicketRecord, []string{"ticket_id", "created_at"}},
		{&models.OpsTicketComment{}, "idx_comment_ticket", models.TableOpsTicketComment, []string{"ticket_id", "created_at"}},
	}
	for _, d := range defs {
		if err := ensureIndexColumns(d.model, d.table, d.name, d.columns); err != nil {
			return fmt.Errorf("%s: %w", d.name, err)
		}
	}
	return nil
}

// ensureIndexColumns 确保索引存在且列集合与期望一致（名称、表名、列名均为代码内字面量）。
func ensureIndexColumns(model any, table, name string, want []string) error {
	indexes, err := models.DB.Migrator().GetIndexes(model)
	if err != nil {
		return err
	}
	exists := false
	for _, idx := range indexes {
		if !strings.EqualFold(idx.Name(), name) {
			continue
		}
		exists = true
		if sameColumnSet(idx.Columns(), want) {
			return nil
		}
		break
	}
	if exists {
		if err := models.DB.Migrator().DropIndex(model, name); err != nil {
			return err
		}
	}
	stmt := fmt.Sprintf("CREATE INDEX %s ON %s (%s)", name, table, strings.Join(want, ", "))
	return models.DB.Exec(stmt).Error
}

// sameColumnSet 忽略列顺序比较列集合（PostgreSQL 的 pg_index 查询不保证返回索引列顺序），
// 避免已正确的复合索引在每次启动时被误判为不一致而反复重建。
func sameColumnSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	wanted := make(map[string]bool, len(want))
	for _, c := range want {
		wanted[strings.ToLower(c)] = true
	}
	for _, c := range got {
		if !wanted[strings.ToLower(c)] {
			return false
		}
	}
	return true
}

// ensureDefaultTicketFlow 创建或复用流程「默认一级审批」，并保证其至少有节点 1「管理员审批」。
func ensureDefaultTicketFlow() (int, error) {
	const flowName = "默认一级审批"
	var flow models.OpsTicketFlow
	err := models.DB.Where("name = ? AND del_flag = ?", flowName, "0").First(&flow).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		flow = models.OpsTicketFlow{Name: flowName, Description: "系统内置默认审批流程", Enabled: "1"}
		flow.DelFlag = "0"
		if createErr := models.DB.Create(&flow).Error; createErr != nil {
			return 0, createErr
		}
	}
	var nodeCount int64
	if err := models.DB.Model(&models.OpsTicketFlowNode{}).
		Where("flow_id = ? AND del_flag = ?", flow.ID, "0").Count(&nodeCount).Error; err != nil {
		return 0, err
	}
	if nodeCount == 0 {
		node := models.OpsTicketFlowNode{
			FlowId:       flow.ID,
			Seq:          1,
			Name:         "管理员审批",
			ApproverType: ApproverTypeRole,
			ApproverIds:  CanonicalIDs([]int{models.AdminUserId}),
			ApproveMode:  ApproveModeAny,
		}
		node.DelFlag = "0"
		if createErr := models.DB.Create(&node).Error; createErr != nil {
			return 0, createErr
		}
	}
	return flow.ID, nil
}

// ensureBuiltinTicketTypes 按 code 幂等写入 4 个内置类型（已存在不覆盖管理员修改过的字段）。
func ensureBuiltinTicketTypes(defaultFlowId int) error {
	builtins := []struct {
		Code     string
		Name     string
		SlaHours int
		Sort     int
	}{
		{"permission", "权限申请", 24, 1},
		{"resource", "资源申请", 48, 2},
		{"incident", "故障处理", 8, 3},
		{"change", "变更申请", 24, 4},
	}
	for _, b := range builtins {
		var existing models.OpsTicketType
		err := models.DB.Where("code = ?", b.Code).First(&existing).Error
		if err == nil {
			updates := map[string]any{}
			if existing.DelFlag == "1" {
				updates["del_flag"] = "0"
			}
			if existing.FlowId == 0 && defaultFlowId > 0 {
				updates["flow_id"] = defaultFlowId
			}
			if len(updates) > 0 {
				if updateErr := models.DB.Model(&models.OpsTicketType{}).Where("id = ?", existing.ID).Updates(updates).Error; updateErr != nil {
					return updateErr
				}
			}
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		t := models.OpsTicketType{
			Code:             b.Code,
			Name:             b.Name,
			NeedExecute:      "1",
			AllowSelfApprove: "0",
			Executor:         ExecutorNone,
			SlaHours:         b.SlaHours,
			FlowId:           defaultFlowId,
			Sort:             b.Sort,
			Enabled:          "1",
			Builtin:          "1",
		}
		t.DelFlag = "0"
		if createErr := models.DB.Create(&t).Error; createErr != nil {
			return createErr
		}
	}
	return nil
}
