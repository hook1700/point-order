package shop

import (
	"github.com/gin-gonic/gin"

	"point-order/internal/common/response"
	"point-order/pkg/errcode"
)

// Handler 商户 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建 Handler
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register 商户注册
func (h *Handler) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMsg(c, errcode.ErrParam, "参数错误: "+err.Error())
		return
	}

	shopID, err := h.svc.Register(c.Request.Context(), &req)
	if err != nil {
		response.Fail(c, errcode.ErrShopCreate)
		return
	}

	response.Success(c, gin.H{"shopId": shopID})
}

// Login 商户登录
func (h *Handler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMsg(c, errcode.ErrParam, "参数错误: "+err.Error())
		return
	}

	resp, code := h.svc.Login(c.Request.Context(), &req)
	if code != errcode.Success {
		response.Fail(c, code)
		return
	}

	response.Success(c, resp)
}
