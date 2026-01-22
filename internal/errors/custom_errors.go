package errors

import "fmt"

type CouponNotFoundError struct {
	Message string
}

func (e *CouponNotFoundError) Error() string {
	return e.Message
}

type CouponExpiredError struct {
	Message string
}

func (e *CouponExpiredError) Error() string {
	return e.Message
}

type CouponUsageLimitExceededError struct {
	Message string
}

func (e *CouponUsageLimitExceededError) Error() string {
	return e.Message
}

type CouponNotApplicableError struct {
	Message string
}

func (e *CouponNotApplicableError) Error() string {
	return e.Message
}

type UnsupportedCouponTypeError struct {
	Message string
}

func (e *UnsupportedCouponTypeError) Error() string {
	return e.Message
}

type InvalidCartError struct {
	Message string
}

func (e *InvalidCartError) Error() string {
	return e.Message
}

func NewCouponNotFoundError(couponID string) error {
	return &CouponNotFoundError{
		Message: fmt.Sprintf("Coupon with id %s not found", couponID),
	}
}

func NewCouponExpiredError() error {
	return &CouponExpiredError{
		Message: "Coupon has expired",
	}
}

func NewCouponUsageLimitExceededError() error {
	return &CouponUsageLimitExceededError{
		Message: "Coupon usage limit exceeded",
	}
}

func NewCouponNotApplicableError() error {
	return &CouponNotApplicableError{
		Message: "Coupon is not applicable to this cart",
	}
}

func NewUnsupportedCouponTypeError(couponType string) error {
	return &UnsupportedCouponTypeError{
		Message: fmt.Sprintf("Unsupported coupon type: %s", couponType),
	}
}
