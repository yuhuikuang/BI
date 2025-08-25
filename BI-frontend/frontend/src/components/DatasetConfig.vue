<template>
  <div class="dataset-config">
    <div v-if="!datasourceId" class="no-datasource">
      <el-empty description="请先选择数据源" :image-size="60" />
    </div>
    
    <div v-else>
      <!-- 创建数据集表单 -->
      <el-form :model="form" label-width="80px" size="small">
        <el-form-item label="实体名称">
          <el-select 
            v-model="form.entity" 
            placeholder="请选择表名或工作表"
            style="width: 100%"
            @change="onEntityChange"
          >
            <el-option 
              v-for="entity in entities" 
              :key="entity" 
              :label="entity" 
              :value="entity"
            />
          </el-select>
          <el-button 
            type="text" 
            size="small" 
            @click="loadEntities" 
            :loading="entitiesLoading"
            style="margin-top: 4px;"
          >
            刷新列表
          </el-button>
        </el-form-item>
        
        <el-form-item label="显示名称">
          <el-input v-model="form.displayName" placeholder="数据集显示名称" />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="createDataset" :loading="loading">
            创建数据集
          </el-button>
        </el-form-item>
      </el-form>
      
      <!-- 数据集列表 -->
      <el-divider>已有数据集</el-divider>
      <div class="dataset-list">
        <el-empty v-if="datasets.length === 0" description="暂无数据集" :image-size="60" />
        <div v-else>
          <div 
            v-for="dataset in datasets" 
            :key="dataset.id"
            class="dataset-item"
            :class="{ active: selectedDataset?.id === dataset.id }"
            @click="selectDataset(dataset)"
          >
            <div class="dataset-info">
              <div class="dataset-name">{{ dataset.display_name }}</div>
              <div class="dataset-entity">{{ dataset.entity }}</div>
            </div>
            <div class="dataset-actions">
              <el-button 
                type="primary" 
                size="small" 
                @click.stop="loadFields(dataset.id)"
                :loading="fieldsLoading"
              >
                加载字段
              </el-button>
              <el-button 
                type="danger" 
                size="small" 
                :icon="Delete" 
                @click.stop="deleteDataset(dataset.id)"
                circle
              />
            </div>
          </div>
        </div>
      </div>
      
      <!-- 字段信息 -->
      <template v-if="fields.length > 0">
        <el-divider>字段信息</el-divider>
        <div class="fields-info">
          <div class="fields-header">
            <span>共 {{ fields.length }} 个字段</span>
            <el-button 
              type="text" 
              size="small" 
              @click="refreshFields"
              :loading="fieldsLoading"
            >
              刷新字段
            </el-button>
          </div>
          <div class="fields-list">
            <div v-for="field in fields" :key="field.name" class="field-item">
              <div class="field-name">{{ field.name }}</div>
              <div class="field-type">
                <el-tag 
                  :type="getFieldTypeColor(field.type)" 
                  size="small"
                >
                  {{ field.type }}
                </el-tag>
                <el-tag v-if="field.is_numeric" type="success" size="small">数值</el-tag>
                <el-tag v-if="field.is_datetime" type="warning" size="small">日期</el-tag>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete } from '@element-plus/icons-vue'
import { dataSourceAPI, datasetAPI } from '../services/api'

// Props
const props = defineProps({
  datasourceId: {
    type: Number,
    default: null
  }
})

// 定义事件
const emit = defineEmits(['dataset-selected', 'fields-loaded'])

// 响应式数据
const form = reactive({
  entity: '',
  displayName: ''
})

const entities = ref([])
const datasets = ref([])
const fields = ref([])
const selectedDataset = ref(null)
const loading = ref(false)
const entitiesLoading = ref(false)
const fieldsLoading = ref(false)

// 方法
const loadEntities = async () => {
  if (!props.datasourceId) return
  
  entitiesLoading.value = true
  try {
    // 获取数据源信息
    const dataSource = await dataSourceAPI.get(props.datasourceId)
    
    if (dataSource.type === 'excel') {
      // 获取Excel工作表列表
      const result = await dataSourceAPI.getSheets(props.datasourceId)
      entities.value = result.sheets || []
    } else if (dataSource.type === 'mysql') {
      // 对于MySQL，这里需要后端提供获取表列表的接口
      // 暂时使用模拟数据
      entities.value = ['users', 'orders', 'products', 'sales']
    }
  } catch (error) {
    ElMessage.error('获取实体列表失败: ' + (error.response?.data?.error || error.message))
    entities.value = []
  } finally {
    entitiesLoading.value = false
  }
}

const onEntityChange = () => {
  if (!form.displayName && form.entity) {
    form.displayName = form.entity + '数据集'
  }
}

