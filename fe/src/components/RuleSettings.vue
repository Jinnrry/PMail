<template>
  <section class="rule-settings">
    <div class="panel-heading">
      <div>
        <h2>{{ lang.rulesTitle }}</h2>
        <p>{{ lang.rulesIntro }}</p>
      </div>
      <button class="btn primary add-btn" @click="openRule()">
        <PMIcon name="Plus" :size="16" />{{ lang.newRule }}
      </button>
    </div>
    <ul class="settings-list" :aria-label="lang.rulesTitle">
      <li v-for="rule in data" :key="rule.id" class="settings-item rule-item">
        <span class="rule-priority" :title="lang.rule_priority"
          ><span class="sr-label">{{ lang.rule_priority }}</span
          >{{ rule.sort }}</span
        >
        <div class="rule-info">
          <strong>{{ rule.name || lang.rulesTitle }}</strong>
          <small v-for="(cond, index) in rule.rules" :key="index"
            >{{ fields[cond.field] || cond.field }} {{ matches[cond.type] || cond.type }}
            {{ cond.rule }}</small
          >
          <small v-if="!rule.rules?.length">{{ lang.allIncoming }}</small>
        </div>
        <span class="rule-target">
          <PMIcon v-if="rule.action === MOVE" name="Folder" :size="16" />
          <span>{{ destination(rule) }}</span>
        </span>
        <div class="row-actions">
          <IconButton name="Pencil" :size="16" :label="lang.edit_rule" @click="openRule(rule)" />
          <el-popconfirm
            :confirm-button-text="lang.delete"
            :cancel-button-text="lang.cancel"
            :icon="InfoFilled"
            @confirm="delRule(rule.id)"
            icon-color="#ef4444"
            :title="lang.del_rule_confirm"
          >
            <template #reference>
              <IconButton class="remove-rule" name="Trash2" :size="16" :label="lang.delete" />
            </template>
          </el-popconfirm>
        </div>
      </li>
      <li class="settings-empty" v-if="!data.length">{{ lang.rule_empty }}</li>
    </ul>
    <p class="panel-note">{{ lang.ruleHint }}</p>
    <el-dialog
      v-model="dialogVisible"
      :title="addRuleForm.id > 0 ? lang.edit_rule : lang.new_rule"
      width="min(840px, calc(100vw - 32px))"
      align-center
      append-to-body
      class="rule-dialog"
    >
      <el-form :model="addRuleForm" label-position="top">
        <div class="form-row">
          <el-form-item :label="lang.rule_name">
            <el-input v-model="addRuleForm.name" />
          </el-form-item>
          <el-form-item :label="lang.rule_priority">
            <el-input
              v-model="addRuleForm.sort"
              type="number"
              oninput="value=value.replace(/[^\-\d]/g, '')"
            />
          </el-form-item>
        </div>

        <el-divider class="custom-divider" />
        <div class="section-title">{{ lang.rule_desc }}</div>

        <div class="rules-list">
          <div v-for="(rule, index) in addRuleForm.rules" :key="index" class="rule-line">
            <el-select
              v-model="rule.field"
              :placeholder="lang.rule_field"
              :aria-label="lang.rule_field"
              class="rule-select"
            >
              <el-option key="From" :label="lang.from" value="From" />
              <el-option key="Subject" :label="lang.subject" value="Subject" />
              <el-option key="To" :label="lang.to" value="To" />
              <el-option key="Cc" :label="lang.cc" value="Cc" />
              <el-option key="Content" :label="lang.content" value="Content" />
            </el-select>

            <el-select
              v-model="rule.type"
              :placeholder="lang.rule_match_type"
              :aria-label="lang.rule_match_type"
              class="rule-select"
            >
              <el-option key="equal" :label="lang.equal" value="equal" />
              <el-option key="contains" :label="lang.contains" value="contains" />
              <el-option key="regex" :label="lang.regex" value="regex" />
            </el-select>

            <el-input
              v-model="rule.rule"
              :placeholder="lang.rule_value"
              :aria-label="lang.rule_value"
              class="rule-value"
            />
            <el-button
              type="danger"
              :icon="Delete"
              :aria-label="lang.remove_rule_condition"
              @click="removeRuleLine(index)"
              text
              circle
            />
          </div>
        </div>
        <div class="add-condition-action">
          <el-button size="small" type="primary" plain @click="addRule()"
            ><el-icon><Plus /></el-icon> {{ lang.add_rule_condition }}</el-button
          >
        </div>

        <el-divider class="custom-divider" />
        <div class="section-title">{{ lang.rule_do }}</div>

        <div class="action-row">
          <el-select
            v-model="addRuleForm.action"
            :placeholder="lang.rule_do"
            :aria-label="lang.rule_do"
            @change="ruleTypeChange"
          >
            <el-option key="mark_read" :label="lang.mark_read" :value="READ" />
            <el-option key="move" :label="lang.move" :value="MOVE" />
            <el-option key="delete" :label="lang.delete" :value="DELETE" />
            <el-option key="forward" :label="lang.forward" :value="FORWARD" />
          </el-select>

          <el-select
            v-if="addRuleForm.action === MOVE"
            v-model="addRuleForm.params"
            :placeholder="lang.rule_target_folder"
            :aria-label="lang.rule_target_folder"
          >
            <el-option
              v-for="gp in groupStore.destinations"
              :key="gp.id"
              :label="gp.name"
              :value="String(gp.id)"
            />
          </el-select>

          <el-input
            v-if="addRuleForm.action === FORWARD"
            v-model="addRuleForm.params"
            :placeholder="lang.rule_forward_address"
            :aria-label="lang.rule_forward_address"
          />
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ lang.cancel }}</el-button>
        <el-button type="primary" @click="submitRule()">{{ lang.save }}</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<script setup>
