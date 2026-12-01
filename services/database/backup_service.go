package database

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

const (
	defaultBackupDir     = "backups/database"
	defaultBackupInterval = 3600
	defaultRetainDays     = 7
	backupFileHeader     = "-- ops-go logical backup\n"
)

// BackupService 数据库备份服务
type BackupService struct{}

// BackupPolicyFilter 备份策略查询条件
type BackupPolicyFilter struct {
	InstanceId int
	Enabled    string
}

// PolicyList 分页查询备份策略
func (s *BackupService) PolicyList(pageNum, pageSize int, filter BackupPolicyFilter) (models.PageResult[models.OpsDbBackupPolicy], error) {
	result, err := models.Paginate[models.OpsDbBackupPolicy](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if filter.InstanceId > 0 {
			db = db.Where("instance_id = ?", filter.InstanceId)
		}
		if filter.Enabled == "0" || filter.Enabled == "1" {
			db = db.Where("enabled = ?", filter.Enabled)
		}
		return db.Order("id desc")
	})
	if err != nil {
		log.Println("查询备份策略失败：", err)
		return result, errors.New("查询备份策略失败")
	}
	return result, nil
}

// PolicyAdd 新增备份策略
func (s *BackupService) PolicyAdd(policy *models.OpsDbBackupPolicy) error {
	if err := validatePolicy(policy); err != nil {
		return err
	}
	var count int64
	if err := models.DB.Model(&models.OpsDbBackupPolicy{}).Where("instance_id = ? AND del_flag = ?", policy.InstanceId, "0").Count(&count).Error; err != nil {
		return errors.New("检查备份策略失败")
	}
	if count > 0 {
		return errors.New("该数据库实例已配置备份策略")
	}
	if err := models.DB.Create(policy).Error; err != nil {
		log.Println("新增备份策略失败：", err)
		return errors.New("新增备份策略失败")
	}
	return nil
}

// PolicyEdit 编辑备份策略
func (s *BackupService) PolicyEdit(policy *models.OpsDbBackupPolicy) error {
	var existing models.OpsDbBackupPolicy
	if err := models.DB.Where("id = ? AND del_flag = ?", policy.ID, "0").First(&existing).Error; err != nil {
		return errors.New("备份策略不存在")
	}
	if err := validatePolicy(policy); err != nil {
		return err
	}
	policy.CreateBy = existing.CreateBy
	if err := models.DB.Model(&existing).Updates(map[string]interface{}{
		"instance_id": policy.InstanceId,
		"interval_sec": policy.IntervalSec,
		"retain_days": policy.RetainDays,
		"enabled":     policy.Enabled,
		"remark":      policy.Remark,
		"update_by":   policy.UpdateBy,
		"updated_at":  time.Now(),
	}).Error; err != nil {
		log.Println("编辑备份策略失败：", err)
		return errors.New("编辑备份策略失败")
	}
	return nil
}

