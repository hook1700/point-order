-- V001__create_shops.sql
-- 商户表

CREATE TABLE IF NOT EXISTS shops (
    id          BIGINT       NOT NULL PRIMARY KEY COMMENT '商户ID(Snowflake)',
    name        VARCHAR(50)  NOT NULL COMMENT '商户名称',
    phone       VARCHAR(11)  NOT NULL COMMENT '手机号',
    password    VARCHAR(64)  NOT NULL COMMENT '密码(SHA256)',
    status      TINYINT      NOT NULL DEFAULT 1 COMMENT '状态: 1=正常 0=禁用',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    UNIQUE KEY uk_shops_phone (phone),
    KEY idx_shops_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='商户表';
