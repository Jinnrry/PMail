<template>
  <section class="folder-settings">
    <div class="panel-heading">
      <div>
        <h2>{{ lang.folders }}</h2>
        <p>{{ lang.email_folders_desc }}</p>
      </div>
      <button class="btn primary add-root-btn" @click="createFolder()">
        <PMIcon name="Plus" :size="16" />{{ lang.addFolder }}
      </button>
    </div>
    <div class="settings-list">
      <el-tree
        v-if="data.length"
        :data="data"
        :indent="14"
        :expand-on-click-node="false"
        default-expand-all
        class="custom-tree"
      >
        <template #default="{ node, data }">
          <div class="tree-node-content">
            <PMIcon name="Folder" :size="18" />
            <span class="node-name">{{ data.label }}</span>
            <div class="node-actions">
              <IconButton name="Plus" :size="17" :label="lang.newChild" @click.stop="add(data, node)" />
              <IconButton name="Trash2" :size="16" :label="lang.delete" @click.stop="del(data)" />
            </div>
          </div>
        </template>
      </el-tree>
      <div v-else class="settings-empty">{{ lang.noFolders }}</div>
    </div>
  </section>
</template>
<script setup>
import { createFolder } from '@/utils/createFolder'
import { computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import useGroupStore from '@/stores/group'
import { http } from '@/utils/axios'
import lang from '@/i18n/i18n'
import PMIcon from './PMIcon.vue'
import IconButton from './IconButton.vue'

const group = useGroupStore()
const data = computed(() => group.tree.filter((folder) => folder.id > 0))
async function del(folder) {
  const confirmed = await ElMessageBox.confirm(lang.deleteFolder, folder.label, {
    type: 'warning',
    confirmButtonText: lang.delete,
    cancelButtonText: lang.cancel,
  }).catch(() => false)
  if (!confirmed) return
  try {
    const res = await http.post('/api/group/del', { id: folder.id })
    if (res.errorNo !== 0) throw new Error(res.errorMsg)
    await group.refresh()
  } catch (e) {
    ElMessage.error(e.message || lang.fail)
  }
}
async function add(parent, node) {
  if (await createFolder(parent)) node.expand()
}
</script>
<style scoped>
.custom-tree {
  background: none;
  color: var(--ink);
  padding: 6px 10px;
  --el-tree-node-hover-bg-color: var(--grey);
}
.custom-tree :deep(.el-tree-node__content) {
  height: auto;
  min-height: 56px;
  border-radius: 8px;
}
.custom-tree :deep(.el-tree-node__expand-icon) {
  flex: none;
}
.tree-node-content {
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 0;
  gap: 12px;
  padding: 8px 6px;
}
.tree-node-content > svg {
  color: var(--blue);
}
.node-name {
  flex: 1;
  min-width: 0;
  white-space: normal;
  overflow-wrap: anywhere;
}
.node-actions {
  display: flex;
  gap: 4px;
}
.node-actions button:last-child:hover {
  color: var(--red);
}
@container panel (max-width:480px) {
  .custom-tree {
    padding: 4px;
  }
  .tree-node-content {
    gap: 6px;
    padding: 8px 0;
  }
  .node-actions {
    gap: 0;
  }
}
</style>
