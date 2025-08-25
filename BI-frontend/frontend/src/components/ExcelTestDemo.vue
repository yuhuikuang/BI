<template>
  <div class="excel-test-demo">
    <el-card header="Excel数据测试演示">
      <div class="demo-content">
        <el-alert
          title="测试说明"
          type="info"
          :closable="false"
          show-icon
        >
          <p>项目根目录下有一个测试Excel文件：<strong>job20250822.xlsx</strong></p>
          <p>您可以使用此文件来测试BI平台的Excel数据导入和分析功能。</p>
        </el-alert>
        
        <div class="file-info">
          <el-descriptions title="文件信息" :column="2" border>
            <el-descriptions-item label="文件名">job20250822.xlsx</el-descriptions-item>
            <el-descriptions-item label="文件位置">项目根目录</el-descriptions-item>
            <el-descriptions-item label="文件类型">Excel工作簿</el-descriptions-item>
            <el-descriptions-item label="建议用途">测试数据导入和分析功能</el-descriptions-item>
          </el-descriptions>
        </div>
        
        <div class="test-steps">
          <h4>测试步骤：</h4>
          <el-steps :active="currentStep" direction="vertical" size="small">
            <el-step title="选择数据源" description="点击工具栏的'数据源'按钮">
              <template #icon>
                <el-icon><Document /></el-icon>
              </template>
            </el-step>
            <el-step title="创建Excel数据源" description="选择Excel文件类型，上传job20250822.xlsx文件">
              <template #icon>
                <el-icon><Upload /></el-icon>
              </template>
            </el-step>
            <el-step title="创建数据集" description="选择工作表，创建数据集">
              <template #icon>
                <el-icon><DataAnalysis /></el-icon>
              </template>
            </el-step>
            <el-step title="配置查询" description="选择维度和度量字段进行数据分析">
              <template #icon>
                <el-icon><Setting /></el-icon>
              </template>
            </el-step>
            <el-step title="查看结果" description="在表格中查看分析结果">
              <template #icon>
                <el-icon><View /></el-icon>
              </template>
            </el-step>
          </el-steps>
        </div>
        
        <div class="demo-actions">
          <el-button type="primary" @click="startDemo">
            开始演示
          </el-button>
          <el-button @click="resetDemo">
            重置
          </el-button>
          <el-button type="success" @click="openFileLocation">
            打开文件位置
          </el-button>
        </div>
        
        <div class="quick-test">
          <el-divider>快速测试</el-divider>
          <p>如果您已经有job20250822.xlsx文件，可以直接在数据源配置中上传此文件进行测试。</p>
          
          <div class="test-guide">
            <el-card shadow="hover">
              <template #header>
                <div class="card-header">
                  <span>📋 详细测试指南</span>
                </div>
              </template>
              <p>我们为您准备了完整的Excel测试指南，包含详细的测试步骤和问题排查方法。</p>
              <el-button type="primary" size="small" @click="openTestGuide">
                查看测试指南
              </el-button>
            </el-card>
          </div>
          
          <el-alert
            title="注意"
            type="warning"
            :closable="false"
            show-icon
          >
            <p>请确保后端服务已启动，否则文件上传和数据查询功能将无法正常工作。</p>
          </el-alert>
        </div>
        
        <div v-if="showTips" class="demo-tips">
          <el-alert
            title="提示"
            type="success"
            :closable="false"
            show-icon
          >
            <p>{{ currentTip }}</p>
          </el-alert>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { 
  Document, 
  Upload, 
  DataAnalysis, 
  Setting, 
  View 
} from '@element-plus/icons-vue'

// 响应式数据
const currentStep = ref(0)
const showTips = ref(false)
const currentTip = ref('')

const tips = [
  '点击页面顶部工具栏的"数据源"按钮开始创建数据源',
  '选择"Excel文件"类型，然后上传项目根目录下的job20250822.xlsx文件',
  '文件上传成功后，点击"数据集"按钮，选择相应的工作表创建数据集',
  '数据集创建完成后，点击"加载字段"按钮获取Excel中的字段信息',
  '在左侧字段面板中选择合适的维度和度量字段进行数据分析'
]

// 方法
const startDemo = () => {
  currentStep.value = 0
  showTips.value = true
  currentTip.value = tips[0]
  ElMessage.success('演示开始！请按照步骤操作')
}

const resetDemo = () => {
  currentStep.value = 0
  showTips.value = false
  currentTip.value = ''
  ElMessage.info('演示已重置')
}

const openFileLocation = () => {
  ElMessage.info('请在项目根目录 d:\\Vscode\\golang\\src\\BI-frontend\\ 下查找 job20250822.xlsx 文件')
}

const openTestGuide = () => {
  ElMessage.info('测试指南已保存在项目根目录的 EXCEL_TEST_GUIDE.md 文件中，请使用文本编辑器或Markdown阅读器查看')
  // 在实际应用中，这里可以打开一个新窗口显示指南内容
  // window.open('/EXCEL_TEST_GUIDE.md', '_blank')
}

// 监听步骤变化（可以通过外部调用来更新步骤）
const nextStep = () => {
  if (currentStep.value < tips.length - 1) {
    currentStep.value++
    currentTip.value = tips[currentStep.value]
  }
}

// 暴露方法供父组件调用
defineExpose({
  nextStep,
  resetDemo
})
</script>

<style scoped>
.excel-test-demo {
  margin: 20px;
}

.demo-content {
  padding: 20px;
}

.test-steps {
  margin: 20px 0;
}

.test-steps h4 {
  margin-bottom: 16px;
  color: #303133;
}

.demo-actions {
  margin: 20px 0;
  text-align: center;
}

.demo-tips {
  margin-top: 20px;
}

.file-info {
  margin: 20px 0;
}

.quick-test {
  margin-top: 20px;
}

.quick-test p {
  margin: 10px 0;
  color: #606266;
  font-size: 14px;
}

.test-guide {
  margin: 16px 0;
}

.test-guide .el-card {
  border-radius: 8px;
}

.card-header {
  display: flex;
  align-items: center;
  font-weight: 600;
}

.card-header span {
  font-size: 16px;
}

:deep(.el-steps) {
  margin: 16px 0;
}

:deep(.el-step__title) {
  font-size: 14px;
  font-weight: 500;
}

:deep(.el-step__description) {
  font-size: 12px;
  color: #909399;
}
</style>