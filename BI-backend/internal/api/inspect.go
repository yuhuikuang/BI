package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
	"github.com/xuri/excelize/v2"
)

type FieldInfo struct {
	Name       string `json:"name"`
	Type       string `json:"type"` // string|number|datetime|boolean
	IsNumeric  bool   `json:"is_numeric"`
	IsDatetime bool   `json:"is_datetime"`
}

func InspectMySQLFields(dsn, table string) ([]FieldInfo, error) {
	db, err := sqlx.Open("mysql", dsn)
	if err != nil { return nil, err }
	defer db.Close()
	if err := db.Ping(); err != nil { return nil, err }

	query := `SELECT COLUMN_NAME, DATA_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION`
	type row struct{ COLUMN_NAME, DATA_TYPE string }
	var rows []row
	if err := db.Select(&rows, query, table); err != nil { return nil, err }
	fis := make([]FieldInfo, 0, len(rows))
	for _, r := range rows {
		t := strings.ToLower(r.DATA_TYPE)
		fi := FieldInfo{Name: r.COLUMN_NAME}
		switch {
		case strings.Contains(t, "int") || strings.Contains(t, "decimal") || strings.Contains(t, "float") || strings.Contains(t, "double"):
			fi.Type = "number"; fi.IsNumeric = true
		case strings.Contains(t, "date") || strings.Contains(t, "time"):
			fi.Type = "datetime"; fi.IsDatetime = true
		default:
			fi.Type = "string"
		}
		fis = append(fis, fi)
	}
	return fis, nil
}

func InspectExcelFields(filePath, sheet string) ([]FieldInfo, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil { return nil, fmt.Errorf("open excel: %w", err) }
	defer f.Close()
	if sheet == "" { sheet = f.GetSheetName(0) }
	rows, err := f.Rows(sheet)
	if err != nil { return nil, err }
	defer rows.Close()
	// 第一行 header
	if !rows.Next() { return nil, fmt.Errorf("empty sheet") }
	headers, err := rows.Columns()
	if err != nil { return nil, err }
	// 采样推断
	counts := make([]struct{ num, dt, str int }, len(headers))
	limit := 200
	for rows.Next() {
		cols, _ := rows.Columns()
		for i := range headers {
			if i >= len(cols) { continue }
			v := cols[i]
			if v == "" { continue }
			if _, err := time.Parse(time.RFC3339, v); err == nil { counts[i].dt++; continue }
			if _, err := time.Parse("2006-01-02", v); err == nil { counts[i].dt++; continue }
			if _, err := time.Parse("2006-01-02 15:04:05", v); err == nil { counts[i].dt++; continue }
			if _, err := strconv.ParseFloat(v, 64); err == nil { counts[i].num++; continue }
			counts[i].str++
		}
		limit--; if limit <= 0 { break }
	}
	fis := make([]FieldInfo, 0, len(headers))
	for i, h := range headers {
		fi := FieldInfo{Name: h}
		if counts[i].num > counts[i].dt && counts[i].num >= counts[i].str { fi.Type = "number"; fi.IsNumeric = true } else if counts[i].dt > 0 { fi.Type = "datetime"; fi.IsDatetime = true } else { fi.Type = "string" }
		fis = append(fis, fi)
	}
	return fis, nil
}