import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../api/index.js'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('whale-deck-token') || '')
  const user = ref(JSON.parse(localStorage.getItem('whale-deck-user') || 'null'))
  
  const isAuthenticated = computed(() => !!token.value)
  
  const login = async (credentials) => {
    try {
      const response = await api.post('/auth/login', credentials)
      
      // 检查登录是否成功
      if (response.data.code === 200) {
        const { token: newToken, user: userInfo } = response.data.data
        
        token.value = newToken
        user.value = userInfo
        
        // 存储到 localStorage
        localStorage.setItem('whale-deck-token', newToken)
        localStorage.setItem('whale-deck-user', JSON.stringify(userInfo))
        
        // 设置请求头
        api.defaults.headers.common['Authorization'] = `Bearer ${newToken}`
        
        return response.data
      } else {
        throw new Error(response.data.message || '登录失败')
      }
    } catch (error) {
      // 如果是网络错误或其他 axios 错误
      if (error.response) {
        // 服务器返回了错误状态码
        throw new Error(error.response.data?.message || '登录失败')
      } else if (error.request) {
        // 请求已发送但没有收到响应
        throw new Error('网络连接失败，请检查服务器状态')
      } else {
        // 其他错误
        throw error
      }
    }
  }
  
  const logout = () => {
    token.value = ''
    user.value = null
    
    // 清除 localStorage
    localStorage.removeItem('whale-deck-token')
    localStorage.removeItem('whale-deck-user')
    
    // 清除请求头
    delete api.defaults.headers.common['Authorization']
  }
  
  const checkAuth = async () => {
    if (!token.value) return false
    
    try {
      // 验证 token 是否有效
      const response = await api.get('/auth/me')
      if (response.data.code === 200) {
        user.value = response.data.data
        return true
      } else {
        logout()
        return false
      }
    } catch (error) {
      logout()
      return false
    }
  }
  
  // 初始化时设置请求头
  if (token.value) {
    api.defaults.headers.common['Authorization'] = `Bearer ${token.value}`
  }
  
  return {
    token,
    user,
    isAuthenticated,
    login,
    logout,
    checkAuth
  }
})