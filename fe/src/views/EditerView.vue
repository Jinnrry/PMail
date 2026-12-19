<template>
  <Teleport to="body">
    <div
      class="compose-mask"
      @keydown.esc="close"
      @keydown.ctrl.enter.prevent="send(ruleFormRef)"
      @keydown.meta.enter.prevent="send(ruleFormRef)"
    >
      <div
        class="composer-container"
        :class="{ wide }"
        role="dialog"
        aria-modal="true"
        :aria-label="composerTitle"
      >
        <div class="composer-header">
          <h2 class="composer-title">{{ composerTitle }}</h2>
          <div class="composer-actions">
            <button class="ib" :title="lang.full" @click="wide = !wide">
              <PMIcon :name="wide ? 'Minimize2' : 'Maximize2'" />
            </button>
            <button class="ib close-compose" :title="lang.close" @click="close">
              <PMIcon name="X" />
            </button>
          </div>
        </div>
        <div v-if="failed" class="load-error">
          {{ lang.fail }} <el-button @click="loadComposerState">{{ lang.retry }}</el-button>
        </div>
        <div v-if="loading" role="status">{{ lang.wait_desc }}</div>
        <div class="composer-body" v-show="!failed" :inert="loading">
          <el-form :rules="rules" ref="ruleFormRef" :model="ruleForm" class="composer-form">
            <div class="compose-row">
              <div class="field-label">{{ lang.senderShort }}</div>
              <el-form-item prop="sender" class="flex-grow-item m-0">
                <el-popover trigger="click" :width="popoverWidth" placement="bottom-start">
                  <template #reference>
                    <div class="sender-selector">
                      <span class="sender-name">{{ ruleForm.nickName }}</span>
                      <span class="sender-email"
                        >&lt;{{ ruleForm.sender }}@{{ ruleForm.pickDomain }}&gt;</span
                      >
                      <el-icon class="arrow-down"><ArrowDown /></el-icon>
                    </div>
                  </template>
                  <template #default>
                    <div class="sender-edit-card">
                      <div class="edit-row">
                        <span class="edit-label">Prefix</span>
                        <el-input
                          :disabled="!globalStatus.userInfos.is_admin"
                          v-model="ruleForm.sender"
                          :placeholder="lang.sender_desc"
                        />
                      </div>
                      <div class="edit-row">
                        <span class="edit-label">Domain</span>
                        <el-select v-model="ruleForm.pickDomain" class="w-full">
                          <el-option :value="item" v-for="item in ruleForm.domains" :key="item">{{
                            item
                          }}</el-option>
                        </el-select>
                      </div>
                      <div class="edit-row">
                        <span class="edit-label">{{ lang.nick_name }}</span>
                        <el-input v-model="ruleForm.nickName" />
                      </div>
                    </div>
                  </template>
                </el-popover>
              </el-form-item>
            </div>

            <div class="compose-row">
              <div class="field-label">{{ lang.toShort }}</div>
              <el-form-item prop="receivers" class="flex-grow-item m-0 border-less-select">
                <el-select
                  v-model="ruleForm.receivers"
                  multiple
                  default-first-option
                  filterable
                  allow-create
                  :reserve-keyword="false"
                  :placeholder="lang.recipientHint"
                ></el-select>
              </el-form-item>
            </div>

            <div class="compose-row" v-if="ruleForm.cc.length > 0 || showCcBcc">
              <div class="field-label">{{ lang.ccShort }}</div>
              <el-form-item prop="cc" class="flex-grow-item m-0 border-less-select">
                <el-select
                  v-model="ruleForm.cc"
                  multiple
                  default-first-option
                  filterable
                  allow-create
                  :reserve-keyword="false"
                  placeholder="Cc..."
                ></el-select>
              </el-form-item>
            </div>

            <div class="compose-row" v-if="ruleForm.bcc.length > 0 || showCcBcc">
              <div class="field-label">{{ lang.bccShort }}</div>
              <el-form-item prop="bcc" class="flex-grow-item m-0 border-less-select">
                <el-select
                  v-model="ruleForm.bcc"
                  multiple
                  default-first-option
                  filterable
                  allow-create
                  :reserve-keyword="false"
                  placeholder="Bcc..."
                ></el-select>
              </el-form-item>
            </div>

            <div class="compose-row subject-row">
              <el-form-item prop="subject" class="w-full m-0 border-less-input">
                <el-input v-model="ruleForm.subject" :placeholder="lang.title"></el-input>
                <div class="cc-bcc-toggle" @click="showCcBcc = !showCcBcc" v-if="!showCcBcc">
                  {{ lang.ccShort }} / {{ lang.bccShort }}
                </div>
              </el-form-item>
            </div>

            <div class="editor-wrapper" :class="{ hideQuote }">
              <Toolbar
                class="editor-toolbar"
                :editor="editorRef"
                :defaultConfig="toolbarConfig"
                :mode="mode"
              />
              <Editor
                class="editor-content"
                v-model="valueHtml"
                :defaultConfig="editorConfig"
                :mode="mode"
                @onCreated="handleCreated"
              />
            </div>

            <button
              class="quote-toggle"
              type="button"
              v-if="route.query.replyId"
              :aria-expanded="!hideQuote"
              @click="hideQuote = !hideQuote"
            >
              <PMIcon name="MoreHorizontal" :size="16" />{{
                hideQuote ? lang.showQuote : lang.hideQuote
              }}
            </button>
            <div class="attachments-preview" v-if="fileList.length > 0">
              <div class="att-chip" v-for="(item, index) in fileList" :key="index">
                <el-icon class="att-icon"><Document /></el-icon>
                <span class="att-name">{{ item.name }}</span>
                <el-icon class="att-remove" @click="delFile(index)"><Close /></el-icon>
              </div>
            </div>
          </el-form>
        </div>

        <footer class="composer-footer">
          <el-button text class="save-draft" @click="save" :disabled="busy || failed">{{
            lang.saveDraft
          }}</el-button>
          <el-button class="action-btn" :disabled="busy || failed" @click="upload">
            <el-icon><Paperclip /></el-icon> {{ lang.add_att }}
          </el-button>
          <el-button
            type="primary"
            class="send-btn"
            :loading="sending"
            :disabled="busy || failed"
            @click="send(ruleFormRef)"
          >
            <el-icon><Position /></el-icon> {{ lang.send }}
          </el-button>
          <input v-show="false" ref="fileRef" type="file" @change="fileChange" multiple />
        </footer>
      </div>
    </div>
  </Teleport>
