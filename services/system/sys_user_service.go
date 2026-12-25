package system

import (
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/zhany/ops-go/controllers/system/api"
	"github.com/zhany/ops-go/middleware"
	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services"
	logService "github.com/zhany/ops-go/services/logs"
	"github.com/zhany/ops-go/utils"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"log"
	"os"
	"strings"
)

type UserService struct {
}

// IsCaptchaEnabled 检查验证码开关是否开启
func IsCaptchaEnabled() bool {
	val := os.Getenv("CAPTCHA_ENABLED")
	return strings.EqualFold(val, "true") || val == "1"
}

func (u *UserService) BastionLogin(username string, password string) (string, error) {
	// 验证用户信息

	var user models.SysUser
	models.DB.First(&user, "user_name=?", username)
	if user.UserName == "" && user.UserName == username {
		return "", errors.New("用户不存在")
	}

	// 用户被禁用后不准登录
	if strings.EqualFold(user.Status, "0") {
		return "", errors.New("用户被禁用，请联系管理员")
	}

	if err := u.CheckHashPassword(password, user.Password); err != nil {
		log.Println("密码错误：", err)
		return "", errors.New("密码错误")
	}

	uid := strings.ReplaceAll(uuid.New().String(), "-", "")
	return uid, nil
}

func (u *UserService) UserLogin(request api.LoginRequest) (*api.LoginResult, error) {
	// 登录日志按「谁、何时、从哪、成功与否」留痕，异步写入不阻塞登录主链路
	// credential 只在密码校验失败时传入，由日志层就地算成不可还原特征后丢弃
	record := func(result int8, reason string, user models.SysUser, credential string) {
		logService.RecordLogin(logService.LoginLogEntry{
			UserName:  request.Username,
			UserId:    user.ID,
			DeptId:    user.DeptId,
			Result:    result,
			Reason:    reason,
			Ip:        request.LoginIP,
			UserAgent: request.UserAgent,
			Platform:  models.LoginSourceWeb,
			Password:  credential,
		})
	}

	// 验证码校验（根据配置开关决定是否校验）
	if IsCaptchaEnabled() {
		captchaService := CaptchaService{}
		capVal := Captcha{
			Uuid: request.Uuid,
			Text: request.Code,
		}
		rs := captchaService.VerifyCaptcha(&capVal)
		if !rs {
			record(models.LoginResultFail, "验证码错误", models.SysUser{}, "")
			return nil, errors.New("验证码错误")
		}
	}
	// 验证用户信息
	username := request.Username
	var user models.SysUser
	models.DB.First(&user, "user_name=?", username)
	if user.UserName == "" && user.UserName == username {
		record(models.LoginResultFail, "用户不存在", models.SysUser{}, "")
		return nil, errors.New("用户不存在")
	}

	// 用户被禁用后不准登录
	if strings.EqualFold(user.Status, "0") {
		record(models.LoginResultFail, "用户被禁用", user, "")
		return nil, errors.New("用户被禁用，请联系管理员")
	}

	if err := u.CheckHashPassword(request.Password, user.Password); err != nil {
		log.Println("密码错误：", err)
		record(models.LoginResultFail, "密码错误", user, request.Password)
		return nil, errors.New("密码错误")
	}

	// MFA 分流：已绑定用户走动态码二次验证；强制模式下未绑定用户先放行、由前端引导绑定
	mfaSvc := MfaService{}
	if user.TotpEnabled == 1 {
		preToken, err := mfaSvc.CreatePreToken(user.ID)
		if err != nil {
			log.Println("生成MFA票据失败：", err)
			return nil, err
		}
		record(models.LoginResultPending, "密码通过，等待MFA验证", user, "")
		return &api.LoginResult{MfaRequired: true, PreToken: preToken}, nil
	}
	if IsMfaRequired() {
		record(models.LoginResultPending, "密码通过，需先绑定MFA", user, "")
		return &api.LoginResult{BindRequired: true}, nil
	}

	jwt, err := IssueLoginToken(user, request.LoginIP)
	if err != nil {
		return nil, err
	}
	record(models.LoginResultSuccess, "", user, "")
	return &api.LoginResult{Token: jwt}, nil
}

