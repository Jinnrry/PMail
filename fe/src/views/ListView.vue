<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import HomeAside from '@/components/HomeAside.vue'
import IconButton from '@/components/IconButton.vue'
import PMIcon from '@/components/PMIcon.vue'
import MoveMenu from '@/components/MoveMenu.vue'
import EmailDetailView from './EmailDetailView.vue'
import useGroupStore from '@/stores/group'
import { useGlobalStatusStore } from '@/stores/useGlobalStatusStore'
import lang from '@/i18n/i18n'
import { mailAPI, identity, sourceFolder, dateLabel, inboxTag, systemFolders } from '@/utils/mail'

const EditerView = defineAsyncComponent(() => import('./EditerView.vue'))
const HomeHeader = defineAsyncComponent(() => import('@/components/HomeHeader.vue'))
const group = useGroupStore(),
  status = useGlobalStatusStore(),
  router = useRouter(),
  route = useRoute()
const rows = ref([]),
  counts = ref({}),
  page = ref(1),
  pages = ref(1),
  filter = ref(''),
  oldest = ref(false)
const bulk = ref(false),
  checked = ref(new Set()),
  focused = ref(false),
  collapsed = ref(false)
const loading = ref(false),
  error = ref(''),
  search = ref(),
  listEl = ref(),
  notice = ref(null)
const keyHint = /Mac/.test(navigator.platform) ? '⌘ K' : 'Ctrl K'
const mobile = window.matchMedia('(max-width:760px)'),
  small = ref(mobile.matches)
const isDetail = computed(() => route.name === 'detail')
const activeId = computed(() => Number(route.params.id) || (!small.value ? rows.value[0]?.id : 0))
const position = computed(() => rows.value.findIndex((r) => r.id === activeId.value))
const active = computed(() => rows.value[position.value])
const selected = computed(() =>
  bulk.value
    ? rows.value.filter((m) => checked.value.has(m.id))
    : [active.value || { id: activeId.value, is_read: true }],
)
const inTrash = computed(() => JSON.parse(group.tag || inboxTag).status === 3)
const canMarkRead = computed(() => selected.value.some((m) => !m.is_read))
const filters = [
  ['', lang.all],
  ['unread', lang.unread],
  ['has_attachments', lang.withFiles],
]
let request = 0,
  countRequest = 0,
  debounce,
  undoTimer
function showError(e) {
  ElMessage.error(e.message || lang.fail)
}

