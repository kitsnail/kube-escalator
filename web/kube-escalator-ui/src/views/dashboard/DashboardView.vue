<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <!-- Statistics Cards -->
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#409eff"><Bell /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total }}</div>
              <div class="stat-label">告警总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#f56c6c"><CircleClose /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.firing }}</div>
              <div class="stat-label">触发中</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#67c23a"><CircleCheck /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.resolved }}</div>
              <div class="stat-label">已解决</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <el-icon class="stat-icon" color="#e6a23c"><Setting /></el-icon>
            <div class="stat-info">
              <div class="stat-value">{{ stats.routes }}</div>
              <div class="stat-label">路由规则</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <!-- Recent Alerts -->
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>最近告警</span>
              <el-button type="primary" text @click="$router.push('/alerts')">
                查看全部
              </el-button>
            </div>
          </template>
          <el-table :data="recentAlerts" style="width: 100%">
            <el-table-column prop="labels.alertname" label="告警名称" />
            <el-table-column prop="labels.severity" label="级别" width="100">
              <template #default="{ row }">
                <el-tag :type="getSeverityType(row.labels.severity)">
                  {{ row.labels.severity }}
                </el-tag>
              </template>
            </el-table-column>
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
          </el-table>
        </el-card>
      </el-col>

      <!-- System Status -->
      <el-col :span="8">
        <el-card>
          <template #header>
            <span>系统状态</span>
          </template>
          <div class="status-list">
            <div class="status-item">
              <span>后端服务</span>
              <el-tag :type="health.backend ? 'success' : 'danger'" size="small">
                {{ health.backend ? '正常' : '异常' }}
              </el-tag>
            </div>
            <div class="status-item">
              <span>配置状态</span>
              <el-tag :type="health.config ? 'success' : 'danger'" size="small">
                {{ health.config ? '正常' : '异常' }}
              </el-tag>
            </div>
            <div class="status-item">
              <span>通知渠道</span>
              <el-tag :type="health.notifiers ? 'success' : 'warning'" size="small">
                {{ health.notifiers ? '正常' : '部分异常' }}
              </el-tag>
            </div>
          </div>
        </el-card>

        <el-card style="margin-top: 20px">
          <template #header>
            <span>快捷操作</span>
          </template>
          <div class="actions">
            <el-button type="primary" @click="$router.push('/config/routes')" style="width: 100%">
              <el-icon><Setting /></el-icon>
              配置路由
            </el-button>
            <el-button type="success" @click="reloadConfig" style="width: 100%; margin-top: 10px">
              <el-icon><Refresh /></el-icon>
              重载配置
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Bell, CircleClose, CircleCheck, Setting, Refresh } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { useConfigStore } from '@/stores/config'
import type { Alert } from '@/types'

const configStore = useConfigStore()

const stats = ref({
  total: 0,
  firing: 0,
  resolved: 0,
  routes: 0,
})

const recentAlerts = ref<Alert[]>([])

const health = ref({
  backend: true,
  config: true,
  notifiers: true,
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

const reloadConfig = async () => {
  await configStore.reloadConfig()
}

onMounted(async () => {
  // Load initial data
  await configStore.fetchConfig()
  if (configStore.config) {
    stats.value.routes = configStore.config.routes?.length || 0
  }

  // Mock data for now
  stats.value.total = 42
  stats.value.firing = 5
  stats.value.resolved = 37

  recentAlerts.value = [
    {
      status: 'firing',
      labels: { alertname: 'HighCPU', severity: 'critical', instance: 'node-1' },
      annotations: { summary: 'CPU usage above 90%' },
      startsAt: new Date().toISOString(),
      endsAt: '',
      generatorURL: '',
    },
    {
      status: 'firing',
      labels: { alertname: 'DiskFull', severity: 'warning', instance: 'node-2' },
      annotations: { summary: 'Disk usage above 80%' },
      startsAt: new Date(Date.now() - 3600000).toISOString(),
      endsAt: '',
      generatorURL: '',
    },
  ]
})
</script>

<style scoped>
.dashboard {
  width: 100%;
}

.stat-card {
  cursor: pointer;
  transition: all 0.3s;
}

.stat-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 15px;
}

.stat-icon {
  font-size: 48px;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 5px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.status-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.status-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.actions {
  display: flex;
  flex-direction: column;
}
</style>
