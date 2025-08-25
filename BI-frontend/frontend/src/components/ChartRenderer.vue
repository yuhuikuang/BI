<template>
  <div class="chart-renderer">
    <div class="chart-header">
      <h3>{{ title }}</h3>
      <div class="chart-controls">
        <el-select v-model="chartType" @change="updateChart" size="small">
          <el-option label="柱状图" value="bar"></el-option>
          <el-option label="折线图" value="line"></el-option>
          <el-option label="饼图" value="pie"></el-option>
        </el-select>
        <el-button size="small" @click="refreshChart" :loading="loading">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </div>
    
    <div class="chart-container">
      <div 
        ref="chartRef" 
        class="chart" 
        :style="{ height: chartHeight + 'px' }"
      ></div>
      
      <div v-if="!hasData" class="no-data">
        <el-empty description="暂无数据">
          <el-button type="primary" @click="$emit('refresh')">
            重新查询
          </el-button>
        </el-empty>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import { Refresh } from '@element-plus/icons-vue'

const props = defineProps({
  data: {
    type: Array,
    default: () => []
  },
  dimensions: {
    type: Array,
    default: () => []
  },
  measures: {
    type: Array,
    default: () => []
  },
  title: {
    type: String,
    default: '数据图表'
  },
  height: {
    type: Number,
    default: 400
  },
  loading: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['refresh', 'chartTypeChange'])

const chartRef = ref(null)
const chartInstance = ref(null)
const chartType = ref('bar')
const chartHeight = ref(props.height)

const hasData = computed(() => {
  return props.data && props.data.length > 0
})

// 初始化图表
const initChart = () => {
  if (!chartRef.value) return
  
  chartInstance.value = echarts.init(chartRef.value)
  updateChart()
}

// 更新图表
const updateChart = () => {
  if (!chartInstance.value || !hasData.value) return
  
  const option = generateChartOption()
  chartInstance.value.setOption(option, true)
}

// 生成图表配置
const generateChartOption = () => {
  const { data, dimensions, measures } = props
  
  if (!data.length || !dimensions.length || !measures.length) {
    return {}
  }
  
  // 获取维度和度量字段
  const dimensionField = dimensions[0]?.field
  const measureField = measures[0]?.field
  
  if (!dimensionField || !measureField) {
    return {}
  }
  
  // 提取数据
  const categories = data.map(item => item[dimensionField])
  const values = data.map(item => item[measureField])
  
  const baseOption = {
    title: {
      text: props.title,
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
        const param = params[0]
        return `${param.name}<br/>${param.seriesName}: ${param.value}`
      }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    toolbox: {
      feature: {
        saveAsImage: {
          title: '保存为图片'
        },
        dataView: {
          title: '数据视图',
          readOnly: true
        }
      },
      right: 20
    }
  }
  
  // 根据图表类型生成不同配置
  switch (chartType.value) {
    case 'bar':
      return {
        ...baseOption,
        xAxis: {
          type: 'category',
          data: categories,
          axisLabel: {
            rotate: categories.some(cat => String(cat).length > 4) ? 45 : 0
          }
        },
        yAxis: {
          type: 'value',
          name: measures[0]?.name || measureField
        },
        series: [{
          name: measures[0]?.name || measureField,
          type: 'bar',
          data: values,
          itemStyle: {
            color: '#409EFF'
          },
          emphasis: {
            itemStyle: {
              color: '#66B1FF'
            }
          }
        }]
      }
      
    case 'line':
      return {
        ...baseOption,
        xAxis: {
          type: 'category',
          data: categories
        },
        yAxis: {
          type: 'value',
          name: measures[0]?.name || measureField
        },
        series: [{
          name: measures[0]?.name || measureField,
          type: 'line',
          data: values,
          smooth: true,
          lineStyle: {
            color: '#409EFF'
          },
          itemStyle: {
            color: '#409EFF'
          }
        }]
      }
      
    case 'pie':
      const pieData = categories.map((cat, index) => ({
        name: cat,
        value: values[index]
      }))
      
      return {
        ...baseOption,
        tooltip: {
          trigger: 'item',
          formatter: '{a} <br/>{b}: {c} ({d}%)'
        },
        legend: {
          orient: 'vertical',
          left: 'left'
        },
        series: [{
          name: measures[0]?.name || measureField,
          type: 'pie',
          radius: '50%',
          data: pieData,
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowOffsetX: 0,
              shadowColor: 'rgba(0, 0, 0, 0.5)'
            }
          }
        }]
      }
      
    default:
      return baseOption
  }
}

// 刷新图表
const refreshChart = () => {
  emit('refresh')
}

// 响应式调整
const resizeChart = () => {
  if (chartInstance.value) {
    chartInstance.value.resize()
  }
}

// 监听数据变化
watch(() => props.data, () => {
  updateChart()
}, { deep: true })

watch(() => props.dimensions, () => {
  updateChart()
}, { deep: true })

watch(() => props.measures, () => {
  updateChart()
}, { deep: true })

watch(chartType, (newType) => {
  updateChart()
  emit('chartTypeChange', newType)
})

// 生命周期
onMounted(() => {
  initChart()
  window.addEventListener('resize', resizeChart)
})

onUnmounted(() => {
  if (chartInstance.value) {
    chartInstance.value.dispose()
  }
  window.removeEventListener('resize', resizeChart)
})

// 暴露方法
defineExpose({
  updateChart,
  resizeChart
})
</script>

<style scoped>
.chart-renderer {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #ebeef5;
  background: #fafafa;
}

.chart-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.chart-controls {
  display: flex;
  align-items: center;
  gap: 12px;
}

.chart-container {
  position: relative;
  padding: 20px;
}

.chart {
  width: 100%;
  min-height: 300px;
}

.no-data {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .chart-header {
    flex-direction: column;
    gap: 12px;
    align-items: flex-start;
  }
  
  .chart-controls {
    width: 100%;
    justify-content: space-between;
  }
  
  .chart-container {
    padding: 12px;
  }
  
  .chart {
    min-height: 250px;
  }
}
</style>