</template>
<script setup>
import '@wangeditor/editor/dist/css/style.css'
import { ElMessage } from 'element-plus'
import { computed, onBeforeUnmount, reactive, ref, shallowRef, onMounted } from 'vue'
import { Close, Paperclip, Position, ArrowDown, Document } from '@element-plus/icons-vue'
import lang from '../i18n/i18n'
import { Editor, Toolbar } from '@wangeditor/editor-for-vue'
import { i18nChangeLanguage } from '@wangeditor/editor'
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router'
import DOMPurify from 'dompurify'
import PMIcon from '@/components/PMIcon.vue'
import { mailAPI } from '@/utils/mail'
import useGroupStore from '../stores/group'
import { useGlobalStatusStore } from '@/stores/useGlobalStatusStore'
import { buildReplyDraft, getSenderIdentity, parseAddressList } from '@/utils/reply'

const route = useRoute()
const router = useRouter()
const groupStore = useGroupStore()
const globalStatus = useGlobalStatusStore()
const hideQuote = ref(false)
const wide = ref(false),
  loading = ref(true),
  sending = ref(false),
  saving = ref(false),
  failed = ref(false)
const busy = computed(() => loading.value || sending.value || saving.value)
const popoverWidth = Math.min(window.innerWidth - 36, 400)
const draftId = Number(route.query.draftId) || 0
const showCcBcc = ref(false)
const inReplyTo = ref('')
const references = ref([])
const composerTitle = computed(() => {
  if (draftId) return lang.editDraft
  if (route.query.mode === 'forward') return lang.forward
  if (!route.query.replyId) return lang.compose
  return route.query.mode === 'replyAll' ? lang.reply_all : lang.reply
})