import { reactive, ref } from 'vue'
import lang from '../i18n/i18n'
import PMIcon from './PMIcon.vue'
import IconButton from './IconButton.vue'
import { Delete, InfoFilled, Plus } from '@element-plus/icons-vue'
import { http } from '@/utils/axios'
import { ElMessageBox, ElNotification } from 'element-plus'
import useGroupStore from '../stores/group'

const data = ref([])
const props = defineProps({ sender: String })
const dialogVisible = ref(false)
const READ = 1
const FORWARD = 2
const DELETE = 3
const MOVE = 4

const ActionName = {
  1: lang.mark_read,
  2: lang.forward,
  3: lang.delete,
  4: lang.move,
}

const init = function () {
  http.post('/api/rule/get').then((res) => {
    data.value = res.data || []
  })
}

init()

const groupStore = useGroupStore()

const fields = {
  From: lang.senderShort,
  To: lang.toShort,
  Cc: lang.ccShort,
  Subject: lang.title,
  Content: lang.content,
}
const matches = { equal: lang.equal, regex: lang.regex, contains: lang.contains }
function destination(rule) {
  if (rule.action === MOVE) {
    const target = groupStore.destinations.find((d) => String(d.id) === rule.params)
    return target?.name || lang.move + ' · ' + rule.params
  }
  if (rule.action === FORWARD) return lang.forward + ' · ' + rule.params
  return ActionName[rule.action]
}

const addRuleForm = reactive({
  id: 0,
  name: '',
  sort: 0,
  rules: [],
  action: '',
  params: '',
})

const delRule = function (id) {
  http.post('/api/rule/del', { id: id }).then((res) => {
    ElNotification({
      title: res.errorNo === 0 ? lang.succ : lang.fail,
      message: res.data,
      type: res.errorNo === 0 ? 'success' : 'error',
    })
    init()
  })
}

const openRule = function (ruleInfo) {
  addRuleForm.id = ruleInfo?.id ?? 0
  addRuleForm.name = ruleInfo?.name ?? ''
  addRuleForm.rules = (ruleInfo?.rules ?? []).map((condition) => ({ ...condition }))
  if (!ruleInfo) addRule()
  addRuleForm.action = ruleInfo?.action ?? ''
  addRuleForm.params = ruleInfo?.params ?? ''
  addRuleForm.sort = ruleInfo?.sort ?? 0
  dialogVisible.value = true
}

const removeRuleLine = function (index) {
  addRuleForm.rules.splice(index, 1)
}

