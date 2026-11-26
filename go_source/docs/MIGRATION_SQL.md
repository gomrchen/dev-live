# 新增表结构迁移 SQL

> 执行前先备份数据库，并确认原系统表字段。表名按 `fa_` 前缀；如线上前缀不同，请按实际配置修改。所有金额使用整数最小单位（分），流水 `amount` 以有符号整数记录正负。

## 直播间表（若现有表结构不同请按需调整）

```sql
CREATE TABLE IF NOT EXISTS `fa_live_room` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `room_id` BIGINT UNSIGNED NOT NULL,
  `title` VARCHAR(255) NOT NULL DEFAULT '',
  `cover` VARCHAR(512) NOT NULL DEFAULT '',
  `anchor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0未开播 1开播中 2已关播',
  `live_type` TINYINT UNSIGNED NOT NULL DEFAULT 0,
  `viewer_cnt` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL,
  `updated_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 礼物表

```sql
CREATE TABLE IF NOT EXISTS `fa_gift` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `gift_id` BIGINT UNSIGNED NOT NULL,
  `name` VARCHAR(64) NOT NULL DEFAULT '',
  `icon` VARCHAR(512) NOT NULL DEFAULT '',
  `price` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '价格（分）',
  `type` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1普通 2高级',
  `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1上架 2下架',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_gift_id` (`gift_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 礼物流水表

```sql
CREATE TABLE IF NOT EXISTS `fa_gift_record` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `room_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `anchor_id` BIGINT UNSIGNED NOT NULL,
  `gift_id` BIGINT UNSIGNED NOT NULL,
  `num` BIGINT UNSIGNED NOT NULL,
  `unit_price` BIGINT UNSIGNED NOT NULL COMMENT '最小货币单位',
  `total` BIGINT UNSIGNED NOT NULL COMMENT '最小货币单位',
  `created_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_room_created` (`room_id`, `created_at`),
  KEY `idx_room_user` (`room_id`, `user_id`),
  KEY `idx_anchor_created` (`anchor_id`, `created_at`),
  KEY `idx_gift_created` (`gift_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 钱包流水表

```sql
CREATE TABLE IF NOT EXISTS `fa_wallet_record` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `type` VARCHAR(32) NOT NULL COMMENT 'withdraw_freeze/withdraw_refund/gift/recharge/game_transfer_in/game_transfer_out',
  `amount` BIGINT NOT NULL COMMENT '有符号金额（分）',
  `balance` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '变动后余额（分）',
  `reference` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '关联业务单号',
  `remark` VARCHAR(255) NOT NULL DEFAULT '',
  `created_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_created` (`user_id`, `created_at`),
  KEY `idx_reference` (`reference`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 提现表

```sql
CREATE TABLE IF NOT EXISTS `fa_withdraw` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `withdraw_no` VARCHAR(64) NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `amount` BIGINT UNSIGNED NOT NULL COMMENT '申请提现金额（分）',
  `channel` VARCHAR(16) NOT NULL,
  `account` VARCHAR(128) NOT NULL COMMENT '收款账号，敏感，接口不返回',
  `account_name` VARCHAR(64) NOT NULL COMMENT '收款人，敏感，接口不返回',
  `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0待审核 1已通过 2已拒绝',
  `remark` VARCHAR(255) NOT NULL DEFAULT '',
  `created_at` DATETIME NOT NULL,
  `updated_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_withdraw_no` (`withdraw_no`),
  KEY `idx_status_created` (`status`, `created_at`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 系统参数配置表

```sql
CREATE TABLE IF NOT EXISTS `fa_sys_config` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `config_key` VARCHAR(64) NOT NULL,
  `config_value` TEXT NOT NULL,
  `remark` VARCHAR(255) NOT NULL DEFAULT '',
  `created_at` DATETIME NOT NULL,
  `updated_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_config_key` (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 第三方游戏账号表

  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `channel` VARCHAR(32) NOT NULL COMMENT 'ag/sa/og/pt',
  `third_uid` VARCHAR(128) NOT NULL DEFAULT '',
  `game_coin` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '游戏额度（分）',
  `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1正常 2禁用',
  `created_at` DATETIME NOT NULL,
  `updated_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_channel` (`user_id`, `channel`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 第三方游戏投注记录表

```sql
CREATE TABLE IF NOT EXISTS `fa_game_bet` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `bet_no` VARCHAR(64) NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `channel` VARCHAR(32) NOT NULL,
  `bet_amount` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '下注金额（分）',
  `win_amount` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '中奖金额（分）',
  `status` TINYINT UNSIGNED NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_bet_no` (`bet_no`),
  KEY `idx_user_created` (`user_id`, `created_at`),
  KEY `idx_channel` (`channel`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 订单表必要约束

确认订单表至少有 `order_no`、`user_id`、`amount`、`coin`、`channel`、`status`、`created_at`、`updated_at`、`paid_at` 字段，并为 `order_no` 添加唯一索引：

```sql
ALTER TABLE `fa_order`
  ADD UNIQUE KEY `uk_order_no` (`order_no`),
  ADD KEY `idx_status_created` (`status`, `created_at`);
```

如索引已存在，不要重复执行。执行前先通过 `SHOW INDEX FROM fa_order` 检查。

## 操作审计表

```sql
CREATE TABLE IF NOT EXISTS `fa_audit_log` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(64) NOT NULL DEFAULT '',
  `role` VARCHAR(32) NOT NULL DEFAULT '',
  `ip` VARCHAR(64) NOT NULL DEFAULT '',
  `method` VARCHAR(8) NOT NULL DEFAULT '',
  `path` VARCHAR(512) NOT NULL DEFAULT '',
  `status_code` INT UNSIGNED NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_created` (`created_at`),
  KEY `idx_username_created` (`username`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 用户表约束

验证码自动注册依赖 `mobile` 唯一。先排查并处理重复手机号，再添加唯一索引：

```sql
ALTER TABLE `fa_user`
  ADD UNIQUE KEY `uk_user_mobile` (`mobile`),
  ADD UNIQUE KEY `uk_user_username` (`username`);
```

> 不可直接对生产大表执行未评估的 `ALTER TABLE`。使用在线 DDL 工具或在维护窗口执行；先在 staging 验证。

## 重要：代码表名映射

Go DAO 当前逻辑表名为 `gift_record`、`wallet_record`、`withdraw`、`game_third_account`、`game_bet`、`order`、`user`、`live_room`、`gift`，需确保 Go-Frame 数据库配置的 `prefix` 为 `fa_`，实际库内表名因此为 `fa_gift_record` 等。若现有表名不同，应修改 DAO 表名而不是盲目建重复表。
