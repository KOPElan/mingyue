import { defineStore } from 'pinia'
import { ref } from 'vue'
import { apiClient, extractApiError, type User } from '@/api/client'

export const useSessionStore = defineStore('session', () => {
  const loaded = ref(false)
  const initialized = ref(false)
  const authenticated = ref(false)
  const user = ref<User | null>(null)

  async function refreshStatus() {
    const { data, error } = await apiClient.GET('/api/v1/auth/status')
    loaded.value = true
    if (error || !data) {
      authenticated.value = false
      user.value = null
      return
    }
    initialized.value = data.initialized
    authenticated.value = data.authenticated
    user.value = data.user ?? null
  }

  async function setupOwner(payload: {
    username: string
    display_name?: string
    password: string
    portal_title?: string
  }) {
    const { data, error } = await apiClient.POST('/api/v1/auth/setup', {
      body: payload,
    })
    if (error || !data) {
      throw new Error(extractApiError(error, '初始化创建失败'))
    }
    initialized.value = true
    authenticated.value = true
    user.value = data.user
    loaded.value = true
  }

  async function login(username: string, password: string) {
    const { data, error } = await apiClient.POST('/api/v1/auth/login', {
      body: { username, password },
    })
    if (error || !data) {
      throw new Error(extractApiError(error, '用户名或密码错误'))
    }
    initialized.value = true
    authenticated.value = true
    user.value = data.user
    loaded.value = true
  }

  async function logout() {
    await apiClient.POST('/api/v1/auth/logout')
    authenticated.value = false
    user.value = null
  }

  return {
    loaded,
    initialized,
    authenticated,
    user,
    refreshStatus,
    setupOwner,
    login,
    logout,
  }
})
