package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"os"

	"bi/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/xuri/excelize/v2"
)

type Dataset struct {
	ID           int64           `db:"id" json:"id"`
	DatasourceID int64           `db:"datasource_id" json:"datasource_id"`
	Entity       string          `db:"entity" json:"entity"`
	DisplayName  string          `db:"display_name" json:"display_name"`
	SchemaCache  json.RawMessage `db:"schema_cache_json" json:"schema_cache,omitempty"`
}

type CreateDatasetReq struct {
	DatasourceID int64  `json:"datasource_id" binding:"required"`
	Entity       string `json:"entity" binding:"required"`
	DisplayName  string `json:"display_name" binding:"required"`
}

func RegisterDatasetRoutes(r *gin.RouterGroup) {
	r.POST("/datasets", createDataset)
	r.GET("/datasets", listDatasets)
	r.GET("/datasets/:id", getDataset)
	r.GET("/datasets/:id/fields", getDatasetFields)
	// 新增：删除与预览
	r.DELETE("/datasets/:id", deleteDataset)
	r.GET("/datasets/:id/preview", getDatasetPreview)
	// 新增：清空字段缓存
	r.DELETE("/datasets/:id/cache", clearDatasetCache)
}

func createDataset(c *gin.Context) {
	var req CreateDatasetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := store.DB.Exec("INSERT INTO datasets(datasource_id, entity, display_name) VALUES(?,?,?)", req.DatasourceID, req.Entity, req.DisplayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func listDatasets(c *gin.Context) {
	var rows []Dataset
	// 去掉 schema_cache_json，避免 NULL 扫描错误
	if err := store.DB.Select(&rows, "SELECT id,datasource_id,entity,display_name FROM datasets ORDER BY id DESC"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

func getDataset(c *gin.Context) {
	var row Dataset
	// 去掉 schema_cache_json，避免 NULL 扫描错误
	if err := store.DB.Get(&row, "SELECT id,datasource_id,entity,display_name FROM datasets WHERE id= ?", c.Param("id")); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}

// getDatasetFields: 探测字段
func getDatasetFields(c *gin.Context) {
	var ds Dataset
	// 去掉 schema_cache_json，避免 NULL 扫描错误
	if err := store.DB.Get(&ds, "SELECT id,datasource_id,entity,display_name FROM datasets WHERE id= ?", c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dataset"})
		return
	}
	// 查询数据源信息
	var dsrc DataSource
	if err := store.DB.Get(&dsrc, "SELECT id,name,type,config_json FROM data_sources WHERE id= ?", ds.DatasourceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid datasource"})
		return
	}

	// 解析 TTL 参数（秒）。<=0 表示不启用 TTL
	var ttl time.Duration
	if s := strings.TrimSpace(c.DefaultQuery("ttl_s", "")); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			ttl = time.Duration(n) * time.Second
		}
	}

	// 对 excel 预解析配置，供缓存命中校验使用
	var excelCfg struct{ FilePath string `json:"file_path"`; Sheet string `json:"sheet"` }
	if dsrc.Type == "excel" {
		_ = json.Unmarshal(dsrc.ConfigJSON, &excelCfg)
		if excelCfg.Sheet == "" { excelCfg.Sheet = ds.Entity }
	}

	// 读取缓存（除非 force=1/true）
	force := strings.ToLower(c.DefaultQuery("force", ""))
	if force != "1" && force != "true" {
		var cache sql.NullString
		if err := store.DB.Get(&cache, "SELECT schema_cache_json FROM datasets WHERE id= ?", ds.ID); err == nil && cache.Valid && cache.String != "" {
			// 定义 envelope 结构，支持版本化缓存
			type cacheEnvelope struct {
				V int `json:"v"`
				Fields []FieldInfo `json:"fields"`
				CachedAt time.Time `json:"cached_at"`
				SrcFingerprint string `json:"src_fingerprint,omitempty"`
			}

			var env cacheEnvelope
			if json.Unmarshal([]byte(cache.String), &env) == nil && env.V > 0 && len(env.Fields) > 0 {
				valid := true
				// TTL 校验
				if ttl > 0 && time.Since(env.CachedAt) > ttl { valid = false }
				// Excel 文件指纹校验（文件修改则失效）
				if valid && dsrc.Type == "excel" {
					if fi, err := os.Stat(excelCfg.FilePath); err == nil {
						fp := fmt.Sprintf("excel|%s|%d", excelCfg.FilePath, fi.ModTime().Unix())
						if env.SrcFingerprint != "" && env.SrcFingerprint != fp { valid = false }
					}
				}
				if valid {
					c.JSON(http.StatusOK, gin.H{"fields": env.Fields, "cached": true})
					return
				}
			}
			// 兼容旧格式：直接存储 []FieldInfo
			var fields []FieldInfo
			if json.Unmarshal([]byte(cache.String), &fields) == nil && len(fields) > 0 {
				// 旧格式无法进行 TTL/指纹校验，直接返回
				c.JSON(http.StatusOK, gin.H{"fields": fields, "cached": true})
				return
			}
		}
	}

	if dsrc.Type == "mysql" {
		var cfg struct{ DSN string `json:"dsn"` }
		_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
		fields, err := InspectMySQLFields(cfg.DSN, ds.Entity)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		// 写入 envelope 缓存
		type cacheEnvelope struct {
			V int `json:"v"`
			Fields []FieldInfo `json:"fields"`
			CachedAt time.Time `json:"cached_at"`
			SrcFingerprint string `json:"src_fingerprint,omitempty"`
		}
		env := cacheEnvelope{ V: 1, Fields: fields, CachedAt: time.Now() }
		if b, err := json.Marshal(env); err == nil { _, _ = store.DB.Exec("UPDATE datasets SET schema_cache_json=? WHERE id= ?", string(b), ds.ID) }
		c.JSON(http.StatusOK, gin.H{"fields": fields, "cached": false})
		return
	}
	if dsrc.Type == "excel" {
		var cfg struct{ FilePath string `json:"file_path"`; Sheet string `json:"sheet"` }
		// 已经预解析 excelCfg 但这里再次保证
		_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
		if cfg.Sheet == "" { cfg.Sheet = ds.Entity }
		fields, err := InspectExcelFields(cfg.FilePath, cfg.Sheet)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		// 计算文件指纹并写入 envelope 缓存
		var fp string
		if fi, err := os.Stat(cfg.FilePath); err == nil {
			fp = fmt.Sprintf("excel|%s|%d", cfg.FilePath, fi.ModTime().Unix())
		}
		type cacheEnvelope struct {
			V int `json:"v"`
			Fields []FieldInfo `json:"fields"`
			CachedAt time.Time `json:"cached_at"`
			SrcFingerprint string `json:"src_fingerprint,omitempty"`
		}
		env := cacheEnvelope{ V: 1, Fields: fields, CachedAt: time.Now(), SrcFingerprint: fp }
		if b, err := json.Marshal(env); err == nil { _, _ = store.DB.Exec("UPDATE datasets SET schema_cache_json=? WHERE id= ?", string(b), ds.ID) }
		c.JSON(http.StatusOK, gin.H{"fields": fields, "cached": false})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unsupported datasource type: %s", dsrc.Type)})
}

// deleteDataset 删除数据集
func deleteDataset(c *gin.Context) {
	res, err := store.DB.Exec("DELETE FROM datasets WHERE id = ?", c.Param("id"))
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	affected, _ := res.RowsAffected()
	if affected == 0 { c.JSON(http.StatusNotFound, gin.H{"error": "not found"}); return }
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

// 新增：清空字段缓存
func clearDatasetCache(c *gin.Context) {
	res, err := store.DB.Exec("UPDATE datasets SET schema_cache_json = NULL WHERE id = ?", c.Param("id"))
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	affected, _ := res.RowsAffected()
	if affected == 0 {
		// 可能是数据集不存在，或者本就为 NULL（MySQL 对无变更行返回0）。进一步判断是否存在。
		var count int
		if err := store.DB.Get(&count, "SELECT COUNT(1) FROM datasets WHERE id = ?", c.Param("id")); err == nil && count > 0 {
			c.JSON(http.StatusOK, gin.H{"cleared": true, "message": "no cache"})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"cleared": true})
}

// getDatasetPreview 预览前N行数据（默认20，最大100）
func getDatasetPreview(c *gin.Context) {
	limit := 20
	if s := c.DefaultQuery("limit", "20"); s != "" {
		if n, err := strconv.Atoi(s); err == nil { limit = n }
	}
	if limit <= 0 { limit = 20 }
	if limit > 100 { limit = 100 }

	var ds Dataset
	if err := store.DB.Get(&ds, "SELECT id,datasource_id,entity,display_name FROM datasets WHERE id= ?", c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dataset"})
		return
	}
	var dsrc DataSource
	if err := store.DB.Get(&dsrc, "SELECT id,name,type,config_json FROM data_sources WHERE id= ?", ds.DatasourceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid datasource"})
		return
	}

	if dsrc.Type == "excel" {
		var cfg struct{ FilePath string `json:"file_path"`; Sheet string `json:"sheet"` }
		_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
		if cfg.Sheet == "" { cfg.Sheet = ds.Entity }
		f, err := excelize.OpenFile(cfg.FilePath)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		defer f.Close()
		rs, err := f.Rows(cfg.Sheet)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		defer rs.Close()
		if !rs.Next() { c.JSON(http.StatusOK, gin.H{"columns": []string{}, "rows": [][]interface{}{} }); return }
		headers, _ := rs.Columns()
		rows := make([][]interface{}, 0, limit)
		count := 0
		for rs.Next() {
			cols, _ := rs.Columns()
			row := make([]interface{}, len(headers))
			for i := range headers {
				if i < len(cols) { row[i] = cols[i] } else { row[i] = nil }
			}
			rows = append(rows, row)
			count++
			if count >= limit { break }
		}
		c.JSON(http.StatusOK, gin.H{"columns": headers, "rows": rows})
		return
	}

	if dsrc.Type == "mysql" {
		var cfg struct{ DSN string `json:"dsn"` }
		_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
		db, err := sqlx.Open("mysql", cfg.DSN)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		defer db.Close()
		if err := db.Ping(); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		query := fmt.Sprintf("SELECT * FROM `%s` LIMIT %d", ds.Entity, limit)
		rowsx, err := db.Queryx(query)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		defer rowsx.Close()
		cols, err := rowsx.Columns()
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		out := make([][]interface{}, 0, limit)
		for rowsx.Next() {
			vals, err := rowsx.SliceScan()
			if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
			for i := range vals {
				if b, ok := vals[i].([]byte); ok { vals[i] = string(b) }
			}
			out = append(out, vals)
			if len(out) >= limit { break }
		}
		c.JSON(http.StatusOK, gin.H{"columns": cols, "rows": out})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unsupported datasource type: %s", dsrc.Type)})
}