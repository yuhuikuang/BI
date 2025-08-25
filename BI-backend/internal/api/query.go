package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"bi/internal/store"
	
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/xuri/excelize/v2"
)

type Metric struct {
	Field string `json:"field"`
	Agg   string `json:"agg"` // sum|count|avg; count(*) => Field="*"
}

type Filter struct {
	Field string      `json:"field"`
	Op    string      `json:"op"`   // =, in, between, >=, <=
	Value interface{} `json:"value"` // 对应op的值
}

type SortSpec struct { By string `json:"by"`; Dir string `json:"dir"` } // asc|desc

type QueryReq struct {
	DatasetID  int64     `json:"dataset_id" binding:"required"`
	Dimensions []string  `json:"dimensions"`
	Metrics    []Metric  `json:"metrics" binding:"required"`
	Filters    []Filter  `json:"filters"`
	Sort       []SortSpec `json:"sort"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
}

type Column struct { Name string `json:"name"`; Type string `json:"type"` }

type QueryResp struct {
	Columns  []Column        `json:"columns"`
	Rows     [][]interface{} `json:"rows"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

func RegisterQueryRoutes(r *gin.RouterGroup) {
	r.POST("/query", handleQuery)
}

func handleQuery(c *gin.Context) {
	var req QueryReq
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	if req.Page <= 0 { req.Page = 1 }
	if req.PageSize <= 0 || req.PageSize > 1000 { req.PageSize = 100 }

	// 获取 dataset & datasource
	var ds Dataset
	if err := store.DB.Get(&ds, "SELECT id,datasource_id,entity,display_name FROM datasets WHERE id= ?", req.DatasetID); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid dataset"}); return }
	var dsrc DataSource
	if err := store.DB.Get(&dsrc, "SELECT id,name,type,config_json FROM data_sources WHERE id= ?", ds.DatasourceID); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid datasource"}); return }

	// 拉字段白名单
	fields, err := getFieldsForDataset(dsrc, ds)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	fieldMap := map[string]FieldInfo{}
	for _, f := range fields { fieldMap[f.Name] = f }

	// 校验维度与指标
	for _, d := range req.Dimensions {
		if _, ok := fieldMap[d]; !ok { c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unknown dimension: %s", d)}); return }
	}
	for _, m := range req.Metrics {
		agg := strings.ToLower(m.Agg)
		if agg != "sum" && agg != "count" && agg != "avg" { c.JSON(http.StatusBadRequest, gin.H{"error": "only sum,count,avg supported"}); return }
		if m.Field != "*" {
			if _, ok := fieldMap[m.Field]; !ok { c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unknown metric field: %s", m.Field)}); return }
		}
	}

	if dsrc.Type == "mysql" {
		var cfg struct{ DSN string `json:"dsn"` }
		_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
		resp, err := queryMySQL(cfg.DSN, ds.Entity, fields, req)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		c.JSON(http.StatusOK, resp)
		return
	}
	if dsrc.Type == "excel" {
		var cfg struct{ FilePath string `json:"file_path"`; Sheet string `json:"sheet"` }
		_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
		if cfg.Sheet == "" { cfg.Sheet = ds.Entity }
		resp, err := queryExcel(cfg.FilePath, cfg.Sheet, fields, req)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		c.JSON(http.StatusOK, resp)
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unsupported datasource type: %s", dsrc.Type)})
}

func getFieldsForDataset(dsrc DataSource, ds Dataset) ([]FieldInfo, error) {
	if dsrc.Type == "mysql" {
		var cfg struct{ DSN string `json:"dsn"` }
		_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
		return InspectMySQLFields(cfg.DSN, ds.Entity)
	}
	var cfg struct{ FilePath string `json:"file_path"`; Sheet string `json:"sheet"` }
	_ = json.Unmarshal(dsrc.ConfigJSON, &cfg)
	if cfg.Sheet == "" { cfg.Sheet = ds.Entity }
	return InspectExcelFields(cfg.FilePath, cfg.Sheet)
}

// ---------------- MySQL 查询路径 ----------------
func queryMySQL(dsn, table string, fields []FieldInfo, req QueryReq) (*QueryResp, error) {
	db, err := sqlx.Open("mysql", dsn)
	if err != nil { return nil, err }
	defer db.Close()
	db.SetConnMaxLifetime(2 * time.Minute)
	if err := db.Ping(); err != nil { return nil, err }

	// 构建SQL
	dims := make([]string, 0, len(req.Dimensions))
	for _, d := range req.Dimensions { dims = append(dims, fmt.Sprintf("`%s`", d)) }
	selects := make([]string, 0)
	selects = append(selects, dims...)
	aliasOf := func(m Metric) string {
		if m.Agg == "count" && m.Field == "*" { return "count_all" }
		if m.Agg == "count" { return fmt.Sprintf("count_%s", m.Field) }
		return fmt.Sprintf("%s_%s", m.Agg, m.Field)
	}
	for _, m := range req.Metrics {
		if m.Agg == "count" && m.Field == "*" {
			selects = append(selects, "COUNT(*) AS count_all")
		} else {
			selects = append(selects, fmt.Sprintf("%s(`%s`) AS %s", strings.ToUpper(m.Agg), m.Field, aliasOf(m)))
		}
	}

	where := make([]string, 0)
	args := make([]interface{}, 0)
	for _, f := range req.Filters {
		op := strings.ToLower(f.Op)
		switch op {
		case "=":
			where = append(where, fmt.Sprintf("`%s` = ?", f.Field))
			args = append(args, f.Value)
		case ">=", "<=":
			where = append(where, fmt.Sprintf("`%s` %s ?", f.Field, op))
			args = append(args, f.Value)
		case "between":
			if v, ok := f.Value.([]interface{}); ok && len(v) == 2 {
				where = append(where, fmt.Sprintf("`%s` BETWEEN ? AND ?", f.Field))
				args = append(args, v[0], v[1])
			}
		case "in":
			if v, ok := f.Value.([]interface{}); ok && len(v) > 0 {
				place := strings.Repeat("?,", len(v))
				place = strings.TrimRight(place, ",")
				where = append(where, fmt.Sprintf("`%s` IN (%s)", f.Field, place))
				for _, x := range v { args = append(args, x) }
			}
		}
	}

	groupBy := strings.Join(dims, ", ")
	whereSQL := ""
	if len(where) > 0 { whereSQL = "WHERE " + strings.Join(where, " AND ") }

	order := make([]string, 0)
	for _, s := range req.Sort {
		dir := strings.ToUpper(s.Dir)
		if dir != "ASC" && dir != "DESC" { dir = "ASC" }
		// 排序字段允许维度或指标别名
		order = append(order, fmt.Sprintf("%s %s", s.By, dir))
	}
	orderSQL := ""
	if len(order) > 0 { orderSQL = " ORDER BY " + strings.Join(order, ", ") }

	limit := req.PageSize
	offset := (req.Page-1) * req.PageSize

	groupSQL := ""
	if len(dims) > 0 { groupSQL = " GROUP BY " + groupBy }

	sqlStr := fmt.Sprintf("SELECT %s FROM `%s` %s%s%s LIMIT ? OFFSET ?", strings.Join(selects, ","), table, whereSQL, groupSQL, orderSQL)
	args = append(args, limit, offset)

	// 执行
	rows, err := db.Queryx(sqlStr, args...)
	if err != nil { return nil, err }
	defer rows.Close()

	cols := make([]Column, 0)
	for _, d := range req.Dimensions { cols = append(cols, Column{Name: d, Type: "string"}) }
	for _, m := range req.Metrics { cols = append(cols, Column{Name: aliasOf(m), Type: "number"}) }

	outRows := make([][]interface{}, 0)
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals { ptrs[i] = &vals[i] }
		if err := rows.Scan(ptrs...); err != nil { return nil, err }
		outRows = append(outRows, vals)
	}

	resp := &QueryResp{Columns: cols, Rows: outRows, Total: 0, Page: req.Page, PageSize: req.PageSize}
	return resp, nil
}

// ---------------- Excel 查询路径 ----------------
func queryExcel(filePath, sheet string, fields []FieldInfo, req QueryReq) (*QueryResp, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil { return nil, err }
	defer f.Close()
	if sheet == "" { sheet = f.GetSheetName(0) }
	rs, err := f.Rows(sheet)
	if err != nil { return nil, err }
	defer rs.Close()
	if !rs.Next() { return nil, fmt.Errorf("empty sheet") }
	headers, _ := rs.Columns()
	idx := map[string]int{}
	for i, h := range headers { idx[h] = i }

	// 校验维度和过滤字段都在 headers
	for _, d := range req.Dimensions { if _, ok := idx[d]; !ok { return nil, fmt.Errorf("unknown dimension: %s", d) } }
	for _, flt := range req.Filters { if flt.Field != "*" { if _, ok := idx[flt.Field]; !ok { return nil, fmt.Errorf("unknown filter field: %s", flt.Field) } } }
	for _, m := range req.Metrics { if m.Field != "*" { if _, ok := idx[m.Field]; !ok { return nil, fmt.Errorf("unknown metric field: %s", m.Field) } } }

	type AggState struct {
		Sum map[string]float64
		Cnt map[string]int
	}
	agg := map[string]*AggState{}
	keyOf := func(cols []string) string { return strings.Join(cols, "\x1f") }
	// 遍历数据行
	for rs.Next() {
		cols, _ := rs.Columns()
		// 过滤
		if !matchFiltersExcel(idx, cols, req.Filters) { continue }
		// 维度key
		dimVals := make([]string, len(req.Dimensions))
		for i, d := range req.Dimensions {
			v := ""
			if p, ok := idx[d]; ok && p < len(cols) { v = cols[p] }
			dimVals[i] = v
		}
		k := keyOf(dimVals)
		st, ok := agg[k]
		if !ok { st = &AggState{Sum: map[string]float64{}, Cnt: map[string]int{}}; agg[k] = st }
		for _, m := range req.Metrics {
			alias := metricAlias(m)
			if m.Agg == "count" && m.Field == "*" {
				st.Cnt[alias]++
				continue
			}
			if m.Agg == "count" {
				val := getNumber(cols, idx[m.Field])
				// 非空计数，简单实现：有值即+1
				if val.valid { st.Cnt[alias]++ }
				continue
			}
			// sum/avg
			val := getNumber(cols, idx[m.Field])
			if val.valid {
				st.Sum[alias] += val.num
				st.Cnt[alias]++
			}
		}
	}

	// 输出
	colsOut := make([]Column, 0)
	for _, d := range req.Dimensions { colsOut = append(colsOut, Column{Name: d, Type: "string"}) }
	for _, m := range req.Metrics { colsOut = append(colsOut, Column{Name: metricAlias(m), Type: "number"}) }

	rowsOut := make([][]interface{}, 0, len(agg))
	for k, st := range agg {
		row := make([]interface{}, 0, len(colsOut))
		// 维度值
		if len(req.Dimensions) > 0 {
			dims := strings.Split(k, "\x1f")
			for _, v := range dims { row = append(row, v) }
		}
		// 指标值
		for _, m := range req.Metrics {
			alias := metricAlias(m)
			if m.Agg == "sum" { row = append(row, st.Sum[alias]) }
			if m.Agg == "count" {
				row = append(row, st.Cnt[alias])
			}
			if m.Agg == "avg" {
				c := st.Cnt[alias]
				if c == 0 { row = append(row, 0.0) } else { row = append(row, st.Sum[alias]/float64(c)) }
			}
		}
		rowsOut = append(rowsOut, row)
	}

	// 排序
	if len(req.Sort) > 0 {
		sort.Slice(rowsOut, func(i, j int) bool {
			for _, s := range req.Sort {
				idx := findColIndex(colsOut, s.By)
				if idx < 0 { continue }
				vi, vj := rowsOut[i][idx], rowsOut[j][idx]
				cmp := compareAny(vi, vj)
				if cmp == 0 { continue }
				if strings.ToLower(s.Dir) == "desc" { return cmp > 0 }
				return cmp < 0
			}
			return false
		})
	}

	// 分页
	total := len(rowsOut)
	start := (req.Page-1) * req.PageSize
	if start > total { start = total }
	end := start + req.PageSize
	if end > total { end = total }
	rowsOut = rowsOut[start:end]

	return &QueryResp{Columns: colsOut, Rows: rowsOut, Total: total, Page: req.Page, PageSize: req.PageSize}, nil
}

func metricAlias(m Metric) string {
	if m.Agg == "count" && m.Field == "*" { return "count_all" }
	if m.Agg == "count" { return fmt.Sprintf("count_%s", m.Field) }
	return fmt.Sprintf("%s_%s", m.Agg, m.Field)
}

func findColIndex(cols []Column, name string) int { for i, c := range cols { if c.Name == name { return i } }; return -1 }

func compareAny(a, b interface{}) int {
	af, aok := a.(float64)
	bf, bok := b.(float64)
	if aok && bok {
		if af < bf { return -1 }
		if af > bf { return 1 }
		return 0
	}
	as, aok := a.(string)
	bs, bok := b.(string)
	if aok && bok {
		if as < bs { return -1 }
		if as > bs { return 1 }
		return 0
	}
	return 0
}

type numVal struct { num float64; valid bool }
func getNumber(cols []string, idx int) numVal {
	if idx < 0 || idx >= len(cols) { return numVal{} }
	var f float64
	if _, err := fmt.Sscan(cols[idx], &f); err == nil { return numVal{num:f, valid:true} }
	return numVal{}
}

// Excel 过滤匹配
func matchFiltersExcel(idx map[string]int, cols []string, filters []Filter) bool {
	parseTime := func(s string) (time.Time, bool) {
		layouts := []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"}
		for _, l := range layouts {
			if t, err := time.Parse(l, s); err == nil { return t, true }
		}
		return time.Time{}, false
	}
	parseFloat := func(s string) (float64, bool) {
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil { return 0, false }
		return f, true
	}
	cmp := func(a, b string) int {
		if ta, ok := parseTime(a); ok {
			if tb, ok2 := parseTime(b); ok2 {
				if ta.Before(tb) { return -1 }
				if ta.After(tb) { return 1 }
				return 0
			}
		}
		if fa, ok := parseFloat(a); ok {
			if fb, ok2 := parseFloat(b); ok2 {
				if fa < fb { return -1 }
				if fa > fb { return 1 }
				return 0
			}
		}
		if a < b { return -1 }
		if a > b { return 1 }
		return 0
	}

	for _, f := range filters {
		if f.Field == "*" { continue }
		pi, ok := idx[f.Field]
		if !ok || pi >= len(cols) { return false }
		cell := cols[pi]
		switch strings.ToLower(f.Op) {
		case "=":
			bv := fmt.Sprint(f.Value)
			if cmp(cell, bv) != 0 { return false }
		case ">=":
			bv := fmt.Sprint(f.Value)
			if cmp(cell, bv) < 0 { return false }
		case "<=":
			bv := fmt.Sprint(f.Value)
			if cmp(cell, bv) > 0 { return false }
		case "between":
			switch v := f.Value.(type) {
			case []interface{}:
				if len(v) != 2 { return false }
				lo := fmt.Sprint(v[0])
				hi := fmt.Sprint(v[1])
				if cmp(cell, lo) < 0 || cmp(cell, hi) > 0 { return false }
			case []string:
				if len(v) != 2 { return false }
				lo := v[0]; hi := v[1]
				if cmp(cell, lo) < 0 || cmp(cell, hi) > 0 { return false }
			default:
				return false
			}
		case "in":
			sw := false
			switch v := f.Value.(type) {
			case []interface{}:
				for _, x := range v { if cmp(cell, fmt.Sprint(x)) == 0 { sw = true; break } }
			case []string:
				for _, x := range v { if cmp(cell, x) == 0 { sw = true; break } }
			}
			if !sw { return false }
		}
	}
	return true
}