// PolicyDelete 软删除备份策略
func (s *BackupService) PolicyDelete(id int) error {
	if err := models.DB.Model(&models.OpsDbBackupPolicy{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		return errors.New("删除备份策略失败")
	}
	return nil
}

// PolicyToggle 启停备份策略
func (s *BackupService) PolicyToggle(id int, enabled string) error {
	if enabled != "0" && enabled != "1" {
		return errors.New("启用状态非法")
	}
	if err := models.DB.Model(&models.OpsDbBackupPolicy{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("enabled", enabled).Error; err != nil {
		return errors.New("更新备份策略状态失败")
	}
	return nil
}

// RecordList 分页查询备份记录
func (s *BackupService) RecordList(pageNum, pageSize, instanceId int) (models.PageResult[models.OpsDbBackupRecord], error) {
	result, err := models.Paginate[models.OpsDbBackupRecord](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if instanceId > 0 {
			db = db.Where("instance_id = ?", instanceId)
		}
		return db.Order("id desc")
	})
	if err != nil {
		log.Println("查询备份记录失败：", err)
		return result, errors.New("查询备份记录失败")
	}
	return result, nil
}

// RecordDelete 删除备份记录及其文件
func (s *BackupService) RecordDelete(id int) error {
	var record models.OpsDbBackupRecord
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&record).Error; err != nil {
		return errors.New("备份记录不存在")
	}
	if err := os.Remove(record.FilePath); err != nil && !os.IsNotExist(err) {
		log.Printf("删除备份文件失败 path=%s: %v", record.FilePath, err)
	}
	if err := models.DB.Model(&record).Update("del_flag", "1").Error; err != nil {
		return errors.New("删除备份记录失败")
	}
	return nil
}

// RecordPath 根据 ID 返回备份文件路径（供下载前校验）
func (s *BackupService) RecordPath(id int) (string, string, error) {
	var record models.OpsDbBackupRecord
	if err := models.DB.Where("id = ? AND del_flag = ? AND status = ?", id, "0", models.DbBackupSuccess).First(&record).Error; err != nil {
		return "", "", errors.New("备份记录不存在或备份未完成")
	}
	// 路径必须落在备份目录内，防止路径穿越
	absRoot, _ := filepath.Abs(backupDir())
	absFile, err := filepath.Abs(record.FilePath)
	if err != nil || !strings.HasPrefix(absFile, absRoot+string(os.PathSeparator)) {
		return "", "", errors.New("备份文件路径非法")
	}
	return absFile, record.FileName, nil
}

// RunBackup 立即执行一次备份（手动或定时任务调用）
func (s *BackupService) RunBackup(instanceId int, operator string) error {
	var inst models.OpsDbInstance
	if err := models.DB.Where("id = ? AND del_flag = ?", instanceId, "0").First(&inst).Error; err != nil {
		return errors.New("数据库实例不存在")
	}
	start := time.Now()
	record := &models.OpsDbBackupRecord{
		InstanceId: inst.ID, InstanceName: inst.Name, DbType: inst.Type,
		Status: models.DbBackupRunning, Operator: operator,
	}
	if err := models.DB.Create(record).Error; err != nil {
		return errors.New("创建备份记录失败")
	}

	fileName := backupFileName(inst.ID, inst.Type, start)
	filePath := filepath.Join(backupDir(), fileName)
	data, err := s.exportData(&inst)
	if err == nil {
		err = writeGzipFile(filePath, data)
	}
	record.DurationMs = time.Since(start).Milliseconds()
	if err != nil {
		record.Status = models.DbBackupFailed
		record.ErrorMessage = truncateDBText(err.Error(), 500)
	} else {
		record.Status = models.DbBackupSuccess
		record.FileName = fileName
		record.FilePath = filePath
		if info, statErr := os.Stat(filePath); statErr == nil {
			record.SizeBytes = info.Size()
		}
	}
	if updateErr := models.DB.Model(record).Updates(map[string]interface{}{
		"file_name": record.FileName, "file_path": record.FilePath, "size_bytes": record.SizeBytes,
		"status": record.Status, "duration_ms": record.DurationMs, "error_message": record.ErrorMessage,
	}).Error; updateErr != nil {
		log.Printf("更新备份记录失败 id=%d: %v", record.ID, updateErr)
	}
	if policyErr := models.DB.Model(&models.OpsDbBackupPolicy{}).Where("instance_id = ? AND del_flag = ?", instanceId, "0").
		Update("last_run_at", start.Unix()).Error; policyErr != nil {
		log.Printf("更新备份策略上次执行时间失败 instance=%d: %v", instanceId, policyErr)
	}
	return err
}

// RestorePreview 恢复预览：读取备份文件头部内容，仅展示，不执行任何恢复。
func (s *BackupService) RestorePreview(id int) (string, error) {
	path, _, err := s.RecordPath(id)
	if err != nil {
		return "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", errors.New("打开备份文件失败")
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return "", errors.New("备份文件格式错误")
	}
	defer reader.Close()
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(reader); err != nil {
		return "", errors.New("读取备份文件失败")
	}
	content := buf.String()
	if len(content) > 4000 {
		content = content[:4000] + "\n…（仅展示前 4000 字符）"
	}
	return content, nil
}

// CleanExpired 清理超过保留天数的备份记录与文件
func (s *BackupService) CleanExpired() {
	var policies []models.OpsDbBackupPolicy
	if err := models.DB.Where("del_flag = ? AND retain_days > ?", "0", 0).Find(&policies).Error; err != nil {
		return
	}
	retainDays := map[int]int{}
	for i := range policies {
		retainDays[policies[i].InstanceId] = policies[i].RetainDays
	}
	var records []models.OpsDbBackupRecord
	if err := models.DB.Where("del_flag = ? AND status = ?", "0", models.DbBackupSuccess).Find(&records).Error; err != nil {
		return
	}
	for i := range records {
		days := retainDays[records[i].InstanceId]
		if days <= 0 {
			days = defaultRetainDays
		}
		recordCutoff := time.Now().AddDate(0, 0, -days)
		if records[i].CreatedAt.Before(recordCutoff) {
			if err := os.Remove(records[i].FilePath); err != nil && !os.IsNotExist(err) {
				log.Printf("清理过期备份文件失败 path=%s: %v", records[i].FilePath, err)
			}
			models.DB.Model(&records[i]).Update("del_flag", "1")
		}
	}
}

// StartScheduler 后台定时执行备份与过期清理
func (s *BackupService) StartScheduler() {
	interval := time.Duration(backupIntervalSec()) * time.Second
	log.Printf("数据库备份调度服务已启动，检查间隔 %v", interval)
	time.Sleep(5 * time.Second)
	s.tick()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		s.tick()
	}
}

