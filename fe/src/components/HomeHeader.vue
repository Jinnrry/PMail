<script setup>
import { computed, ref } from 'vue'
import { getSenderIdentity } from '@/utils/reply'
import Brand from './PMBrand.vue'
import PMIcon from './PMIcon.vue'
import SecuritySettings from './SecuritySettings.vue'
import GroupSettings from './GroupSettings.vue'
import RuleSettings from './RuleSettings.vue'
import UserManagement from './UserManagement.vue'
import PluginSettings from './PluginSettings.vue'
import DNSSettings from './DNSSettings.vue'
import { useGlobalStatusStore } from '@/stores/useGlobalStatusStore'
import lang from '@/i18n/i18n'
defineEmits(['inbox'])
const status = useGlobalStatusStore()
const main = ref()
const profile = computed(() => {
  const { prefix, domains } = getSenderIdentity(status.userInfos)
  return { name: status.userInfos.name || prefix, email: [prefix, domains[0]].filter(Boolean).join('@') }
})
const sections = computed(() => [
  ['security', lang.accountSecurity, 'LockKeyhole', SecuritySettings],
  ['folders', lang.folders, 'Folder', GroupSettings],
  ['rules', lang.rulesTitle, 'ListFilter', RuleSettings],
  ['plugins', lang.plugin_settings, 'Puzzle', PluginSettings],
  ...(status.userInfos.is_admin
    ? [
        ['users', lang.user_management, 'Users', UserManagement],
        ['dns', lang.dns_records, 'Globe', DNSSettings],
      ]
    : []),
])
const active = computed(() => sections.value.find((v) => v[0] === status.section) || sections.value[0])
function select(key) {
  status.ruleSender = ''
  status.section = key
  main.value?.scrollTo(0, 0)
}
</script>
<template>
  <div class="settings-drawer">
    <aside class="settings-nav">
      <header><Brand @inbox="$emit('inbox')" /></header>
      <button class="btn return-mail" @click="status.settingsDrawerVisible = false">
        <PMIcon name="ArrowLeft" :size="16" />{{ lang.back }}
      </button>
      <nav :aria-label="lang.settings">
        <template v-for="[key, name, icon] in sections" :key="key">
          <div v-if="key === 'security' || key === 'users'" class="group-head">
            {{ key === 'security' ? lang.personal : lang.admin }}
          </div>
          <button
            class="folder"
            :class="{ active: status.section === key }"
            :aria-current="status.section === key ? 'page' : undefined"
            :data-section="key"
            @click="select(key)"
          >
            <PMIcon :name="icon" :size="18" />{{ name }}
          </button>
        </template>
      </nav>
      <div class="flight"></div>
      <footer>
        <span class="initial">{{ profile.name?.[0]?.toUpperCase() }}</span
        ><span class="stack"
          ><strong>{{ profile.name }}</strong
          ><small :title="profile.email">{{ profile.email }}</small></span
        >
      </footer>
    </aside>
    <header class="settings-mobile">
      <button class="btn" @click="status.settingsDrawerVisible = false">
        <PMIcon name="ArrowLeft" :size="16" />{{ lang.back }}
      </button>
      <select :value="status.section" :aria-label="lang.settings" @change="select($event.target.value)">
        <option v-for="[key, name] in sections" :key="key" :value="key">{{ name }}</option>
      </select>
    </header>
    <main ref="main" class="scroll">
      <div class="settings-content">
        <h2 v-if="['security', 'plugins', 'dns'].includes(status.section)">{{ active[1] }}</h2>
        <component
          :is="active[3]"
          v-bind="status.section === 'rules' ? { sender: status.ruleSender } : {}"
        />
      </div>
    </main>
  </div>
