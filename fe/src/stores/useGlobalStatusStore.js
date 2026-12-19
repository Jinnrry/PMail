import { defineStore } from 'pinia'
import { http } from '@/utils/axios'

export const useGlobalStatusStore = defineStore('useGlobalStatusStore', {
  state: () => ({
    userInfos: {},
    mobileDrawerVisible: false,
    settingsDrawerVisible: false,
    section: 'rules',
    ruleSender: '',
  }),
  getters: { isLogin: (state) => Boolean(state.userInfos.account) },
  actions: {
    async init() {
      const res = await http.post('/api/user/info', {})
      if (res.errorNo === 0) this.userInfos = res.data
      return res.errorNo === 0
    },
    settings(section = 'rules', sender = '') {
      this.mobileDrawerVisible = false
      this.section = section
      this.ruleSender = sender
      this.settingsDrawerVisible = true
    },
  },
})
