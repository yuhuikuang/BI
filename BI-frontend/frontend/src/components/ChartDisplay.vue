<template>
  <div class="chart-display">
    <div v-if="loading" class="chart-loading">
      <el-loading-spinner size="large" />
      <p>正在加载图表数据...</p>
    </div>
    
    <div v-else-if="!chartData" class="no-data">
      <el-empty description="暂无数据，请先执行查询" :image-size="100" />
    </div>
    
    <div v-else class="chart-container">
      <!-- 图表工具栏 -->
      <div class="chart-toolbar">
        <div class="chart-info">
          <span class="data-count">共 {{ chartData.total || 0 }} 条数据</span>
          <span class="page-info" v-if="chartData.page">
            第 {{ chartData.page }} 页，每页 {{ chartData.page_size }} 条
          </span>
        </div>
        <div class="chart-actions">
          <el-button size="small" @click="refreshChart">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
          <el-button size="small" @click="downloadChart">
            <el-icon><Download /></el-icon>
            下载
          </el-button>
        </div>
      </div>
      
      <!-- ECharts图表 -->
      <div ref="chartRef" class="chart" :style="{ height: chartHeight + 'px' }"></div>
      
      <!-- 数据表格 -->
      <div class="data-table">
        <el-table 
          :data="tableData" 
          stripe 
          size="small"
          max-height="200"
          style="width: 100%"
        >
          <el-table-column 
            v-for="column in chartData.columns" 
            :key="column.name"
            :prop="column.name"
            :label="column.name"
            :width="getColumnWidth(column)"
          >
            <template #default="{ row }">
              <span v-if="column.type === 'number'">
                {{ formatNumber(row[column.name]) }}
              </span>
              <span v-else>
                {{ row[column.name] }}
              </span>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Download } from '@element-plus/icons-vue'
import * as echarts from 'echarts'

// Props
const props = defineProps({
  chartData: {
    type: Object,
    default: null
  },
  loading: {
    type: Boolean,
    default: false
  }
})

// 定义事件
const emit = defineEmits(['refresh'])

// 响应式数据
const chartRef = ref(null)
const chartInstance = ref(null)
const chartHeight = ref(400)

// 计算属性
const tableData = computed(() => {
  if (!props.chartData || !props.chartData.rows) return []
  
  return props.chartData.rows.map(row => {
    const rowData = {}
    props.chartData.columns.forEach((column, index) => {
      rowData[column.name] = row[index]
    })
    return rowData
  })
})

// 方法
const initChart = () => {
  if (!chartRef.value) return
  
  chartInstance.value = echarts.init(chartRef.value)
  
  // 监听窗口大小变化
  window.addEventListener('resize', handleResize)
}

const handleResize = () => {
  if (chartInstance.value) {
    chartInstance.value.resize()
  }
}

const updateChart = () => {
  if (!chartInstance.value || !props.chartData) return
  
  const option = generateChartOption()
  chartInstance.value.setOption(option, true)
}

const generateChartOption = () => {
  if (!props.chartData || !props.chartData.columns || !props.chartData.rows) {
    return {}
  }
  
  const columns = props.chartData.columns
  const rows = props.chartData.rows
  
  // 找到维度列和指标列
  const dimensionColumns = columns.filter(col => col.type === 'string')
  const metricColumns = columns.filter(col => col.type === 'number')
  
  if (dimensionColumns.length === 0 || metricColumns.length === 0) {
    return {
      title: {
        text: '数据格式不支持图表展示',
        left: 'center',
        top: 'middle'
      }
    }
  }
  
  // 使用第一个维度列作为X轴
  const dimensionIndex = columns.findIndex(col => col.name === dimensionColumns[0].name)
  const categories = rows.map(row => row[dimensionIndex])
  
  // 生成系列数据
  const series = metricColumns.map(metricCol => {
    const metricIndex = columns.findIndex(col => col.name === metricCol.name)
    return {
      name: metricCol.name,
      type: 'bar',
      data: rows.map(row => row[metricIndex]),
      itemStyle: {
        borderRadius: [4, 4, 0, 0]
      }
    }
  })
  
  return {
    title: {
      text: '数据分析图表',
      left: 'center',
      textStyle: {
        fontSize: 16,
        fontWeight: 'normal'
      }
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow'
      },
      formatter: function(params) {
        let result = params[0].axisValue + '<br/>'
        params.forEach(param => {
          result += param.marker + param.seriesName + ': ' + formatNumber(param.value) + '<br/>'
        })
        return result
      }
    },
    legend: {
      data: metricColumns.map(col => col.name),
      top: 30
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '15%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: categories,
      axisLabel: {
        rotate: categories.some(cat => String(cat).length > 6) ? 45 : 0,
        interval: 0
      }
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: function(value) {
          return formatNumber(value)
        }
      }
    },
    series: series,
    color: ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399']
  }
}

const formatNumber = (value) => {
  if (value === null || value === undefined) return '-'
  if (typeof value !== 'number') return value
  
  if (Math.abs(value) >= 1000000) {
    return (value / 1000000).toFixed(1) + 'M'
  } else if (Math.abs(value) >= 1000) {
    return (value / 1000).toFixed(1) + 'K'
  } else if (value % 1 === 0) {
    return value.toString()
  } else {
    return value.toFixed(2)
  }
}

const getColumnWidth = (column) => {
  if (column.type === 'number') return 120
  return 150
}

const refreshChart = () => {
  emit('refresh')
}

const downloadChart = () => {
  if (!chartInstance.value) {
    ElMessage.warning('图表未初始化')
    return
  }
  
  try {
    const url = chartInstance.value.getDataURL({
      type: 'png',
      backgroundColor: '#fff'
    })
    
    const link = document.createElement('a')
    link.download = `chart_${new Date().getTime()}.png`
    link.href = url
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    
    ElMessage.success('图表下载成功')
  } catch (error) {
    ElMessage.error('图表下载失败')
  }
}

// 监听数据变化
watch(() => props.chartData, () => {
  nextTick(() => {
    updateChart()
  })
}, { deep: true })

// 生命周期
onMounted(() => {
  nextTick(() => {
    initChart()
    if (props.chartData) {
      updateChart()
    }
  })
})

onUnmounted(() => {
  if (chartInstance.value) {
    chartInstance.value.dispose()
  }
  window.removeEventListener('resize', handleResize)
})
</script>

<style scoped>
.chart-display {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.chart-loading {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #909399;
}

.chart-loading p {
  margin-top: 16px;
  font-size: 14px;
}

.no-data {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.chart-container {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.chart-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background-color: #f8f9fa;
  border-bottom: 1px solid #e4e7ed;
}

.chart-info {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: #606266;
}

.data-count {
  font-weight: 600;
}

.chart-actions {
  display: flex;
  gap: 8px;
}

.chart {
  flex: 1;
  min-height: 300px;
}

.data-table {
  border-top: 1px solid #e4e7ed;
  background-color: #fff;
}

:deep(.el-table) {
  font-size: 12px;
}

:deep(.el-table th) {
  background-color: #f5f7fa;
  font-weight: 600;
}

:deep(.el-table td) {
  padding: 8px 0;
}
</style>