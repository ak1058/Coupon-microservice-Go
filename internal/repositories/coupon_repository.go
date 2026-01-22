package repositories

import (
	"time"

	"github.com/ak1058/coupon-service-go/internal/models"
	"gorm.io/gorm"
)

type CouponRepository struct {
	db *gorm.DB
}

func NewCouponRepository(db *gorm.DB) *CouponRepository {
	return &CouponRepository{db: db}
}

func (r *CouponRepository) Create(coupon *models.Coupon) error {
	return r.db.Create(coupon).Error
}

func (r *CouponRepository) FindByID(id string) (*models.Coupon, error) {
	var coupon models.Coupon
	err := r.db.Where("id = ?", id).First(&coupon).Error
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

func (r *CouponRepository) FindAll() ([]models.Coupon, error) {
	var coupons []models.Coupon
	err := r.db.Where("is_active = ?", true).Find(&coupons).Error
	return coupons, err
}

func (r *CouponRepository) FindActive() ([]models.Coupon, error) {
	var coupons []models.Coupon
	now := time.Now()

	err := r.db.Where("is_active = ?", true).
		Where("expires_at IS NULL OR expires_at > ?", now).
		Find(&coupons).Error

	return coupons, err
}

func (r *CouponRepository) Update(coupon *models.Coupon) error {
	coupon.UpdatedAt = time.Now()
	return r.db.Save(coupon).Error
}

func (r *CouponRepository) Delete(id string) error {
	return r.db.Model(&models.Coupon{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_active":  false,
			"updated_at": time.Now(),
		}).Error
}

func (r *CouponRepository) IncrementUsageCount(id string) error {
	return r.db.Model(&models.Coupon{}).
		Where("id = ?", id).
		Update("usage_count", gorm.Expr("usage_count + ?", 1)).Error
}
