<template>
  <div class="sidebar-main">
    <div class="brand">
      <router-link to="/" class="brand-link">
        <span class="brand-dot"></span>
        <span class="brand-text">PMail</span>
      </router-link>
    </div>
    <div class="search-box">
      <el-input
        v-model="searchQuery"
        :placeholder="lang.search"
        @keyup.enter="search"
        @clear="search"
        clearable
        class="custom-search"
      >
        <template #prefix>
          <el-button text circle :icon="Search" :aria-label="lang.search" @click="search" />
        </template>
      </el-input>
    </div>
    
    <div class="menu-container">
      <el-tree
        :data="groupStore.tree"
        node-key="tag"
        :current-node-key="activeGroup"
        default-expand-all
        highlight-current
        :expand-on-click-node="false"
        :indent="16"
        :empty-text="''"
        class="sidebar-tree"
        @node-click="selectGroup"
      >
        <template #default="{ data: item }">
          <span class="menu-label">{{ item.label }}</span>
        </template>
      </el-tree>
    </div>
    <div class="sidebar-footer" v-if="isLogin">
      <div class="settings-btn" @click="openSettings">
        <el-icon><Setting /></el-icon>
        <span class="settings-label">{{ lang.settings }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from "vue-router";
import { ref, computed, watch } from "vue";
import useGroupStore from "../stores/group";
import lang from "../i18n/i18n";
import { Search, Setting } from "@element-plus/icons-vue";
import { useGlobalStatusStore } from "../stores/useGlobalStatusStore";

const groupStore = useGroupStore();
const globalStatus = useGlobalStatusStore();
const isLogin = computed(() => globalStatus.isLogin);
const router = useRouter();
const searchQuery = ref(groupStore.keyword);
const activeGroup = computed(() => groupStore.tag || groupStore.tree[0]?.tag);

groupStore.refresh();
watch(() => groupStore.keyword, value => {
  searchQuery.value = value;
});

const search = () => {
  groupStore.keyword = searchQuery.value.trim();
  globalStatus.mobileDrawerVisible = false;
  router.push({ name: "list" });
};

const selectGroup = function (group) {
  if (group.tag != null) {
    searchQuery.value = "";
    groupStore.select(group);
    globalStatus.mobileDrawerVisible = false;
    router.push({ name: "list" });
  }
};

const openSettings = function () {
  if (Object.keys(globalStatus.userInfos).length === 0) {
    globalStatus.init(() => {
      globalStatus.settingsDrawerVisible = true;
    });
  } else {
    globalStatus.settingsDrawerVisible = true;
  }
};
</script>

<style scoped>
.sidebar-main {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: linear-gradient(180deg, var(--pm-sidebar-grad-start) 0%, var(--pm-sidebar-grad-end) 100%);
  animation: pm-rise-in 0.4s var(--pm-ease-out);
}

.brand {
  padding: 18px 20px 8px;
}

.brand-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.brand-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--pm-primary-color);
  box-shadow: 0 0 0 6px rgba(0, 113, 227, 0.14);
  animation: pm-soft-pulse 2.6s ease-in-out infinite;
}

.brand-text {
  font-size: 19px;
  font-weight: 600;
  color: var(--pm-text-primary);
  letter-spacing: -0.02em;
}

.search-box {
  padding: 12px 18px 16px;
}

.custom-search :deep(.el-input__wrapper) {
  border-radius: 999px;
  background-color: var(--pm-surface-solid);
}

.custom-search :deep(.el-input__wrapper:hover) {
  background-color: var(--pm-bg-secondary);
  box-shadow: 0 0 0 1px var(--pm-border-color) inset;
}

.custom-search :deep(.el-input__wrapper.is-focus) {
  background-color: var(--pm-bg-secondary);
  box-shadow: 0 0 0 1px var(--pm-primary-color) inset;
}

.menu-container {
  flex-grow: 1;
  overflow-y: auto;
  padding: 0 10px;
}

.sidebar-tree {
  --el-tree-node-hover-bg-color: var(--pm-bg-hover);
  --el-tree-text-color: var(--pm-text-secondary);
  background: transparent;
}

.sidebar-tree :deep(.el-tree-node__content) {
  height: auto;
  min-height: 42px;
  border-radius: 999px;
  margin-bottom: 4px;
  font-weight: 500;
}

.sidebar-tree :deep(.el-tree-node.is-current > .el-tree-node__content) {
  background: linear-gradient(90deg, #eaf3ff 0%, #f2f7ff 100%);
  color: var(--pm-primary-color);
  font-weight: 600;
}

.sidebar-tree :deep(.el-tree-node:focus-visible > .el-tree-node__content) {
  outline: 2px solid var(--pm-primary-color);
  outline-offset: -2px;
}

.menu-label {
  padding: 8px 12px 8px 0;
  font-size: 14px;
  line-height: 1.4;
  white-space: normal;
  overflow-wrap: anywhere;
}

.sidebar-footer {
  padding: 14px 16px 18px;
  border-top: 1px solid var(--pm-border-color);
  margin-top: auto;
}

.settings-btn {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  font-size: 14px;
  font-weight: 500;
  color: var(--pm-text-secondary);
  border-radius: 14px;
  background: var(--pm-surface-glass);
  border: 1px solid var(--pm-border-color);
  cursor: pointer;
  transition: all 0.2s ease;
}

.settings-btn .el-icon {
  font-size: 18px;
}

.settings-btn:hover {
  background-color: var(--pm-bg-hover);
  color: var(--pm-text-primary);
  transform: translateY(-1px);
}
</style>
