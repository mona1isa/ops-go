package cmdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services/instance"
	"gorm.io/gorm"
)

// reloadCommandPattern 允许的重载命令白名单（纯只读运维动作）
var reloadCommandPattern = regexp.MustCompile(`^(?:sudo\s+)?(?:nginx\s+-s\s+(?:reload|reopen)|systemctl\s+(?:reload|restart)\s+[a-zA-Z0-9@._-]+|apache2ctl\s+(?:graceful|reload)|httpd\s+-k\s+(?:graceful|restart)|true)$`)

// shellQuote 单引号包裹路径，防止 shell 元字符注入
func shellQuote(path string) string {
	return "'" + strings.ReplaceAll(path, `'`, `'"'"'`) + "'"
}

// BuildDeployPreview 生成部署预览命令（纯函数，绝不执行命令）
func BuildDeployPreview(certPath, keyPath, remoteCertPath, remoteKeyPath, reloadCmd, user, host string, port int) ([]string, error) {
	for _, path := range []string{certPath, keyPath, remoteCertPath, remoteKeyPath} {
		if strings.TrimSpace(path) == "" {
			return nil, errors.New("证书与私钥路径不能为空")
		}
	}
	if strings.ContainsAny(certPath+keyPath+remoteCertPath+remoteKeyPath, "\n\r\x00") {
		return nil, errors.New("路径不能包含换行或空字符")
	}
	if port <= 0 {
		port = 22
	}
	reload := strings.TrimSpace(reloadCmd)
	if reload != "" && !reloadCommandPattern.MatchString(reload) {
		return nil, errors.New("重载命令不在白名单内，仅允许 nginx -s reload / systemctl reload <service> 等")
	}
	commands := []string{
		fmt.Sprintf("mkdir -p %s %s", shellQuote(dirOf(remoteCertPath)), shellQuote(dirOf(remoteKeyPath))),
		fmt.Sprintf("scp -P %d %s %s@%s:%s", port, shellQuote(certPath), user, host, shellQuote(remoteCertPath)),
		fmt.Sprintf("scp -P %d %s %s@%s:%s", port, shellQuote(keyPath), user, host, shellQuote(remoteKeyPath)),
	}
	if reload != "" {
		commands = append(commands, reload)
	}
	return commands, nil
}

func dirOf(path string) string {
	idx := strings.LastIndex(path, "/")
	if idx <= 0 {
		return "/"
	}
	return path[:idx]
}

// CertDeployService 证书 SSH 部署服务
type CertDeployService struct{}

// Preview 创建预览任务，只记录命令文本不执行
func (s *CertDeployService) Preview(assetId, instanceId int, certPath, keyPath, remoteCertPath, remoteKeyPath, reloadCmd, userId string, taskId *int) error {
	key, err := instanceKeyFor(instanceId)
	if err != nil {
		return err
	}
	commands, err := BuildDeployPreview(certPath, keyPath, remoteCertPath, remoteKeyPath, reloadCmd, key.User, hostOf(instanceId), key.Port)
	if err != nil {
		return err
	}
	previewJSON, _ := json.Marshal(commands)
	task := &models.OpsCertDeployTask{
		AssetId: assetId, TargetInstanceId: instanceId,
		CertPath: certPath, KeyPath: keyPath,
		RemoteCertPath: remoteCertPath, RemoteKeyPath: remoteKeyPath,
		ReloadCommand: reloadCmd, PreviewCommands: string(previewJSON),
		Status: models.CertDeployPreview, Operator: userId,
		Base: models.Base{CreateBy: userId, UpdateBy: userId},
	}
	if err := models.DB.Create(task).Error; err != nil {
		return errors.New("创建证书部署任务失败")
	}
	*taskId = task.ID
	return nil
}

