package services

import (
	"encoding/json"
	"math"
	"sort"
	"time"

	"github.com/ak1058/coupon-service-go/internal/errors"
	"github.com/ak1058/coupon-service-go/internal/models"
	"github.com/ak1058/coupon-service-go/internal/repositories"
	"github.com/ak1058/coupon-service-go/internal/schemas"
	"gorm.io/datatypes"
)

type CouponService struct {
	repo               *repositories.CouponRepository
	discountCalculator *DiscountCalculator
}

func NewCouponService(repo *repositories.CouponRepository) *CouponService {
	return &CouponService{
		repo:               repo,
		discountCalculator: NewDiscountCalculator(),
	}
}

func (s *CouponService) CreateCoupon(req schemas.CouponCreateRequest) (*schemas.CouponResponse, error) {
	// Marshal details to JSON
	detailsJSON, err := json.Marshal(req.Details)
	if err != nil {
		return nil, err
	}

	coupon := &models.Coupon{
		Type:        req.Type,
		Title:       req.Title,
		Description: req.Description,
		Details:     datatypes.JSON(detailsJSON),
		ExpiresAt:   req.ExpiresAt,
		UsageLimit:  req.UsageLimit,
		IsActive:    true,
		UsageCount:  0,
	}

	if err := s.repo.Create(coupon); err != nil {
		return nil, err
	}

	return s.toCouponResponse(coupon), nil
}

func (s *CouponService) GetCoupon(id string) (*schemas.CouponResponse, error) {
	coupon, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.NewCouponNotFoundError(id)
	}
	return s.toCouponResponse(coupon), nil
}

func (s *CouponService) GetAllCoupons() ([]schemas.CouponResponse, error) {
	coupons, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]schemas.CouponResponse, len(coupons))
	for i, coupon := range coupons {
		responses[i] = *s.toCouponResponse(&coupon)
	}
	return responses, nil
}

func (s *CouponService) UpdateCoupon(id string, req schemas.CouponUpdateRequest) (*schemas.CouponResponse, error) {
	coupon, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.NewCouponNotFoundError(id)
	}

	// Update fields if provided
	if req.Title != nil {
		coupon.Title = *req.Title
	}
	if req.Description != nil {
		coupon.Description = req.Description
	}
	if req.Details != nil {
		detailsJSON, err := json.Marshal(req.Details)
		if err != nil {
			return nil, err
		}
		coupon.Details = datatypes.JSON(detailsJSON)
	}
	if req.ExpiresAt != nil {
		coupon.ExpiresAt = req.ExpiresAt
	}
	if req.UsageLimit != nil {
		coupon.UsageLimit = req.UsageLimit
	}
	if req.IsActive != nil {
		coupon.IsActive = *req.IsActive
	}

	if err := s.repo.Update(coupon); err != nil {
		return nil, err
	}

	return s.toCouponResponse(coupon), nil
}

func (s *CouponService) DeleteCoupon(id string) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.NewCouponNotFoundError(id)
	}
	return s.repo.Delete(id)
}

func (s *CouponService) GetApplicableCoupons(cart schemas.Cart, sortBy string) (*schemas.ApplicableCouponsResponse, error) {
	activeCoupons, err := s.repo.FindActive()
	if err != nil {
		return nil, err
	}

	applicableCoupons := []schemas.ApplicableCoupon{}
	cartTotal := calculateCartTotal(cart)

	// Find all applicable coupons
	for _, coupon := range activeCoupons {
		if !s.isCouponValid(&coupon) {
			continue
		}

		applicable, err := s.discountCalculator.IsCouponApplicable(cart, &coupon)
		if err != nil {
			continue
		}

		if applicable {
			discount, err := s.discountCalculator.CalculateDiscount(cart, &coupon)
			if err != nil {
				continue
			}

			if discount > 0 {
				discountPercentage := 0.0
				if cartTotal > 0 {
					discountPercentage = (discount / cartTotal) * 100
				}

				applicableCoupons = append(applicableCoupons, schemas.ApplicableCoupon{
					CouponID:           coupon.ID,
					Type:               coupon.Type,
					Discount:           roundToTwo(discount),
					Title:              &coupon.Title,
					Description:        coupon.Description,
					DiscountPercentage: &discountPercentage,
				})
			}
		}
	}

	// Sort coupons
	s.sortCoupons(applicableCoupons, sortBy)

	// Find best coupon and calculate total savings
	var bestCoupon *schemas.ApplicableCoupon
	if len(applicableCoupons) > 0 {
		bestCoupon = &applicableCoupons[0]
	}

	totalSavings := 0.0
	for _, coupon := range applicableCoupons {
		totalSavings += coupon.Discount
	}

	return &schemas.ApplicableCouponsResponse{
		ApplicableCoupons:     applicableCoupons,
		BestCoupon:            bestCoupon,
		TotalSavingsPotential: roundToTwo(totalSavings),
	}, nil
}

