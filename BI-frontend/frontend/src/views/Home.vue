<template>
  <div class="home">
    <el-container class="main-container">
      <!-- 顶部工具栏 -->
      <el-header class="toolbar">
        <div class="toolbar-left">
          <el-button-group>
            <el-button size="small" @click="showDataSourcePanel = true">
              数据源
            </el-button>
            <el-button size="small" @click="showDatasetPanel = true" :disabled="!selectedDataSourceId">
              数据集
            </el-button>
            <el-button size="small" :icon="Refresh" @click="refreshData" :loading="loading" :disabled="!selectedDatasetId">
              刷新
            </el-button>
            <el-button size="small" :icon="Download" :disabled="tableData.length === 0">
            导出
          </el-button>
          <el-button size="small" type="success" @click="showTestDemo = true">
            Excel测试
          </el-button>
          </el-button-group>
        </div>
        <div class="toolbar-center">
          <el-button-group>
            <el-button size="small" :icon="ArrowLeft">左右合并</el-button>
            <el-button size="small" :icon="ArrowUp">上下合并</el-button>
            <el-button size="small" :icon="Grid">分组工具</el-button>
            <el-button size="small" :icon="Filter">过滤</el-button>
            <el-button size="small" :icon="Sort">排序</el-button>
            <el-button size="small" :icon="Setting">字段设置</el-button>
            <el-button size="small" :icon="MoreFilled">更多</el-button>
          </el-button-group>
        </div>
        <div class="toolbar-right">
          <el-tag v-if="selectedDataSourceId" size="small" type="info">数据源已选择</el-tag>
          <el-tag v-if="selectedDatasetId" size="small" type="success">数据集已选择</el-tag>
          <el-switch
            v-model="autoRefresh"
            size="small"
            active-text="自动刷新"
          />
        </div>
      </el-header>

      <el-container>
        <!-- 左侧字段面板 -->
        <el-aside width="280px" class="fields-panel">
          <div class="fields-header">
            <el-icon class="fields-icon"><Document /></el-icon>
            <span>字段</span>
          </div>
          
          <div class="fields-content">
            <!-- 无字段时的提示 -->
            <div v-if="availableFields.length === 0" class="empty-fields-panel">
              <el-empty description="请先选择数据源和数据集" :image-size="60">
                <template #description>
                  <p>请按以下步骤操作：</p>
                  <ol>
                    <li>点击"数据源"按钮选择或创建数据源</li>
                    <li>点击"数据集"按钮选择或创建数据集</li>
                    <li>字段将自动加载到此处</li>
                  </ol>
                </template>
              </el-empty>
            </div>
            
            <!-- 有字段时显示字段列表 -->
            <template v-else>
              <!-- 维度字段 -->
              <div class="field-section">
                <div class="section-header">
                  <el-icon><Folder /></el-icon>
                  <span>维度</span>
                  <el-tag size="small" type="info">{{ dimensions.length }}</el-tag>
                </div>
                <div class="field-items">
                  <div v-if="dimensions.length === 0" class="no-fields-hint">
                    <span>暂无维度字段</span>
                  </div>
                  <div v-else class="field-item dimension" v-for="dim in dimensions" :key="dim.name">
                    <el-tag size="small" type="info">{{ dim.name }}</el-tag>
                    <span class="field-name">{{ dim.label }}</span>
                  </div>
                </div>
              </div>

              <!-- 度量字段 -->
              <div class="field-section">
                <div class="section-header">
                  <el-icon><DataAnalysis /></el-icon>
                  <span>度量</span>
                  <el-tag size="small" type="success">{{ measures.length }}</el-tag>
                </div>
                <div class="field-items">
                  <div v-if="measures.length === 0" class="no-fields-hint">
                    <span>暂无度量字段</span>
                  </div>
                  <div v-else class="field-item measure" v-for="measure in measures" :key="measure.name">
                    <el-tag size="small" type="success"># {{ measure.name }}</el-tag>
                    <span class="field-name">{{ measure.label }}</span>
                  </div>
                </div>
              </div>
            </template>
          </div>
        </el-aside>
        
        <!-- 主要内容区域 -->
        <el-main class="main-content">
          <!-- 查询配置区域 -->
          <div class="query-area">
            <div class="query-section">
              <div class="query-label">分组</div>
              <div class="query-fields">
                <el-tag v-for="field in selectedDimensions" :key="field" closable size="small" type="info">
                  {{ field }}
                </el-tag>
                <el-button size="small" text @click="showDimensionSelector = true">+ 添加维度</el-button>
              </div>
            </div>
            
            <div class="query-section">
              <div class="query-label">汇总</div>
              <div class="query-fields">
                <el-tag v-for="field in selectedMeasures" :key="field" closable size="small" type="success">
                  {{ field }}
                </el-tag>
                <el-button size="small" text @click="showMeasureSelector = true">+ 添加度量</el-button>
              </div>
            </div>
            
            <div class="query-section">
              <div class="query-label">过滤条件</div>
              <div class="query-fields">
                <el-tag v-for="filter in activeFilters" :key="filter.id" closable size="small" type="warning" @close="removeFilter(filter.id)">
                  {{ filter.field }} {{ filter.operator }} {{ filter.value }}
                </el-tag>
                <el-button size="small" text @click="showFilterPanel = true">+ 添加过滤</el-button>
              </div>
            </div>
          </div>
          
          <!-- 数据展示区域 -->
          <div class="data-display">
            <!-- 视图切换标签 -->
            <el-tabs v-model="activeTab" class="data-tabs">
              <el-tab-pane label="数据表格" name="table">
                <div class="data-table">
                  <el-table 
                    :data="tableData" 
                    stripe 
                    border
                    height="400px"
                    :loading="loading"
                    @selection-change="handleSelectionChange"
                  >
                    <el-table-column type="selection" width="55" />
                    <el-table-column 
                      v-for="col in tableColumns" 
                      :key="col.prop"
                      :prop="col.prop"
                      :label="col.label"
                      :width="col.width"
                      :formatter="col.formatter"
                      show-overflow-tooltip
                    />
                  </el-table>
                </div>
              </el-tab-pane>
              
              <el-tab-pane label="数据图表" name="chart">
                <ChartRenderer
                  :data="tableData"
                  :dimensions="getSelectedDimensionObjects()"
                  :measures="getSelectedMeasureObjects()"
                  :title="getChartTitle()"
                  :loading="loading"
                  @refresh="refreshData"
                  @chart-type-change="handleChartTypeChange"
                />
              </el-tab-pane>
            </el-tabs>
          </div>
        </el-main>
      </el-container>
    </el-container>
    
    <!-- 维度选择对话框 -->
    <el-dialog v-model="showDimensionSelector" title="选择维度" width="400px" append-to-body>
      <div v-if="dimensions.length === 0" class="empty-fields">
        <el-empty description="暂无可用维度字段" :image-size="60" />
      </div>
      <el-checkbox-group v-else v-model="selectedDimensions">
        <div v-for="dim in dimensions" :key="dim.name" class="dimension-item">
          <el-checkbox :value="dim.name" :label="dim.label" />
        </div>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="showDimensionSelector = false">取消</el-button>
        <el-button type="primary" @click="applyDimensions" :disabled="dimensions.length === 0">确定</el-button>
      </template>
    </el-dialog>
    
    <!-- 度量选择对话框 -->
    <el-dialog v-model="showMeasureSelector" title="选择度量" width="400px" append-to-body>
      <div v-if="measures.length === 0" class="empty-fields">
        <el-empty description="暂无可用度量字段" :image-size="60" />
      </div>
      <el-checkbox-group v-else v-model="selectedMeasures">
        <div v-for="measure in measures" :key="measure.name" class="measure-item">
          <el-checkbox :value="measure.name" :label="measure.label" />
        </div>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="showMeasureSelector = false">取消</el-button>
        <el-button type="primary" @click="applyMeasures" :disabled="measures.length === 0">确定</el-button>
      </template>
    </el-dialog>
    
    <!-- 数据源配置面板 -->
    <el-drawer
      v-model="showDataSourcePanel"
      title="数据源配置"
      direction="rtl"
      size="500px"
    >
      <DataSourceConfig @datasource-selected="handleDataSourceSelected" />
    </el-drawer>
    
    <!-- 数据集配置面板 -->
     <el-drawer
       v-model="showDatasetPanel"
       title="数据集配置"
       direction="rtl"
       size="500px"
     >
       <DatasetConfig 
         v-if="selectedDataSourceId"
         :data-source-id="selectedDataSourceId"
         @dataset-selected="handleDatasetSelected"
         @fields-loaded="handleFieldsLoaded"
       />
     </el-drawer>
     
     <!-- Excel测试演示对话框 -->
     <el-dialog
       v-model="showTestDemo"
       title="Excel数据测试演示"
       width="600px"
       append-to-body
     >
       <ExcelTestDemo />
     </el-dialog>
     
     <!-- 过滤条件配置对话框 -->
     <el-dialog
       v-model="showFilterPanel"
       title="配置过滤条件"
       width="600px"
       append-to-body
     >
       <FilterConfig
         :fields="allFields"
         :filters="activeFilters"
         @filters-change="handleFiltersChange"
       />
     </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { 
  Plus, ArrowLeft, ArrowUp, Grid, Filter, Sort, Setting, MoreFilled,
  Document, Folder, DataAnalysis, Refresh, Download 
} from '@element-plus/icons-vue'
import DataSourceConfig from '../components/DataSourceConfig.vue'
import DatasetConfig from '../components/DatasetConfig.vue'
import ExcelTestDemo from '../components/ExcelTestDemo.vue'
import ChartRenderer from '../components/ChartRenderer.vue'
import FilterConfig from '../components/FilterConfig.vue'
import { executeQuery, datasetAPI, dataSourceAPI } from '../services/api'

