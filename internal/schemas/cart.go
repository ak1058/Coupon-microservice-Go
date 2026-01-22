package schemas

type CartItem struct {
	ProductID int     `json:"product_id" binding:"required,gt=0"`
	Quantity  int     `json:"quantity" binding:"required,gt=0"`
	Price     float64 `json:"price" binding:"required,gt=0"`
}

type Cart struct {
	Items []CartItem `json:"items" binding:"required,min=1,dive"`
}

type CartItemResponse struct {
	ProductID       int      `json:"product_id"`
	Quantity        int      `json:"quantity"`
	Price           float64  `json:"price"`
	TotalDiscount   float64  `json:"total_discount"`
	DiscountedPrice *float64 `json:"discounted_price,omitempty"`
}

type UpdatedCart struct {
	Items         []CartItemResponse `json:"items"`
	TotalPrice    float64            `json:"total_price"`
	TotalDiscount float64            `json:"total_discount"`
	FinalPrice    float64            `json:"final_price"`
}

type ApplicableCoupon struct {
	CouponID           string   `json:"coupon_id"`
	Type               string   `json:"type"`
	Discount           float64  `json:"discount"`
	Title              *string  `json:"title,omitempty"`
	Description        *string  `json:"description,omitempty"`
	DiscountPercentage *float64 `json:"discount_percentage,omitempty"`
}

type ApplicableCouponsResponse struct {
	ApplicableCoupons     []ApplicableCoupon `json:"applicable_coupons"`
	BestCoupon            *ApplicableCoupon  `json:"best_coupon,omitempty"`
	TotalSavingsPotential float64            `json:"total_savings_potential"`
}

type ApplyCouponRequest struct {
	Cart Cart `json:"cart" binding:"required"`
}

type ApplyCouponResponse struct {
	UpdatedCart UpdatedCart `json:"updated_cart"`
}