if (lang.lang === 'zhCn') {
  i18nChangeLanguage('zh-CN')
} else {
  i18nChangeLanguage('en')
}

// 内容 HTML
const valueHtml = ref('<p><br></p>')

const toolbarConfig = {
  toolbarKeys: [
    'bold',
    'italic',
    'underline',
    'through',
    '|',
    'color',
    'bgColor',
    '|',
    'bulletedList',
    'numberedList',
    'blockquote',
    'insertLink',
    'uploadImage',
    '|',
    'undo',
    'redo',
  ],
}
const editorConfig = {
  MENU_CONF: {},
  placeholder: lang.writeHere,
}

editorConfig.MENU_CONF['uploadImage'] = {
  base64LimitSize: 100 * 1024 * 1024 * 1024,
}
const mode = ref()
const fileRef = ref()
const ruleFormRef = ref()
const ruleForm = reactive({
  nickName: '',
  sender: '',
  receivers: [],
  cc: [],
  bcc: [],
  subject: '',
  domains: [],
  pickDomain: '',
})
const fileList = reactive([])

const applyDefaultSender = () => {
  const userInfos = globalStatus.userInfos || {}
  const { prefix, domains } = getSenderIdentity(userInfos)
  ruleForm.sender = prefix
  ruleForm.domains = domains
  ruleForm.pickDomain = domains[0] || ''
  ruleForm.nickName = userInfos.name || ''
}

const syncEditorHtml = (html) => {
  valueHtml.value = html
  if (editorRef.value && editorRef.value.getHtml() !== html) {
    editorRef.value.setHtml(html)
  }
}

let initial,
  leaving = false
async function loadComposerState() {
  loading.value = true
  failed.value = false
  try {
    if (!globalStatus.isLogin) await globalStatus.init()
    applyDefaultSender()
    const replyId = Number(route.query.replyId)
    const mode = route.query.mode
    if (draftId || replyId) {
      const data = await mailAPI('detail', { id: draftId || replyId })
      if (!data?.id) throw Error(lang.fail)
      if (draftId) {
        if (data.status !== 4) throw Error(lang.fail)
        const [prefix, domain] = data.from_address.split('@')
        if (
          ruleForm.domains.includes(domain) &&
          (globalStatus.userInfos.is_admin || prefix === ruleForm.sender)
        ) {
          ruleForm.sender = prefix
          ruleForm.pickDomain = domain
        }
        ruleForm.nickName = data.from_name
        ruleForm.subject = data.subject
        ruleForm.receivers = parseAddressList(data.to).map((v) => v.email)
        ruleForm.cc = parseAddressList(data.cc).map((v) => v.email)
        ruleForm.bcc = parseAddressList(data.bcc).map((v) => v.email)
        inReplyTo.value = data.in_reply_to || ''
        references.value = data.references?.split(/\s+/).filter(Boolean) || []
        syncEditorHtml(
          DOMPurify.sanitize(data.html || '', {
            USE_PROFILES: { html: true },
            FORBID_TAGS: ['style', 'form', 'input', 'button', 'video', 'audio', 'source'],
            FORBID_ATTR: ['style', 'srcset'],
            ALLOW_DATA_ATTR: false,
          }),
        )
      } else {
        const draft = buildReplyDraft(data, { mode, currentUser: globalStatus.userInfos, lang })
        if (mode === 'forward') ruleForm.subject = 'Fwd: ' + (data.subject || '')
        else {
          ruleForm.receivers = draft.receivers
          ruleForm.cc = draft.cc
          ruleForm.subject = draft.subject
          inReplyTo.value = draft.inReplyTo
          references.value = draft.references
          if (draft.replySender) Object.assign(ruleForm, draft.replySender)
        }
        syncEditorHtml(draft.html)
      }
      showCcBcc.value = !!(ruleForm.cc.length || ruleForm.bcc.length)
      if (draftId || mode === 'forward') {
        const files = await Promise.all(
          (data.attachments || []).map(async (file) => {
            if (file.Size === 0)
              return asAttachment(new Blob([], { type: file.ContentType }), file.Filename)
            const res = await fetch('/attachments/download/' + data.id + '/' + file.Index)
            if (!res.ok || !res.headers.get('Content-Disposition')?.startsWith('attachment'))
              throw Error(lang.fail)
            const blob = await res.blob()
            return asAttachment(blob.slice(0, blob.size, file.ContentType || blob.type), file.Filename)
          }),
        )
        fileList.splice(0, fileList.length, ...files)
      }
    }
    initial = JSON.stringify(payload())
  } catch (e) {
    failed.value = true
    ElMessage.error(e.message || lang.fail)
  } finally {
    loading.value = false
  }
}
onMounted(loadComposerState)
const validateSender = function (rule, value, callback) {
  if (
    typeof ruleForm.sender === 'undefined' ||
    ruleForm.sender === null ||
    ruleForm.sender.trim() === ''
  ) {
    callback(new Error(lang.err_sender_must))
  } else if (ruleForm.sender.includes('@')) {
    callback(new Error(lang.only_prefix))
  } else {
    callback()
  }
}

