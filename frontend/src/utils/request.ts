import { getAccessToken } from './storage'

type HttpMethod = 'GET' | 'POST' | 'PUT' | 'DELETE'

interface RequestOptions {
  url: string
  method?: HttpMethod
  data?: Record<string, unknown> | string | ArrayBuffer
  header?: Record<string, string>
}

interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

const defaultBaseURL = 'http://localhost:8080/api/v1'

function getBaseURL() {
  return import.meta.env.VITE_API_BASE_URL || defaultBaseURL
}

export function request<T>(options: RequestOptions): Promise<T> {
  const token = getAccessToken()

  return new Promise((resolve, reject) => {
    uni.request({
      url: `${getBaseURL()}${options.url}`,
      method: options.method || 'GET',
      data: options.data,
      header: {
        'content-type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(options.header || {})
      },
      success(response) {
        const statusCode = response.statusCode || 0
        const body = response.data as ApiResponse<T> | T

        if (statusCode < 200 || statusCode >= 300) {
          reject(new Error(`HTTP ${statusCode}`))
          return
        }

        if (body && typeof body === 'object' && 'code' in body) {
          const apiBody = body as ApiResponse<T>
          if (apiBody.code === 0) {
            resolve(apiBody.data)
            return
          }

          reject(new Error(apiBody.message || '请求失败'))
          return
        }

        resolve(body as T)
      },
      fail(error) {
        reject(error)
      }
    })
  })
}

export async function withFallback<T>(runner: () => Promise<T>, fallback: T): Promise<T> {
  if (import.meta.env.VITE_USE_API !== 'true') {
    return fallback
  }

  try {
    return await runner()
  } catch {
    return fallback
  }
}