// LogOut 退出登录
func (u *UserService) LogOut(tokenString string) {
	err := middleware.InvalidateToken(tokenString)
	if err != nil {
		return
	}
}

// GetUserInfo 获取用户信息
func (u *UserService) GetUserInfo(userId string) (*api.UserInfo, error) {
	user := models.SysUser{}
	if err := models.DB.Model(&models.SysUser{}).Where("id = ?", userId).First(&user).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	roleIds := make([]int, 0)
	var roleNames string
	userRole, err := GetUserRole()
	if err != nil {
		log.Println("查询用户角色异常：", err)
	}
	for _, v := range userRole {
		if v.UserId == user.ID {
			roleIds = append(roleIds, v.RoleId)
			roleNames += v.RoleName + ","
		}
	}
	roleNames = strings.TrimSuffix(roleNames, ",")

	perms := GetUserPerms(userId)
	loginDate := user.LoginDate.Format("2006-01-02 15:04:05")
	userInfo := &api.UserInfo{
		Id:          user.ID,
		DeptId:      user.DeptId,
		UserName:    user.UserName,
		Nickname:    user.NickName,
		Email:       user.Email,
		Phone:       user.Phone,
		Sex:         user.Sex,
		Avatar:      user.Avatar,
		Status:      user.Status,
		IpAddr:      user.LoginIP,
		LoginDate:   loginDate,
		RoleIds:     roleIds,
		RoleNames:   roleNames,
		Perms:       perms,
		MfaEnabled:  user.TotpEnabled == 1,
		MfaRequired: IsMfaRequired(),
	}

	return userInfo, nil
}

// AddUser 新增用户
func (u *UserService) AddUser(request api.UserRequest) error {
	password := request.Password
	hashedPassword, err := u.HashPassword(password)
	if err != nil {
		log.Println("密码加密失败：", err)
		return err
	}
	user := models.SysUser{
		DeptId:   request.DeptId,
		UserName: request.UserName,
		NickName: request.Nickname,
		Email:    request.Email,
		Phone:    request.Phone,
		Sex:      request.Sex,
		Avatar:   request.Avatar,
		Status:   request.Status,
		RoleIds:  request.RoleIds,
	}
	user.CreateBy = request.CreateBy
	user.UpdateBy = request.UpdateBy
	// 加密存储密码
	user.Password = hashedPassword
	if err := models.DB.Create(&user).Error; err != nil {
		log.Println("添加用户失败：", err)
		return err
	}
	// 保存用户角色移动到 Hook 中执行

	return nil
}

func (u *UserService) UpdatePersonalInfo(request api.EditUserRequest) error {
	id := request.Id
	var user models.SysUser
	if err := models.DB.Where("id = ?", id).First(&user).Error; err != nil {
		log.Println("用户不存在，ID: ", id)
		return errors.New("用户不存在")
	}

	updateUser := models.SysUser{
		NickName: request.Nickname,
		Email:    request.Email,
		Phone:    request.Phone,
		Sex:      request.Sex,
	}
	updateUser.UpdateBy = request.UpdateBy
	if err := models.DB.Model(&models.SysUser{}).Where("id = ?", id).UpdateColumns(&updateUser).Error; err != nil {
		log.Println("更新用户失败：", err)
		errInfo := fmt.Sprintf("更新用户失败：%s", err)
		return errors.New(errInfo)
	}
	return nil
}

