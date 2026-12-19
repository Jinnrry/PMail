<template>
  <section class="user-settings">
    <div class="panel-heading">
      <div>
        <h2>{{ lang.user_management }}</h2>
        <p>{{ lang.userIntro }}</p>
      </div>
      <button class="btn primary new-btn" @click="createUser">
        <PMIcon name="Plus" :size="16" />{{ lang.newUser }}
      </button>
    </div>
    <ul class="settings-list" :aria-label="lang.user_management">
      <li v-for="user in userList" :key="user.ID" class="settings-item user-item">
        <span
          class="initial"
          aria-hidden="true"
          :style="{ '--accent': colors[user.ID % colors.length] }"
          >{{ (user.Name || user.Account)?.[0]?.toUpperCase() }}</span
        >
        <div class="user-info" :title="'ID ' + user.ID">
          <strong>{{ user.Name || user.Account }}</strong>
          <small v-if="user.Name && user.Name !== user.Account">{{ user.Account }}</small>
        </div>
        <span class="account-status" :class="{ inactive: user.Disabled === 1 }">
          {{
            user.Disabled === 1 ? lang.inactiveAccount : user.IsAdmin ? lang.admin : lang.activeAccount
          }}
        </span>
        <IconButton
          name="Pencil"
          :size="16"
          :label="lang.editUser + ' · ' + user.Account"
          @click="handleEdit(user)"
        />
      </li>
      <li v-if="!userList.length" class="settings-empty">{{ lang.noUsers }}</li>
    </ul>
    <div class="pagination-wrapper" v-if="totalPage > 1">
      <el-pagination
        v-model:current-page="currentPage"
        size="small"
        :pager-count="5"
        layout="prev, pager, next"
        :page-count="totalPage"
        @current-change="reflushList"
      />
    </div>
    <el-dialog
      v-model="userInfoDialog"
      :title="title"
      width="min(450px, calc(100vw - 28px))"
      align-center
      append-to-body
      class="premium-dialog"
    >
      <div class="dialog-content">
        <el-form label-position="top">
          <el-form-item :label="lang.account">
            <el-input
              :disabled="editModel === 'edit'"
              v-model="editUserInfo.account"
              placeholder="username or user@domain"
            />
          </el-form-item>

          <el-form-item :label="lang.user_name">
            <el-input v-model="editUserInfo.name" />
          </el-form-item>

          <el-form-item :label="lang.password">
            <el-input
              :placeholder="lang.resetPwd"
              v-model="editUserInfo.password"
              type="password"
              show-password
            />
          </el-form-item>

          <el-form-item>
            <div class="status-switch">
              <span class="switch-label">{{ lang.accountStatus }}</span>
              <el-switch
                v-model="editUserInfo.disabled"
                class="ml-2"
                :active-text="lang.disabled"
                :inactive-text="lang.enabled"
                active-color="#ef4444"
                inactive-color="#10b981"
              />
            </div>
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="userInfoDialog = false">{{ lang.cancel }}</el-button>
          <el-button type="primary" @click="submit">{{ lang.confirm }}</el-button>
        </span>
      </template>
    </el-dialog>
  </section>
</template>

<script setup>
import { reactive, ref } from 'vue'
import lang from '../i18n/i18n'
import { http } from '@/utils/axios'
import { ElNotification } from 'element-plus'
import PMIcon from './PMIcon.vue'
import IconButton from './IconButton.vue'

const colors = ['#237e78', '#b45142', '#ad661a', '#2867d5', '#875cc4']

const userList = reactive([])
const currentPage = ref(1)
const totalPage = ref(1)
const userInfoDialog = ref(false)
const editModel = ref('edit')
const editUserInfo = reactive({
  account: '',
  name: '',
  password: '',
  disabled: false,
})
const title = ref(lang.editUser)

const reflushList = function () {
  http.post('/api/user/list', { current_page: currentPage.value, page_size: 10 }).then((res) => {
    userList.length = 0
    totalPage.value = res.data.total_page
    if (res.data['list']) {
      userList.push(...res.data['list'])
    }
  })
}

const handleEdit = function (row) {
  editUserInfo.account = row.Account
  editUserInfo.name = row.Name
  editUserInfo.disabled = row.Disabled === 1
  editUserInfo.password = ''
  editModel.value = 'edit'
  title.value = lang.editUser
  userInfoDialog.value = true
}

const createUser = function () {
  editUserInfo.account = ''
  editUserInfo.name = ''
  editUserInfo.disabled = false
  editUserInfo.password = ''
  editModel.value = 'create'
  title.value = lang.newUser
  userInfoDialog.value = true
}

const submit = function () {
  if (editModel.value === 'edit') {
    let newData = {
      account: editUserInfo.account,
      username: editUserInfo.name,
      disabled: editUserInfo.disabled ? 1 : 0,
    }
    if (editUserInfo.password !== '') {
      newData['password'] = editUserInfo.password
    }

    http.post('/api/user/edit', newData).then((res) => {
      ElNotification({
        title: res.errorNo === 0 ? lang.succ : lang.fail,
        message: res.errorNo === 0 ? '' : res.errorMsg || res.data,
        type: res.errorNo === 0 ? 'success' : 'error',
      })
      if (res.errorNo === 0) {
        reflushList()
        userInfoDialog.value = false
      }
    })
  } else {
    let newData = {
      account: editUserInfo.account,
      username: editUserInfo.name,
      disabled: editUserInfo.disabled ? 1 : 0,
      password: editUserInfo.password,
    }

    http.post('/api/user/create', newData).then((res) => {
      ElNotification({
        title: res.errorNo === 0 ? lang.succ : lang.fail,
        message: res.errorNo === 0 ? '' : res.errorMsg || res.data,
        type: res.errorNo === 0 ? 'success' : 'error',
      })
      if (res.errorNo === 0) {
        reflushList()
        userInfoDialog.value = false
      }
    })
  }
}

reflushList()
</script>

<style scoped>
.user-item {
  grid-template-columns: 38px minmax(0, 1fr) auto 34px;
}
.user-item .initial {
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 13%, var(--paper));
}
.account-status {
  background: color-mix(in srgb, var(--green) 12%, var(--paper));
  color: var(--green);
  padding: 4px 10px;
  border-radius: 7px;
  font-size: 12px;
  font-weight: 500;
}
.account-status.inactive {
  background: var(--grey);
  color: var(--sub);
}
.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}
@media (prefers-color-scheme: dark) {
  .user-item .initial {
    color: color-mix(in srgb, var(--accent), white 48%);
    background: color-mix(in srgb, var(--accent) 30%, var(--paper));
  }
}
@container panel (max-width:480px) {
  .user-item {
    grid-template-columns: 32px minmax(0, 1fr) 40px;
  }
  .user-item .initial {
    width: 32px;
    height: 32px;
    font-size: 14px;
    align-self: start;
  }
  .user-item .ib {
    grid-area: 1/3/3/4;
  }
  .account-status {
    grid-column: 2;
    justify-self: start;
    padding: 2px 8px;
  }
}

.premium-dialog :deep(.el-dialog__header) {
  border-bottom: 1px solid var(--pm-border-color);
  padding-bottom: 16px;
  margin-bottom: 20px;
}

.dialog-content {
  padding: 0 8px;
}

.status-switch {
  display: flex;
  align-items: center;
  gap: 16px;
  width: 100%;
  padding: 8px 12px;
  background: var(--pm-bg-secondary);
  border-radius: var(--pm-radius-sm);
  border: 1px solid var(--pm-border-color);
}

.switch-label {
  font-size: 14px;
  font-weight: 500;
  color: var(--pm-text-primary);
}
</style>