const checkEmail = function (str) {
  const re = /.+@.+\..+/
  return re.test(str)
}

const validateReceivers = function (rule, value, callback) {
  for (let index = 0; index < ruleForm.receivers.length; index++) {
    let element = ruleForm.receivers[index]
    if (!checkEmail(element)) {
      callback(new Error(lang.err_email_format))
      return
    }
  }
  callback()
}

const validateCc = function (rule, value, callback) {
  for (let index = 0; index < ruleForm.cc.length; index++) {
    let element = ruleForm.cc[index]
    if (!checkEmail(element)) {
      callback(new Error(lang.err_email_format))
      return
    }
  }
  callback()
}

const validateBcc = function (rule, value, callback) {
  for (let index = 0; index < ruleForm.bcc.length; index++) {
    let element = ruleForm.bcc[index]
    if (!checkEmail(element)) {
      callback(new Error(lang.err_email_format))
      return
    }
  }
  callback()
}

const rules = reactive({
  sender: [{ validator: validateSender, trigger: 'change' }],
  receivers: [{ validator: validateReceivers, trigger: 'change' }],
  cc: [{ validator: validateCc, trigger: 'change' }],
  bcc: [{ validator: validateBcc, trigger: 'change' }],
  subject: [{ required: true, message: lang.err_title_must, trigger: 'change' }],
})

const editorRef = shallowRef()
onBeforeUnmount(() => {
  const editor = editorRef.value
  if (editor == null) return
  editor.destroy()
})

const handleCreated = (editor) => {
  editorRef.value = editor
  if (valueHtml.value && editor.getHtml() !== valueHtml.value) {
    editor.setHtml(valueHtml.value)
  }
}