func (s *CouponService) ApplyCoupon(couponID string, cart schemas.Cart) (*schemas.UpdatedCart, error) {
	coupon, err := s.repo.FindByID(couponID)
	if err != nil {
		return nil, errors.NewCouponNotFoundError(couponID)
	}

	if !s.isCouponValid(coupon) {
		if coupon.ExpiresAt != nil && coupon.ExpiresAt.Before(time.Now()) {
			return nil, errors.NewCouponExpiredError()
		}
		if coupon.UsageLimit != nil && coupon.UsageCount >= *coupon.UsageLimit {
			return nil, errors.NewCouponUsageLimitExceededError()
		}
	}

	applicable, err := s.discountCalculator.IsCouponApplicable(cart, coupon)
	if err != nil {
		return nil, err
	}
	if !applicable {
		return nil, errors.NewCouponNotApplicableError()
	}

	updatedCart, err := s.discountCalculator.ApplyDiscount(cart, coupon)
	if err != nil {
		return nil, err
	}

	// Increment usage count
	s.repo.IncrementUsageCount(couponID)

	return &updatedCart, nil
}

// Helper methods

func (s *CouponService) toCouponResponse(coupon *models.Coupon) *schemas.CouponResponse {
	var details interface{}
	json.Unmarshal(coupon.Details, &details)

	return &schemas.CouponResponse{
		ID:          coupon.ID,
		Type:        coupon.Type,
		Title:       coupon.Title,
		Description: coupon.Description,
		Details:     details,
		IsActive:    coupon.IsActive,
		CreatedAt:   coupon.CreatedAt,
		UpdatedAt:   coupon.UpdatedAt,
		ExpiresAt:   coupon.ExpiresAt,
		UsageLimit:  coupon.UsageLimit,
		UsageCount:  coupon.UsageCount,
	}
}

func (s *CouponService) isCouponValid(coupon *models.Coupon) bool {
	if !coupon.IsActive {
		return false
	}

	now := time.Now()
	if coupon.ExpiresAt != nil && coupon.ExpiresAt.Before(now) {
		return false
	}

	if coupon.UsageLimit != nil && coupon.UsageCount >= *coupon.UsageLimit {
		return false
	}

	return true
}

func (s *CouponService) sortCoupons(coupons []schemas.ApplicableCoupon, sortBy string) {
	switch sortBy {
	case "discount":
		sort.Slice(coupons, func(i, j int) bool {
			return coupons[i].Discount > coupons[j].Discount
		})
	case "percentage":
		sort.Slice(coupons, func(i, j int) bool {
			pi := 0.0
			pj := 0.0
			if coupons[i].DiscountPercentage != nil {
				pi = *coupons[i].DiscountPercentage
			}
			if coupons[j].DiscountPercentage != nil {
				pj = *coupons[j].DiscountPercentage
			}
			return pi > pj
		})
	case "type":
		typePriority := map[string]int{
			"bxgy":         1,
			"product-wise": 2,
			"cart-wise":    3,
		}
		sort.Slice(coupons, func(i, j int) bool {
			return typePriority[coupons[i].Type] < typePriority[coupons[j].Type]
		})
	case "hybrid":
		sort.Slice(coupons, func(i, j int) bool {
			pi := 0.0
			pj := 0.0
			if coupons[i].DiscountPercentage != nil {
				pi = *coupons[i].DiscountPercentage
			}
			if coupons[j].DiscountPercentage != nil {
				pj = *coupons[j].DiscountPercentage
			}
			scoreI := coupons[i].Discount*0.7 + pi*0.3
			scoreJ := coupons[j].Discount*0.7 + pj*0.3
			return scoreI > scoreJ
		})
	default:
		// Default to discount sorting
		sort.Slice(coupons, func(i, j int) bool {
			return coupons[i].Discount > coupons[j].Discount
		})
	}
}

func calculateCartTotal(cart schemas.Cart) float64 {
	total := 0.0
	for _, item := range cart.Items {
		total += float64(item.Quantity) * item.Price
	}
	return total
}

func roundToTwo(value float64) float64 {
	return math.Round(value*100) / 100
}
