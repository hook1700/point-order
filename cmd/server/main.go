package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"point-order/internal/auth"
	"point-order/internal/common/config"
	"point-order/internal/common/db"
	"point-order/internal/common/limiter"
	"point-order/internal/common/mq"
	rds "point-order/internal/common/redis"
	"point-order/internal/common/response"
	"point-order/internal/order"
	"point-order/internal/print"
	"point-order/internal/product"
	"point-order/internal/shop"
	"point-order/internal/stock"
	"point-order/pkg/errcode"
	"point-order/pkg/logger"
	"point-order/pkg/snowflake"
)

func main() {
	// 1. 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// 2. 初始化基础设施
	logger.Init(cfg.Server.Mode)
	defer logger.Sync()

	snowflake.Init(1)

	mysqlDB, err := db.Init(&cfg.MySQL)
	if err != nil {
		log.Fatalf("init mysql: %v", err)
	}
	defer mysqlDB.Close()

	redisClient, err := rds.Init(&cfg.Redis)
	if err != nil {
		log.Fatalf("init redis: %v", err)
	}
	defer redisClient.Close()

	// 3. 初始化各 Domain

	// JWT
	jwtMgr := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expire)

	// MQ
	stream := mq.NewStream(redisClient)

	// Limiter: 每个 shop 每秒最多 1000 次请求
	rateLimiter := limiter.NewRateLimiter(redisClient, 1000, time.Second)

	// Stock
	stockSvc := stock.NewRedisStock(redisClient)

	// Shop
	shopRepo := shop.NewRepository(mysqlDB)
	shopSvc := shop.NewService(shopRepo, jwtMgr)
	shopHandler := shop.NewHandler(shopSvc)

	// Product
	productRepo := product.NewRepository(mysqlDB)
	productSvc := product.NewService(productRepo, redisClient, stockSvc)
	productHandler := product.NewHandler(productSvc)

	// Print
	printProducer := print.NewProducer(stream)
	printer := print.NewConsolePrinter() // 开发环境用控制台打印
	printConsumer := print.NewConsumer(stream, printer)

	// Order
	orderRepo := order.NewRepository(mysqlDB)
	orderSvc := order.NewService(orderRepo, stockSvc, productRepo, printProducer, rateLimiter)
	orderHandler := order.NewHandler(orderSvc)

	// 4. 启动打印消费者
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := printConsumer.Start(ctx); err != nil {
			log.Fatalf("start print consumer: %v", err)
		}
	}()

	// 5. 配置 Gin 路由
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(auth.RecoveryMiddleware())
	r.Use(auth.TraceMiddleware())
	r.Use(gin.Logger())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		response.Success(c, gin.H{"status": "ok"})
	})

	// 公开路由（无需认证）
	authGroup := r.Group("/api/v1/auth")
	{
		authGroup.POST("/register", shopHandler.Register)
		authGroup.POST("/login", shopHandler.Login)
	}

	// 需要认证的路由
	api := r.Group("/api/v1")
	api.Use(auth.Middleware(jwtMgr))
	{
		// 商品
		api.GET("/shops/:shopId/products", shopGuard(), productHandler.List)
		api.POST("/shops/:shopId/products", shopGuard(), productHandler.Create)
		api.PUT("/shops/:shopId/products/:id", shopGuard(), productHandler.Update)
		api.DELETE("/shops/:shopId/products/:id", shopGuard(), productHandler.Delete)

		// 订单
		api.POST("/shops/:shopId/orders", shopGuard(), orderHandler.Create)
		api.GET("/shops/:shopId/orders/:orderId", shopGuard(), orderHandler.GetByID)
	}

	// 6. 启动 HTTP Server（优雅关闭）
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	go func() {
		logger.Info("server starting on port " + fmt.Sprintf("%d", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	cancel() // 停止消费者

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
	logger.Info("server exited")
}

// shopGuard 校验 URL 中的 shopId 是否与 token 中的一致（防止跨商户访问）
func shopGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenShopID, exists := c.Get("shopId")
		if !exists {
			response.Fail(c, errcode.ErrUnauthorized)
			c.Abort()
			return
		}

		paramShopID, err := fmt.Sscanf(c.Param("shopId"), "%d", new(int64))
		if err != nil || paramShopID == 0 {
			response.Fail(c, errcode.ErrParam)
			c.Abort()
			return
		}

		var urlShopID int64
		fmt.Sscanf(c.Param("shopId"), "%d", &urlShopID)

		if urlShopID != tokenShopID.(int64) {
			response.Fail(c, errcode.ErrForbidden)
			c.Abort()
			return
		}

		c.Next()
	}
}
