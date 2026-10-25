package webhook

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Endpoint 对应表 webhook_endpoint；Events 以逗号分隔存储。
type Endpoint struct {
	database.TenantModel
	Name    string `gorm:"column:name"`
	URL     string `gorm:"column:url"`
	Secret  string `gorm:"column:secret"`
	Events  string `gorm:"column:events"`
	Enabled bool   `gorm:"column:enabled"`
}

func (Endpoint) TableName() string { return "webhook_endpoint" }

// Delivery 对应表 webhook_delivery。
type Delivery struct {
	database.TenantModel
	EndpointID idgen.ID `gorm:"column:endpoint_id"`
	Event      string   `gorm:"column:event"`
	Payload    string   `gorm:"column:payload"`
	Status     string   `gorm:"column:status"`
	Attempts   int      `gorm:"column:attempts"`
	LastError  string   `gorm:"column:last_error"`
}

func (Delivery) TableName() string { return "webhook_delivery" }