const createDataset = async () => {
  if (!form.entity || !form.displayName) {
    ElMessage.warning('请填写完整信息')
    return
  }
  
  loading.value = true
  try {
    const dataset = await datasetAPI.create({
      datasource_id: props.datasourceId,
      entity: form.entity,
      display_name: form.displayName
    })
    
    ElMessage.success('数据集创建成功，正在自动加载字段...')
    await loadDatasets()
    
    // 自动选择刚创建的数据集并加载字段
    selectDataset(dataset)
    await loadFields(dataset.id)
    
    // 提示用户数据已准备就绪
    setTimeout(() => {
      ElMessage.success('字段加载完成，数据查询已自动执行！')
    }, 1500)
    
    // 重置表单
    form.entity = ''
    form.displayName = ''
  } catch (error) {
    ElMessage.error('创建数据集失败: ' + (error.response?.data?.error || error.message))
  } finally {
    loading.value = false
  }
}

const loadDatasets = async () => {
  if (!props.datasourceId) return
  
  try {
    const allDatasets = await datasetAPI.list()
    // 过滤出当前数据源的数据集
    datasets.value = allDatasets.filter(ds => ds.datasource_id === props.datasourceId)
  } catch (error) {
    console.error('加载数据集列表失败:', error)
    datasets.value = []
  }
}

const selectDataset = (dataset) => {
  selectedDataset.value = dataset
  emit('dataset-selected', dataset.id)
}

const deleteDataset = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这个数据集吗？', '确认删除', {
      type: 'warning'
    })
    
    await datasetAPI.delete(id)
    ElMessage.success('数据集删除成功')
    await loadDatasets()
    
    // 如果删除的是当前选中的数据集，清空选择
    if (selectedDataset.value?.id === id) {
      selectedDataset.value = null
      fields.value = []
      emit('dataset-selected', null)
      emit('fields-loaded', [])
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除数据集失败: ' + (error.response?.data?.error || error.message))
    }
  }
}

const loadFields = async (datasetId) => {
  fieldsLoading.value = true
  try {
    const result = await datasetAPI.getFields(datasetId)
    fields.value = result.fields || []
    emit('fields-loaded', fields.value)
    
    // 如果不是当前选中的数据集，则选中它
    if (selectedDataset.value?.id !== datasetId) {
      const dataset = datasets.value.find(ds => ds.id === datasetId)
      if (dataset) {
        selectDataset(dataset)
      }
    }
  } catch (error) {
    ElMessage.error('加载字段信息失败: ' + (error.response?.data?.error || error.message))
    fields.value = []
  } finally {
    fieldsLoading.value = false
  }
}

const refreshFields = () => {
  if (selectedDataset.value) {
    loadFields(selectedDataset.value.id)
  }
}

const getFieldTypeColor = (type) => {
  const colorMap = {
    'string': '',
    'number': 'success',
    'datetime': 'warning',
    'boolean': 'info'
  }
  return colorMap[type] || ''
}

// 监听数据源变化
watch(() => props.datasourceId, (newId) => {
  if (newId) {
    loadEntities()
    loadDatasets()
  } else {
    entities.value = []
    datasets.value = []
    fields.value = []
    selectedDataset.value = null
  }
  
  // 重置表单
  form.entity = ''
  form.displayName = ''
})

// 生命周期
onMounted(() => {
  if (props.datasourceId) {
    loadEntities()
    loadDatasets()
  }
})
</script>

<style scoped>
.dataset-config {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.no-datasource {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.dataset-list {
  flex: 1;
  overflow-y: auto;
  max-height: 200px;
}

.dataset-item {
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

.dataset-item:hover {
  border-color: #409eff;
  background-color: #f0f9ff;
}

.dataset-item.active {
  border-color: #409eff;
  background-color: #e6f7ff;
}

.dataset-info {
  flex: 1;
}

.dataset-name {
  font-size: 14px;
  color: #303133;
  font-weight: 500;
}

.dataset-entity {
  font-size: 12px;
  color: #909399;
  margin-top: 2px;
}

.dataset-actions {
  display: flex;
  gap: 8px;
}

.fields-info {
  border-top: 1px solid #e4e7ed;
  padding-top: 12px;
}

.fields-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  font-size: 12px;
  color: #606266;
}

.fields-list {
  max-height: 150px;
  overflow-y: auto;
}

.field-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 8px;
  margin-bottom: 4px;
  background-color: #f8f9fa;
  border-radius: 4px;
}

.field-name {
  font-size: 12px;
  color: #303133;
  font-weight: 500;
}

.field-type {
  display: flex;
  gap: 4px;
}

:deep(.el-form-item) {
  margin-bottom: 16px;
}

:deep(.el-form-item__label) {
  font-size: 12px;
}
</style>