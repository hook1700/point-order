-- V003__create_orders.sql
-- 订单表 + 订单明细表

CREATE TABLE IF NOT EXISTS orders (
    id           BIGINT       NOT NULL PRIMARY KEY COMMENT '订单ID(Snowflake)',
    shop_id      BIGINT       NOT NULL COMMENT '商户ID',
    order_no     VARCHAR(32)  NOT NULL COMMENT '订单号',
    status       TINYINT      NOT NULL DEFAULT 1 COMMENT '状态: 1=待制作 2=制作中 3=已完成 4=已取消',
    total_amount BIGINT       NOT NULL DEFAULT 0 COMMENT '总金额(分)',
    item_count   INT          NOT NULL DEFAULT 0 COMMENT '商品数量',
    remark       VARCHAR(200) NOT NULL DEFAULT '' COMMENT '备注',
    created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    UNIQUE KEY uk_orders_order_no (order_no),
    KEY idx_orders_shop_id (shop_id),
    KEY idx_orders_shop_status (shop_id, status),
    KEY idx_orders_shop_created (shop_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单表';

CREATE TABLE IF NOT EXISTS order_items (
    id         BIGINT       NOT NULL PRIMARY KEY COMMENT '明细ID(Snowflake)',
    order_id   BIGINT       NOT NULL COMMENT '订单ID',
    shop_id    BIGINT       NOT NULL COMMENT '商户ID',
    product_id BIGINT       NOT NULL COMMENT '商品ID',
    name       VARCHAR(100) NOT NULL COMMENT '商品名称(快照)',
    price      BIGINT       NOT NULL COMMENT '单价(分,快照)',
    quantity   INT          NOT NULL COMMENT '数量',
    amount     BIGINT       NOT NULL COMMENT '小计(分)',

    KEY idx_order_items_order_id (order_id),
    KEY idx_order_items_shop_id (shop_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单明细表';
