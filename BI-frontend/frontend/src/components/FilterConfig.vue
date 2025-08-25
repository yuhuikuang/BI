<template>
  <div class="filter-config">
    <div class="filter-header">
      <h3>过滤条件</h3>
      <el-button size="small" type="primary" @click="addFilter" :disabled="!availableFields.length">
        <el-icon><Plus /></el-icon>
        添加条件
      </el-button>
    </div>
    
    <div class="filter-content">
      <div v-if="filters.length === 0" class="empty-filters">
        <el-empty description="暂无过滤条件" :image-size="60">
          <el-button type="primary" @click="addFilter" :disabled="!availableFields.length">
            添加第一个过滤条件
          </el-button>
        </el-empty>
      </div>
      
      <div v-else class="filter-list">
        <div 
          v-for="(filter, index) in filters" 
          :key="filter.id"
          class="filter-item"
        >
          <div class="filter-row">
            <!-- 逻辑连接符 -->
            <div v-if="index > 0" class="logic-operator">
              <el-select v-model="filter.logic" size="small" style="width: 60px">
                <el-option label="且" value="AND"></el-option>
                <el-option label="或" value="OR"></el-option>
              </el-select>
            </div>
            
            <!-- 字段选择 -->
            <div class="filter-field">
              <el-select 
                v-model="filter.field" 
                placeholder="选择字段"
                size="small"
                @change="onFieldChange(filter)"
              >
                <el-option 
                  v-for="field in availableFields"
                  :key="field.name"
                  :label="field.label || field.name"
                  :value="field.name"
                >
                  <span>{{ field.label || field.name }}</span>
                  <el-tag size="small" :type="getFieldTypeColor(field.type)" style="margin-left: 8px">
                    {{ getFieldTypeLabel(field.type) }}
                  </el-tag>
                </el-option>
              </el-select>
            </div>
            
            <!-- 操作符选择 -->
            <div class="filter-operator">
              <el-select 
                v-model="filter.operator" 
                placeholder="操作符"
                size="small"
                :disabled="!filter.field"
              >
                <el-option 
                  v-for="op in getAvailableOperators(filter)"
                  :key="op.value"
                  :label="op.label"
                  :value="op.value"
                ></el-option>
              </el-select>
            </div>
            
            <!-- 值输入 -->
            <div class="filter-value">
              <!-- 文本输入 -->
              <el-input 
                v-if="isTextInput(filter)"
                v-model="filter.value"
                placeholder="输入值"
                size="small"
                :disabled="!filter.operator"
              />
              
              <!-- 数值输入 -->
              <el-input-number 
                v-else-if="isNumberInput(filter)"
                v-model="filter.value"
                placeholder="输入数值"
                size="small"
                :disabled="!filter.operator"
                style="width: 100%"
              />
              
              <!-- 日期选择 -->
              <el-date-picker 
                v-else-if="isDateInput(filter)"
                v-model="filter.value"
                type="date"
                placeholder="选择日期"
                size="small"
                :disabled="!filter.operator"
                style="width: 100%"
              />
              
              <!-- 多选输入 -->
              <el-select 
                v-else-if="isMultiSelect(filter)"
                v-model="filter.value"
                multiple
                placeholder="选择值"
                size="small"
                :disabled="!filter.operator"
                style="width: 100%"
              >
                <el-option 
                  v-for="option in getFieldOptions(filter)"
                  :key="option"
                  :label="option"
                  :value="option"
                ></el-option>
              </el-select>
            </div>
            
            <!-- 删除按钮 -->
            <div class="filter-actions">
              <el-button 
                size="small" 
                type="danger" 
                text 
                @click="removeFilter(index)"
              >
                <el-icon><Delete /></el-icon>
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <div class="filter-footer" v-if="filters.length > 0">
      <div class="filter-summary">
        <el-text type="info" size="small">
          共 {{ filters.length }} 个过滤条件
        </el-text>
      </div>
      <div class="filter-actions">
        <el-button size="small" @click="clearFilters">
          清空
        </el-button>
        <el-button size="small" type="primary" @click="applyFilters">
          应用过滤
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { Plus, Delete } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

const props = defineProps({
  fields: {
    type: Array,
    default: () => []
  },
  modelValue: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['update:modelValue', 'apply', 'change'])

// 过滤条件列表
const filters = ref([])
let filterId = 0

// 可用字段
const availableFields = computed(() => {
  return props.fields || []
})

// 操作符定义
const operators = {
  string: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '包含', value: 'contains' },
    { label: '不包含', value: 'not_contains' },
    { label: '开始于', value: 'starts_with' },
    { label: '结束于', value: 'ends_with' },
    { label: '为空', value: 'is_null' },
    { label: '不为空', value: 'is_not_null' },
    { label: '在列表中', value: 'in' },
    { label: '不在列表中', value: 'not_in' }
  ],
  number: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '大于', value: 'gt' },
    { label: '大于等于', value: 'gte' },
    { label: '小于', value: 'lt' },
    { label: '小于等于', value: 'lte' },
    { label: '为空', value: 'is_null' },
    { label: '不为空', value: 'is_not_null' },
    { label: '在范围内', value: 'between' },
    { label: '在列表中', value: 'in' }
  ],
  datetime: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '早于', value: 'lt' },
    { label: '早于等于', value: 'lte' },
    { label: '晚于', value: 'gt' },
    { label: '晚于等于', value: 'gte' },
    { label: '为空', value: 'is_null' },
    { label: '不为空', value: 'is_not_null' },
    { label: '在范围内', value: 'between' }
  ],
  boolean: [
    { label: '为真', value: 'eq_true' },
    { label: '为假', value: 'eq_false' },
    { label: '为空', value: 'is_null' },
    { label: '不为空', value: 'is_not_null' }
  ]
}