const addRule = function () {
  addRuleForm.rules.push({ field: '', type: '', rule: '' })
}

const submitRule = async function () {
  if (addRuleForm.rules.length === 0) {
    const confirmed = await ElMessageBox.confirm(lang.rule_match_all_confirm, lang.auto_rules, {
      confirmButtonText: lang.save,
      cancelButtonText: lang.cancel,
      type: 'warning',
    }).then(
      () => true,
      () => false,
    )
    if (!confirmed) return
  }
  let api = '/api/rule/add'
  if (addRuleForm.id > 0) {
    api = '/api/rule/update'
  }

  addRuleForm.sort = parseInt(addRuleForm.sort)

  http.post(api, addRuleForm).then((res) => {
    if (res.errorNo !== 0) {
      ElNotification({
        title: lang.fail,
        message: res.data,
        type: 'error',
      })
    } else {
      init()
      dialogVisible.value = false
    }
  })
}

const ruleTypeChange = function () {
  addRuleForm.params = ''
}
if (props.sender) {
  openRule()
  addRuleForm.rules = [{ field: 'From', type: 'equal', rule: props.sender }]
}
</script>

<style scoped>
.rule-item {
  grid-template-columns: minmax(40px, max-content) minmax(0, 1.35fr) minmax(0, 1fr) auto;
}
.rule-priority {
  font-size: 13px;
  font-weight: 600;
  text-align: center;
  background: var(--sky);
  color: var(--blue);
  padding: 5px 7px;
  border-radius: 7px;
  font-variant-numeric: tabular-nums;
  max-width: 90px;
}
.sr-label {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}
.rule-target {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 7px;
  color: var(--sub);
  font-size: 13px;
}
.rule-target svg {
  color: var(--blue);
}
.row-actions {
  display: flex;
  align-items: center;
  gap: 3px;
}
.row-actions .remove-rule:hover {
  color: var(--red);
}
p.panel-note {
  margin-top: 18px;
  padding: 13px 18px;
  background: var(--sky);
  border-radius: 10px;
  font-size: 13px;
}
@container panel (max-width:620px) {
  .rule-item {
    grid-template-columns: minmax(36px, max-content) minmax(0, 1fr) auto;
  }
  .rule-priority {
    align-self: start;
    max-width: 56px;
  }
  .rule-target {
    grid-column: 2/-1;
    justify-content: flex-start;
  }
  .row-actions {
    grid-area: 1/3;
    align-self: start;
  }
}
@container panel (max-width:400px) {
  .rule-item {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .rule-priority {
    align-self: center;
    justify-self: start;
    max-width: 100%;
  }
  .rule-info,
  .rule-target {
    grid-column: 1/-1;
  }
  .row-actions {
    grid-area: 1/2;
  }
}
:global(.rule-dialog.el-dialog) {
  display: flex;
  flex-direction: column;
  max-height: calc(100dvh - 32px);
}

:global(.rule-dialog .el-dialog__body) {
  min-height: 0;
  overflow-y: auto;
}

.form-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 104px;
  gap: 12px;
}

.section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--pm-text-primary);
  margin-bottom: 12px;
}

.rules-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.rule-line {
  display: grid;
  grid-template-columns: 176px 136px minmax(0, 1fr) 36px;
  gap: 8px;
  align-items: center;
}

.add-condition-action {
  margin-top: 12px;
}

.action-row {
  display: grid;
  grid-template-columns: 176px minmax(0, 1fr);
  gap: 12px;
  align-items: center;
}

.custom-divider {
  margin: 16px 0;
  border-color: var(--pm-border-color);
}

.form-row :deep(.el-form-item) {
  margin-bottom: 0;
}

@media (max-width: 640px) {
  .rule-line {
    grid-template-columns: repeat(2, minmax(0, 1fr)) 36px;
  }

  .rule-value {
    grid-column: 1 / 3;
  }
}

@media (max-width: 480px) {
  .rule-line {
    grid-template-columns: minmax(0, 1fr) 36px;
  }

  .rule-select {
    grid-column: 1 / -1;
  }

  .rule-value {
    grid-column: auto;
  }

  .action-row {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
