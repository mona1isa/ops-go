package models

// OpsConfigVarSet 变量集；敏感变量值以 utils.EncryptPassword 密文存入 Vars JSON。
type OpsConfigVarSet struct {
	Name        string `gorm:"column:name;type:varchar(64);not null;comment:变量集名" json:"name"`
	Description string `gorm:"column:description;type:varchar(500);comment:说明" json:"description"`
	Vars        string `gorm:"column:vars;type:longtext;comment:变量JSON数组（敏感值为密文）" json:"vars"`
	Enabled     string `gorm:"column:enabled;type:varchar(1);not null;default:1;index:idx_config_varset_enabled;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	Base
}

const TableOpsConfigVarSet = "ops_config_var_set"

func (OpsConfigVarSet) TableName() string {
	return TableOpsConfigVarSet
}
