import axios, { type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'

const request = axios.create({
  baseURL: '/api/v1',
  timeout: 60000
})

request.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers = config.headers ?? {}
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

request.interceptors.response.use(
  (resp) => {
    const body = resp.data
    if (body && typeof body === 'object' && 'code' in body) {
      if (body.code === 0) {
        return body.data
      }
      if (body.code === 401) {
        ElMessage.error({
          message: body.msg || '未登录或登录已过期',
          zIndex: 40000,
          appendTo: document.body
        })
        localStorage.removeItem('access_token')
        if (location.pathname !== '/login') {
          location.href = '/login'
        }
        return Promise.reject(new Error(body.msg))
      }
      ElMessage.error({
        message: body.msg || '请求失败',
        duration: 8000,
        showClose: true,
        zIndex: 40000,
        appendTo: document.body
      })
      return Promise.reject(new Error(body.msg))
    }
    return body
  },
  (err) => {
    const body = err?.response?.data as { msg?: string; code?: number } | undefined
    const msg =
      body?.msg ||
      (typeof err?.response?.data === 'string' ? err.response.data : '') ||
      err.message ||
      '网络错误'
    ElMessage.error({
      message: msg,
      duration: 8000,
      showClose: true,
      zIndex: 40000,
      appendTo: document.body
    })
    return Promise.reject(err)
  }
)

export function get<T = any>(url: string, params?: any, cfg?: AxiosRequestConfig) {
  return request.get<T, T>(url, { params, ...cfg })
}

export function post<T = any>(url: string, data?: any, cfg?: AxiosRequestConfig) {
  return request.post<T, T>(url, data, cfg)
}

export function put<T = any>(url: string, data?: any, cfg?: AxiosRequestConfig) {
  return request.put<T, T>(url, data, cfg)
}

export function del<T = any>(url: string, cfg?: AxiosRequestConfig) {
  return request.delete<T, T>(url, cfg)
}

export default request