// 响应式数据
const loading = ref(false)
const autoRefresh = ref(true)
const showDimensionSelector = ref(false)
const showMeasureSelector = ref(false)
const showDataSourcePanel = ref(false)
const showDatasetPanel = ref(false)
const showTestDemo = ref(false)
const showFilterPanel = ref(false)
const activeTab = ref('table')

// 过滤条件相关
const activeFilters = ref([])

// 数据源和数据集相关
const selectedDataSourceId = ref(null)
const selectedDatasetId = ref(null)
const availableFields = ref([])

// 维度和度量数据（从字段信息中生成）
const dimensions = computed(() => {
  return availableFields.value
    .filter(field => !field.is_numeric || field.is_datetime)
    .map(field => ({
      name: field.name,
      label: field.name
    }))
})

const measures = computed(() => {
  return availableFields.value
    .filter(field => field.is_numeric && !field.is_datetime)
    .map(field => ({
      name: field.name,
      label: field.name
    }))
})

// 所有字段（用于过滤配置）
const allFields = computed(() => {
  return availableFields.value.map(field => ({
    name: field.name,
    label: field.name,
    type: field.is_numeric ? (field.is_datetime ? 'datetime' : 'number') : 'string'
  }))
})

const selectedDimensions = ref([])
const selectedMeasures = ref([])

