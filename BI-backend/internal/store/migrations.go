package store

import (
	"fmt"
)

func Migrate() error {
	// 创建数据库（若不存在）
	if _, err := DB.Exec("CREATE DATABASE IF NOT EXISTS bi_meta CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		return fmt.Errorf("create db: %w", err)
	}
	if _, err := DB.Exec("USE bi_meta"); err != nil {
		return fmt.Errorf("use db: %w", err)
	}

	// data_sources 表
	_, err := DB.Exec(`
CREATE TABLE IF NOT EXISTS data_sources (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(128) NOT NULL,
  type VARCHAR(16) NOT NULL, -- excel/mysql
  config_json JSON NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`)
	if err != nil {
		return fmt.Errorf("create table data_sources: %w", err)
	}

	// datasets 表
	_, err = DB.Exec(`
CREATE TABLE IF NOT EXISTS datasets (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  datasource_id BIGINT NOT NULL,
  entity VARCHAR(255) NOT NULL,
  display_name VARCHAR(255) NOT NULL,
  schema_cache_json JSON NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_ds_datasource (datasource_id),
  CONSTRAINT fk_ds_datasource FOREIGN KEY (datasource_id) REFERENCES data_sources(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`)
	if err != nil {
		return fmt.Errorf("create table datasets: %w", err)
	}

	return nil
}