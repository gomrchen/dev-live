-- 本地开发用 SQLite 建表脚本（从 docs/MIGRATION_SQL.md 适配而来）
-- 表名前缀 fa_，与 config.yaml 中 database.default.prefix 一致

CREATE TABLE IF NOT EXISTS fa_user (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL DEFAULT '',
  mobile TEXT NOT NULL DEFAULT '',
  password TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 1,
  coin INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME,
  updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_user_mobile ON fa_user(mobile);
CREATE UNIQUE INDEX IF NOT EXISTS uk_user_username ON fa_user(username);

CREATE TABLE IF NOT EXISTS fa_order (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  order_no TEXT NOT NULL DEFAULT '',
  user_id INTEGER NOT NULL DEFAULT 0,
  amount INTEGER NOT NULL DEFAULT 0,
  coin INTEGER NOT NULL DEFAULT 0,
  channel TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME,
  updated_at DATETIME,
  paid_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_order_no ON fa_order(order_no);

CREATE TABLE IF NOT EXISTS fa_gift (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  gift_id INTEGER NOT NULL,
  name TEXT NOT NULL DEFAULT '',
  icon TEXT NOT NULL DEFAULT '',
  price INTEGER NOT NULL DEFAULT 0,
  type INTEGER NOT NULL DEFAULT 1,
  status INTEGER NOT NULL DEFAULT 1
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_gift_id ON fa_gift(gift_id);

CREATE TABLE IF NOT EXISTS fa_gift_record (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  room_id INTEGER NOT NULL DEFAULT 0,
  user_id INTEGER NOT NULL DEFAULT 0,
  anchor_id INTEGER NOT NULL DEFAULT 0,
  gift_id INTEGER NOT NULL DEFAULT 0,
  num INTEGER NOT NULL DEFAULT 0,
  unit_price INTEGER NOT NULL DEFAULT 0,
  total INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME
);

CREATE TABLE IF NOT EXISTS fa_wallet_record (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL DEFAULT 0,
  type TEXT NOT NULL DEFAULT '',
  amount INTEGER NOT NULL DEFAULT 0,
  balance INTEGER NOT NULL DEFAULT 0,
  reference TEXT NOT NULL DEFAULT '',
  remark TEXT NOT NULL DEFAULT '',
  created_at DATETIME
);

CREATE TABLE IF NOT EXISTS fa_withdraw (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  withdraw_no TEXT NOT NULL,
  user_id INTEGER NOT NULL DEFAULT 0,
  amount INTEGER NOT NULL DEFAULT 0,
  channel TEXT NOT NULL DEFAULT '',
  account TEXT NOT NULL DEFAULT '',
  account_name TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 0,
  remark TEXT NOT NULL DEFAULT '',
  created_at DATETIME,
  updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_withdraw_no ON fa_withdraw(withdraw_no);

CREATE TABLE IF NOT EXISTS fa_sys_config (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  config_key TEXT NOT NULL,
  config_value TEXT NOT NULL DEFAULT '',
  remark TEXT NOT NULL DEFAULT '',
  created_at DATETIME,
  updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_config_key ON fa_sys_config(config_key);

CREATE TABLE IF NOT EXISTS fa_game_third_account (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL DEFAULT 0,
  channel TEXT NOT NULL DEFAULT '',
  third_uid TEXT NOT NULL DEFAULT '',
  game_coin INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME,
  updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_user_channel ON fa_game_third_account(user_id, channel);

CREATE TABLE IF NOT EXISTS fa_game_bet (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  bet_no TEXT NOT NULL,
  user_id INTEGER NOT NULL DEFAULT 0,
  channel TEXT NOT NULL DEFAULT '',
  bet_amount INTEGER NOT NULL DEFAULT 0,
  win_amount INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_bet_no ON fa_game_bet(bet_no);

CREATE TABLE IF NOT EXISTS fa_audit_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL DEFAULT '',
  role TEXT NOT NULL DEFAULT '',
  ip TEXT NOT NULL DEFAULT '',
  method TEXT NOT NULL DEFAULT '',
  path TEXT NOT NULL DEFAULT '',
  status_code INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_audit_created ON fa_audit_log(created_at);

CREATE TABLE IF NOT EXISTS fa_live_room (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  room_id INTEGER NOT NULL,
  title TEXT NOT NULL DEFAULT '',
  cover TEXT NOT NULL DEFAULT '',
  anchor_id INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 0,
  live_type INTEGER NOT NULL DEFAULT 0,
  viewer_cnt INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME,
  updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_room_id ON fa_live_room(room_id);

-- 演示数据（便于联调验证列表展示）
INSERT OR IGNORE INTO fa_user (id, username, mobile, password, status, coin, created_at, updated_at)
VALUES (1, 'demo_user', '13800000001', '', 1, 10000, datetime('now'), datetime('now'));
INSERT OR IGNORE INTO fa_user (id, username, mobile, password, status, coin, created_at, updated_at)
VALUES (2, 'test_user', '13800000002', '', 2, 500, datetime('now'), datetime('now'));

INSERT OR IGNORE INTO fa_gift (gift_id, name, icon, price, type, status)
VALUES (1001, '小心心', '', 10, 1, 1);
INSERT OR IGNORE INTO fa_gift (gift_id, name, icon, price, type, status)
VALUES (1002, '火箭', '', 5000, 2, 1);

INSERT OR IGNORE INTO fa_live_room (room_id, title, cover, anchor_id, status, viewer_cnt, created_at, updated_at)
VALUES (2001, '测试直播间', '', 1, 1, 0, datetime('now'), datetime('now'));

INSERT OR IGNORE INTO fa_sys_config (config_key, config_value, remark, created_at, updated_at)
VALUES ('withdraw_min', '1000', '最低提现金额（分）', datetime('now'), datetime('now'));