// 查询结果数据
const tableData = ref([])
const queryResult = ref(null)

// 计算表格列
const tableColumns = computed(() => {
  if (!queryResult.value || !queryResult.value.columns) {
    return []
  }
  
  // 根据后端返回的columns信息生成表格列配置
  return queryResult.value.columns.map(col => ({
    prop: col.name,
    label: col.name,
    width: 120,
    align: col.type === 'number' ? 'right' : 'left'
  }))
})

// 处理选择变化
const handleSelectionChange = (selection) => {
  console.log('选中的行:', selection)
}

// 获取选中的维度对象
const getSelectedDimensionObjects = () => {
  return dimensions.value.filter(dim => selectedDimensions.value.includes(dim.name))
}

// 获取选中的度量对象
const getSelectedMeasureObjects = () => {
  return measures.value.filter(measure => selectedMeasures.value.includes(measure.name))
}

// 生成图表标题
const getChartTitle = () => {
  const dimNames = selectedDimensions.value.join('、')
  const measureNames = selectedMeasures.value.join('、')
  
  if (dimNames && measureNames) {
    return `${dimNames} vs ${measureNames}`
  } else if (measureNames) {
    return measureNames
  } else {
    return '数据分析图表'
  }
}

// 处理图表类型变化
const handleChartTypeChange = (chartType) => {
  console.log('图表类型变更为:', chartType)
}

