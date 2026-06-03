package shop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"point-order/internal/auth"
	"point-order/pkg/errcode"
	"point-order/pkg/logger"
	"point-order/pkg/snowflake"

	"go.uber.org/zap"
)

// Service 商户业务逻辑
type Service struct {
	repo   *Repository
	jwtMgr *auth.JWTManager
}

// NewService 创建 Service
func NewService(repo *Repository, jwtMgr *auth.JWTManager) *Service {
	return &Service{
		repo:   repo,
		jwtMgr: jwtMgr,
	}
}

// Register 注册商户
func (s *Service) Register(ctx context.Context, req *RegisterReq) (int64, error) {
	// 检查手机号是否已注册
	existing, err := s.repo.GetByPhone(ctx, req.Phone)
	if err != nil {
		logger.Error("check phone exists failed", zap.Error(err))
		return 0, fmt.Errorf("%w: %d", err, errcode.ErrInternal)
	}
	if existing != nil {
		return 0, fmt.Errorf("shop exists: %d", errcode.ErrShopExists)
	}

	shopID := snowflake.MustGenID()
	shop := &Shop{
		ID:       shopID,
		Name:     req.Name,
		Phone:    req.Phone,
		Password: hashPassword(req.Password),
		Status:   1,
	}

	if err := s.repo.Create(ctx, shop); err != nil {
		logger.Error("create shop failed", zap.Error(err))
		return 0, fmt.Errorf("create shop: %d", errcode.ErrShopCreate)
	}

	return shopID, nil
}

// Login 商户登录
func (s *Service) Login(ctx context.Context, req *LoginReq) (*LoginResp, int) {
	shop, err := s.repo.GetByPhone(ctx, req.Phone)
	if err != nil {
		logger.Error("query shop failed", zap.Error(err))
		return nil, errcode.ErrInternal
	}
	if shop == nil {
		return nil, errcode.ErrShopLogin
	}

	if shop.Password != hashPassword(req.Password) {
		return nil, errcode.ErrShopLogin
	}

	if shop.Status != 1 {
		return nil, errcode.ErrShopDisabled
	}

	token, err := s.jwtMgr.GenerateToken(shop.ID, shop.Name)
	if err != nil {
		logger.Error("generate token failed", zap.Error(err))
		return nil, errcode.ErrAuthTokenGenerate
	}

	return &LoginResp{
		Token:    token,
		ShopID:   shop.ID,
		ShopName: shop.Name,
	}, errcode.Success
}

func hashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	h.Write([]byte("point-order-salt"))
	return hex.EncodeToString(h.Sum(nil))
}
