<script setup>
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useGlobalStatusStore } from '@/stores/useGlobalStatusStore'
import lang from '@/i18n/i18n'
import { getReplyTargets, parseAddressList } from '@/utils/reply'
import { mailAPI, identity, dateLabel } from '@/utils/mail'
import MailBodyFrame from '@/components/MailBodyFrame.vue'
import PMIcon from '@/components/PMIcon.vue'
import IconButton from '@/components/IconButton.vue'
import MoveMenu from '@/components/MoveMenu.vue'
const props = defineProps({
  id: Number,
  preview: Boolean,
  row: Object,
  position: Number,
  total: Number,
  focused: Boolean,
  trash: Boolean,
})
const emit = defineEmits(['opened', 'step', 'move', 'mark', 'star', 'remove', 'focus'])
const router = useRouter(),
  status = useGlobalStatusStore()
const detail = ref(),
  error = ref(''),
  expanded = ref(false)
const sender = computed(() => identity(detail.value.from_name, detail.value.from_address))
const targets = computed(() => getReplyTargets(detail.value, status.userInfos))
const names = computed(() =>
  parseAddressList(detail.value.to)
    .map((p) => p.name || p.email)
    .join(', '),
)
const draft = computed(() => props.row?.status === 4 && detail.value.status === 4)
const read = computed(() => props.row?.is_read ?? true)
function addresses(raw) {
  return parseAddressList(raw)
    .map((p) => (p.name ? `${p.name} <${p.email}>` : p.email))
    .join(', ')
}
function compose(mode) {
  const query = mode === 'draft' ? { draftId: props.id } : { replyId: props.id, mode }
  router.push({ name: 'editer', query })
}
function fileInfo(file) {
  const ext = file.Filename?.split('.').pop().toUpperCase().slice(0, 4) || 'FILE'
  const size = file.Size || 0
  return {
    ext,
    color: { PDF: '#f25656', XLSX: '#16ad77', DOCX: '#407ff4', ZIP: '#eba033' }[ext] || '#6886b1',
    size:
      size < 1024
        ? size + ' B'
        : size < 1048576
          ? (size / 1024).toFixed(1) + ' KB'
          : (size / 1048576).toFixed(1) + ' MB',
  }
}
let request = 0
async function load() {
  const current = ++request,
    id = props.id,
    preview = props.preview
  if (detail.value?.id !== id) detail.value = null
  expanded.value = false
  error.value = ''
  try {
    const data = await mailAPI('detail', { id, preview })
    if (!preview) emit('opened', id)
    if (current !== request) return
    if (!data?.id) throw new Error(lang.fail)
    detail.value = data
  } catch (e) {
    if (current === request) error.value = e.message || lang.fail
  }
}
watch(() => [props.id, props.preview], load, { immediate: true })
</script>
<template>
  <article class="reader">
    <header class="bar">
      <div class="tools">
        <IconButton
          class="back"
          name="ArrowLeft"
          :label="lang.back"
          @click="router.replace({ name: 'list' })"
        />
        <IconButton
          :name="read ? 'Mail' : 'MailOpen'"
          :label="read ? lang.markUnread : lang.mark_read"
          @click="emit('mark', read)"
        />
        <MoveMenu @move="emit('move', $event)" />
        <IconButton
          name="Trash2"
          :label="trash ? lang.permanent : lang.delete"
          @click="emit('remove')"
        />
        <i></i>
        <el-dropdown trigger="click" :disabled="!detail">
          <IconButton name="MoreHorizontal" :label="lang.more" />
          <template #dropdown
            ><el-dropdown-menu>
              <el-dropdown-item
                v-if="detail?.from_address"
                @click="status.settings('rules', detail.from_address)"
                >{{ lang.new_rule }}</el-dropdown-item
              >
              <el-dropdown-item @click="compose('forward')">{{ lang.forward }}</el-dropdown-item>
            </el-dropdown-menu></template
          >
        </el-dropdown>
      </div>
      <div class="tools">
        <small class="position" v-if="position >= 0">{{ position + 1 }} / {{ total }}</small>
        <IconButton
          name="ChevronLeft"
          :label="lang.prior"
          :disabled="position < 1"
          @click="emit('step', -1)"
        />
        <IconButton
          name="ChevronRight"
          :label="lang.following"
          :disabled="position < 0 || position >= total - 1"
          @click="emit('step', 1)"
        />
        <i class="fullscreen"></i
        ><IconButton
          class="fullscreen"
          :name="focused ? 'Minimize2' : 'Maximize2'"
          :label="focused ? lang.collapse : lang.expand"
          @click="emit('focus')"
        />
      </div>
    </header>
    <div class="empty" v-if="error">
      <h3>{{ error }}</h3>
      <button class="link" @click="load">{{ lang.retry }}</button>
    </div>
    <div class="reading" v-else-if="detail" :key="'message-' + id">
      <div class="letter">
        <div class="heading">
          <h2>{{ detail.subject || lang.noSubject }}</h2>
          <IconButton
            v-if="row"
            name="Star"
            :class="{ lit: row.starred }"
            :label="row.starred ? lang.unstar : lang.star"
            :size="21"
            @click="emit('star', row)"
          />
        </div>
        <div class="sender">
          <div class="sender-meta">
            <div :title="detail.from_address">
              <b class="cut">{{ sender.label }}</b
              ><span v-if="sender.email" class="cut">&lt;{{ sender.email }}&gt;</span>
            </div>
            <button class="to" :aria-expanded="expanded" @click="expanded = !expanded">
              <span class="cut">{{ lang.sendTo }} {{ names || lang.noTo }}</span
              ><PMIcon name="ChevronDown" :size="14" />
            </button>
          </div>
          <time :title="detail.send_date">{{ dateLabel(detail.send_date) }}</time>
        </div>
        <div v-if="expanded" class="address-info">
          <p>{{ lang.sender }} · {{ detail.from_address }}</p>
          <p>{{ lang.to }} · {{ addresses(detail.to) }}</p>
          <p v-if="addresses(detail.cc)">{{ lang.cc }} · {{ addresses(detail.cc) }}</p>
          <p>{{ lang.date }} · {{ detail.send_date }}</p>
        </div>
        <p v-if="row?.dangerous || detail.error" class="warning">
          <PMIcon name="ShieldAlert" />{{ detail.error || lang.dangerous }}
        </p>
        <MailBodyFrame v-if="detail.html" :preview="preview" :html="detail.html" />
        <div v-else class="body">{{ detail.text }}</div>
        <section class="attachments" v-if="detail.attachments?.length">
          <div class="files-label">
            <PMIcon name="Paperclip" :size="16" />{{ lang.attachment }} ({{ detail.attachments.length }})
          </div>
          <div class="files">
            <a
              class="file"
              v-for="file in detail.attachments"
              :key="file.Index"
              :href="'/attachments/download/' + id + '/' + file.Index"
              :title="file.Filename"
              :download="file.Filename"
            >
              <span class="paper" :style="{ '--file': fileInfo(file).color }">{{
                fileInfo(file).ext
              }}</span>
              <span class="stack"
                ><strong>{{ file.Filename }}</strong
                ><small>{{ fileInfo(file).size }}</small></span
              ><PMIcon name="Download" :size="17" />
            </a>
          </div>
        </section>
        <div class="responses action-buttons">
          <button v-if="draft" class="btn primary" @click="compose('draft')">
            <PMIcon name="PenSquare" />{{ lang.editDraft }}
          </button>
          <template v-else>
            <button v-if="targets.to.length" class="btn primary reply-btn" @click="compose('reply')">
              <PMIcon name="Reply" />{{ lang.reply }}
            </button>
            <button
              v-if="targets.to.length && targets.replyAllCc.length"
              class="btn reply-btn"
              @click="compose('replyAll')"
            >
              <PMIcon name="ReplyAll" />{{ lang.reply_all }}
            </button>
            <button class="btn" @click="compose('forward')">
              <PMIcon name="Forward" />{{ lang.forward }}
            </button>
          </template>
        </div>
      </div>
    </div>
    <div v-else class="reading" v-loading="true"></div>
  </article>
</template>
<style scoped>
.address-info {
  padding: 14px 18px;
  background: var(--grey);
  color: var(--sub);
  border-radius: 10px;
  margin-bottom: 20px;
  line-height: 1.9;
}
.responses {
  flex-wrap: wrap;
}
</style>