func (s *UserService) UpdatePassword(request api.UpdatePasswordRequest) error {
	id := request.Id
	var user models.SysUser
	if err := models.DB.Where("id = ?", id).First(&user).Error; err != nil {
		log.Println("用户不存在，ID: ", id)
		return errors.New("用户不存在")
	}

	privateKey, err := utils.ParsePrivateKeyFromPEM(utils.PrivateKey)
	if err != nil {
		log.Println("解析私钥失败：", err)
		return errors.New("解析私钥失败")
	}

	base64OldPassword := request.OldPassword
	encrptOldPwd, err2 := base64.StdEncoding.DecodeString(base64OldPassword)
	if err2 != nil {
		log.Println("密码解密失败：", err2)
		return errors.New("解码密码失败")
	}

	oldPassword, err := utils.Decrypt(privateKey, encrptOldPwd)
	if err != nil {
		log.Println("密码解密失败：", err)
		return errors.New("密码解密失败")
	}

	if err := s.CheckHashPassword(string(oldPassword), user.Password); err != nil {
		log.Println("密码错误：", err)
		return errors.New("密码错误")
	}

	// 新密码
	base64NewPassword := request.NewPassword
	encrptNewPwd, err2 := base64.StdEncoding.DecodeString(base64NewPassword)
	if err2 != nil {
		log.Println("新密码解码失败：", err2)
		return errors.New("新密码解码失败")
	}
	newPassword, err := utils.Decrypt(privateKey, encrptNewPwd)
	if err != nil {
		log.Println("新密码解密失败：", err)
		return errors.New("新密码解密失败")
	}

	// 确认密码
	base64ConfirmPassword := request.ConfirmPassword
	encrptConfirmPwd, err2 := base64.StdEncoding.DecodeString(base64ConfirmPassword)
	if err2 != nil {
		log.Println("确认密码解码失败：", err2)
		return errors.New("确认密码解码失败")
	}

	confirmPassword, err := utils.Decrypt(privateKey, encrptConfirmPwd)
	if err != nil {
		log.Println("确认密码解密失败：", err)
		return errors.New("确认密码解密失败")
	}

	if string(newPassword) != string(confirmPassword) {
		return errors.New("两次密码不一致")
	}

	hashedPassword, err := s.HashPassword(string(newPassword))
	if err != nil {
		log.Println("密码加密失败：", err)
		return err
	}
	updateUser := models.SysUser{
		Password: hashedPassword,
	}
	updateUser.UpdateBy = request.UpdateBy
	if err := models.DB.Model(&models.SysUser{}).Where("id = ?", id).UpdateColumns(&updateUser).Error; err != nil {
		log.Println("更新用户失败：", err)
		return err
	}
	// 改密后使该用户所有会话失效，避免旧凭证继续访问
	if err := models.DB.Where("user_id = ?", id).Delete(&models.SysUserToken{}).Error; err != nil {
		log.Printf("清除用户 %d 会话失败: %v", id, err)
	}
	return nil
}

// EditUser 编辑用户
func (u *UserService) EditUser(request api.EditUserRequest) error {
	id := request.Id
	var user models.SysUser
	if err := models.DB.Where("id = ?", id).First(&user).Error; err != nil {
		log.Println("用户不存在，ID: ", id)
		return errors.New("用户不存在")
	}
	user.DeptId = request.DeptId
	user.UserName = request.UserName
	user.NickName = request.Nickname
	user.Email = request.Email
	user.Phone = request.Phone
	user.Sex = request.Sex
	user.Avatar = request.Avatar
	user.Status = request.Status
	user.RoleIds = request.RoleIds
	user.UpdateBy = request.UpdateBy
	result := models.DB.Save(&user)
	if result.RowsAffected == 0 {
		log.Println("更新用户失败：", result.Error)
		errInfo := fmt.Sprintf("更新用户失败：%s", result.Error)
		return errors.New(errInfo)
	}
	// 修改角色逻辑移动到Hook中执行

	return nil
}

// Page 用户列表分页
func (u *UserService) Page(userRequest *api.PageUserRequest) (models.PageResult[models.SysUser], error) {
	pageNum := userRequest.PageNum
	pageSize := userRequest.PageSize

	var scopes []func(db *gorm.DB) *gorm.DB
	userNmae := userRequest.UserName
	if userNmae != "" {
		scopes = append(scopes, UserNameScope(userNmae))
	}
	// 启用（1）排在停用（0）之前，同状态内保持 id 升序稳定
	scopes = append(scopes, func(db *gorm.DB) *gorm.DB { return db.Order("status desc, id asc") })

	pageResult, err := models.Paginate[models.SysUser](models.DB, pageNum, pageSize, scopes...)
	if err != nil {
		log.Println("查询用户列表异常：", err)
		panic(err)
	}

	// 查询部门信息
	sysDepts, err := services.FindAll[models.SysDept]()

	// 查询用户角色
	userRole, err := GetUserRole()
	if err != nil {
		log.Println("查询用户角色异常：", err)
	}
	for idx, user := range pageResult.Data {
		// 赋值部门信息
		for _, dept := range sysDepts {
			if user.DeptId == dept.ID {
				pageResult.Data[idx].DeptName = dept.Name
			}
		}
		// 赋值角色信息
		roleNames := ""
		roleIds := make([]int, 0)
		for _, role := range userRole {
			if user.ID == role.UserId {
				roleNames = roleNames + role.RoleName + ","
				roleIds = append(roleIds, role.RoleId)
			}
		}
		roleNames = strings.TrimRight(roleNames, ",")
		pageResult.Data[idx].RoleNames = roleNames
		pageResult.Data[idx].RoleIds = roleIds
	}

	return pageResult, nil
}

