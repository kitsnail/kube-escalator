import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Config } from '@/types'
import { configApi } from '@/api'

export const useConfigStore = defineStore('config', () => {
  const config = ref<Config | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Fetch config
  async function fetchConfig() {
    loading.value = true
    error.value = null
    try {
      const response = await configApi.getConfig()
      config.value = response.data || null
    } catch (err: any) {
      error.value = err.message
    } finally {
      loading.value = false
    }
  }

  // Reload config
  async function reloadConfig() {
    loading.value = true
    error.value = null
    try {
      await configApi.reloadConfig()
      await fetchConfig()
      ElMessage.success('配置重载成功')
    } catch (err: any) {
      error.value = err.message
      ElMessage.error('配置重载失败')
    } finally {
      loading.value = false
    }
  }

  return {
    config,
    loading,
    error,
    fetchConfig,
    reloadConfig,
  }
})
