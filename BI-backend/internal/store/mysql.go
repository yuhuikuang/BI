package store

import (
	"fmt"
	"log"
	"strings"
	"time"

	"bi/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
)

var DB *sqlx.DB

// splitDSN 将 MySQL DSN 拆分为 前缀(到"/"为止)、db名 和 后缀(包含?参数)
func splitDSN(dsn string) (prefix, db, suffix string) {
	// 形如: user:pass@tcp(127.0.0.1:3306)/dbname?charset=...
	i := strings.Index(dsn, ")/")
	if i == -1 {
		// 尝试最后一个'/'
		j := strings.LastIndex(dsn, "/")
		if j == -1 { return dsn, "", "" }
		prefix = dsn[:j+1]
		rest := dsn[j+1:]
		if k := strings.Index(rest, "?"); k >= 0 { db = rest[:k]; suffix = rest[k:]} else { db = rest }
		return
	}
	base := i + 2
	prefix = dsn[:base]
	rest := dsn[base:]
	if k := strings.Index(rest, "?"); k >= 0 { db = rest[:k]; suffix = rest[k:]} else { db = rest }
	return
}

func InitMySQL() error {
	dsn := config.C.MySQL.DSN
	// 首次尝试直接连接
	db, err := sqlx.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		// 若因库不存在报错，则尝试自动创建
		if strings.Contains(err.Error(), "Unknown database") {
			prefix, dbname, suffix := splitDSN(dsn)
			if dbname == "" {
				return fmt.Errorf("ping mysql: %w", err)
			}
			_ = db.Close()
			noDBDSN := prefix + suffix // 去掉数据库名
			db2, err2 := sqlx.Open("mysql", noDBDSN)
			if err2 != nil { return fmt.Errorf("open mysql(no db): %w", err2) }
			db2.SetMaxOpenConns(10)
			db2.SetMaxIdleConns(5)
			db2.SetConnMaxLifetime(5 * time.Minute)
			if err2 = db2.Ping(); err2 != nil { return fmt.Errorf("ping mysql(no db): %w", err2) }
			// 创建数据库
			createSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbname)
			if _, err2 = db2.Exec(createSQL); err2 != nil {
				_ = db2.Close()
				return fmt.Errorf("create database %s: %w", dbname, err2)
			}
			_ = db2.Close()
			// 重新按原DSN连接
			db, err = sqlx.Open("mysql", dsn)
			if err != nil { return fmt.Errorf("reopen mysql: %w", err) }
			db.SetMaxOpenConns(20)
			db.SetMaxIdleConns(10)
			db.SetConnMaxLifetime(5 * time.Minute)
			if err = db.Ping(); err != nil { return fmt.Errorf("ping mysql(after create db): %w", err) }
		} else {
			return fmt.Errorf("ping mysql: %w", err)
		}
	}
	DB = db
	log.Println("mysql connected")
	return nil
}