// 数据源选择处理
const handleDataSourceSelected = async (dataSourceId) => {
  console.log('处理数据源选择:', dataSourceId)
  selectedDataSourceId.value = dataSourceId
  selectedDatasetId.value = null
  availableFields.value = []
  selectedDimensions.value = []
  selectedMeasures.value = []
  tableData.value = []
  showDataSourcePanel.value = false
  
  if (dataSourceId) {
    // 自动加载该数据源下的数据集
    try {
      console.log('正在获取数据集列表...')
      const allDatasets = await datasetAPI.list()
      console.log('所有数据集:', allDatasets)
      const datasourceDatasets = allDatasets.filter(ds => ds.datasource_id === dataSourceId)
      console.log('当前数据源的数据集:', datasourceDatasets, '数量:', datasourceDatasets.length)
      
      if (datasourceDatasets.length === 1) {
        // 如果只有一个数据集，自动选择并加载字段
        const dataset = datasourceDatasets[0]
        selectedDatasetId.value = dataset.id
        ElMessage.success('数据源已选择，正在自动加载数据集和字段...')
        
        // 加载字段
        const fieldsResponse = await datasetAPI.getFields(dataset.id)
        handleFieldsLoaded(fieldsResponse.fields || [])
      } else if (datasourceDatasets.length > 1) {
        // 多个数据集，打开数据集面板让用户选择
        showDatasetPanel.value = true
        ElMessage.success(`数据源已选择，发现${datasourceDatasets.length}个数据集，请选择一个`)
      } else {
        // 没有数据集，尝试自动创建（特别是Excel数据源）
        await tryAutoCreateDataset(dataSourceId)
      }
    } catch (error) {
      console.error('加载数据集失败:', error)
      showDatasetPanel.value = true
      ElMessage.warning('数据源已选择，请手动创建或选择数据集')
    }
  }
}

// 尝试自动创建数据集（主要针对Excel数据源）
const tryAutoCreateDataset = async (dataSourceId) => {
  console.log('tryAutoCreateDataset 被调用，dataSourceId:', dataSourceId)
  try {
    // 获取数据源信息
    console.log('正在获取数据源信息...')
    const dataSource = await dataSourceAPI.get(dataSourceId)
    console.log('数据源信息:', dataSource)
    
    if (dataSource.type === 'excel') {
      // Excel数据源，获取工作表列表
      ElMessage.info('正在获取Excel工作表信息...')
      const sheetsResponse = await dataSourceAPI.getSheets(dataSourceId)
      const sheets = sheetsResponse.sheets || []
      
      if (sheets.length > 0) {
        // 使用第一个工作表自动创建数据集
        const firstSheet = sheets[0]
        const datasetName = `${dataSource.name}_${firstSheet}`
        
        ElMessage.info('正在自动创建数据集...')
        const dataset = await datasetAPI.create({
          datasource_id: dataSourceId,
          entity: firstSheet,
          display_name: datasetName
        })
        
        // 自动选择刚创建的数据集并加载字段
        selectedDatasetId.value = dataset.id
        ElMessage.success('数据集创建成功，正在加载字段...')
        
        const fieldsResponse = await datasetAPI.getFields(dataset.id)
        handleFieldsLoaded(fieldsResponse.fields || [])
        
        ElMessage.success('Excel数据已准备就绪，可以开始数据分析！')
      } else {
        // 没有工作表，打开数据集面板
        showDatasetPanel.value = true
        ElMessage.warning('Excel文件中没有找到工作表，请手动创建数据集')
      }
    } else {
      // 非Excel数据源，打开数据集面板让用户创建
      showDatasetPanel.value = true
      ElMessage.success('数据源已选择，请创建数据集')
    }
  } catch (error) {
    console.error('自动创建数据集失败:', error)
    showDatasetPanel.value = true
    ElMessage.warning('自动创建数据集失败，请手动创建: ' + (error.response?.data?.error || error.message))
  }
}