func (s *BackupService) tick() {
	var policies []models.OpsDbBackupPolicy
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").Find(&policies).Error; err != nil {
		log.Println("数据库备份调度：查询策略失败", err)
		return
	}
	now := time.Now().Unix()
	for i := range policies {
		p := &policies[i]
		if p.IntervalSec <= 0 {
			continue
		}
		if p.LastRunAt > 0 && now-p.LastRunAt < int64(p.IntervalSec) {
			continue
		}
		if err := s.RunBackup(p.InstanceId, "scheduler"); err != nil {
			log.Printf("数据库备份调度：实例 %d 备份失败: %v", p.InstanceId, err)
		}
	}
	s.CleanExpired()
}

// exportData 按实例类型导出逻辑备份内容
func (s *BackupService) exportData(inst *models.OpsDbInstance) ([]byte, error) {
	if inst.Type == models.DbTypeRedis {
		return s.exportRedis(inst)
	}
	driver, dsn, err := BuildDSN(inst)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	var buf bytes.Buffer
	buf.WriteString(backupFileHeader)
	buf.WriteString("-- type: " + inst.Type + "\n")
	buf.WriteString("-- exported_at: " + time.Now().Format(time.RFC3339) + "\n\n")

	tables, err := listTables(ctx, db, inst.Type, inst.Database)
	if err != nil {
		return nil, err
	}
	sort.Strings(tables)
	for _, table := range tables {
		if err := exportTable(ctx, &buf, db, inst.Type, table); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func listTables(ctx context.Context, db *sql.DB, dbType, database string) ([]string, error) {
	var query string
	switch dbType {
	case models.DbTypeMySQL:
		query = "SHOW TABLES"
	case models.DbTypePostgres:
		query = "SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' AND table_type = 'BASE TABLE'"
	default:
		return nil, errors.New("不支持的备份类型")
	}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tables := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

func exportTable(ctx context.Context, buf *bytes.Buffer, db *sql.DB, dbType, table string) error {
	quoted := quoteIdentifier(dbType, table)
	rows, err := db.QueryContext(ctx, "SELECT * FROM "+quoted)
	if err != nil {
		return fmt.Errorf("读取表 %s 失败: %w", table, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	buf.WriteString("-- TABLE: " + table + "\n")
	for rows.Next() {
		values := make([]interface{}, len(columns))
		holders := make([]interface{}, len(columns))
		for i := range values {
			holders[i] = &values[i]
		}
		if err := rows.Scan(holders...); err != nil {
			return err
		}
		literals := make([]string, len(columns))
		for i, value := range values {
			literals[i] = sqlLiteral(value)
		}
		buf.WriteString("INSERT INTO " + quoted + " (" + strings.Join(columns, ",") + ") VALUES (" + strings.Join(literals, ",") + ");\n")
	}
	buf.WriteString("\n")
	return rows.Err()
}

// quoteIdentifier 用当前数据库类型的引用符包裹表名（表名来自数据库元数据，非用户输入）
func quoteIdentifier(dbType, table string) string {
	if dbType == models.DbTypePostgres {
		return `"` + strings.ReplaceAll(table, `"`, `""`) + `"`
	}
	return "`" + strings.ReplaceAll(table, "`", "``") + "`"
}

// sqlLiteral 把扫描值转成 SQL 字面量，nil → NULL，数字直出，其余转义为单引号字符串
func sqlLiteral(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return "NULL"
	case []byte:
		return "'" + strings.ReplaceAll(string(v), "'", "''") + "'"
	case string:
		return "'" + strings.ReplaceAll(v, "'", "''") + "'"
	case time.Time:
		return "'" + v.Format("2006-01-02 15:04:05") + "'"
	case bool:
		if v {
			return "1"
		}
		return "0"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (s *BackupService) exportRedis(inst *models.OpsDbInstance) ([]byte, error) {
	password, err := inst.GetPlainPassword()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client := redis.NewClient(&redis.Options{Addr: fmt.Sprintf("%s:%d", inst.Host, defaultPort(inst.Port, models.DbTypeRedis)), Password: password})
	defer client.Close()

	var buf bytes.Buffer
	buf.WriteString(backupFileHeader)
	buf.WriteString("-- type: redis\n")
	buf.WriteString("-- note: RESTORE 命令需在目标实例手动执行\n\n")
	var cursor uint64
	for {
		keys, next, err := client.Scan(ctx, cursor, "*", 500).Result()
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			keyType, err := client.Type(ctx, key).Result()
			if err != nil {
				continue
			}
			ttl, _ := client.TTL(ctx, key).Result()
			dump, err := client.Dump(ctx, key).Result()
			if err != nil {
				continue
			}
			ttlSec := -1
			if ttl > 0 {
				ttlSec = int(ttl.Seconds())
			}
			buf.WriteString(fmt.Sprintf("RESTORE \"%s\" %d %x REPLACE\n", strings.ReplaceAll(key, `"`, `\"`), ttlSec, dump))
			_ = keyType
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return buf.Bytes(), nil
}

// truncateDBText 按字符截断并去除换行，用于错误信息
func truncateDBText(text string, max int) string {
	text = strings.NewReplacer("\n", " ", "\r", " ").Replace(text)
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max])
}

// backupFileName 生成备份文件名（纯函数，便于单测）
func backupFileName(instanceId int, dbType string, at time.Time) string {
	return fmt.Sprintf("db%d_%s_%s.sql.gz", instanceId, dbType, at.Format("20060102_150405"))
}

func writeGzipFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return err
	}
	tmp := path + ".tmp"
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	writer := gzip.NewWriter(file)
	if _, err := writer.Write(data); err != nil {
		writer.Close()
		file.Close()
		os.Remove(tmp)
		return err
	}
	if err := writer.Close(); err != nil {
		file.Close()
		os.Remove(tmp)
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		os.Remove(tmp)
		return err
	}
	if err := file.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func backupDir() string {
	if dir := strings.TrimSpace(os.Getenv("DB_BACKUP_DIR")); dir != "" {
		return dir
	}
	return defaultBackupDir
}

func backupIntervalSec() int {
	if val := strings.TrimSpace(os.Getenv("DB_BACKUP_INTERVAL")); val != "" {
		if n, err := strconv.Atoi(val); err == nil && n >= 60 {
			return n
		}
	}
	return 300
}

func validatePolicy(policy *models.OpsDbBackupPolicy) error {
	if policy.InstanceId <= 0 {
		return errors.New("请选择数据库实例")
	}
	var count int64
	if err := models.DB.Model(&models.OpsDbInstance{}).Where("id = ? AND del_flag = ?", policy.InstanceId, "0").Count(&count).Error; err != nil || count == 0 {
		return errors.New("数据库实例不存在")
	}
	if policy.IntervalSec < 60 || policy.IntervalSec > 86400*30 {
		return errors.New("备份间隔需在 60 到 2592000 秒之间")
	}
	if policy.RetainDays < 1 || policy.RetainDays > 365 {
		return errors.New("保留天数需在 1 到 365 之间")
	}
	if policy.Enabled != "0" && policy.Enabled != "1" {
		policy.Enabled = "1"
	}
	return nil
}
