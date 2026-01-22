package handlers

import (
	"net/http"

	"github.com/ak1058/coupon-service-go/internal/errors"
	"github.com/ak1058/coupon-service-go/internal/schemas"
	"github.com/ak1058/coupon-service-go/internal/services"
	"github.com/gin-gonic/gin"
)

type CouponHandler struct {
	service *services.CouponService
}

func NewCouponHandler(service *services.CouponService) *CouponHandler {
	return &CouponHandler{service: service}
}

// CreateCoupon godoc
// @Summary Create a new coupon
// @Description Create a new coupon with cart-wise, product-wise, or bxgy type
// @Tags coupons
// @Accept json
// @Produce json
// @Param coupon body schemas.CouponCreateRequest true "Coupon data"
// @Success 201 {object} schemas.CouponResponse
// @Failure 400 {object} map[string]string
// @Router /coupons [post]
func (h *CouponHandler) CreateCoupon(c *gin.Context) {
	var req schemas.CouponCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.CreateCoupon(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetAllCoupons godoc
// @Summary Get all active coupons
// @Description Retrieve all active coupons
// @Tags coupons
// @Produce json
// @Success 200 {array} schemas.CouponResponse
// @Router /coupons [get]
func (h *CouponHandler) GetAllCoupons(c *gin.Context) {
	coupons, err := h.service.GetAllCoupons()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, coupons)
}

// GetCoupon godoc
// @Summary Get a specific coupon
// @Description Retrieve a coupon by ID
// @Tags coupons
// @Produce json
// @Param id path string true "Coupon ID"
// @Success 200 {object} schemas.CouponResponse
// @Failure 404 {object} map[string]string
// @Router /coupons/{id} [get]
func (h *CouponHandler) GetCoupon(c *gin.Context) {
	id := c.Param("id")

	coupon, err := h.service.GetCoupon(id)
	if err != nil {
		if _, ok := err.(*errors.CouponNotFoundError); ok {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, coupon)
}

// UpdateCoupon godoc
// @Summary Update a coupon
// @Description Update a specific coupon by ID
// @Tags coupons
// @Accept json
// @Produce json
// @Param id path string true "Coupon ID"
// @Param coupon body schemas.CouponUpdateRequest true "Update data"
// @Success 200 {object} schemas.CouponResponse
// @Failure 404 {object} map[string]string
// @Router /coupons/{id} [put]
func (h *CouponHandler) UpdateCoupon(c *gin.Context) {
	id := c.Param("id")

	var req schemas.CouponUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.UpdateCoupon(id, req)
	if err != nil {
		if _, ok := err.(*errors.CouponNotFoundError); ok {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// DeleteCoupon godoc
// @Summary Delete a coupon
// @Description Soft delete a coupon by ID
// @Tags coupons
// @Param id path string true "Coupon ID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /coupons/{id} [delete]
func (h *CouponHandler) DeleteCoupon(c *gin.Context) {
	id := c.Param("id")

	err := h.service.DeleteCoupon(id)
	if err != nil {
		if _, ok := err.(*errors.CouponNotFoundError); ok {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetApplicableCoupons godoc
// @Summary Get applicable coupons for a cart
// @Description Fetch all applicable coupons for the given cart with sorting options
// @Tags coupons
// @Accept json
// @Produce json
// @Param cart body schemas.ApplyCouponRequest true "Cart data"
// @Param sort_by query string false "Sort by: discount, percentage, type, hybrid" default(discount)
// @Success 200 {object} schemas.ApplicableCouponsResponse
// @Failure 400 {object} map[string]string
// @Router /coupons/applicable-coupons [post]
func (h *CouponHandler) GetApplicableCoupons(c *gin.Context) {
	var req schemas.ApplyCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sortBy := c.DefaultQuery("sort_by", "discount")

	response, err := h.service.GetApplicableCoupons(req.Cart, sortBy)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// ApplyCoupon godoc
// @Summary Apply a coupon to cart
// @Description Apply a specific coupon to the cart and return updated cart
// @Tags coupons
// @Accept json
// @Produce json
// @Param id path string true "Coupon ID"
// @Param cart body schemas.ApplyCouponRequest true "Cart data"
// @Success 200 {object} schemas.ApplyCouponResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /coupons/apply-coupon/{id} [post]
func (h *CouponHandler) ApplyCoupon(c *gin.Context) {
	id := c.Param("id")

	var req schemas.ApplyCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedCart, err := h.service.ApplyCoupon(id, req.Cart)
	if err != nil {
		switch err.(type) {
		case *errors.CouponNotFoundError:
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case *errors.CouponExpiredError, *errors.CouponUsageLimitExceededError, *errors.CouponNotApplicableError:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case *errors.UnsupportedCouponTypeError:
			c.JSON(http.StatusNotImplemented, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, schemas.ApplyCouponResponse{
		UpdatedCart: *updatedCart,
	})
}