function payload() {
  const people = (values) => values.map((email) => ({ name: '', email }))
  return {
    from: { name: ruleForm.nickName, email: ruleForm.sender + '@' + ruleForm.pickDomain },
    to: people(ruleForm.receivers),
    cc: people(ruleForm.cc),
    bcc: people(ruleForm.bcc),
    subject: ruleForm.subject,
    text: editorRef.value?.getText() || '',
    html: editorRef.value?.getHtml() || valueHtml.value,
    attrs: fileList,
    in_reply_to: inReplyTo.value || undefined,
    references: references.value.length ? references.value : undefined,
  }
}
function exitComposer() {
  leaving = true
  return router.replace({ name: 'list' })
}
async function saveDraft() {
  if (busy.value || failed.value) return false
  saving.value = true
  try {
    await mailAPI('draft', { ...payload(), id: draftId })
    ElMessage.success(lang.draftSaved)
    return true
  } catch {
    ElMessage.error(lang.saveFailed)
    return false
  } finally {
    saving.value = false
  }
}
async function save() {
  if (await saveDraft()) exitComposer()
}
function close() {
  if (!busy.value) router.replace({ name: 'list' })
}
function changed() {
  if (!initial || failed.value) return false
  const current = payload()
  if (
    !draftId &&
    !route.query.replyId &&
    !current.subject &&
    !current.text.trim() &&
    !current.to.length &&
    !current.cc.length &&
    !current.bcc.length &&
    !current.attrs.length &&
    !current.html.includes('<img')
  )
    return false
  return initial !== JSON.stringify(current)
}
onBeforeRouteLeave(async (to) => {
  if (leaving || to.name === 'login' || to.name === 'setup') return true
  if (busy.value) return false
  return !changed() || (await saveDraft())
})
function beforeUnload(event) {
  if (!leaving && changed()) {
    event.preventDefault()
    event.returnValue = ''
  }
}
window.addEventListener('beforeunload', beforeUnload)
onBeforeUnmount(() => window.removeEventListener('beforeunload', beforeUnload))

async function send(formEl) {
  if (busy.value || failed.value || !formEl) return
  sending.value = true
  try {
    if (!(await formEl.validate().catch(() => false))) return
    if (!ruleForm.receivers.length) return ElMessage.warning(lang.noTo)
    await mailAPI('send', payload())
    ElMessage.success(lang.succ_send)
    if (draftId) {
      try {
        await mailAPI('del', { ids: [draftId], forcedDel: false })
      } catch {
        ElMessage.warning(lang.draftCleanup)
      }
    }
    groupStore.select({ label: lang.outbox, tag: '{"type":1,"status":-1,"group_id":0}' })
    await exitComposer()
  } catch (e) {
    ElMessage.error(e.message || lang.fail)
  } finally {
    sending.value = false
  }
}

function upload() {
  fileRef.value.click()
}
function asAttachment(blob, name) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve({ name, data: reader.result })
    reader.onerror = reject
    reader.readAsDataURL(blob)
  })
}
async function fileChange(e) {
  loading.value = true
  try {
    const files = Array.from(e.target.files)
    fileList.push(...(await Promise.all(files.map((f) => asAttachment(f, f.name)))))
  } catch {
    ElMessage.error(lang.fail)
  } finally {
    e.target.value = ''
    loading.value = false
  }
}
const delFile = function (index) {
  fileList.splice(index, 1)
}
</script>

<style scoped>
.compose-mask {
  position: fixed;
  inset: 0;
  background: #11234455;
  z-index: 1000;
  display: grid;
  place-items: center;
  color: var(--ink);
  font:
    14px/1.5 system-ui,
    sans-serif;
}
.composer-container {
  display: flex;
  flex-direction: column;
  width: min(820px, 94vw);
  height: min(765px, 91dvh);
  background: var(--paper);
  border-radius: 17px;
  box-shadow: var(--shadow);
  overflow: hidden;
}
.composer-container.wide {
  width: 96vw;
  height: 96dvh;
}
.composer-header,
.composer-footer {
  display: flex;
  align-items: center;
  padding: 14px 24px;
  gap: 10px;
  flex: none;
}
.composer-header {
  border-bottom: 1px solid var(--line);
  justify-content: space-between;
  background: var(--nav);
}
.composer-title {
  font-size: 18px;
  font-weight: 600;
  margin: 0;
}
.composer-actions {
  display: flex;
  gap: 8px;
}
.composer-actions .ib {
  border: 0;
  background: none;
  color: var(--sub);
  cursor: pointer;
}
.composer-actions .ib:hover {
  background: var(--sky);
  color: var(--blue);
}
.composer-footer {
  border-top: 1px solid var(--line);
}
.composer-footer .el-button {
  margin: 0;
  border-radius: 9px;
  min-height: 39px;
  gap: 6px;
}
.composer-footer .save-draft {
  margin-right: auto;
}
.composer-footer .send-btn {
  background: #2765f6;
  color: white;
  padding-inline: 24px;
}
.load-error {
  margin: auto;
}
.hideQuote :deep(.w-e-text-container blockquote:first-of-type) {
  display: none;
}
.quote-toggle {
  border: 0;
  margin: 8px 20px;
  padding: 4px 9px;
  display: flex;
  align-items: center;
  gap: 8px;
  background: var(--grey);
  color: var(--sub);
  align-self: flex-start;
  border-radius: 7px;
  cursor: pointer;
}
.composer-body {
  flex-grow: 1;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}

