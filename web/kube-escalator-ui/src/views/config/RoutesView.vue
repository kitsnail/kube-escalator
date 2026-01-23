<template>
  <div class="routes-view">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>路由规则</span>
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            新增路由
          </el-button>
        </div>
      </template>

      <el-table :data="routes" style="width: 100%" v-loading="loading">
        <el-table-column prop="name" label="名称" width="200" />
        <el-table-column prop="receiver" label="接收器" width="150" />
        <el-table-column label="匹配器" show-overflow-tooltip>
          <template #default="{ row }">
            <el-tag v-for="(matcher, index) in row.matchers" :key="index" style="margin: 2px">
              {{ matcher.key }} {{ matcher.operator }} {{ matcher.value }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button type="text" size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button type="text" size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { useConfigStore } from '@/stores/config'
import type { Route } from '@/types'

const configStore = useConfigStore()
const loading = ref(false)
const routes = ref<Route[]>([])

const fetchRoutes = async () => {
  loading.value = true
  try {
    await configStore.fetchConfig()
    routes.value = configStore.config?.routes || []
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  ElMessage.info('新增路由功能开发中...')
}

const handleEdit = (route: Route) => {
  ElMessage.info('编辑路由功能开发中...')
}

const handleDelete = (route: Route) => {
  ElMessageBox.confirm(`确定要删除路由 ${route.name} 吗？`, '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  }).then(() => {
    ElMessage.success('删除成功')
  })
}

onMounted(() => {
  fetchRoutes()
})
</script>

<style scoped>
.routes-view {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
