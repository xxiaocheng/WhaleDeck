import axios from 'axios'
import { ElMessage } from 'element-plus'

// 创建 axios 实例
const api = axios.create({
  baseURL: '/api/v1',
  timeout: 300000
})

// 请求拦截器
api.interceptors.request.use(
  config => config,
  error => Promise.reject(error)
)

// 响应拦截器
api.interceptors.response.use(
  // 成功直接透传（也可以 return response.data，看你项目习惯）
  response => response,
  error => {
    // 统一拿出后端的 message
    const msg =
      error?.response?.data?.message ||
      error?.message ||
      '网络错误'

    // 标准化：给组件一个固定取值点
    error.normalizedMessage = msg

    // 静默开关：在请求 config 上带 { silent: true } 可完全不弹
    const silent = error?.config?.silent === true

    // 防重复：如果已经弹过，就不再弹
    if (!silent && !error.__shown) {
      ElMessage.error(msg)
      error.__shown = true
    }

    return Promise.reject(error)
  }
)


export default api
