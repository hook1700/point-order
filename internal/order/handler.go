package order

import (
	"github.com/gin-gonic/gin"

	"point-order/internal/common/response"
	"point-order/pkg/errcode"
	"point-order/pkg/utils"
)

// Handler 订单 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建 Handler
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Create 创建订单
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

	resp, code := h.svc.CreateOrder(c.Request.Context(), shopID, &req)
	if code != errcode.Success {
		response.Fail(c, code)
		return
	}

	response.Success(c, resp)
}

// GetByID 查询订单详情
func (h *Handler) GetByID(c *gin.Context) {
	shopID, err := utils.ParseInt64Param(c, "shopId")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	orderID, err := utils.ParseInt64Param(c, "orderId")
	if err != nil {
		response.Fail(c, errcode.ErrParam)
		return
	}

	resp, code := h.svc.GetOrder(c.Request.Context(), shopID, orderID)
	if code != errcode.Success {
		response.Fail(c, code)
		return
	}

	response.Success(c, resp)
}