.composer-form {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.compose-row {
  display: flex;
  align-items: center;
  border-bottom: 1px solid var(--pm-border-subtle);
  padding: 6px 20px;
}

.field-label {
  width: 70px;
  color: var(--pm-text-secondary);
  font-weight: 600;
  font-size: 13px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.flex-grow-item {
  flex-grow: 1;
}

.m-0 {
  margin: 0;
}
.w-full {
  width: 100%;
}

.sender-selector {
  display: inline-flex;
  align-items: center;
  padding: 8px 12px;
  border-radius: 12px;
  cursor: pointer;
  background-color: var(--pm-surface-muted);
  border: 1px solid var(--pm-border-color);
  transition: background 0.2s;
}

.sender-selector:hover {
  background-color: var(--pm-surface-solid);
  transform: translateY(-1px);
}

.sender-name {
  font-weight: 600;
  margin-right: 6px;
  color: var(--pm-text-primary);
}

.sender-email {
  color: var(--pm-text-secondary);
  margin-right: 8px;
}

.arrow-down {
  font-size: 12px;
  color: var(--pm-text-muted);
}

.sender-edit-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.edit-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.edit-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--pm-text-secondary);
}

/* Borderless inputs to make it look like integrated fields */
.border-less-select :deep(.el-input__wrapper),
.border-less-input :deep(.el-input__wrapper) {
  box-shadow: none !important;
  background: transparent;
  padding-left: 0;
}

.border-less-select :deep(.el-select .el-input__wrapper) {
  background: var(--pm-surface-muted) !important;
  box-shadow: 0 0 0 1px var(--pm-border-color) inset !important;
  border-radius: 10px;
  padding: 2px 10px;
}

.border-less-select :deep(.el-select .el-input__wrapper:hover),
.border-less-select :deep(.el-select .el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 1px var(--pm-primary-color) inset !important;
  background: var(--pm-surface-solid) !important;
}

.border-less-select :deep(.el-select__tags .el-tag) {
  background: var(--pm-surface-glass);
  border-color: var(--pm-border-color);
  color: var(--pm-text-primary);
}

.border-less-select :deep(.el-input__inner),
.border-less-input :deep(.el-input__inner) {
  font-size: 15px;
}

.subject-row {
  position: relative;
}

.cc-bcc-toggle {
  position: absolute;
  right: 0;
  top: 50%;
  transform: translateY(-50%);
  font-size: 13px;
  color: var(--pm-primary-color);
  cursor: pointer;
  font-weight: 500;
}

.cc-bcc-toggle:hover {
  text-decoration: underline;
}

.editor-wrapper {
  flex-grow: 1;
  display: flex;
  flex-direction: column;
  min-height: 300px;
  --w-e-toolbar-bg-color: var(--pm-surface-glass-soft);
  --w-e-toolbar-color: var(--pm-text-primary);
  --w-e-toolbar-active-color: var(--pm-primary-color);
  --w-e-toolbar-active-bg-color: var(--pm-row-hover);
  --w-e-textarea-bg-color: transparent;
  --w-e-textarea-color: var(--pm-text-primary);
  --w-e-textarea-slight-bg-color: transparent;
  --w-e-textarea-slight-color: var(--pm-text-muted);
  --w-e-border-color: var(--pm-border-subtle);
}