// Confirm 用户确认后执行上传与重载；乐观锁防止重复执行
func (s *CertDeployService) Confirm(id int) error {
	var task models.OpsCertDeployTask
	result := models.DB.Where("id = ? AND status = ? AND del_flag = ?", id, models.CertDeployPreview, "0").First(&task)
	if result.Error != nil {
		return errors.New("部署任务不存在或已确认")
	}
	// 乐观锁：仅当仍为 preview 时转为 confirmed
	updated := models.DB.Model(&models.OpsCertDeployTask{}).
		Where("id = ? AND status = ?", id, models.CertDeployPreview).
		Update("status", models.CertDeployConfirmed)
	if updated.RowsAffected == 0 {
		return errors.New("部署任务已被其他操作确认")
	}

	key, err := instanceKeyFor(task.TargetInstanceId)
	if err != nil {
		s.fail(id, err.Error())
		return err
	}
	host := hostOf(task.TargetInstanceId)
	base := instance.ExecTask{
		HostId: uint64(task.TargetInstanceId), InstanceIP: host, Port: key.Port,
		User: key.User, Credentials: key.Credentials, KeyType: key.Type, Timeout: 120,
	}
	// 1) 上传证书
	fileTask := base
	fileTask.CommandType = models.TaskTypeFile
	fileTask.SrcPath = task.CertPath
	fileTask.DestPath = task.RemoteCertPath
	if _, err := instance.ExecuteOnHost(fileTask); err != nil {
		s.fail(id, "上传证书失败: "+err.Error())
		return err
	}
	// 2) 上传私钥
	fileTask.SrcPath = task.KeyPath
	fileTask.DestPath = task.RemoteKeyPath
	if _, err := instance.ExecuteOnHost(fileTask); err != nil {
		s.fail(id, "上传私钥失败: "+err.Error())
		return err
	}
	// 3) 重载（仅执行白名单命令）
	if reload := strings.TrimSpace(task.ReloadCommand); reload != "" {
		cmdTask := base
		cmdTask.CommandType = models.TaskTypeCommand
		cmdTask.Content = reload
		if _, err := instance.ExecuteOnHost(cmdTask); err != nil {
			s.fail(id, "重载服务失败: "+err.Error())
			return err
		}
	}

	if err := models.DB.Model(&task).Update("status", models.CertDeploySuccess).Error; err != nil {
		return errors.New("更新部署任务状态失败")
	}
	s.writeAssetAttrs(&task)
	return nil
}

func (s *CertDeployService) fail(id int, msg string) {
	models.DB.Model(&models.OpsCertDeployTask{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status": models.CertDeployFailed, "error": truncateCertText(msg, 1000),
	})
}

// writeAssetAttrs 把部署路径写回资产 Attrs JSON（读-改-写）
func (s *CertDeployService) writeAssetAttrs(task *models.OpsCertDeployTask) {
	var asset models.OpsCmdbAsset
	if err := models.DB.Where("id = ?", task.AssetId).First(&asset).Error; err != nil {
		return
	}
	attrs := map[string]interface{}{}
	if asset.Attrs != "" {
		_ = json.Unmarshal([]byte(asset.Attrs), &attrs)
	}
	attrs["certPath"] = task.CertPath
	attrs["keyPath"] = task.KeyPath
	attrs["remoteCertPath"] = task.RemoteCertPath
	attrs["remoteKeyPath"] = task.RemoteKeyPath
	attrs["lastDeployAt"] = task.UpdatedAt.Unix()
	encoded, _ := json.Marshal(attrs)
	models.DB.Model(&asset).Update("attrs", string(encoded))
	writeChangeLog(asset.ID, "cert-deploy", fmt.Sprintf("证书部署完成：%s", task.RemoteCertPath), task.Operator)
}

// instanceKeyFor 供证书部署与资产发现共用的凭证解析
func instanceKeyFor(instanceId int) (*models.OpsKey, error) {
	var binding models.OpsInstanceKey
	if err := models.DB.Where("instance_id = ?", instanceId).First(&binding).Error; err != nil {
		return nil, errors.New("目标主机未绑定凭证")
	}
	var key models.OpsKey
	if err := models.DB.Where("id = ? AND del_flag = ? AND status = ?", binding.KeyId, "0", "1").First(&key).Error; err != nil {
		return nil, errors.New("目标主机凭证不可用")
	}
	return &key, nil
}

func hostOf(instanceId int) string {
	var inst models.OpsInstance
	if err := models.DB.Where("id = ? AND del_flag = ?", instanceId, "0").First(&inst).Error; err != nil {
		return ""
	}
	return inst.Ip
}

// List / Detail 查询部署任务
func (s *CertDeployService) List(pageNum, pageSize int) (models.PageResult[models.OpsCertDeployTask], error) {
	result, err := models.Paginate[models.OpsCertDeployTask](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		return db.Where("del_flag = ?", "0").Order("id desc")
	})
	if err != nil {
		return result, errors.New("查询证书部署任务失败")
	}
	return result, nil
}

func (s *CertDeployService) Detail(id int) (*models.OpsCertDeployTask, error) {
	var task models.OpsCertDeployTask
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&task).Error; err != nil {
		return nil, errors.New("证书部署任务不存在")
	}
	return &task, nil
}
