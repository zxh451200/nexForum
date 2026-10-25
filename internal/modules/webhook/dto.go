package webhook

import "time"

// EndpointView 不含 secret。
type EndpointView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CreateForm 新建端点；secret 至少 16 位。
type CreateForm struct {
	Name    string   `json:"name" binding:"required,max=100"`
	URL     string   `json:"url" binding:"required,max=500"`
	Secret  string   `json:"secret" binding:"required,min=16,max=100"`
	Events  []string `json:"events" binding:"required"`
	Enabled *bool    `json:"enabled"`
}

// UpdateForm 部分更新。
type UpdateForm struct {
	Name    *string   `json:"name"`
	URL     *string   `json:"url"`
	Secret  *string   `json:"secret"`
	Events  *[]string `json:"events"`
	Enabled *bool     `json:"enabled"`
}

// DeliveryView 是投递记录。
type DeliveryView struct {
	ID         string    `json:"id"`
	EndpointID string    `json:"endpointId"`
	Event      string    `json:"event"`
	Status     string    `json:"status"`
	Attempts   int       `json:"attempts"`
	LastError  string    `json:"lastError"`
	CreatedAt  time.Time `json:"createdAt"`
}
