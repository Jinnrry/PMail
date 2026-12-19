<script setup>
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import lang from '@/i18n/i18n'
import { http } from '@/utils/axios'
import { useGlobalStatusStore } from '@/stores/useGlobalStatusStore'
import useGroupStore from '@/stores/group'
import Brand from '@/components/PMBrand.vue'
import PMIcon from '@/components/PMIcon.vue'
import IconButton from '@/components/IconButton.vue'
const status = useGlobalStatusStore(),
  group = useGroupStore(),
  router = useRouter()
const loading = ref(false),
  visible = ref(false)
const form = reactive({ account: '', password: '' })
async function submit() {
  if (loading.value) return
  if (!form.account || !form.password) return ElMessage.warning(lang.login_fill_required)
  loading.value = true
  try {
    const res = await http.post('/api/login', form)
    if (res.errorNo !== 0) throw new Error(res.errorMsg)
    status.$reset()
    group.$patch({ tree: [], destinations: [], tag: '', keyword: '', name: lang.inbox })
    if (res.data?.account && res.data?.domains) status.userInfos = res.data
    await router.replace({ name: 'list' })
  } catch (e) {
    ElMessage.error(e.message || lang.fail)
  } finally {
    loading.value = false
  }
}
</script>
<template>
  <div class="login scroll">
    <aside class="horizon"><Brand /></aside>
    <section>
      <form class="fields auth-form" @submit.prevent="submit">
        <div class="intro">
          <h1>{{ lang.loginTitle }}</h1>
          <p>{{ lang.login_subtitle }}</p>
        </div>
        <label
          >{{ lang.account
          }}<span class="field"
            ><PMIcon name="UserRound" /><input
              v-model.trim="form.account"
              :placeholder="lang.account"
              name="account"
              autocomplete="username"
              required /></span
        ></label>
        <label
          >{{ lang.password
          }}<span class="field"
            ><PMIcon name="LockKeyhole" /><input
              v-model="form.password"
              :placeholder="lang.password"
              name="password"
              autocomplete="current-password"
              :type="visible ? 'text' : 'password'"
              required /><IconButton
              :name="visible ? 'EyeOff' : 'Eye'"
              :label="lang.password"
              :aria-pressed="visible"
              @click="visible = !visible" /></span
        ></label>
        <button class="btn primary login-btn login-submit" type="submit" :disabled="loading">
          {{ loading ? lang.wait_desc : lang.loginTitle }}<PMIcon name="ArrowRight" />
        </button>
      </form>
    </section>
  </div>
</template>
<style scoped>
.intro p {
  margin-top: 8px;
  color: var(--sub);
}
.field {
  margin-top: 8px;
}
.field input {
  background: none;
  min-width: 0;
}
</style>
