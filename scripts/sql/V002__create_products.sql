-- V002__create_products.sql
-- 商品表

CREATE TABLE IF NOT EXISTS products (
    id          BIGINT        NOT NULL PRIMARY KEY COMMENT '商品ID(Snowflake)',
    shop_id     BIGINT        NOT NULL COMMENT '商户ID',
    name        VARCHAR(100)  NOT NULL COMMENT '商品名称',
    price       BIGINT        NOT NULL COMMENT '价格(分)',
    stock       INT           NOT NULL DEFAULT 0 COMMENT '基准库存(实际以Redis为准)',
    category_id BIGINT        NOT NULL DEFAULT 0 COMMENT '分类ID',
    image       VARCHAR(255)  NOT NULL DEFAULT '' COMMENT '图片URL',
    status      TINYINT       NOT NULL DEFAULT 1 COMMENT '状态: 1=上架 0=下架',
    created_at  DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at  DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    KEY idx_products_shop_id (shop_id),
    KEY idx_products_shop_category (shop_id, category_id),
    KEY idx_products_shop_status (shop_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='商品表';
