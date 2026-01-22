package schemas

import "time"

// Coupon detail types
type CartWiseDetails struct {
	Threshold    float64  `json:"threshold" binding:"required,gt=0"`
	Discount     float64  `json:"discount" binding:"required,gt=0"`
	DiscountType string   `json:"discount_type" binding:"required,oneof=percentage fixed"`
	MaxDiscount  *float64 `json:"max_discount,omitempty" binding:"omitempty,gt=0"`
	DiscountCap  *float64 `json:"discount_cap,omitempty" binding:"omitempty,gt=0"`
}

type ProductWiseDetails struct {
	ProductID         []int   `json:"product_id" binding:"required,min=1,dive,gt=0"`
	Discount          float64 `json:"discount" binding:"required,gt=0"`
	DiscountType      string  `json:"discount_type" binding:"required,oneof=percentage fixed"`
	QuantityThreshold *int    `json:"quantity_threshold,omitempty" binding:"omitempty,gte=1"`
}

type BxGyProduct struct {
	ProductID int `json:"product_id" binding:"required,gt=0"`
	Quantity  int `json:"quantity" binding:"required,gt=0"`
}

type BxGyDetails struct {
	BuyProducts     []BxGyProduct `json:"buy_products" binding:"required,min=1,dive"`
	GetProducts     []BxGyProduct `json:"get_products" binding:"required,min=1,dive"`
	RepetitionLimit int           `json:"repetition_limit" binding:"required,gt=0"`
}

// Request schemas
type CouponCreateRequest struct {
	Type        string      `json:"type" binding:"required,oneof=cart-wise product-wise bxgy"`
	Title       string      `json:"title" binding:"required,min=1,max=100"`
	Description *string     `json:"description,omitempty" binding:"omitempty,max=500"`
	Details     interface{} `json:"details" binding:"required"`
	ExpiresAt   *time.Time  `json:"expires_at,omitempty"`
	UsageLimit  *int        `json:"usage_limit,omitempty" binding:"omitempty,gt=0"`
}

type CouponUpdateRequest struct {
	Title       *string     `json:"title,omitempty" binding:"omitempty,min=1,max=100"`
	Description *string     `json:"description,omitempty" binding:"omitempty,max=500"`
	Details     interface{} `json:"details,omitempty"`
	ExpiresAt   *time.Time  `json:"expires_at,omitempty"`
	UsageLimit  *int        `json:"usage_limit,omitempty" binding:"omitempty,gt=0"`
	IsActive    *bool       `json:"is_active,omitempty"`
}

// Response schema
type CouponResponse struct {
	ID          string      `json:"id"`
	Type        string      `json:"type"`
	Title       string      `json:"title"`
	Description *string     `json:"description,omitempty"`
	Details     interface{} `json:"details"`
	IsActive    bool        `json:"is_active"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	ExpiresAt   *time.Time  `json:"expires_at,omitempty"`
	UsageLimit  *int        `json:"usage_limit,omitempty"`
	UsageCount  int         `json:"usage_count"`
}
