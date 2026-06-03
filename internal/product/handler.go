package product

import (
	"github.com/gin-gonic/gin"

	"point-order/internal/common/response"
	"point-order/pkg/errcode"
	"point-order/pkg/utils"
)

// Handler 商品 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建 Handler
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Create 创建商品
func (h *Handler) Create(c *gin.Context) {
	shopID, err := utils.ParseInt64Param(c, "shopId")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	var req CreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMsg(c, errcode.ErrParam, "参数错误: "+err.Error())
		return
	}

	product, err := h.svc.Create(c.Request.Context(), shopID, &req)
	if err != nil {
		response.Fail(c, errcode.ErrProductCreate)
		return
	}

	response.Success(c, product)
}

// List 商品列表
func (h *Handler) List(c *gin.Context) {
	shopID, err := utils.ParseInt64Param(c, "shopId")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	var req ListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailMsg(c, errcode.ErrParam, "参数错误: "+err.Error())
		return
	}

	products, total, err := h.svc.List(c.Request.Context(), shopID, &req)
	if err != nil {
		response.Fail(c, errcode.ErrInternal)
		return
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	response.SuccessPage(c, products, total, page, pageSize)
}

// Update 更新商品
func (h *Handler) Update(c *gin.Context) {
	shopID, err := utils.ParseInt64Param(c, "shopId")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	productID, err := utils.ParseInt64Param(c, "id")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	var req UpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMsg(c, errcode.ErrParam, "参数错误: "+err.Error())
		return
	}

	if err := h.svc.Update(c.Request.Context(), shopID, productID, &req); err != nil {
		response.Fail(c, errcode.ErrProductUpdate)
		return
	}

	response.Success(c, nil)
}

// Delete 删除商品
func (h *Handler) Delete(c *gin.Context) {
	shopID, err := utils.ParseInt64Param(c, "shopId")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	productID, err := utils.ParseInt64Param(c, "id")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	if err := h.svc.Delete(c.Request.Context(), shopID, productID); err != nil {
		response.Fail(c, errcode.ErrProductDelete)
		return
	}

	response.Success(c, nil)
}
