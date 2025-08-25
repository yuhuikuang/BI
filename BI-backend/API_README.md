# BI平台 API 文档

## 概述

本文档为BI平台的RESTful API接口文档，基于OpenAPI 3.0规范编写。BI平台支持Excel文件和MySQL数据库作为数据源，提供灵活的数据查询和分析功能。

## 快速开始

### 1. 查看API文档

- **Swagger文档**: `swagger.yaml`
- **在线查看**: 可以使用Swagger UI或其他OpenAPI工具查看
- **服务地址**: `http://localhost:8080/api/v1`

### 2. 基本工作流程

```mermaid
graph TD
    A[创建数据源] --> B[创建数据集]
    B --> C[获取字段信息]
    C --> D[构建查询]
    D --> E[执行查询]
    E --> F[获取结果]
```

#### 步骤详解：

1. **创建数据源** (`POST /datasources`)
   - Excel: 提供文件路径
   - MySQL: 提供DSN连接字符串

2. **创建数据集** (`POST /datasets`)
   - 指定数据源ID和实体名称（表名/工作表名）

3. **获取字段信息** (`GET /datasets/{id}/fields`)
   - 自动推断字段类型
   - 支持缓存机制

4. **执行查询** (`POST /query`)
   - 指定维度、指标、过滤条件等
   - 支持分页和排序

## API 接口分类

### 数据源管理
- `POST /datasources` - 创建数据源
- `GET /datasources` - 获取数据源列表
- `GET /datasources/{id}` - 获取数据源详情
- `DELETE /datasources/{id}` - 删除数据源
- `POST /datasources/{id}/test` - 测试连接
- `GET /datasources/{id}/sheets` - 获取Excel工作表列表

### 数据集管理
- `POST /datasets` - 创建数据集
- `GET /datasets` - 获取数据集列表
- `GET /datasets/{id}` - 获取数据集详情
- `DELETE /datasets/{id}` - 删除数据集
- `GET /datasets/{id}/fields` - 获取字段信息
- `GET /datasets/{id}/preview` - 预览数据
- `DELETE /datasets/{id}/cache` - 清空缓存

### 数据查询
- `POST /query` - 执行复杂查询

### 文件上传
- `POST /upload/excel` - 上传Excel文件

## 前端开发指南

### 1. 文件上传

#### 上传Excel文件示例：
```javascript
const formData = new FormData();
formData.append('file', fileInput.files[0]);

const response = await fetch('/api/v1/upload/excel', {
  method: 'POST',
  body: formData
});

const result = await response.json();
// 返回: { file_path: "uploads/excel/20240115_143022_sales.xlsx", original_name: "sales.xlsx", size: 1048576 }
```

#### 文件上传限制：
- **支持格式**: .xlsx, .xls
- **文件大小**: 最大50MB
- **存储位置**: uploads/excel/目录下
- **文件命名**: 自动添加时间戳前缀避免冲突

#### 完整工作流程：
1. 上传Excel文件获取file_path
2. 使用file_path创建Excel数据源
3. 基于数据源创建数据集
4. 进行数据查询和分析

### 2. 数据源配置

#### Excel数据源示例：
```json
{
  "name": "销售数据Excel",
  "type": "excel",
  "config": {
    "file_path": "uploads/excel/20240115_143022_sales.xlsx"
  }
}
```

**注意**: file_path应使用文件上传接口返回的路径

#### MySQL数据源示例：
```json
{
  "name": "生产数据库",
  "type": "mysql",
  "config": {
    "dsn": "user:password@tcp(localhost:3306)/database?charset=utf8mb4"
  }
}
```

### 2. 查询构建

#### 基础查询示例：
```json
{
  "dataset_id": 1,
  "dimensions": ["category", "region"],
  "metrics": [
    {"field": "amount", "agg": "sum"},
    {"field": "*", "agg": "count"}
  ],
  "page": 1,
  "page_size": 20
}
```

#### 复杂查询示例：
```json
{
  "dataset_id": 1,
  "dimensions": ["category"],
  "metrics": [
    {"field": "amount", "agg": "sum"},
    {"field": "quantity", "agg": "avg"}
  ],
  "filters": [
    {
      "field": "date",
      "op": "between",
      "value": ["2024-01-01", "2024-12-31"]
    },
    {
      "field": "status",
      "op": "in",
      "value": ["active", "pending"]
    }
  ],
  "sort": [
    {"by": "sum_amount", "dir": "desc"}
  ],
  "page": 1,
  "page_size": 50
}
```

### 3. 字段类型说明

