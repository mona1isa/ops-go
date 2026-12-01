package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/utils"
	"gorm.io/gorm"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/go-sql-driver/mysql"
)

// DbInstanceService 数据库实例管理服务
type DbInstanceService struct{}

// DbInstanceFilter 实例列表查询条件
type DbInstanceFilter struct {
	Name    string
	Type    string
	Enabled string
}

// List 分页查询数据库实例
func (s *DbInstanceService) List(pageNum, pageSize int, filter DbInstanceFilter) (models.PageResult[models.OpsDbInstance], error) {
	result, err := models.Paginate[models.OpsDbInstance](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if filter.Name != "" {
			db = db.Where("name like ?", "%"+EscapeLike(filter.Name)+"%")
		}
		if filter.Type != "" {
			db = db.Where("type = ?", filter.Type)
		}
		if filter.Enabled != "" {
			db = db.Where("enabled = ?", filter.Enabled)
		}
		return db.Order("id desc")
	})
	if err != nil {
		log.Println("查询数据库实例失败：", err)
		return result, errors.New("查询数据库实例失败")
	}
	// Password 字段是 json:"-"，此处再显式清空，杜绝任何序列化泄漏
	for i := range result.Data {
		result.Data[i].Password = ""
	}
	return result, nil
}

// Options 启用中的实例下拉列表（不含密码）
func (s *DbInstanceService) Options() ([]models.OpsDbInstance, error) {
	var instances []models.OpsDbInstance
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").Select(
		"id, name, type, host, port, database_name, username, status, enabled").Find(&instances).Error; err != nil {
		log.Println("查询数据库实例下拉列表失败：", err)
		return nil, errors.New("查询数据库实例下拉列表失败")
	}
	for i := range instances {
		instances[i].Password = ""
	}
	return instances, nil
}

// Add 新增数据库实例
func (s *DbInstanceService) Add(inst *models.OpsDbInstance) error {
	if err := validateInstance(inst); err != nil {
		return err
	}
	var count int64
	if err := models.DB.Model(&models.OpsDbInstance{}).Where("name = ? AND del_flag = ?", inst.Name, "0").Count(&count).Error; err != nil {
		return errors.New("检查实例名称失败")
	}
	if count > 0 {
		return errors.New("数据库实例名称已存在")
	}
	encrypted, err := encryptPassword(inst.Password)
	if err != nil {
		return err
	}
	inst.Password = encrypted
	inst.Status = models.DbStatusUnknown
	if err := models.DB.Create(inst).Error; err != nil {
		log.Println("新增数据库实例失败：", err)
		return errors.New("新增数据库实例失败")
	}
	inst.Password = ""
	return nil
}

// Edit 编辑数据库实例；密码为空或已加密时保留原密文，避免二次加密
func (s *DbInstanceService) Edit(inst *models.OpsDbInstance) error {
	var existing models.OpsDbInstance
	if err := models.DB.Where("id = ? AND del_flag = ?", inst.ID, "0").First(&existing).Error; err != nil {
		return errors.New("数据库实例不存在")
	}
	if err := validateInstance(inst); err != nil {
		return err
	}
	var count int64
	if err := models.DB.Model(&models.OpsDbInstance{}).Where("name = ? AND del_flag = ? AND id <> ?", inst.Name, "0", inst.ID).Count(&count).Error; err != nil {
		return errors.New("检查实例名称失败")
	}
	if count > 0 {
		return errors.New("数据库实例名称已存在")
	}
	inst.CreateBy = existing.CreateBy
	// 前端传空密码 = 不修改；传密文 = 保留；传新明文 = 加密覆盖
	incoming := strings.TrimSpace(inst.Password)
	switch {
	case incoming == "":
		inst.Password = existing.Password
	case IsCiphertext(incoming):
		inst.Password = incoming
	default:
		encrypted, err := encryptPassword(incoming)
		if err != nil {
			return err
		}
		inst.Password = encrypted
	}
	if err := models.DB.Model(&existing).Updates(map[string]interface{}{
		"name":          inst.Name,
		"type":          inst.Type,
		"host":          inst.Host,
		"port":          inst.Port,
		"database_name": inst.Database,
		"username":      inst.Username,
		"password":      inst.Password,
		"options":       inst.Options,
		"enabled":       inst.Enabled,
		"remark":        inst.Remark,
		"update_by":     inst.UpdateBy,
		"updated_at":    time.Now(),
	}).Error; err != nil {
		log.Println("编辑数据库实例失败：", err)
		return errors.New("编辑数据库实例失败")
	}
	return nil
}

