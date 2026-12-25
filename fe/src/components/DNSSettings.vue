<template>
  <div class="dns-settings">
    <div class="settings-header">
      <p class="settings-desc">{{ lang.dns_desc }}</p>
      <p v-if="dodomainEnabled" class="settings-desc">{{ lang.dodomain_desc }}</p>
    </div>
    <div v-for="(records, domain) in dnsInfos" :key="domain" class="domain-block">
      <div class="domain-title">
        <h4>{{ domain }}</h4>
        <el-button v-if="dodomainEnabled" size="small" :loading="connecting === domain" @click="connect(domain)">
          {{ lang.dodomain_button }}
        </el-button>
      </div>
      <DNSRecordTable :records="records" />
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElNotification } from 'element-plus'
import lang from '../i18n/i18n'
import { http } from '@/utils/axios'
import DNSRecordTable from '@/components/DNSRecordTable.vue'

const dnsInfos = ref({})
const dodomainEnabled = ref(false)
const connecting = ref('')

onMounted(() => {
  http.post('/api/domain/dns', {}).then((res) => {
    if (res.errorNo !== 0) {
      ElNotification({ title: lang.fail, message: res.errorMsg, type: 'error' })
      return
    }
    dnsInfos.value = res.data
  })
  http.post('/api/domain/dodomain', {}).then((res) => {
    dodomainEnabled.value = res.errorNo === 0 && res.data?.enabled === true
  })
})

const connect = (domain) => {
  connecting.value = domain
  http
    .post('/api/domain/dodomain/connect', { domain, returnUrl: window.location.href })
    .then((res) => {
      if (res.errorNo !== 0) {
        ElNotification({ title: lang.fail, message: res.errorMsg, type: 'error' })
        return
      }
      window.location.href = res.data.url
    })
    .finally(() => {
      connecting.value = ''
    })
}
</script>

<style scoped>
.settings-header {
  margin-bottom: 24px;
}

.settings-desc {
  font-size: 14px;
  color: var(--pm-text-secondary);
  margin: 0;
}

.settings-desc + .settings-desc {
  margin-top: 8px;
}

.settings-header {
  margin-top: 8px;
}
.domain-block {
  overflow-wrap: anywhere;
  margin-bottom: 24px;
}

.domain-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin: 0 0 10px 0;
}

.domain-title h4 {
  font-size: 15px;
  font-weight: 600;
  color: var(--pm-text-primary);
  margin: 0;
}
</style>
