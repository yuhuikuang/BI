<template>
  <div class="query-config">
    <div v-if="fields.length === 0" class="no-fields">
      <el-empty description="请先加载字段信息" :image-size="60" />
    </div>
    
    <div v-else class="config-content">
      <!-- 维度选择 -->
      <div class="config-section">
        <div class="section-title">
          <el-icon><Grid /></el-icon>
          <span>维度字段</span>
        </div>
        <el-select 
          v-model="queryForm.dimensions" 
          multiple 
          placeholder="选择维度字段"
          style="width: 100%"
          size="small"
        >
          <el-option 
            v-for="field in dimensionFields" 
            :key="field.name" 
            :label="field.name" 
            :value="field.name"
          >
            <span>{{ field.name }}</span>
            <el-tag :type="getFieldTypeColor(field.type)" size="small" style="margin-left: 8px;">
              {{ field.type }}
            </el-tag>
          </el-option>
        </el-select>
      </div>
      
      <!-- 指标选择 -->
      <div class="config-section">
        <div class="section-title">
          <el-icon><DataAnalysis /></el-icon>
          <span>指标字段</span>
        </div>
        <div class="metrics-config">
          <div v-for="(metric, index) in queryForm.metrics" :key="index" class="metric-item">
            <el-select 
              v-model="metric.field" 
              placeholder="选择字段"
              style="flex: 1"
              size="small"
            >
              <el-option label="计数(*)" value="*" />
              <el-option 
                v-for="field in metricFields" 
                :key="field.name" 
                :label="field.name" 
                :value="field.name"
              >
                <span>{{ field.name }}</span>
                <el-tag type="success" size="small" style="margin-left: 8px;">
                  {{ field.type }}
                </el-tag>
              </el-option>
            </el-select>
            
            <el-select 
              v-model="metric.agg" 
              placeholder="聚合函数"
              style="width: 100px; margin-left: 8px;"
              size="small"
            >
              <el-option label="求和" value="sum" :disabled="metric.field === '*'" />
              <el-option label="计数" value="count" />
              <el-option label="平均" value="avg" :disabled="metric.field === '*'" />
            </el-select>
            
            <el-button 
              type="danger" 
              :icon="Delete" 
              size="small" 
              @click="removeMetric(index)"
              circle
              style="margin-left: 8px;"
            />
          </div>
          
          <el-button 
            type="primary" 
            :icon="Plus" 
            size="small" 
            @click="addMetric"
            style="width: 100%; margin-top: 8px;"
          >
            添加指标
          </el-button>
        </div>
      </div>
      
      <!-- 过滤条件 -->
      <div class="config-section">
        <div class="section-title">
          <el-icon><Filter /></el-icon>
          <span>过滤条件</span>
        </div>
        <div class="filters-config">
          <div v-for="(filter, index) in queryForm.filters" :key="index" class="filter-item">
            <el-select 
              v-model="filter.field" 
              placeholder="选择字段"
              style="flex: 1"
              size="small"
              @change="onFilterFieldChange(index)"
            >
              <el-option 
                v-for="field in fields" 
                :key="field.name" 
                :label="field.name" 
                :value="field.name"
              />
            </el-select>
            
            <el-select 
              v-model="filter.op" 
              placeholder="操作符"
              style="width: 100px; margin-left: 8px;"
              size="small"
              @change="onFilterOpChange(index)"
            >
              <el-option label="等于" value="=" />
              <el-option label="大于等于" value=">=" />
              <el-option label="小于等于" value="<=" />
              <el-option label="包含" value="in" />
              <el-option label="范围" value="between" />
            </el-select>
            
            <!-- 单值输入 -->
            <el-input 
              v-if="filter.op && !['in', 'between'].includes(filter.op)"
              v-model="filter.value"
              placeholder="输入值"
              style="flex: 1; margin-left: 8px;"
              size="small"
            />
            
            <!-- 多值输入 -->
            <el-select 
              v-else-if="filter.op === 'in'"
              v-model="filter.value"
              multiple
              allow-create
              filterable
              placeholder="输入多个值"
              style="flex: 1; margin-left: 8px;"
              size="small"
            >
            </el-select>
            
            <!-- 范围输入 -->
            <div v-else-if="filter.op === 'between'" style="flex: 1; margin-left: 8px; display: flex; gap: 4px;">
              <el-input 
                v-model="filter.value[0]"
                placeholder="起始值"
                size="small"
              />
              <span style="line-height: 24px;">-</span>
              <el-input 
                v-model="filter.value[1]"
                placeholder="结束值"
                size="small"
              />
            </div>
            
            <el-button 
              type="danger" 
              :icon="Delete" 
              size="small" 
              @click="removeFilter(index)"
              circle
              style="margin-left: 8px;"
            />
          </div>
          
          <el-button 
            type="primary" 
            :icon="Plus" 
            size="small" 
            @click="addFilter"
            style="width: 100%; margin-top: 8px;"
          >
            添加过滤条件
          </el-button>
        </div>
      </div>
      
      <!-- 分页设置 -->
      <div class="config-section">
        <div class="section-title">
          <el-icon><Document /></el-icon>
          <span>分页设置</span>
        </div>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-input-number 
              v-model="queryForm.page" 
              :min="1" 
              placeholder="页码"
              size="small"
              style="width: 100%"
            />
          </el-col>
          <el-col :span="12">
            <el-input-number 
              v-model="queryForm.pageSize" 
              :min="1" 
              :max="1000" 
              placeholder="每页大小"
              size="small"
              style="width: 100%"
            />
          </el-col>
        </el-row>
      </div>
      
      <!-- 执行查询按钮 -->
      <div class="query-actions">
        <el-button 
          type="primary" 
          @click="executeQuery" 
          :loading="loading"
          :disabled="!canExecuteQuery"
          style="width: 100%"
        >
          <el-icon><Search /></el-icon>
          执行查询
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { 
  Grid, 
  DataAnalysis, 
  Filter, 
  Document, 
  Search, 
  Plus, 
  Delete 
} from '@element-plus/icons-vue'
import { queryAPI } from '../services/api'

