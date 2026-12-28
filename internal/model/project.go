package model

// Project 项目
type Project struct {
	BaseModel
	Name        string `gorm:"size:128;not null" json:"name"`
	Code        string `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Description string `gorm:"type:text" json:"description"`
}