</template>
<style scoped>
.settings-drawer {
  display: grid;
  grid-template-columns: clamp(216px, 18vw, 264px) minmax(0, 1fr);
  height: 100%;
  background: var(--paper);
  grid-template-rows: minmax(0, 1fr);
}
.settings-nav {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  background: var(--nav);
  border-right: 1px solid var(--line);
}
.settings-nav header {
  display: flex;
  align-items: center;
  min-height: 72px;
  padding: 0 24px;
}
.return-mail {
  margin: 0 22px;
}
.settings-nav nav {
  overflow: auto;
  padding: 0 14px 12px;
  min-height: 0;
  scrollbar-width: thin;
}
.settings-nav .group-head {
  border-color: var(--line);
  margin: 18px 6px 10px;
  padding: 16px 7px 0;
}
.settings-nav .group-head:first-child {
  border: none;
  margin-top: 14px;
}
.settings-nav .folder {
  min-height: 40px;
  height: auto;
  line-height: 1.4;
  padding: 9px 14px;
  gap: 12px;
  text-align: left;
}
.settings-nav footer {
  display: flex;
  align-items: center;
  padding: 17px 22px;
  gap: 12px;
  background: var(--sky);
  border-top: 1px solid var(--line);
}
.settings-nav .initial {
  color: var(--blue);
  background: var(--paper);
}
.settings-mobile {
  display: none;
}
.settings-content {
  width: min(100%, 1080px);
  margin: 0 auto;
  padding: clamp(32px, 8vh, 78px) clamp(28px, 6vw, 78px);
  container: panel / inline-size;
}
.settings-content h2,
.settings-content :deep(.panel-heading h2) {
  font-size: 26px;
  line-height: 1.4;
}
.settings-content :deep(.panel-heading) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px 20px;
  flex-wrap: wrap;
  margin-bottom: 28px;
}
.settings-content :deep(.panel-heading p),
.settings-content :deep(.panel-note) {
  color: var(--sub);
  margin-top: 8px;
  line-height: 1.65;
  overflow-wrap: anywhere;
}
.settings-content :deep(.panel-heading .btn) {
  flex: none;
}
.settings-content :deep(.settings-card) {
  margin-top: 24px;
  border: 1px solid var(--line);
  border-radius: 14px;
  padding: 24px;
  min-width: 0;
}
.settings-content :deep(.settings-list) {
  border: 1px solid var(--line);
  border-radius: 14px;
  list-style: none;
  min-width: 0;
}
.settings-content :deep(.settings-item) {
  display: grid;
  align-items: center;
  gap: 12px 16px;
  min-height: 84px;
  padding: 18px 22px;
  overflow-wrap: anywhere;
}
.settings-content :deep(.settings-item + .settings-item) {
  border-top: 1px solid var(--line);
}
.settings-content :deep(.settings-item strong) {
  display: block;
  font-size: 15px;
  line-height: 1.55;
}
.settings-content :deep(.settings-item small) {
  display: block;
  margin-top: 4px;
  font-size: 13px;
  line-height: 1.55;
  white-space: normal;
}
.settings-content :deep(.settings-empty) {
  text-align: center;
  color: var(--sub);
  padding: 40px 16px;
}
.settings-content :deep(.el-button:not(.is-circle)) {
  border-radius: 9px;
}
.settings-content :deep(.el-button--primary:not(.is-text):not(.is-link)) {
  background: #2765ed;
  color: white;
}
@media (max-width: 1000px) {
  .settings-content {
    padding: 38px 24px;
  }
}
@media (max-width: 760px) {
  .settings-drawer {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
  }
  .settings-nav {
    display: none;
  }
  .settings-mobile {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    border-bottom: 1px solid var(--line);
    padding: 12px 16px;
  }
  .settings-mobile select {
    min-width: 0;
    max-width: 56%;
    height: 40px;
    padding: 0 9px;
    border-radius: 9px;
    background: var(--paper);
    border: 1px solid var(--line);
    color: var(--ink);
    font-size: 15px;
  }
  .settings-mobile .btn {
    padding: 8px 12px;
    min-height: 40px;
  }
  .settings-content {
    padding: 24px 16px 36px;
  }
}
@container panel (max-width:600px) {
  .settings-content :deep(.panel-heading) {
    margin-bottom: 20px;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 8px;
  }
  .settings-content :deep(.panel-heading > div) {
    display: contents;
  }
  .settings-content :deep(.panel-heading p) {
    grid-column: 1/-1;
    margin: 0;
  }
  .settings-content :deep(.panel-heading h2),
  .settings-content h2 {
    font-size: 22px;
  }
  .settings-content :deep(.panel-heading .btn) {
    grid-area: 1/2;
    padding-inline: 12px;
  }
  .settings-content :deep(.settings-card) {
    padding: 16px;
    margin-top: 16px;
  }
  .settings-content :deep(.settings-item) {
    min-height: 70px;
    padding: 14px;
    gap: 10px;
  }
}
</style>
