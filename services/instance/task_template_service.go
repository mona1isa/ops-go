package instance

import (
	"errors"
	"log"

	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// TaskTemplateService 任务模板服务
type TaskTemplateService struct{}

// List 分页查询任务模板
func (s *TaskTemplateService) List(pageNum, pageSize int, name string, taskType *int8) (models.PageResult[models.OpsTaskTemplate], error) {
	return models.Paginate[models.OpsTaskTemplate](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		if name != "" {
			db = db.Where("name like ?", "%"+name+"%")
		}
		if taskType != nil {
			db = db.Where("type = ?", *taskType)
		}
		return db.Where("del_flag = ?", "0").Order("id desc")
	})
}

// GetByID 根据ID查询任务模板
func (s *TaskTemplateService) GetByID(id int) (*models.OpsTaskTemplate, error) {
	var template models.OpsTaskTemplate
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&template).Error; err != nil {
		return nil, errors.New("模板不存在")
	}
	return &template, nil
}

// Add 新增任务模板
func (s *TaskTemplateService) Add(template *models.OpsTaskTemplate) error {
	if template.Name == "" {
		return errors.New("模板名称不能为空")
	}
	if template.Type < models.TaskTypeCommand || template.Type > models.TaskTypeFile {
		return errors.New("无效的任务类型")
	}
	if template.Timeout <= 0 {
		template.Timeout = 300
	}
	if err := models.DB.Create(template).Error; err != nil {
		log.Printf("新增任务模板失败: %v", err)
		return errors.New("新增失败")
	}
	return nil
}

// Edit 编辑任务模板
func (s *TaskTemplateService) Edit(template *models.OpsTaskTemplate) error {
	if template.ID == 0 {
		return errors.New("模板ID不能为空")
	}
	var existing models.OpsTaskTemplate
	if err := models.DB.Where("id = ? AND del_flag = ?", template.ID, "0").First(&existing).Error; err != nil {
		return errors.New("模板不存在")
	}
	updates := map[string]interface{}{
		"name":        template.Name,
		"type":        template.Type,
		"content":     template.Content,
		"script_lang": template.ScriptLang,
		"src_path":    template.SrcPath,
		"dest_path":   template.DestPath,
		"timeout":     template.Timeout,
		"key_id":      template.KeyId,
		"description": template.Description,
	}
	if err := models.DB.Model(&existing).Updates(updates).Error; err != nil {
		return errors.New("更新失败")
	}
	return nil
}

// Delete 删除任务模板
func (s *TaskTemplateService) Delete(id int) error {
	var existing models.OpsTaskTemplate
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		return errors.New("模板不存在")
	}
	if err := models.DB.Model(&existing).Update("del_flag", "1").Error; err != nil {
		return errors.New("删除失败")
	}
	return nil
}

// InitTaskMenu 初始化任务编排菜单
func InitTaskMenu() {
	initTaskMenus()
}
