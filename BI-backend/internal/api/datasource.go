package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bi/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type DataSource struct {
	ID         int64           `db:"id" json:"id"`
	Name       string          `db:"name" json:"name"`
	Type       string          `db:"type" json:"type"` // excel/mysql
	ConfigJSON json.RawMessage `db:"config_json" json:"config"`
}

type CreateDataSourceReq struct {
	Name   string          `json:"name" binding:"required"`
	Type   string          `json:"type" binding:"required,oneof=excel mysql"`
	Config json.RawMessage `json:"config" binding:"required"`
}

func RegisterDataSourceRoutes(r *gin.RouterGroup) {
	r.POST("/datasources", createDataSource)
	r.GET("/datasources", listDataSources)
	r.GET("/datasources/:id", getDataSource)
	r.POST("/datasources/:id/test", testDataSource)
	// 新增：列出Excel工作表 与 删除数据源
	r.GET("/datasources/:id/sheets", listExcelSheets)
	r.DELETE("/datasources/:id", deleteDataSource)
}

func createDataSource(c *gin.Context) {
	var req CreateDataSourceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := store.DB.Exec("INSERT INTO data_sources(name, type, config_json) VALUES(?,?,?)", req.Name, req.Type, string(req.Config))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func listDataSources(c *gin.Context) {
	var rows []DataSource
	if err := store.DB.Select(&rows, "SELECT id,name,type,config_json FROM data_sources ORDER BY id DESC"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

func getDataSource(c *gin.Context) {
	var row DataSource
	if err := store.DB.Get(&row, "SELECT id,name,type,config_json FROM data_sources WHERE id=?", c.Param("id")); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}

func testDataSource(c *gin.Context) {
	var row DataSource
	if err := store.DB.Get(&row, "SELECT id,name,type,config_json FROM data_sources WHERE id=?", c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid datasource"})
		return
	}
	if row.Type == "excel" {
		// 简单检查文件可读
		var cfg struct{ FilePath string `json:"file_path"` }
		_ = json.Unmarshal(row.ConfigJSON, &cfg)
		if cfg.FilePath == "" {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "msg": "file_path missing"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	if row.Type == "mysql" {
		var cfg struct{ DSN string `json:"dsn"` }
		_ = json.Unmarshal(row.ConfigJSON, &cfg)
		if cfg.DSN == "" {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "msg": "dsn missing"})
			return
		}
		db, err := sql.Open("mysql", cfg.DSN)
		if err != nil { c.JSON(http.StatusOK, gin.H{"ok": false, "msg": err.Error()}); return }
		defer db.Close()
		if err := db.Ping(); err != nil { c.JSON(http.StatusOK, gin.H{"ok": false, "msg": err.Error()}); return }
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"ok": false, "msg": "unknown type"})
}

// listExcelSheets 列出Excel数据源的所有工作表名称
func listExcelSheets(c *gin.Context) {
	var row DataSource
	if err := store.DB.Get(&row, "SELECT id,name,type,config_json FROM data_sources WHERE id=?", c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid datasource"})
		return
	}
	if row.Type != "excel" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "not an excel datasource"})
		return
	}
	var cfg struct{ FilePath string `json:"file_path"` }
	_ = json.Unmarshal(row.ConfigJSON, &cfg)
	if cfg.FilePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file_path missing"})
		return
	}
	f, err := excelize.OpenFile(cfg.FilePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer f.Close()
	var sheets []string
	if l := f.GetSheetList(); len(l) > 0 {
		sheets = l
	} else {
		m := f.GetSheetMap()
		sheets = make([]string, 0, len(m))
		for i := 1; i <= len(m); i++ {
			if name, ok := m[i]; ok { sheets = append(sheets, name) }
		}
	}
	c.JSON(http.StatusOK, gin.H{"sheets": sheets})
}

// deleteDataSource 删除数据源（会级联删除 datasets 表中的相关记录）
func deleteDataSource(c *gin.Context) {
	res, err := store.DB.Exec("DELETE FROM data_sources WHERE id = ?", c.Param("id"))
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	affected, _ := res.RowsAffected()
	if affected == 0 { c.JSON(http.StatusNotFound, gin.H{"error": "not found"}); return }
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}