func GetUserRole() ([]models.SysUserRoleResult, error) {
	var result []models.SysUserRoleResult
	err := models.DB.Model(&models.SysUser{}).Joins("JOIN sys_user_role ON sys_user_role.user_id = sys_user.id").
		Joins("JOIN sys_role ON sys_role.id = sys_user_role.role_id").Select("sys_user.id AS user_id, sys_role.name AS role_name, sys_role.id AS role_id").Scan(&result).Error
	if err != nil {
		return result, err
	}
	return result, nil
}

// Delete 删除用户
func (*UserService) Delete(id string) error {
	var user models.SysUser
	if err := models.DB.Where("id = ?", id).First(&user).Error; err != nil {
		log.Println("用户不存在，ID: ", id)
		return errors.New("用户不存在")
	}
	tx := models.DB.Delete(&user, id)
	if tx.Error != nil {
		log.Println("删除用户失败：", tx.Error)
		return errors.New("删除用户失败")
	}
	// 删除用户关联角色信息在hook中执行
	return nil
}

// ChangeStatus 修改用户状态
func (*UserService) ChangeStatus(request api.UserStatusRequest) error {
	id := request.Id
	var user models.SysUser
	if err := models.DB.Where("id = ?", id).First(&user).Error; err != nil {
		log.Println("用户不存在，ID: ", id)
		return errors.New("用户不存在")
	}
	user.Status = request.Status
	if err := models.DB.Save(&user).Error; err != nil {
		log.Println("更新用户状态失败：", err)
		return errors.New("更新用户状态失败")
	}
	return nil
}

// HashPassword 密码加密
func (*UserService) HashPassword(password string) (string, error) {
	fromPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("密码加密失败：", err)
		return "", errors.New("密码加密失败")
	}
	return string(fromPassword), nil
}

func (*UserService) CheckHashPassword(password string, hashedPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		log.Println("密码校验失败：", err)
		return errors.New("密码校验失败")
	}
	return nil
}

func UserNameScope(userName string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("user_name like ?", "%"+userName+"%")
	}
}

// GetUserPerms 获取用户权限点：返回用户「启用角色」被授予的「未删除」C（页面）与 F（按钮）菜单上的 perms，
// M（目录）菜单不返回；停用/已删除角色与已删除菜单的权限点一律不返回。
// 页面级权限点同样可能作为服务层的数据范围判定依据
// （例如工单模块的 ticket:all:list 挂在「全部工单」页面上，用于判定工单管理员），
// 因此这里不能只取 F 按钮。标志列一律按字符串绑定，兼容 MySQL / PostgreSQL。
func GetUserPerms(userId string) []string {
	var perms []string
	if err := models.DB.Model(&models.SysUserRole{}).
		Joins("JOIN sys_role ON sys_role.id = sys_user_role.role_id").
		Joins("JOIN sys_role_menu ON sys_user_role.role_id = sys_role_menu.role_id").
		Joins("JOIN sys_menu ON sys_menu.id = sys_role_menu.menu_id").
		Where("sys_role.status = ? AND sys_role.del_flag = ? AND sys_menu.del_flag = ? "+
			"AND sys_menu.type IN ('C','F') AND sys_user_role.user_id = ?",
			"1", "0", "0", userId).
		Select("sys_menu.perms").Scan(&perms).Error; err != nil {
		log.Println("查询用户权限失败：", err)
		return perms
	}
	return perms
}
