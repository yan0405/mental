import { request, withFallback } from '@/utils/request'
import { setTokens } from '@/utils/storage'
import type { UserProfile } from '@/types/user'

interface LoginResponse {
  accessToken: string
  refreshToken: string
  user: UserProfile
}

export async function mockLogin() {
  const data = await withFallback(
    () =>
      request<LoginResponse>({
        url: '/auth/wechat-login',
        method: 'POST',
        data: { code: 'mock-code' }
      }),
    {
      accessToken: 'mock-access-token',
      refreshToken: 'mock-refresh-token',
      user: {
        id: 1,
        nickname: '李明',
        avatarUrl: '',
        companyName: '蓝果科技',
        department: '产品部',
        position: '产品经理'
      }
    }
  )

  setTokens(data.accessToken, data.refreshToken)
  return data
}
