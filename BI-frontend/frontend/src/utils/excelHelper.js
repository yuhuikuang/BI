// Excel文件处理辅助工具

/**
 * 获取Excel文件的基本信息
 * @param {File} file - Excel文件对象
 * @returns {Object} 文件信息
 */
export function getExcelFileInfo(file) {
  return {
    name: file.name,
    size: formatFileSize(file.size),
    type: file.type,
    lastModified: new Date(file.lastModified).toLocaleString('zh-CN'),
    extension: getFileExtension(file.name)
  }
}

/**
 * 格式化文件大小
 * @param {number} bytes - 文件大小（字节）
 * @returns {string} 格式化后的文件大小
 */
function formatFileSize(bytes) {
  if (bytes === 0) return '0 Bytes'
  
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

/**
 * 获取文件扩展名
 * @param {string} filename - 文件名
 * @returns {string} 文件扩展名
 */
function getFileExtension(filename) {
  return filename.slice((filename.lastIndexOf('.') - 1 >>> 0) + 2)
}

/**
 * 验证Excel文件格式
 * @param {File} file - 文件对象
 * @returns {Object} 验证结果
 */
export function validateExcelFile(file) {
  const validExtensions = ['xlsx', 'xls']
  const validMimeTypes = [
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
    'application/vnd.ms-excel'
  ]
  
  const extension = getFileExtension(file.name).toLowerCase()
  const isValidExtension = validExtensions.includes(extension)
  const isValidMimeType = validMimeTypes.includes(file.type)
  
  return {
    isValid: isValidExtension && (isValidMimeType || file.type === ''),
    extension,
    mimeType: file.type,
    errors: [
      ...(!isValidExtension ? ['文件扩展名不正确，请选择.xlsx或.xls文件'] : []),
      ...(file.type && !isValidMimeType ? ['文件类型不正确'] : [])
    ]
  }
}

/**
 * 生成Excel测试数据源配置
 * @param {string} filename - 文件名
 * @returns {Object} 数据源配置
 */
export function generateExcelDataSourceConfig(filename) {
  return {
    name: filename.replace(/\.[^/.]+$/, '') + '_数据源',
    type: 'excel',
    description: `从${filename}创建的Excel数据源`,
    config: {
      file_path: `/uploads/${filename}`
    }
  }
}

/**
 * 生成测试建议
 * @param {string} filename - 文件名
 * @returns {Array} 测试建议列表
 */
export function generateTestSuggestions(filename) {
  return [
    {
      title: '数据源创建',
      description: `使用${filename}创建Excel类型的数据源`,
      action: 'create_datasource'
    },
    {
      title: '工作表选择',
      description: '选择包含数据的工作表创建数据集',
      action: 'select_worksheet'
    },
    {
      title: '字段分析',
      description: '查看Excel中的字段类型和数据分布',
      action: 'analyze_fields'
    },
    {
      title: '数据查询',
      description: '配置维度和度量进行数据分析',
      action: 'query_data'
    },
    {
      title: '结果验证',
      description: '验证查询结果的准确性和完整性',
      action: 'validate_results'
    }
  ]
}

/**
 * 获取常见的Excel数据类型映射
 * @returns {Object} 数据类型映射
 */
export function getExcelDataTypeMapping() {
  return {
    'string': {
      label: '文本',
      color: 'default',
      description: '字符串类型数据，适合作为维度'
    },
    'number': {
      label: '数值',
      color: 'success',
      description: '数值类型数据，适合作为度量'
    },
    'datetime': {
      label: '日期时间',
      color: 'warning',
      description: '日期时间类型，适合作为时间维度'
    },
    'boolean': {
      label: '布尔',
      color: 'info',
      description: '布尔类型数据，适合作为筛选条件'
    }
  }
}

export default {
  getExcelFileInfo,
  validateExcelFile,
  generateExcelDataSourceConfig,
  generateTestSuggestions,
  getExcelDataTypeMapping
}