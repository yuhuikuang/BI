import axios from 'axios'

// 创建axios实例
const api = axios.create({
  baseURL: 'http://localhost:8080/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
api.interceptors.request.use(
  config => {
    console.log('API Request:', config.method?.toUpperCase(), config.url, config.data)
    return config
  },
  error => {
    console.error('Request Error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
api.interceptors.response.use(
  response => {
    console.log('API Response:', response.status, response.data)
    return response.data
  },
  error => {
    console.error('Response Error:', error.response?.data || error.message)
    throw error
  }
)

// 数据源相关API
export const dataSourceAPI = {
  // 创建数据源
  create(data) {
    return api.post('/datasources', data)
  },
  
  // 获取数据源列表
  list() {
    return api.get('/datasources')
  },
  
  // 获取数据源详情
  get(id) {
    return api.get(`/datasources/${id}`)
  },
  
  // 删除数据源
  delete(id) {
    return api.delete(`/datasources/${id}`)
  },
  
  // 测试数据源连接
  test(id) {
    return api.post(`/datasources/${id}/test`)
  },
  
  // 获取Excel工作表列表
  getSheets(id) {
    return api.get(`/datasources/${id}/sheets`)
  },
  
  // 上传Excel文件
  uploadFile(file) {
    const formData = new FormData()
    formData.append('file', file)
    
    return api.post('/upload/excel', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      },
      timeout: 60000 // 文件上传可能需要更长时间
    })
  }
}

// 数据集相关API
export const datasetAPI = {
  // 创建数据集
  create(data) {
    return api.post('/datasets', data)
  },
  
  // 获取数据集列表
  list() {
    return api.get('/datasets')
  },
  
  // 获取数据集详情
  get(id) {
    return api.get(`/datasets/${id}`)
  },
  
  // 删除数据集
  delete(id) {
    return api.delete(`/datasets/${id}`)
  },
  
  // 获取数据集字段信息
  getFields(id, params = {}) {
    return api.get(`/datasets/${id}/fields`, { params })
  },
  
  // 清空数据集缓存
  clearCache(id) {
    return api.delete(`/datasets/${id}/cache`)
  },
  
  // 预览数据集数据
  preview(id, params = {}) {
    return api.get(`/datasets/${id}/preview`, { params })
  }
}

// 查询相关API
export const queryAPI = {
  // 执行查询
  execute(data) {
    return api.post('/query', data)
  }
}

// 导出executeQuery函数以便直接使用
export const executeQuery = (data) => {
  return queryAPI.execute(data)
}

export default api