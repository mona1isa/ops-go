package cmdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// discoverySem 限制同时运行的发现任务数
var discoverySem = make(chan struct{}, 5)

// DiscoveryService 资产发现任务服务
type DiscoveryService struct{}

// DiscoveryConfig 各来源的目标配置
type DiscoveryConfig struct {
	InstanceIds []int         `json:"instanceIds,omitempty"`
	KeyIds      map[int]int   `json:"keyIds,omitempty"` // instanceId -> 指定凭证ID
	IpRanges    []string      `json:"ipRanges,omitempty"`
	Targets     []string      `json:"targets,omitempty"`
	Community   string        `json:"community,omitempty"`
}

// Create 创建发现任务并异步执行，立即返回任务 ID
func (s *DiscoveryService) Create(source, configJSON, userId string, taskId *int) error {
	source = strings.ToLower(strings.TrimSpace(source))
	switch source {
	case models.DiscoverySourceSSH, models.DiscoverySourceNetwork, models.DiscoverySourceSNMP:
	default:
		return errors.New("发现来源仅支持 ssh/network/snmp")
	}
	var config DiscoveryConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return errors.New("目标配置不是合法 JSON")
	}
	if err := validateDiscoveryConfig(source, &config); err != nil {
		return err
	}
	task := &models.OpsAssetDiscoveryTask{
		Source: source, TargetConfig: configJSON, Status: models.DiscoveryStatusRunning,
		StartedAt: time.Now().Unix(),
		Base:      models.Base{CreateBy: userId, UpdateBy: userId},
	}
	if err := models.DB.Create(task).Error; err != nil {
		return errors.New("创建发现任务失败")
	}
	*taskId = task.ID
	go s.run(task, config)
	return nil
}

func validateDiscoveryConfig(source string, config *DiscoveryConfig) error {
	switch source {
	case models.DiscoverySourceSSH:
		if len(config.InstanceIds) == 0 {
			return errors.New("请至少选择一台纳管主机")
		}
	case models.DiscoverySourceNetwork:
		if len(config.IpRanges) == 0 {
			return errors.New("请填写要扫描的 IP 网段")
		}
	case models.DiscoverySourceSNMP:
		if len(config.Targets) == 0 {
			return errors.New("请填写 SNMP 目标")
		}
		if strings.TrimSpace(config.Community) == "" {
			return errors.New("请填写 SNMP community")
		}
	}
	return nil
}

// run 后台执行探测器并落结果
func (s *DiscoveryService) run(task *models.OpsAssetDiscoveryTask, config DiscoveryConfig) {
	discoverySem <- struct{}{}
	defer func() { <-discoverySem }()

	var findings []DiscoveryFinding
	var err error
	switch task.Source {
	case models.DiscoverySourceSSH:
		findings, err = DiscoverSSH(config.InstanceIds, config.KeyIds)
	case models.DiscoverySourceNetwork:
		findings, err = DiscoverNetwork(config.IpRanges)
	case models.DiscoverySourceSNMP:
		findings, err = DiscoverSNMP(config.Targets, config.Community)
	}

	status := models.DiscoveryStatusSuccess
	if err != nil && len(findings) == 0 {
		status = models.DiscoveryStatusFailed
	} else if err != nil {
		status = models.DiscoveryStatusPartial
	}
	errText := ""
	if err != nil {
		errText = truncateDiscoveryText(err.Error(), 1000)
	}

	results := dedupFindings(findings)
	if persistErr := s.persist(task, results); persistErr != nil {
		status = models.DiscoveryStatusFailed
		errText = truncateDiscoveryText(persistErr.Error(), 1000)
	}
	updates := map[string]interface{}{
		"status": status, "found_count": len(results), "error": errText,
		"finished_at": time.Now().Unix(), "updated_at": time.Now(),
	}
	if dbErr := models.DB.Model(task).Updates(updates).Error; dbErr != nil {
		log.Printf("更新发现任务状态失败 task=%d: %v", task.ID, dbErr)
	}
}

// dedupFindings 同一 IP 只保留一条结果，后续标记为 skipped
func dedupFindings(findings []DiscoveryFinding) []DiscoveryFinding {
	seen := map[string]bool{}
	result := make([]DiscoveryFinding, 0, len(findings))
	for _, finding := range findings {
		ip := strings.TrimSpace(finding.Ip)
		if ip == "" || seen[ip] {
			continue
		}
		seen[ip] = true
		result = append(result, finding)
	}
	return result
}

// persist 把发现结果写入预览表，并对照现有资产标注 new/updated
func (s *DiscoveryService) persist(task *models.OpsAssetDiscoveryTask, findings []DiscoveryFinding) error {
	if len(findings) == 0 {
		return nil
	}
	rows := make([]models.OpsAssetDiscoveryResult, 0, len(findings))
	for _, finding := range findings {
		detail, _ := json.Marshal(finding.Detail)
		status := models.DiscoveryResultNew
		var count int64
		if err := models.DB.Model(&models.OpsCmdbAsset{}).
			Where("del_flag = ? AND model_type = ? AND (name = ? OR (ip <> '' AND ip = ?))", "0", finding.ModelType, finding.Name, finding.Ip).
			Count(&count).Error; err == nil && count > 0 {
			status = models.DiscoveryResultUpdated
		}
		rows = append(rows, models.OpsAssetDiscoveryResult{
			TaskId: task.ID, Ip: finding.Ip, ModelType: finding.ModelType, Name: finding.Name,
			Status: status, Detail: truncateDiscoveryText(string(detail), 4000),
			Base: models.Base{CreateBy: task.CreateBy, UpdateBy: task.CreateBy},
		})
	}
	return models.DB.Create(&rows).Error
}