// 数据集选择处理
const handleDatasetSelected = (datasetId) => {
  selectedDatasetId.value = datasetId
  showDatasetPanel.value = false
}

// 字段加载处理
const handleFieldsLoaded = (fields) => {
  availableFields.value = fields
  // 自动选择前几个维度和度量
  const dims = fields.filter(f => !f.is_numeric || f.is_datetime).slice(0, 2)
  const meas = fields.filter(f => f.is_numeric && !f.is_datetime).slice(0, 1)
  selectedDimensions.value = dims.map(d => d.name)
  selectedMeasures.value = meas.map(m => m.name)
  
  // 自动执行查询
  if (selectedDimensions.value.length > 0 || selectedMeasures.value.length > 0) {
    executeDataQuery()
  }
}

const applyDimensions = () => {
  showDimensionSelector.value = false
  executeDataQuery()
}

const applyMeasures = () => {
  showMeasureSelector.value = false
  executeDataQuery()
}

// 过滤条件处理
const handleFiltersChange = (filters) => {
  activeFilters.value = filters
  showFilterPanel.value = false
  executeDataQuery()
}

// 清除所有过滤条件
const clearAllFilters = () => {
  activeFilters.value = []
  executeDataQuery()
}

// 删除单个过滤条件
const removeFilter = (filterId) => {
  activeFilters.value = activeFilters.value.filter(f => f.id !== filterId)
  executeDataQuery()
}

// 执行数据查询
const executeDataQuery = async () => {
  if (!selectedDatasetId.value) {
    ElMessage.warning('请先选择数据集')
    return
  }
  
  if (selectedDimensions.value.length === 0 && selectedMeasures.value.length === 0) {
    ElMessage.warning('请至少选择一个维度或度量')
    return
  }
  
  loading.value = true
  try {
    // 构建metrics数组，每个measure转换为{field, agg}格式
    const metrics = selectedMeasures.value.map(measure => ({
      field: measure,
      agg: 'sum' // 默认使用sum聚合，后续可以让用户选择
    }))
    
    const queryData = {
      dataset_id: selectedDatasetId.value,
      dimensions: selectedDimensions.value,
      metrics: metrics,
      filters: activeFilters.value,
      page: 1,
      page_size: 100
    }
    
    const result = await executeQuery(queryData)
    queryResult.value = result
    
    // 将后端返回的rows二维数组转换为对象数组
    if (result.rows && result.columns) {
      tableData.value = result.rows.map(row => {
        const obj = {}
        result.columns.forEach((col, index) => {
          obj[col.name] = row[index]
        })
        return obj
      })
    } else {
      tableData.value = []
    }
    
    ElMessage.success(`查询成功，共 ${tableData.value.length} 条记录`)
  } catch (error) {
    ElMessage.error('查询失败: ' + (error.response?.data?.error || error.message))
    tableData.value = []
  } finally {
    loading.value = false
  }
}

const refreshData = () => {
  executeDataQuery()
}

// 组件挂载时初始化数据
onMounted(() => {
  // 不自动执行查询，等待用户选择数据源和数据集
  console.log('Home组件已挂载，等待用户操作')
})
</script>

<style scoped>
.home {
  height: 100vh;
  background-color: #f8f9fa;
  overflow: hidden;
}

.main-container {
  height: 100%;
}

/* 顶部工具栏样式 */
.toolbar {
  height: 60px;
  background: white;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
}

