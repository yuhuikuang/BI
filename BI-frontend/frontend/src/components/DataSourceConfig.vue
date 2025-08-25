<template>
  <div class="datasource-config">
    <!-- 数据源类型选择 -->
    <el-form :model="form" label-width="80px" size="small">
      <el-form-item label="数据源类型">
        <el-radio-group v-model="form.type" @change="onTypeChange">
          <el-radio value="excel">Excel文件</el-radio>
          <el-radio value="mysql">MySQL数据库</el-radio>
        </el-radio-group>
      </el-form-item>
      
      <el-form-item label="数据源名称">
        <el-input v-model="form.name" placeholder="请输入数据源名称" />
      </el-form-item>
      
      <!-- Excel配置 -->
      <template v-if="form.type === 'excel'">
        <el-form-item label="Excel文件">
          <div class="test-file-hint" v-if="!fileList.length">
            <el-alert
              title="测试提示"
              type="info"
              :closable="false"
              show-icon
            >
              <p>项目根目录下有测试文件 <strong>job20250822.xlsx</strong>，您可以直接上传此文件进行功能测试。</p>
              <p>该文件包含店号、店名、销售额等字段，适合进行BI数据分析演示。</p>
            </el-alert>
          </div>
          
          <el-upload
            ref="uploadRef"
            class="upload-demo"
            :auto-upload="false"
            :on-change="handleFileChange"
            :file-list="fileList"
            accept=".xlsx,.xls"
            :limit="1"
          >
            <el-button type="primary" :icon="Upload">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">
                支持 .xlsx 和 .xls 格式文件
              </div>
            </template>
          </el-upload>
        </el-form-item>
      </template>
      
      <!-- MySQL配置 -->
      <template v-if="form.type === 'mysql'">
        <el-form-item label="主机地址">
          <el-input v-model="mysqlConfig.host" placeholder="localhost" />
        </el-form-item>
        <el-form-item label="端口">
          <el-input-number v-model="mysqlConfig.port" :min="1" :max="65535" placeholder="3306" />
        </el-form-item>
        <el-form-item label="数据库名">
          <el-input v-model="mysqlConfig.database" placeholder="数据库名称" />
        </el-form-item>
        <el-form-item label="用户名">
          <el-input v-model="mysqlConfig.username" placeholder="用户名" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="mysqlConfig.password" type="password" placeholder="密码" show-password />
        </el-form-item>
      </template>
      
      <!-- 操作按钮 -->
      <el-form-item>
        <el-button type="primary" @click="createDataSource" :loading="loading">
          创建数据源
        </el-button>
        <el-button v-if="form.type === 'mysql'" @click="testConnection" :loading="testLoading">
          测试连接
        </el-button>
      </el-form-item>
    </el-form>
    
    <!-- 数据源列表 -->
    <el-divider>已有数据源</el-divider>
    <div class="datasource-list">
      <el-empty v-if="dataSources.length === 0" description="暂无数据源" :image-size="60" />
      <div v-else>
        <div 
          v-for="ds in dataSources" 
          :key="ds.id"
          class="datasource-item"
          :class="{ active: selectedDataSource?.id === ds.id }"
          @click="selectDataSource(ds)"
        >
          <div class="ds-info">
            <el-tag :type="ds.type === 'excel' ? 'success' : 'primary'" size="small">
              {{ ds.type.toUpperCase() }}
            </el-tag>
            <span class="ds-name">{{ ds.name }}</span>
          </div>
          <el-button 
            type="danger" 
            size="small" 
            :icon="Delete" 
            @click.stop="deleteDataSource(ds.id)"
            circle
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Upload, Delete } from '@element-plus/icons-vue'
import { dataSourceAPI } from '../services/api'

// 定义事件
const emit = defineEmits(['datasource-selected'])

// 响应式数据
const form = reactive({
  type: 'excel',
  name: ''
})

const mysqlConfig = reactive({
  host: 'localhost',
  port: 3306,
  database: '',
  username: '',
  password: ''
})

const fileList = ref([])
const uploadRef = ref()
const loading = ref(false)
const testLoading = ref(false)
const dataSources = ref([])
const selectedDataSource = ref(null)

// 方法
const onTypeChange = () => {
  form.name = ''
  fileList.value = []
  Object.assign(mysqlConfig, {
    host: 'localhost',
    port: 3306,
    database: '',
    username: '',
    password: ''
  })
}

const handleFileChange = (file) => {
  fileList.value = [file]
  if (!form.name) {
    form.name = file.name.replace(/\.[^/.]+$/, '')
  }
  
  // 检查是否是测试文件
  if (file.name === 'job20250822.xlsx') {
    ElMessage.success('检测到测试文件 job20250822.xlsx，这是一个很好的测试数据源！')
  }
}

