<script setup>
import { computed } from 'vue'
import { createFolder } from '@/utils/createFolder'
import { useRouter } from 'vue-router'
import Brand from './PMBrand.vue'
import IconButton from './IconButton.vue'
import PMIcon from './PMIcon.vue'
import useGroupStore from '@/stores/group'
import { useGlobalStatusStore } from '@/stores/useGlobalStatusStore'
import { getSenderIdentity } from '@/utils/reply'
import lang from '@/i18n/i18n'
import { inboxTag } from '@/utils/mail'

const emit = defineEmits(['collapse', 'select', 'inbox'])
const props = defineProps({ counts: Object })
const router = useRouter(),
  group = useGroupStore(),
  status = useGlobalStatusStore()
const account = computed(() => {
  const user = status.userInfos
  const identity = getSenderIdentity(user)
  const email = [identity.prefix, identity.domains[0]].filter(Boolean).join('@')
  return { name: user.name || identity.prefix, email }
})
const builtin = computed(() => {
  const system = group.tree.filter((g) => !g.id)
  return [
    [lang.inbox, 'Inbox', 0, -1, 'inbox'],
    [lang.starred, 'Star', -1, -1, 'starred'],
    [lang.drafts, 'FileText', 0, 4, 'draft'],
    [lang.outbox, 'Send', 1, -1, 'sent'],
    [lang.junk, 'ShieldAlert', -1, 5, 'junk'],
    [lang.trash, 'Trash2', -1, 3, 'trash'],
  ].map(([label, icon, type, status, key]) => {
    const existing = system.find((g) => {
      const t = JSON.parse(g.tag)
      return t.type === type && t.status === status
    })
    return {
      label,
      icon,
      key,
      tag:
        existing?.tag ||
        JSON.stringify({ type, status, group_id: 0, starred: key === 'starred' || undefined }),
    }
  })
})
function flatten(tree, depth = 0) {
  return tree
    .filter((g) => g.id > 0)
    .flatMap((g) => [{ ...g, depth }, ...flatten(g.children || [], depth + 1)])
}
const folders = computed(() => flatten(group.tree))
function compose() {
  status.mobileDrawerVisible = false
  router.push({ name: 'editer' })
}
</script>
<template>
  <aside class="rail">
    <header>
      <Brand @inbox="emit('inbox')" />
      <IconButton name="PanelLeft" :label="lang.hideNav" @click="emit('collapse')" />
    </header>
    <button class="btn primary compose compose-btn" @click="compose">
      <PMIcon name="PenSquare" />{{ lang.compose }}
    </button>
    <nav :aria-label="lang.folders">
      <button
        v-for="f in builtin"
        :key="f.key"
        :class="['folder', { active: (group.tag || inboxTag) === f.tag }]"
        @click="emit('select', f)"
      >
        <PMIcon :name="f.icon" :size="19" /><span class="cut">{{ f.label }}</span
        ><span v-if="props.counts[f.key]" class="count">{{ props.counts[f.key] }}</span>
      </button>
      <div class="group-head">
        {{ lang.folders }}<IconButton name="Plus" :label="lang.add_group" @click="createFolder()" />
      </div>
      <button
        v-for="(f, i) in folders"
        :key="f.id"
        :class="['folder', { active: group.tag === f.tag }]"
        :style="{ paddingLeft: 15 + Math.min(f.depth, 5) * 13 + 'px' }"
        @click="emit('select', f)"
      >
        <PMIcon
          name="Folder"
          :size="19"
          :style="{ color: ['#5283ff', '#efa134', '#27b897', '#a583e6'][i % 4] }"
        /><span class="cut" :title="f.label">{{ f.label }}</span
        ><span class="count" v-if="counts[f.id]">{{ counts[f.id] }}</span>
      </button>
    </nav>
    <div class="flight"></div>
    <footer>
      <button class="profile" @click="status.settings('security')">
        <span class="initial">{{ account.name?.[0]?.toUpperCase() }}</span
        ><span class="stack"
          ><strong>{{ account.name }}</strong
          ><small :title="account.email">{{ account.email }}</small></span
        >
      </button>
      <IconButton
        class="settings-btn"
        name="Settings"
        :label="lang.settings"
        @click="status.settings()"
      />
    </footer>
  </aside>
</template>