.toolbar-left,
.toolbar-center {
  display: flex;
  align-items: center;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.auto-refresh-text {
  font-size: 14px;
  color: #606266;
}

/* 左侧字段面板样式 */
.fields-panel {
  background: white;
  border-right: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
}

.fields-header {
  height: 50px;
  display: flex;
  align-items: center;
  padding: 0 16px;
  border-bottom: 1px solid #e4e7ed;
  background-color: #fafafa;
  font-weight: 600;
  color: #303133;
}

.fields-icon {
  margin-right: 8px;
  color: #909399;
}

.fields-content {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
}

.field-section {
  margin-bottom: 24px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  margin-bottom: 12px;
  font-weight: 600;
  color: #303133;
  font-size: 14px;
  gap: 6px;
}

.section-header .el-icon {
  color: #909399;
}

.section-header .el-tag {
  margin-left: auto;
}

.field-items {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.field-item {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.field-item:hover {
  background-color: #f5f7fa;
}

.field-item .el-tag {
  margin-right: 8px;
  font-size: 12px;
}

.field-name {
  font-size: 13px;
  color: #606266;
}

/* 主内容区域样式 */
.main-content {
  display: flex;
  flex-direction: column;
  padding: 0;
  background-color: #f8f9fa;
}

/* 查询配置区域样式 */
.query-area {
  background: white;
  border-bottom: 1px solid #e4e7ed;
  padding: 16px 20px;
}

.query-section {
  display: flex;
  align-items: center;
  margin-bottom: 12px;
}

.query-section:last-child {
  margin-bottom: 0;
}

.query-label {
  width: 60px;
  font-weight: 600;
  color: #303133;
  font-size: 14px;
  margin-right: 16px;
}

.query-fields {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.query-fields .el-tag {
  margin-right: 8px;
}

/* 数据展示区域样式 */
.data-display {
  flex: 1;
  margin: 16px 20px 20px;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.data-tabs {
  height: 100%;
}

.data-tabs :deep(.el-tabs__content) {
  height: calc(100% - 40px);
  padding: 0;
}

.data-tabs :deep(.el-tab-pane) {
  height: 100%;
}

.data-table {
  height: 100%;
  padding: 16px;
}

/* Element Plus 组件样式覆盖 */
:deep(.el-button-group .el-button) {
  border-radius: 4px;
  font-size: 13px;
  padding: 6px 12px;
}

:deep(.el-table) {
  font-size: 13px;
}

:deep(.el-table th) {
  background-color: #fafafa;
  font-weight: 600;
  color: #303133;
}

:deep(.el-table td) {
  padding: 8px 0;
}

:deep(.el-table .el-table__cell) {
  padding: 8px 12px;
}

:deep(.el-dialog__header) {
  padding: 16px 20px;
  border-bottom: 1px solid #e4e7ed;
}

:deep(.el-dialog__body) {
  padding: 20px;
}

:deep(.el-checkbox-group) {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

:deep(.el-checkbox) {
  margin-right: 0;
}

.dimension-item,
.measure-item {
  margin-bottom: 8px;
}

.empty-fields {
  padding: 20px;
  text-align: center;
}

.empty-fields-panel {
  padding: 40px 20px;
  text-align: center;
}

.empty-fields-panel p {
  margin: 16px 0 8px;
  color: #606266;
  font-size: 14px;
}

.empty-fields-panel ol {
  text-align: left;
  margin: 12px 0;
  padding-left: 20px;
  color: #909399;
  font-size: 13px;
}

.empty-fields-panel li {
  margin: 8px 0;
  line-height: 1.5;
}

.no-fields-hint {
  padding: 12px;
  text-align: center;
  color: #909399;
  font-size: 13px;
  font-style: italic;
}



/* 抽屉样式 */
:deep(.el-drawer__header) {
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e4e7ed;
}

:deep(.el-drawer__body) {
  padding: 20px;
}

/* 标签样式 */
.toolbar-right .el-tag {
  margin-right: 8px;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .fields-panel {
    width: 240px !important;
  }
  
  .toolbar {
    padding: 0 12px;
  }
  
  .data-table {
    margin: 12px 16px 16px;
  }
}

@media (max-width: 768px) {
  .fields-panel {
    width: 200px !important;
  }
  
  .toolbar {
    height: 50px;
    padding: 0 8px;
  }
  
  .toolbar-center .el-button {
    padding: 4px 8px;
    font-size: 12px;
  }
  
  .query-area {
    padding: 12px 16px;
  }
  
  .data-table {
    margin: 8px 12px 12px;
  }
}
</style>