// 添加过滤条件
const addFilter = () => {
  if (!availableFields.value.length) {
    ElMessage.warning('没有可用的字段')
    return
  }
  
  const newFilter = {
    id: ++filterId,
    logic: 'AND',
    field: '',
    operator: '',
    value: null,
    fieldType: 'string'
  }
  
  filters.value.push(newFilter)
  emitChange()
}

// 删除过滤条件
const removeFilter = (index) => {
  filters.value.splice(index, 1)
  emitChange()
}

// 清空所有过滤条件
const clearFilters = () => {
  filters.value = []
  emitChange()
  ElMessage.success('已清空所有过滤条件')
}

// 字段变化处理
const onFieldChange = (filter) => {
  const field = availableFields.value.find(f => f.name === filter.field)
  if (field) {
    filter.fieldType = field.type || 'string'
    filter.operator = ''
    filter.value = null
  }
  emitChange()
}

// 获取可用操作符
const getAvailableOperators = (filter) => {
  const fieldType = filter.fieldType || 'string'
  return operators[fieldType] || operators.string
}

// 获取字段类型颜色
const getFieldTypeColor = (type) => {
  const colorMap = {
    'string': 'default',
    'number': 'success',
    'datetime': 'warning',
    'boolean': 'info'
  }
  return colorMap[type] || 'default'
}

// 获取字段类型标签
const getFieldTypeLabel = (type) => {
  const labelMap = {
    'string': '文本',
    'number': '数值',
    'datetime': '日期',
    'boolean': '布尔'
  }
  return labelMap[type] || '文本'
}

// 判断输入类型
const isTextInput = (filter) => {
  const textOperators = ['eq', 'ne', 'contains', 'not_contains', 'starts_with', 'ends_with']
  return filter.fieldType === 'string' && textOperators.includes(filter.operator)
}

const isNumberInput = (filter) => {
  const numberOperators = ['eq', 'ne', 'gt', 'gte', 'lt', 'lte']
  return filter.fieldType === 'number' && numberOperators.includes(filter.operator)
}

const isDateInput = (filter) => {
  const dateOperators = ['eq', 'ne', 'gt', 'gte', 'lt', 'lte']
  return filter.fieldType === 'datetime' && dateOperators.includes(filter.operator)
}

const isMultiSelect = (filter) => {
  return ['in', 'not_in'].includes(filter.operator)
}

// 获取字段选项（用于多选）
const getFieldOptions = (filter) => {
  // 这里可以根据实际需求从数据中提取唯一值
  // 暂时返回示例数据
  return ['选项1', '选项2', '选项3']
}

// 应用过滤条件
const applyFilters = () => {
  const validFilters = filters.value.filter(f => f.field && f.operator)
  
  if (validFilters.length === 0) {
    ElMessage.warning('请至少配置一个有效的过滤条件')
    return
  }
  
  emit('apply', validFilters)
  ElMessage.success(`已应用 ${validFilters.length} 个过滤条件`)
}

// 发出变化事件
const emitChange = () => {
  emit('update:modelValue', filters.value)
  emit('change', filters.value)
}

// 监听外部值变化
watch(() => props.modelValue, (newValue) => {
  if (newValue && Array.isArray(newValue)) {
    filters.value = [...newValue]
  }
}, { immediate: true, deep: true })

// 暴露方法
defineExpose({
  addFilter,
  clearFilters,
  applyFilters
})
</script>

<style scoped>
.filter-config {
  background: #fff;
  border-radius: 8px;
  border: 1px solid #ebeef5;
}

.filter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #ebeef5;
  background: #fafafa;
}

.filter-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.filter-content {
  padding: 16px 20px;
  min-height: 200px;
}

.empty-filters {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 150px;
}

.filter-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.filter-item {
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  padding: 12px;
  background: #fafafa;
}

.filter-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.logic-operator {
  min-width: 60px;
}

.filter-field {
  min-width: 150px;
  flex: 1;
}

.filter-operator {
  min-width: 120px;
}

.filter-value {
  min-width: 150px;
  flex: 1;
}

.filter-actions {
  min-width: 40px;
}

.filter-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 20px;
  border-top: 1px solid #ebeef5;
  background: #f5f7fa;
}

.filter-summary {
  color: #909399;
  font-size: 12px;
}

.filter-actions {
  display: flex;
  gap: 8px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .filter-row {
    flex-direction: column;
    align-items: stretch;
  }
  
  .logic-operator,
  .filter-field,
  .filter-operator,
  .filter-value {
    min-width: auto;
    width: 100%;
  }
  
  .filter-header {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }
  
  .filter-footer {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }
}
</style>