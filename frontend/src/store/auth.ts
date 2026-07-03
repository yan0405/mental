import { defineStore } from 'pinia'
import { mockLogin } from '@/api/auth'
import { clearTokens, getAccessToken } from '@/utils/storage'
import type { UserProfile } from '@/types/user'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: getAccessToken(),
    user: null as UserProfile | null
  }),
  actions: {
    async login() {
      const data = await mockLogin()
      this.token = data.accessToken
      this.user = data.user
    },
    logout() {
      clearTokens()
      this.token = ''
      this.user = null
    }
  }
})