.editor-toolbar {
  border-bottom: 1px solid var(--pm-border-subtle);
  background-color: var(--pm-surface-glass-soft) !important;
}

.editor-content {
  flex-grow: 1;
  padding: 14px 20px;
  overflow-y: hidden;
}

.editor-content :deep(.w-e-text-container),
.editor-content :deep(.w-e-scroll),
.editor-content :deep(.w-e-text) {
  background: transparent !important;
  color: var(--pm-text-primary) !important;
}

.editor-content :deep(.w-e-text-placeholder) {
  color: var(--pm-text-muted) !important;
}

.attachments-preview {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  padding: 14px 20px;
  border-top: 1px solid var(--pm-border-color);
  background: var(--pm-surface-glass-soft);
}

.att-chip {
  display: flex;
  align-items: center;
  background: var(--pm-bg-secondary);
  border: 1px solid var(--pm-border-color);
  padding: 6px 12px;
  border-radius: 999px;
  font-size: 13px;
  box-shadow: var(--pm-shadow-sm);
  transition:
    transform 0.2s var(--pm-ease-out),
    box-shadow 0.2s var(--pm-ease-out);
}

.att-chip:hover {
  transform: translateY(-1px);
  box-shadow: var(--pm-shadow-md);
}

.att-icon {
  margin-right: 6px;
  color: var(--pm-text-secondary);
}

.att-name {
  max-width: 150px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-right: 8px;
}

.att-remove {
  cursor: pointer;
  color: var(--pm-text-muted);
}

.att-remove:hover {
  color: #ef4444;
}

@media (prefers-color-scheme: dark) {
  .editor-wrapper {
    background: var(--pm-surface-glass-soft);
  }

  .editor-content :deep(.w-e-text-container) {
    border-left-color: transparent !important;
    border-right-color: transparent !important;
  }

  .editor-content :deep(.w-e-bar) {
    background: var(--pm-surface-glass-soft) !important;
    color: var(--pm-text-primary) !important;
  }

  .editor-content :deep(.w-e-bar-item button),
  .editor-content :deep(.w-e-menu-tooltip-v5) {
    color: var(--pm-text-primary) !important;
  }
}

.compose-row {
  padding: 8px 22px;
  border-color: var(--line);
}
.field-label {
  font-weight: 400;
  color: var(--sub);
  text-transform: none;
  letter-spacing: 0;
  width: 82px;
  flex: none;
}
.flex-grow-item {
  min-width: 0;
}
.sender-selector {
  padding: 2px 0;
  background: none;
  border: 0;
  max-width: 100%;
}
.sender-email,
.sender-name {
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow: hidden;
}
.border-less-select :deep(.el-select__wrapper) {
  box-shadow: none;
  padding-left: 0;
  background: transparent;
}
.subject-row :deep(input) {
  padding-right: 100px;
}
.editor-wrapper {
  min-height: 210px;
}
.editor-toolbar {
  padding: 4px 10px;
  background: var(--paper) !important;
}
.editor-content {
  min-height: 170px;
}
.composer-body,
.composer-form {
  min-height: 0;
}
@media (max-width: 760px) {
  .composer-container,
  .composer-container.wide {
    height: 100dvh;
    width: 100%;
    border-radius: 0;
  }
  .composer-header,
  .composer-footer {
    padding: 10px 12px;
  }
  .composer-footer {
    padding-bottom: max(10px, env(safe-area-inset-bottom));
    gap: 5px;
  }
  .composer-actions .ib:first-child {
    display: none;
  }
  .composer-footer .el-button {
    padding-inline: 10px;
  }
  .compose-row {
    padding: 6px 14px;
  }
  .field-label {
    width: 68px;
  }
  .editor-content {
    padding: 8px;
  }
  .editor-toolbar {
    padding: 0;
  }
  .sender-name {
    display: none;
  }
}
</style>
