import axios, { type AxiosError } from 'axios'
import { ElMessage } from 'element-plus'
import type { ApiErrorBody } from '@/types/api'

// Lets a request opt out of the error popup: http.get(url, { silent: true })
declare module 'axios' {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  export interface AxiosRequestConfig<D = any> {
    silent?: boolean
  }
}

export const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api/v1',
  timeout: 8000,
})

http.interceptors.response.use(
  (response) => response,
  (error: AxiosError<ApiErrorBody>) => {
    if (!error.config?.silent) {
      let message = error.response?.data?.error?.message
      if (!message) {
        message = error.response
          ? `Request failed (${error.response.status})`
          : 'Cannot reach the backend. Is it running?'
      }
      ElMessage.error(message)
    }
    return Promise.reject(error)
  },
)
