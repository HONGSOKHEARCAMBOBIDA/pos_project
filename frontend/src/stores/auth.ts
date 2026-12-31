import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { AuthUser, AuthResponse } from '../types/auth'

const TOKEN_KEY = 'access_token'
const CURRENCY_KEY = 'currency_key'
const USER_KEY = 'user_key'
const APPNAME_KEY = 'app_name_key'
const PHONE_KEY = 'phone_key'
export const useAuthStore = defineStore('auth', () => {
  const accessToken = ref(localStorage.getItem(TOKEN_KEY) || '')
  const currencySymbol = ref(localStorage.getItem(CURRENCY_KEY) || '')
  const appName = ref(localStorage.getItem(APPNAME_KEY) || '')
  const phone = ref(localStorage.getItem(PHONE_KEY) || '')
  const user = ref(localStorage.getItem(USER_KEY) || '')

  const isLoggedIn = computed(() => !!accessToken.value)

  function setAuth(data: AuthResponse) {
    if (!data?.access_token) {
      console.error('setAuth: missing access_token')
      return
    }
    accessToken.value = data.access_token
    currencySymbol.value = data.currency_symbol
    appName.value = data.app_name
    phone.value = data.phone
    user.value = data.name
    localStorage.setItem(TOKEN_KEY, data.access_token)
    localStorage.setItem(CURRENCY_KEY,data.currency_symbol)
    localStorage.setItem(APPNAME_KEY,data.app_name)
    localStorage.setItem(PHONE_KEY,data.phone)
    localStorage.setItem(USER_KEY,data.name)
  }

  function logout() {
    accessToken.value = ''
    currencySymbol.value = ''
    user.value = ''
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(CURRENCY_KEY)
    localStorage.removeItem(APPNAME_KEY)
    localStorage.removeItem(PHONE_KEY)
    localStorage.removeItem(USER_KEY)
  }

  return {
    accessToken,
    currencySymbol,
    appName,
    phone,
    user,
    isLoggedIn,
    setAuth,
    logout,
  }
})