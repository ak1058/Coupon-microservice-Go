package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Coupon struct {
	ID          string         `gorm:"type:uuid;primaryKey" json:"id"`
	Type        string         `gorm:"type:varchar(50);not null" json:"type"` // cart-wise, product-wise, bxgy
	Title       string         `gorm:"type:varchar(100);not null" json:"title"`
	Description *string        `gorm:"type:text" json:"description,omitempty"`
	Details     datatypes.JSON `gorm:"type:jsonb;not null" json:"details"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	UsageLimit  *int           `json:"usage_limit,omitempty"`
	UsageCount  int            `gorm:"default:0" json:"usage_count"`
}

// BeforeCreate hook to generate UUID
func (c *Coupon) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

// TableName specifies the table name
func (Coupon) TableName() string {
	return "coupons"
}
