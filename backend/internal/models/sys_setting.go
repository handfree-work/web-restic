package models

// SysSetting 保存系统级键值配置及其可见范围。
type SysSetting struct {
	Id      int64  `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Key     string `json:"key" gorm:"column:key;size:100;not null;uniqueIndex"`
	Scope   string `json:"scope" gorm:"column:scope;size:20;not null;default:private"`
	Setting string `json:"setting" gorm:"column:setting;type:text;not null"`
}

// TableName 固定使用首版约定的单数表名。
func (SysSetting) TableName() string {
	return "sys_setting"
}