// Props
const props = defineProps({
  fields: {
    type: Array,
    default: () => []
  },
  datasetId: {
    type: Number,
    default: null
  }
})

// 定义事件
const emit = defineEmits(['query-execute'])

// 响应式数据
const queryForm = reactive({
  dimensions: [],
  metrics: [{ field: '*', agg: 'count' }],
  filters: [],
  page: 1,
  pageSize: 20
})

const loading = ref(false)

// 计算属性
const dimensionFields = computed(() => {
  return props.fields.filter(field => !field.is_numeric || field.type === 'string')
})

const metricFields = computed(() => {
  return props.fields.filter(field => field.is_numeric)
})

const canExecuteQuery = computed(() => {
  return props.datasetId && queryForm.metrics.length > 0 && 
         queryForm.metrics.every(m => m.field && m.agg)
})

// 方法
const addMetric = () => {
  queryForm.metrics.push({ field: '', agg: 'sum' })
}

const removeMetric = (index) => {
  if (queryForm.metrics.length > 1) {
    queryForm.metrics.splice(index, 1)
  } else {
    ElMessage.warning('至少需要保留一个指标')
  }
}

const addFilter = () => {
  queryForm.filters.push({ field: '', op: '=', value: '' })
}

const removeFilter = (index) => {
  queryForm.filters.splice(index, 1)
}

const onFilterFieldChange = (index) => {
  // 重置操作符和值
  queryForm.filters[index].op = '='
  queryForm.filters[index].value = ''
}

const onFilterOpChange = (index) => {
  const filter = queryForm.filters[index]
  if (filter.op === 'between') {
    filter.value = ['', '']
  } else if (filter.op === 'in') {
    filter.value = []
  } else {
    filter.value = ''
  }
}

const executeQuery = async () => {
  if (!canExecuteQuery.value) {
    ElMessage.warning('请完善查询配置')
    return
  }
  
  // 验证指标配置
  const invalidMetrics = queryForm.metrics.filter(m => !m.field || !m.agg)
  if (invalidMetrics.length > 0) {
    ElMessage.warning('请完善指标配置')
    return
  }
  
  // 验证过滤条件
  const invalidFilters = queryForm.filters.filter(f => {
    if (!f.field || !f.op) return true
    if (f.op === 'between') {
      return !Array.isArray(f.value) || f.value.length !== 2 || !f.value[0] || !f.value[1]
    }
    if (f.op === 'in') {
      return !Array.isArray(f.value) || f.value.length === 0
    }
    return !f.value
  })
  
  if (invalidFilters.length > 0) {
    ElMessage.warning('请完善过滤条件配置')
    return
  }
  
  loading.value = true
  try {
    const queryData = {
      dataset_id: props.datasetId,
      dimensions: queryForm.dimensions,
      metrics: queryForm.metrics,
      filters: queryForm.filters.filter(f => f.field && f.op && f.value),
      page: queryForm.page,
      page_size: queryForm.pageSize
    }
    
    console.log('执行查询:', queryData)
    const result = await queryAPI.execute(queryData)
    
    ElMessage.success('查询执行成功')
    emit('query-execute', result)
  } catch (error) {
    ElMessage.error('查询执行失败: ' + (error.response?.data?.error || error.message))
  } finally {
    loading.value = false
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

// 监听字段变化，重置查询配置
watch(() => props.fields, (newFields) => {
  if (newFields.length === 0) {
    queryForm.dimensions = []
    queryForm.metrics = [{ field: '*', agg: 'count' }]
    queryForm.filters = []
  }
})

// 监听数据集变化，重置查询配置
watch(() => props.datasetId, () => {
  queryForm.dimensions = []
  queryForm.metrics = [{ field: '*', agg: 'count' }]
  queryForm.filters = []
  queryForm.page = 1
})
</script>

<style scoped>
.query-config {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.no-fields {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.config-content {
  flex: 1;
  overflow-y: auto;
}

.config-section {
  margin-bottom: 16px;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
}

.metrics-config,
.filters-config {
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 8px;
  background-color: #fafafa;
}

.metric-item,
.filter-item {
  display: flex;
  align-items: center;
  margin-bottom: 8px;
}

.metric-item:last-child,
.filter-item:last-child {
  margin-bottom: 0;
}

.query-actions {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #e4e7ed;
}

:deep(.el-select) {
  width: 100%;
}

:deep(.el-input-number) {
  width: 100%;
}
</style>