// Delete 软删除数据库实例
func (s *DbInstanceService) Delete(id int) error {
	if err := models.DB.Model(&models.OpsDbInstance{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		log.Println("删除数据库实例失败：", err)
		return errors.New("删除数据库实例失败")
	}
	return nil
}

// Toggle 启停数据库实例
func (s *DbInstanceService) Toggle(id int, enabled string) error {
	if enabled != "0" && enabled != "1" {
		return errors.New("启用状态非法")
	}
	if err := models.DB.Model(&models.OpsDbInstance{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("enabled", enabled).Error; err != nil {
		log.Println("更新数据库实例状态失败：", err)
		return errors.New("更新数据库实例状态失败")
	}
	return nil
}

// TestConnection 用短连接测试实例连通性，返回延迟毫秒数并更新实例状态
func (s *DbInstanceService) TestConnection(id int) (int64, error) {
	var inst models.OpsDbInstance
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&inst).Error; err != nil {
		return 0, errors.New("数据库实例不存在")
	}
	driver, dsn, err := BuildDSN(&inst)
	if err != nil {
		return 0, err
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	switch driver {
	case "mysql", "pgx":
		db, err := sql.Open(driver, dsn)
		if err != nil {
			s.markStatus(id, models.DbStatusOffline)
			return 0, fmt.Errorf("打开连接失败: %w", err)
		}
		defer db.Close()
		db.SetMaxOpenConns(1)
		if err := db.PingContext(ctx); err != nil {
			s.markStatus(id, models.DbStatusOffline)
			return 0, fmt.Errorf("连接失败: %w", err)
		}
	case "redis":
		password, err := inst.GetPlainPassword()
		if err != nil {
			return 0, err
		}
		client := redis.NewClient(&redis.Options{
			Addr: dsn, Password: password, DialTimeout: 3 * time.Second, ReadTimeout: 3 * time.Second,
		})
		defer client.Close()
		if err := client.Ping(ctx).Err(); err != nil {
			s.markStatus(id, models.DbStatusOffline)
			return 0, fmt.Errorf("连接失败: %w", err)
		}
	default:
		return 0, errors.New("不支持的数据库类型")
	}
	elapsed := time.Since(start).Milliseconds()
	s.markStatus(id, models.DbStatusOnline)
	return elapsed, nil
}

func (s *DbInstanceService) markStatus(id int, status string) {
	if err := models.DB.Model(&models.OpsDbInstance{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status": status, "last_check_at": time.Now().Unix(),
	}).Error; err != nil {
		log.Printf("更新数据库实例连通性状态失败 id=%d: %v", id, err)
	}
}

// encryptPassword 明文加密，已加密的密文直接保留
func encryptPassword(password string) (string, error) {
	if strings.TrimSpace(password) == "" {
		return "", nil
	}
	if IsCiphertext(password) {
		return password, nil
	}
	encrypted, err := utils.EncryptPassword(password)
	if err != nil {
		log.Println("加密数据库密码失败：", err)
		return "", errors.New("加密数据库密码失败")
	}
	return encrypted, nil
}

func validateInstance(inst *models.OpsDbInstance) error {
	inst.Name = strings.TrimSpace(inst.Name)
	if inst.Name == "" {
		return errors.New("实例名称不能为空")
	}
	if len([]rune(inst.Name)) > 128 {
		return errors.New("实例名称过长")
	}
	switch inst.Type {
	case models.DbTypeMySQL, models.DbTypePostgres, models.DbTypeRedis:
	default:
		return errors.New("数据库类型仅支持 mysql/postgres/redis")
	}
	inst.Host = strings.TrimSpace(inst.Host)
	if inst.Host == "" {
		return errors.New("主机地址不能为空")
	}
	if strings.ContainsAny(inst.Host, " \t\r\n") {
		return errors.New("主机地址不能包含空白字符")
	}
	if inst.Port < 0 || inst.Port > 65535 {
		return errors.New("端口号不合法")
	}
	inst.Database = strings.TrimSpace(inst.Database)
	inst.Username = strings.TrimSpace(inst.Username)
	inst.Options = strings.TrimSpace(inst.Options)
	if inst.Enabled != "0" && inst.Enabled != "1" {
		inst.Enabled = "1"
	}
	inst.Remark = strings.TrimSpace(inst.Remark)
	return nil
}

// DefaultPort 各类型默认端口，供前端展示占位
func DefaultPort(dbType string) int {
	switch dbType {
	case models.DbTypeMySQL:
		return 3306
	case models.DbTypePostgres:
		return 5432
	case models.DbTypeRedis:
		return 6379
	default:
		return 0
	}
}
