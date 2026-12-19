<template>
  <div class="settings-card">
    <h3 class="settings-heading">{{ lang.auto_rules }}</h3>

    <div class="table-container" role="region" :aria-label="lang.auto_rules" tabindex="0">
      <el-table :data="data" :empty-text="lang.rule_empty" class="modern-table">
        <el-table-column prop="name" :label="lang.rule_name" min-width="150" show-overflow-tooltip/>
        <el-table-column prop="action" :label="lang.rule_do" width="112">
          <template #default="scope">
            <el-tag size="small" effect="plain" class="action-tag">{{ ActionName[scope.row.action] }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="params" :label="lang.rule_params" min-width="112" show-overflow-tooltip/>
        <el-table-column prop="sort" :label="lang.rule_priority" width="78"/>
        <el-table-column width="92" align="right">
          <template #default="scope">
            <div class="row-actions">
              <el-button size="small" type="primary" :icon="Edit" :aria-label="lang.edit_rule" circle text @click="openRule(scope.row)"/>
              <el-popconfirm :confirm-button-text="lang.delete" :cancel-button-text="lang.cancel" :icon="InfoFilled"
                             @confirm="delRule(scope.row.id)" icon-color="#ef4444" :title="lang.del_rule_confirm">
                <template #reference>
                  <el-button size="small" type="danger" :icon="Delete" :aria-label="lang.delete" circle text/>
                </template>
              </el-popconfirm>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <div class="form-actions">
      <el-button type="primary" @click="openRule()" class="add-btn">
        <el-icon><Plus /></el-icon> {{ lang.new_rule }}
      </el-button>
    </div>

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
            <el-input v-model="addRuleForm.name"/>
          </el-form-item>
          <el-form-item :label="lang.rule_priority">
            <el-input v-model="addRuleForm.sort" type="number" oninput="value=value.replace(/[^\-\d]/g, '')"/>
          </el-form-item>
        </div>

        <el-divider class="custom-divider"/>
        <div class="section-title">{{ lang.rule_desc }}</div>

        <div class="rules-list">
          <div v-for="(rule, index) in addRuleForm.rules" :key="index" class="rule-line">
            <el-select v-model="rule.field" :placeholder="lang.rule_field" :aria-label="lang.rule_field" class="rule-select">
              <el-option key="From" :label="lang.from" value="From"/>
              <el-option key="Subject" :label="lang.subject" value="Subject"/>
              <el-option key="To" :label="lang.to" value="To"/>
              <el-option key="Cc" :label="lang.cc" value="Cc"/>
              <el-option key="Content" :label="lang.content" value="Content"/>
            </el-select>

            <el-select v-model="rule.type" :placeholder="lang.rule_match_type" :aria-label="lang.rule_match_type" class="rule-select">
              <el-option key="equal" :label="lang.equal" value="equal"/>
              <el-option key="contains" :label="lang.contains" value="contains"/>
              <el-option key="regex" :label="lang.regex" value="regex"/>
            </el-select>

            <el-input v-model="rule.rule" :placeholder="lang.rule_value" :aria-label="lang.rule_value" class="rule-value"/>
            <el-button type="danger" :icon="Delete" :aria-label="lang.remove_rule_condition" @click="removeRuleLine(index)" text circle/>
          </div>
        </div>
        <div class="add-condition-action">
          <el-button size="small" type="primary" plain @click="addRule()"><el-icon><Plus/></el-icon> {{ lang.add_rule_condition }}</el-button>
        </div>

        <el-divider class="custom-divider"/>
        <div class="section-title">{{ lang.rule_do }}</div>

        <div class="action-row">
          <el-select v-model="addRuleForm.action" :placeholder="lang.rule_do" :aria-label="lang.rule_do" @change="ruleTypeChange">
            <el-option key="mark_read" :label="lang.mark_read" :value="READ"/>
            <el-option key="move" :label="lang.move" :value="MOVE"/>
            <el-option key="delete" :label="lang.delete" :value="DELETE"/>
            <el-option key="forward" :label="lang.forward" :value="FORWARD"/>
          </el-select>

          <el-select v-if="addRuleForm.action === MOVE" v-model="addRuleForm.params" :placeholder="lang.rule_target_folder" :aria-label="lang.rule_target_folder">
            <el-option v-for="gp in groupStore.destinations" :key="gp.id" :label="gp.name" :value="String(gp.id)"/>
          </el-select>

          <el-input v-if="addRuleForm.action === FORWARD" v-model="addRuleForm.params" :placeholder="lang.rule_forward_address" :aria-label="lang.rule_forward_address"/>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ lang.cancel }}</el-button>
        <el-button type="primary" @click="submitRule()">{{ lang.save }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {reactive, ref} from 'vue';
import lang from '../i18n/i18n';
import {Delete, Edit, InfoFilled, Plus} from '@element-plus/icons-vue'
import {http} from "@/utils/axios";
import {ElMessageBox, ElNotification} from "element-plus";
import useGroupStore from "../stores/group";

const data = ref([])
const dialogVisible = ref(false)
const READ = 1
const FORWARD = 2
const DELETE = 3
const MOVE = 4

const ActionName = {
  1: lang.mark_read,
  2: lang.forward,
  3: lang.delete,
  4: lang.move
}

const init = function () {
  http.post("/api/rule/get").then((res) => {
    data.value = res.data || []
  })
}

init()

const groupStore = useGroupStore()

const addRuleForm = reactive({
  "id": 0,
  "name": "",
  "sort": 0,
  "rules": [],
  "action": "",
  "params": ""
})

const delRule = function (id) {
  http.post("/api/rule/del", {"id": id}).then((res) => {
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
  addRuleForm.name = ruleInfo?.name ?? ""
  addRuleForm.rules = (ruleInfo?.rules ?? []).map(condition => ({...condition}))
  if (!ruleInfo) addRule()
  addRuleForm.action = ruleInfo?.action ?? ""
  addRuleForm.params = ruleInfo?.params ?? ""
  addRuleForm.sort = ruleInfo?.sort ?? 0
  dialogVisible.value = true
}

const removeRuleLine = function (index) {
  addRuleForm.rules.splice(index, 1);
}

const addRule = function () {
  addRuleForm.rules.push({"field": "", "type": "", "rule": ""})
}

const submitRule = async function () {
  if (addRuleForm.rules.length === 0) {
    const confirmed = await ElMessageBox.confirm(lang.rule_match_all_confirm, lang.auto_rules, {
      confirmButtonText: lang.save, cancelButtonText: lang.cancel, type: 'warning'
    }).then(() => true, () => false)
    if (!confirmed) return
  }
  let api = "/api/rule/add"
  if (addRuleForm.id > 0) {
    api = "/api/rule/update"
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
</script>

<style scoped>
.settings-card {
  padding: 0;
}

.settings-heading {
  font-size: 18px;
  font-weight: 600;
  color: var(--pm-text-primary);
  margin: 0 0 16px;
}

.table-container {
  border: 1px solid var(--pm-border-color);
  border-radius: var(--pm-radius-sm);
  overflow-x: auto;
  margin-bottom: 24px;
}

.modern-table {
  width: 100%;
  min-width: 544px;
}

.modern-table :deep(th.el-table__cell) {
  background-color: var(--pm-bg-secondary);
  color: var(--pm-text-secondary);
  font-weight: 600;
}

.action-tag {
  border-radius: var(--pm-radius-sm);
}

.row-actions {
  display: flex;
  justify-content: flex-end;
  opacity: 0.7;
  transition: opacity 0.2s;
}

.modern-table :deep(tr:hover) .row-actions {
  opacity: 1;
}

.form-actions {
  display: flex;
  justify-content: flex-start;
}

.add-btn {
  border-radius: var(--pm-radius-sm);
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