// List 分页查询发现任务
func (s *DiscoveryService) List(pageNum, pageSize int, source, status, keyword string) (models.PageResult[models.OpsAssetDiscoveryTask], error) {
	result, err := models.Paginate[models.OpsAssetDiscoveryTask](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if source != "" {
			db = db.Where("source = ?", strings.ToLower(source))
		}
		if status != "" {
			db = db.Where("status = ?", status)
		}
		if keyword != "" {
			db = db.Where("source like ? OR error like ?", "%"+escapeDiscoveryLike(keyword)+"%", "%"+escapeDiscoveryLike(keyword)+"%")
		}
		return db.Order("id desc")
	})
	if err != nil {
		return result, errors.New("查询发现任务失败")
	}
	// 敏感字段掩码，社区字符串绝不返回前端
	for i := range result.Data {
		result.Data[i].TargetConfig = maskDiscoveryConfig(result.Data[i].TargetConfig)
	}
	return result, nil
}

// Detail 任务详情（含掩码后的配置）
func (s *DiscoveryService) Detail(id int) (*models.OpsAssetDiscoveryTask, error) {
	var task models.OpsAssetDiscoveryTask
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&task).Error; err != nil {
		return nil, errors.New("发现任务不存在")
	}
	task.TargetConfig = maskDiscoveryConfig(task.TargetConfig)
	return &task, nil
}

// ResultList 分页查询任务发现结果
func (s *DiscoveryService) ResultList(taskId, pageNum, pageSize int, status string) (models.PageResult[models.OpsAssetDiscoveryResult], error) {
	result, err := models.Paginate[models.OpsAssetDiscoveryResult](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ? AND task_id = ?", "0", taskId)
		if status != "" {
			db = db.Where("status = ?", status)
		}
		return db.Order("id asc")
	})
	if err != nil {
		return result, errors.New("查询发现结果失败")
	}
	return result, nil
}

// Delete 删除任务及其结果
func (s *DiscoveryService) Delete(id int) error {
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.OpsAssetDiscoveryTask{}).Where("id = ?", id).Update("del_flag", "1").Error; err != nil {
			return err
		}
		return tx.Model(&models.OpsAssetDiscoveryResult{}).Where("task_id = ?", id).Update("del_flag", "1").Error
	}); err != nil {
		log.Printf("删除发现任务失败 task=%d: %v", id, err)
		return errors.New("删除发现任务失败")
	}
	return nil
}

// ImportSelected 把选中的发现结果导入 CMDB（复用资产查重与变更日志）
func (s *DiscoveryService) ImportSelected(taskId int, resultIds []int, userId string) (int, error) {
	if len(resultIds) == 0 {
		return 0, errors.New("请选择要导入的结果")
	}
	var results []models.OpsAssetDiscoveryResult
	if err := models.DB.Where("id IN ? AND task_id = ? AND del_flag = ? AND status <> ?",
		resultIds, taskId, "0", models.DiscoveryResultImported).Find(&results).Error; err != nil {
		return 0, errors.New("查询发现结果失败")
	}
	imported := 0
	for i := range results {
		row := &results[i]
		var count int64
		if err := models.DB.Model(&models.OpsCmdbAsset{}).
			Where("del_flag = ? AND model_type = ? AND (name = ? OR (ip <> '' AND ip = ?))", "0", row.ModelType, row.Name, row.Ip).
			Count(&count).Error; err != nil {
			continue
		}
		if count > 0 {
			continue
		}
		asset := &models.OpsCmdbAsset{
			ModelType: row.ModelType, Name: row.Name, Ip: row.Ip,
			Status: models.CmdbStatusRunning, Attrs: row.Detail,
			Source: "discovery", Base: models.Base{CreateBy: userId, UpdateBy: userId},
		}
		if err := models.DB.Create(asset).Error; err != nil {
			log.Printf("导入发现资产失败 result=%d: %v", row.ID, err)
			continue
		}
		writeChangeLog(asset.ID, "import", fmt.Sprintf("从自动发现导入：%s(%s)", row.Name, row.Ip), userId)
		models.DB.Model(row).Updates(map[string]interface{}{
			"status": models.DiscoveryResultImported, "asset_id": asset.ID, "updated_at": time.Now(),
		})
		imported++
	}
	return imported, nil
}

// maskDiscoveryConfig 把 community/password 字段替换为 ******，避免敏感信息下发前端
func maskDiscoveryConfig(configJSON string) string {
	configJSON = strings.TrimSpace(configJSON)
	if configJSON == "" {
		return configJSON
	}
	var generic map[string]interface{}
	if err := json.Unmarshal([]byte(configJSON), &generic); err != nil {
		return "{}"
	}
	for key := range generic {
		lower := strings.ToLower(key)
		if lower == "community" || lower == "password" || lower == "secret" {
			generic[key] = "******"
		}
	}
	masked, err := json.Marshal(generic)
	if err != nil {
		return "{}"
	}
	return string(masked)
}

func escapeDiscoveryLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

func truncateDiscoveryText(text string, max int) string {
	text = strings.NewReplacer("\n", " ", "\r", " ").Replace(text)
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max])
}

// RecoverOrphanTasks 启动时把上次进程遗留的 running 任务标记为 failed（goroutine 已随进程消失）
func RecoverOrphanTasks() {
	if err := models.DB.Model(&models.OpsAssetDiscoveryTask{}).
		Where("del_flag = ? AND status = ?", "0", models.DiscoveryStatusRunning).
		Updates(map[string]interface{}{
			"status": models.DiscoveryStatusFailed, "error": "服务重启导致任务中断",
			"finished_at": time.Now().Unix(),
		}).Error; err != nil {
		log.Printf("清理孤儿发现任务失败: %v", err)
	}
}