async function loadCounts() {
  const current = ++countRequest
  try {
    const values = await mailAPI('counts')
    if (current !== countRequest) return
    const totals = {}
    for (const { group_id, status, total } of values || []) {
      const key =
        status === 4
          ? 'draft'
          : status === 5
            ? 'junk'
            : group_id && group_id !== systemFolders.inbox
              ? group_id
              : 'inbox'
      totals[key] = (totals[key] || 0) + total
    }
    counts.value = totals
  } catch {
    if (current === countRequest) counts.value = {}
  }
}
function contact(m) {
  const outgoing = m.type === 1 || m.status === 4
  const person = outgoing ? m.to?.[0] : m.sender
  return outgoing && !person ? { label: lang.noTo } : identity(person?.Name, person?.EmailAddress)
}
function selectMode(value) {
  bulk.value = value
  checked.value.clear()
  focused.value = false
}
async function load(resetScroll = false) {
  const current = ++request
  const tag = JSON.parse(group.tag || inboxTag)
  if (filter.value) tag[filter.value] = true
  if (oldest.value) tag.oldest_first = true
  loading.value = true
  error.value = ''
  try {
    const data = await mailAPI('list', {
      keyword: group.keyword.trim(),
      tag: JSON.stringify(tag),
      page_size: 15,
      current_page: page.value,
    })
    if (current !== request) return
    pages.value = Math.max(1, data?.total_page || 1)
    if (page.value > pages.value) {
      page.value = pages.value
      return load(true)
    }
    rows.value = (data?.list || []).map((m) => ({ ...m, contact: contact(m) }))
    if (resetScroll) listEl.value?.scrollTo(0, 0)
  } catch (e) {
    if (current === request) error.value = e.message || lang.fail
  } finally {
    if (current === request) loading.value = false
  }
}
function refresh() {
  if (bulk.value) selectMode(false)
  loadCounts()
  return load()
}
function resetList(n) {
  clearTimeout(debounce)
  selectMode(false)
  page.value = n
}
async function listPage(n = 1) {
  resetList(n)
  if (isDetail.value) await router.replace({ name: 'list' })
  return load(true)
}
function openInbox() {
  group.select({ label: lang.inbox, tag: inboxTag })
  filter.value = ''
  oldest.value = false
  resetList(1)
  status.mobileDrawerVisible = false
  // Closing settings already refreshes the folders, counts and list.
  if (status.settingsDrawerVisible) status.settingsDrawerVisible = false
  else refresh()
  nextTick(() => listEl.value?.scrollTo(0, 0))
}
function changeFilter(key) {
  filter.value = key
  listPage()
}
function toggleOrder() {
  oldest.value = !oldest.value
  listPage()
}
function searchChanged() {
  clearTimeout(debounce)
  debounce = setTimeout(() => listPage(), 300)
}
function clearSearch() {
  group.keyword = ''
  filter.value = ''
  listPage()
}
function selectFolder(f) {
  group.select(f)
  status.mobileDrawerVisible = false
  clearSearch()
  loadCounts()
}
function toggleNavigation() {
  if (window.matchMedia('(max-width:1080px)').matches)
    status.mobileDrawerVisible = !status.mobileDrawerVisible
  else collapsed.value = !collapsed.value
}
function openRow(m) {
  if (!m) return
  if (bulk.value) {
    if (!checked.value.delete(m.id)) checked.value.add(m.id)
    return
  }
  if (activeId.value === m.id && isDetail.value) {
    if (!m.is_read) mark(false)
    return
  }
  router[isDetail.value ? 'replace' : 'push']({ name: 'detail', params: { id: m.id } })
}
function markOpened(id) {
  const row = rows.value.find((m) => m.id === id)
  if (row && !row.is_read) {
    row.is_read = true
    loadCounts()
  }
}
async function star(row) {
  try {
    const starred = !row.starred
    await mailAPI('star', { ids: [row.id], starred })
    row.starred = starred
    if (!starred && JSON.parse(group.tag || inboxTag).starred) await afterChange()
  } catch (e) {
    showError(e)
  }
}
function notify(message, undo) {
  clearTimeout(undoTimer)
  notice.value = { message, undo }
  undoTimer = setTimeout(() => (notice.value = null), 5500)
}
async function undo() {
  const action = notice.value.undo
  notice.value = null
  try {
    await action()
    await refresh()
    ElMessage.success(lang.undone)
  } catch (e) {
    showError(e)
  }
}
async function mark(unread) {
  const ids = selected.value.filter((m) => !!m.is_read === unread).map((m) => m.id)
  if (!ids.length) return ElMessage.info(lang.chooseRows)
  try {
    await mailAPI('read', { ids, unread })
    notify(unread ? lang.markUnread : lang.mark_read, () => mailAPI('read', { ids, unread: !unread }))
    if (filter.value === 'unread' && !unread) await afterChange()
    else await refresh()
  } catch (e) {
    showError(e)
  }
}
async function afterChange() {
  focused.value = false
  if (isDetail.value) await router.replace({ name: 'list' })
  await refresh()
}
async function relocate(folder) {
  const messages = selected.value,
    ids = messages.map((m) => m.id)
  if (!ids.length) return ElMessage.info(lang.chooseRows)
  const permanent = !folder && inTrash.value
  if (
    permanent &&
    !(await ElMessageBox.confirm(lang.permanentWarn, lang.permanent, {
      type: 'warning',
      confirmButtonText: lang.permanent,
      cancelButtonText: lang.cancel,
    }).catch(() => false))
  )
    return
  try {
    if (folder) await mailAPI('move', { ids, group_id: folder.id, group_name: folder.name })
    else await mailAPI('del', { ids, forcedDel: permanent })
    if (permanent || (!active.value && !bulk.value)) ElMessage.success(lang.updated)
    else {
      const groups = new Map()
      for (const m of messages) {
        const key = sourceFolder(m)
        if (!groups.has(key)) groups.set(key, [])
        groups.get(key).push(m.id)
      }
      notify(folder ? lang.moved + ' ' + folder.name : lang.removed, () =>
        Promise.all(Array.from(groups, ([group_id, ids]) => mailAPI('move', { group_id, ids }))),
      )
    }
    await afterChange()
  } catch (e) {
    showError(e)
  }
}
function keyboard(event) {
  if (route.name === 'editer' || document.querySelector('.el-overlay:not([style*="display: none"])'))
    return
  if (status.settingsDrawerVisible) {
    if (event.key === 'Escape') status.settingsDrawerVisible = false
    return
  }
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    focused.value = false
    if (small.value && isDetail.value) router.replace({ name: 'list' }).then(() => search.value?.focus())
    else search.value?.focus()
    return
  }
  if (event.key === 'Escape') {
    status.mobileDrawerVisible = false
    selectMode(false)
    if (small.value && isDetail.value) router.replace({ name: 'list' })
  }
  if (
    event.ctrlKey ||
    event.altKey ||
    event.metaKey ||
    event.target.closest('input,textarea,select,[contenteditable],.el-dropdown-menu')
  )
    return
  if (!bulk.value && ['ArrowUp', 'ArrowDown'].includes(event.key)) {
    const next = rows.value[position.value + (event.key === 'ArrowDown' ? 1 : -1)]
    if (next) {
      event.preventDefault()
      openRow(next)
      listEl.value?.querySelector('[data-id="' + next.id + '"]')?.scrollIntoView({ block: 'nearest' })
    }
    return
  }
  if (event.key === 'c') router.push({ name: 'editer' })
  if (!bulk.value && activeId.value && event.key === 'r')
    router.push({ name: 'editer', query: { replyId: activeId.value, mode: 'reply' } })
}
function resize() {
  small.value = mobile.matches
  focused.value = false
}
watch(
  () => status.settingsDrawerVisible,
  async (shown) => {
    if (!shown && status.isLogin) {
      await group.refresh()
      await refresh()
    }
  },
)
let previousFolder = group.tag
watch(
  () => route.name,
  (name, from) => {
    status.mobileDrawerVisible = false
    if (name !== 'detail') focused.value = false
    if (name === 'editer') {
      previousFolder = group.tag
      clearTimeout(debounce)
      selectMode(false)
      notice.value = null
    }
    if (from === 'editer') {
      if (group.tag !== previousFolder) {
        page.value = 1
        filter.value = ''
        oldest.value = false
      }
      refresh()
    }
  },
)
onMounted(async () => {
  document.addEventListener('keydown', keyboard)
  mobile.addEventListener('change', resize)
  try {
    if (!status.isLogin && !(await status.init())) {
      error.value = lang.fail
      return
    }
    await Promise.all([group.refresh(), refresh()])
  } catch (e) {
    error.value = e.message || lang.fail
  }
})
onBeforeUnmount(() => {
  document.removeEventListener('keydown', keyboard)
  mobile.removeEventListener('change', resize)
  clearTimeout(debounce)
  clearTimeout(undoTimer)
})
</script>
<template>
  <div
    v-show="!status.settingsDrawerVisible"
    class="workspace"
    :class="{
      collapsed,
      focused,
      'drawer-open': status.mobileDrawerVisible,
      'reading-mail': isDetail && !bulk,
    }"
    :inert="route.name === 'editer'"
  >
    <button class="veil" :aria-label="lang.hideNav" @click="status.mobileDrawerVisible = false"></button>
    <HomeAside :counts="counts" @select="selectFolder" @inbox="openInbox" @collapse="toggleNavigation" />
    <section class="messages" :aria-label="group.name">
      <header>
        <IconButton class="drawer-btn" name="Menu" :label="lang.openNav" @click="toggleNavigation" />
        <h1 class="cut">{{ group.name }}</h1>
        <div class="tools">
          <IconButton name="RefreshCw" :label="lang.refresh" @click="refresh" />
          <IconButton
            class="bulk-toggle"
            :name="bulk ? 'X' : 'CheckSquare'"
            :label="bulk ? lang.unselect : lang.select"
            @click="selectMode(!bulk)"
          />
        </div>
      </header>
      <label class="search"
        ><PMIcon name="Search" :size="17" /><input
          ref="search"
          type="search"
          autocomplete="off"
          :aria-label="lang.search"
          v-model="group.keyword"
          :placeholder="lang.search"
          @input="searchChanged"
          @keydown.enter="listPage()"
        /><kbd>{{ keyHint }}</kbd></label
      >
      <div class="filters" v-if="!bulk">
        <button
          v-for="[key, label] in filters"
          :key="key"
          :class="{ on: filter === key }"
          @click="changeFilter(key)"
        >
          {{ label }}
        </button>
        <IconButton
          :name="oldest ? 'ArrowUpNarrowWide' : 'ArrowDownWideNarrow'"
          :label="oldest ? lang.newest : lang.oldest"
          @click="toggleOrder"
        />
      </div>
      <div class="filters" v-else>
        <button class="link" @click="checked = new Set(rows.map((m) => m.id))">
          {{ lang.select_all_btn }}
        </button>
        <button
          class="link"
          @click="checked = new Set(rows.filter((m) => !checked.has(m.id)).map((m) => m.id))"
        >
          {{ lang.invert_selection_btn }}
        </button>
        <span>{{ checked.size }}</span>
        <div class="tools">
          <IconButton
            class="bulk-read"
            :name="canMarkRead ? 'MailOpen' : 'Mail'"
            :label="canMarkRead ? lang.mark_read : lang.markUnread"
            @click="mark(!canMarkRead)"
          />
          <MoveMenu @move="relocate" />
          <IconButton
            class="bulk-delete"
            name="Trash2"
            :label="inTrash ? lang.permanent : lang.delete"
            @click="relocate()"
          />
        </div>
      </div>
      <div v-if="loading" class="load-line"></div>
      <div class="rows" ref="listEl" :aria-busy="loading">
        <div v-if="error" class="empty">
          <h3>{{ error }}</h3>
          <button class="link" @click="refresh">{{ lang.retry }}</button>
        </div>
        <div v-else-if="!rows.length && !loading" class="empty">
          <PMIcon name="MailSearch" :size="34" />
          <h3>{{ filter || group.keyword ? lang.noMatch : lang.noMail }}</h3>
          <button v-if="filter || group.keyword" class="link" @click="clearSearch">
            {{ lang.clear }}
          </button>
        </div>
        <div
          v-else
          v-for="m in rows"
          :key="m.id"
          class="row"
          :data-id="m.id"
          :class="{ unread: !m.is_read, selected: bulk ? checked.has(m.id) : m.id === activeId }"
        >
          <button
            class="open-mail"
            @click="openRow(m)"
            :aria-pressed="bulk ? checked.has(m.id) : undefined"
          >
            <span v-if="bulk" class="box-check" :class="{ yes: checked.has(m.id) }"
              ><PMIcon v-if="checked.has(m.id)" name="Check" :size="16"
            /></span>
            <span class="summary">
              <span class="row-top"
                ><b class="cut">{{ m.contact.label }}</b
                ><span v-if="!bulk && m.contact.email" class="list-address cut">{{
                  m.contact.email
                }}</span
                ><time :title="m.datetime">{{ dateLabel(m.datetime) }}</time></span
              >
              <span class="subject mail-subject cut">{{ m.title || lang.noSubject }}</span>
              <span class="preview cut">{{ m.error || m.desc }}</span>
            </span>
          </button>
          <span class="row-flag"
            ><PMIcon v-if="m.has_attachments" name="Paperclip" :size="14" /><PMIcon
              v-if="m.dangerous || m.error"
              name="ShieldAlert"
              :size="15" />
            <IconButton
              v-if="!bulk"
              name="Star"
              :class="m.starred ? 'lit' : 'dim'"
              :label="m.starred ? lang.unstar : lang.star"
              :size="16"
              @click="star(m)"
          /></span>
        </div>
      </div>
      <el-pagination
        v-if="pages > 1"
        class="mail-pages"
        size="small"
        layout="prev,pager,next"
        :current-page="page"
        :page-count="pages"
        :pager-count="5"
        @current-change="listPage"
      />
      <button class="btn primary fab" @click="router.push({ name: 'editer' })">
        <PMIcon name="PenSquare" />{{ lang.compose }}
      </button>
    </section>
    <EmailDetailView
      v-if="activeId && !bulk && route.name !== 'editer'"
      :id="activeId"
      :preview="!isDetail"
      :row="active"
      :position="position"
      :total="rows.length"
      :focused="focused"
      :trash="inTrash"
      @opened="markOpened"
      @step="openRow(rows[position + $event])"
      @star="star"
      @mark="mark"
      @move="relocate"
      @remove="relocate()"
      @focus="focused = !focused"
    />
    <article v-else class="reader">
      <div class="empty">
        <img width="165" src="../assets/flight.svg" alt="" />
        <h3>{{ bulk ? lang.selected + ' ' + checked.size : lang.choose }}</h3>
        <button v-if="bulk" class="link" @click="selectMode(false)">{{ lang.unselect }}</button>
      </div>
    </article>
    <div v-if="notice" class="undo-bar" role="status">
      {{ notice.message }} <button @click="undo">{{ lang.undo }}</button>
    </div>
  </div>
  <HomeHeader v-if="status.settingsDrawerVisible" @inbox="openInbox" />
  <EditerView v-if="route.name === 'editer'" :key="route.fullPath" />
</template>
