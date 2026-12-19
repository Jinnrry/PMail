<template>
  <div class="plugin-panel">
    <p class="panel-note">{{ lang.extensions_desc }}</p>

    <div class="plugin-container">
      <el-tabs class="custom-tabs" v-if="Object.keys(pluginList).length">
        <el-tab-pane v-for="(src, name) in pluginList" :key="src" :label="name">
          <iframe :title="name" :src="src" @load="sizePlugin($event.target)"></iframe>
        </el-tab-pane>
      </el-tabs>
      <p class="settings-empty" v-else>{{ lang.emptyPlugins }}</p>
    </div>
  </div>
</template>

<script setup>
import { onBeforeUnmount, reactive } from 'vue'
import { http } from '@/utils/axios'
import lang from '../i18n/i18n'

const pluginList = reactive({})
const observers = new Map()

// Only opt-in pages use the settings panel's scrollbar. Other plugins can size to their viewport.
function sizePlugin(frame) {
  observers.get(frame)?.disconnect()
  observers.delete(frame)
  frame.style.height = ''
  const body = frame.contentDocument?.body
  if (!body?.hasAttribute('data-auto-height') || !window.ResizeObserver) return

  const observer = new ResizeObserver(() => {
    const height = Math.ceil(body.getBoundingClientRect().height)
    if (height) frame.style.height = height + 'px'
  })
  observer.observe(body, { box: 'border-box' })
  observers.set(frame, observer)
}

onBeforeUnmount(() => observers.forEach((observer) => observer.disconnect()))

http.get('/api/plugin/list').then((res) => {
  if (res.data != null && res.data.length > 0) {
    for (let i = 0; i < res.data.length; i++) {
      let name = res.data[i]
      pluginList[name] = '/api/plugin/settings/' + name + '/index.html'
    }
  }
})
</script>

<style scoped>
.plugin-container {
  margin-top: 24px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--paper);
  overflow: hidden;
}

.custom-tabs :deep(.el-tabs__header) {
  margin-bottom: 0;
  padding: 0 clamp(14px, 3cqw, 24px);
  border-bottom: 1px solid var(--line);
}

.custom-tabs :deep(.el-tabs__nav-wrap::after) {
  display: none;
}

.custom-tabs :deep(.el-tabs__item) {
  height: 48px;
  font-weight: 600;
  color: var(--sub);
}

.custom-tabs :deep(.el-tabs__item:is(.is-active, :hover)) {
  color: var(--blue);
}

.custom-tabs :deep(.el-tabs__active-bar) {
  background: var(--blue);
}

iframe {
  display: block;
  width: 100%;
  height: max(400px, 100vh - 250px);
  border: 0;
}
</style>
