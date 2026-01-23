<template>
  <div class="alerts-view">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>告警列表</span>
          <div>
            <el-button type="primary" @click="refreshAlerts">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" :model="filters" class="filter-form">
        <el-form-item label="状态">
          <el-select v-model="filters.status" placeholder="选择状态" clearable>
            <el-option label="全部" value="" />
            <el-option label="触发中" value="firing" />
            <el-option label="已解决" value="resolved" />
          </el-select>
        </el-form-item>
        <el-form-item label="级别">
          <el-select v-model="filters.severity" placeholder="选择级别" clearable>
            <el-option label="全部" value="" />
            <el-option label="Critical" value="critical" />
            <el-option label="Warning" value="warning" />
            <el-option label="Info" value="info" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleFilter">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- Alerts Table -->
      <el-table :data="alerts" style="width: 100%" v-loading="loading">
        <el-table-column type="expand">
          <template #default="{ row }">
            <div class="alert-detail">
              <div class="detail-section">
                <h4>标签</h4>
                <el-tag v-for="(value, key) in row.labels" :key="key" style="margin: 5px">
                  {{ key }}: {{ value }}
                </el-tag>
              </div>
              <div class="detail-section">
                <h4>注解</h4>
                <p v-for="(value, key) in row.annotations" :key="key">
                  <strong>{{ key }}:</strong> {{ value }}
                </p>
              </div>
              <div class="detail-section" v-if="row.generatorURL">
                <h4>来源</h4>
                <el-link :href="row.generatorURL" target="_blank" type="primary">
                  查看 Prometheus
                </el-link>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="labels.alertname" label="告警名称" width="200" />
        <el-table-column prop="labels.severity" label="级别" width="120">
          <template #default="{ row }">
            <el-tag :type="getSeverityType(row.labels.severity)">
              {{ row.labels.severity }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="labels.instance" label="实例" width="150" />
        <el-table-column prop="annotations.summary" label="摘要" show-overflow-tooltip />
        <el-table-column prop="startsAt" label="开始时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.startsAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'firing' ? 'danger' : 'success'">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button type="text" size="small" @click="handleSilence(row)">
              静默
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.size"
        :total="pagination.total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        style="margin-top: 20px; justify-content: flex-end"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import type { Alert } from '@/types'

const loading = ref(false)
const alerts = ref<Alert[]>([])

const filters = ref({
  status: '',
  severity: '',
})

const pagination = ref({
  page: 1,
  size: 20,
  total: 0,
})

const getSeverityType = (severity: string) => {
  const map: Record<string, any> = {
    critical: 'danger',
    warning: 'warning',
    info: 'info',
  }
  return map[severity] || 'info'
}

const formatTime = (time: string) => {
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

const fetchAlerts = async () => {
  loading.value = true
  try {
    // TODO: Call API to fetch alerts
    // Mock data for now
    const severities = ['critical', 'warning', 'info']
    alerts.value = Array.from({ length: 10 }, (_, i) => ({
      status: i % 3 === 0 ? 'resolved' : 'firing',
      labels: {
        alertname: `Alert${i + 1}`,
        severity: severities[i % 3],
        instance: `node-${i + 1}`,
      },
      annotations: {
        summary: `This is alert ${i + 1} summary`,
        description: `Detailed description for alert ${i + 1}`,
      },
      startsAt: new Date(Date.now() - i * 3600000).toISOString(),
      endsAt: '',
      generatorURL: 'http://prometheus:9090/graph',
    }))
    pagination.value.total = 100
  } finally {
    loading.value = false
  }
}

const refreshAlerts = () => {
  fetchAlerts()
}

const handleFilter = () => {
  pagination.value.page = 1
  fetchAlerts()
}

const handleReset = () => {
  filters.value = {
    status: '',
    severity: '',
  }
  handleFilter()
}

const handleSizeChange = () => {
  fetchAlerts()
}

const handlePageChange = () => {
  fetchAlerts()
}

const handleSilence = (alert: Alert) => {
  ElMessageBox.confirm(
    `确定要静默告警 ${alert.labels.alertname} 吗？`,
    '提示',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  ).then(() => {
    ElMessage.success('静默成功')
  })
}

onMounted(() => {
  fetchAlerts()
})
</script>

<style scoped>
.alerts-view {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-form {
  margin-bottom: 20px;
}

.alert-detail {
  padding: 20px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.detail-section {
  margin-bottom: 15px;
}

.detail-section h4 {
  margin-bottom: 10px;
  color: #303133;
}

.detail-section p {
  margin: 5px 0;
  color: #606266;
}
</style>