| 类型 | 描述 | 示例 |
|------|------|------|
| `string` | 字符串类型 | "产品A", "北京" |
| `number` | 数值类型 | 1000.5, 42 |
| `datetime` | 日期时间类型 | "2024-01-01", "2024-01-01 10:30:00" |
| `boolean` | 布尔类型 | true, false |

### 4. 聚合函数说明

| 函数 | 描述 | 适用字段类型 |
|------|------|-------------|
| `sum` | 求和 | number |
| `count` | 计数 | 所有类型（使用"*"计算总行数） |
| `avg` | 平均值 | number |

### 5. 过滤操作符说明

| 操作符 | 描述 | 值类型 | 示例 |
|--------|------|--------|------|
| `=` | 等于 | 单值 | `{"field": "status", "op": "=", "value": "active"}` |
| `>=` | 大于等于 | 单值 | `{"field": "amount", "op": ">=", "value": 1000}` |
| `<=` | 小于等于 | 单值 | `{"field": "amount", "op": "<=", "value": 5000}` |
| `in` | 包含于 | 数组 | `{"field": "category", "op": "in", "value": ["A", "B"]}` |
| `between` | 区间 | 两元素数组 | `{"field": "date", "op": "between", "value": ["2024-01-01", "2024-12-31"]}` |

### 6. 缓存机制

- **字段缓存**: 字段信息会被缓存以提高性能
- **TTL支持**: 可以设置缓存过期时间（`ttl_s`参数）
- **强制刷新**: 使用`force=true`参数强制刷新缓存
- **缓存清理**: 使用`DELETE /datasets/{id}/cache`清空缓存

### 7. 分页说明

- `page`: 页码，从1开始
- `page_size`: 每页大小，最大1000
- 响应中包含`total`字段表示总记录数

### 8. 错误处理

所有错误响应都遵循统一格式：
```json
{
  "error": "错误描述信息"
}
```

常见HTTP状态码：
- `200`: 成功
- `201`: 创建成功
- `400`: 请求参数错误
- `404`: 资源不存在
- `500`: 服务器内部错误

## 开发建议

### 1. 前端架构建议

```
前端应用
├── 数据源管理模块
│   ├── 数据源列表
│   ├── 创建数据源
│   └── 测试连接
├── 数据集管理模块
│   ├── 数据集列表
│   ├── 创建数据集
│   └── 字段管理
└── 查询分析模块
    ├── 查询构建器
    ├── 结果展示
    └── 图表可视化
```

### 2. 状态管理建议

- 缓存数据源和数据集列表
- 缓存字段信息（注意TTL）
- 保存用户的查询历史
- 管理查询状态（加载中、成功、失败）

### 3. 用户体验建议

- 提供数据预览功能
- 实现查询构建器的可视化界面
- 支持查询结果的多种展示方式（表格、图表）
- 提供查询模板和保存功能

### 4. 性能优化建议

- 合理使用字段缓存
- 实现查询结果的前端分页
- 对大数据集提供数据采样预览
- 实现查询防抖和节流

## 示例代码

### JavaScript/TypeScript 示例

```typescript
// API客户端基础类
class BIApiClient {
  private baseUrl = 'http://localhost:8080/api/v1';

  // 文件上传
  async uploadExcel(file: File) {
    const formData = new FormData();
    formData.append('file', file);
    
    const response = await fetch(`${this.baseUrl}/upload/excel`, {
      method: 'POST',
      body: formData
    });
    return response.json();
  }

  // 完整的Excel数据源创建流程
  async createExcelDataSourceFromFile(file: File, name: string) {
    // 1. 上传文件
    const uploadResult = await this.uploadExcel(file);
    
    // 2. 创建数据源
    const dataSource = await this.createDataSource({
      name: name,
      type: 'excel',
      config: {
        file_path: uploadResult.file_path
      }
    });
    
    return { uploadResult, dataSource };
  }

  async createDataSource(data: CreateDataSourceRequest) {
    const response = await fetch(`${this.baseUrl}/datasources`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    });
    return response.json();
  }

  async getDatasetFields(datasetId: number, ttl?: number) {
    const params = new URLSearchParams();
    if (ttl) params.set('ttl_s', ttl.toString());
    
    const response = await fetch(
      `${this.baseUrl}/datasets/${datasetId}/fields?${params}`
    );
    return response.json();
  }

  async executeQuery(query: QueryRequest) {
    const response = await fetch(`${this.baseUrl}/query`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(query)
    });
    return response.json();
  }
}
```

## 联系方式

如有问题或建议，请联系BI平台开发团队。