const testConnection = async () => {
  if (!mysqlConfig.host || !mysqlConfig.database || !mysqlConfig.username) {
    ElMessage.warning('请填写完整的数据库连接信息')
    return
  }
  
  testLoading.value = true
  try {
    const dsn = `${mysqlConfig.username}:${mysqlConfig.password}@tcp(${mysqlConfig.host}:${mysqlConfig.port})/${mysqlConfig.database}?charset=utf8mb4`
    
    // 创建临时数据源进行测试
    const tempDataSource = await dataSourceAPI.create({
      name: 'temp_test',
      type: 'mysql',
      config: { dsn }
    })
    
    // 测试连接
    await dataSourceAPI.test(tempDataSource.id)
    
    // 删除临时数据源
    await dataSourceAPI.delete(tempDataSource.id)
    
    ElMessage.success('数据库连接测试成功')
  } catch (error) {
    ElMessage.error('数据库连接测试失败: ' + (error.response?.data?.error || error.message))
  } finally {
    testLoading.value = false
  }
}

const createDataSource = async () => {
  if (!form.name) {
    ElMessage.warning('请输入数据源名称')
    return
  }
  
  if (form.type === 'excel' && fileList.value.length === 0) {
    ElMessage.warning('请选择Excel文件')
    return
  }
  
  if (form.type === 'mysql' && (!mysqlConfig.host || !mysqlConfig.database || !mysqlConfig.username)) {
    ElMessage.warning('请填写完整的数据库连接信息')
    return
  }
  
  loading.value = true
  try {
    let config
    if (form.type === 'excel') {
      // 先上传Excel文件到服务器
      ElMessage.info('正在上传Excel文件...')
      const uploadResult = await dataSourceAPI.uploadFile(fileList.value[0].raw)
      
      config = {
        file_path: uploadResult.file_path
      }
      
      ElMessage.success('Excel文件上传成功')
    } else {
      config = {
        dsn: `${mysqlConfig.username}:${mysqlConfig.password}@tcp(${mysqlConfig.host}:${mysqlConfig.port})/${mysqlConfig.database}?charset=utf8mb4`
      }
    }
    
    const dataSource = await dataSourceAPI.create({
      name: form.name,
      type: form.type,
      config
    })
    
    ElMessage.success('数据源创建成功，正在自动选择...')
    await loadDataSources()
    
    // 自动选择刚创建的数据源
    selectDataSource(dataSource)
    
    // 重置表单
    form.name = ''
    fileList.value = []
    Object.assign(mysqlConfig, {
      host: 'localhost',
      port: 3306,
      database: '',
      username: '',
      password: ''
    })
    
  } catch (error) {
    if (form.type === 'excel' && error.message.includes('upload')) {
      ElMessage.error('Excel文件上传失败: ' + (error.response?.data?.error || error.message))
    } else {
      ElMessage.error('创建数据源失败: ' + (error.response?.data?.error || error.message))
    }
  } finally {
    loading.value = false
  }
}

const loadDataSources = async () => {
  try {
    dataSources.value = await dataSourceAPI.list()
  } catch (error) {
    console.error('加载数据源列表失败:', error)
  }
}

const selectDataSource = (dataSource) => {
  selectedDataSource.value = dataSource
  console.log('选择数据源:', dataSource)
  emit('datasource-selected', dataSource.id)
}

const deleteDataSource = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这个数据源吗？', '确认删除', {
      type: 'warning'
    })
    
    await dataSourceAPI.delete(id)
    ElMessage.success('数据源删除成功')
    await loadDataSources()
    
    // 如果删除的是当前选中的数据源，清空选择
    if (selectedDataSource.value?.id === id) {
      selectedDataSource.value = null
      emit('datasource-selected', null)
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除数据源失败: ' + (error.response?.data?.error || error.message))
    }
  }
}

// 生命周期
onMounted(() => {
  loadDataSources()
})
</script>

<style scoped>
.datasource-config {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.upload-demo {
  width: 100%;
}

.test-file-hint {
  margin-bottom: 16px;
}

.test-file-hint p {
  margin: 8px 0;
  font-size: 14px;
}

.test-file-hint strong {
  color: #409eff;
  font-weight: 600;
}

.datasource-list {
  flex: 1;
  overflow-y: auto;
}

.datasource-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  margin-bottom: 8px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s;
}

.datasource-item:hover {
  border-color: #409eff;
  background-color: #f0f9ff;
}

.datasource-item.active {
  border-color: #409eff;
  background-color: #e6f7ff;
}

.ds-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.ds-name {
  font-size: 14px;
  color: #303133;
}

:deep(.el-form-item) {
  margin-bottom: 16px;
}

:deep(.el-form-item__label) {
  font-size: 12px;
}
</style>