<script setup>
import IconButton from './IconButton.vue'
import useGroupStore from '@/stores/group'
import lang from '@/i18n/i18n'
const group = useGroupStore()
defineEmits(['move'])
</script>
<template>
  <el-dropdown trigger="click" @command="$emit('move', $event)" :max-height="360">
    <IconButton name="FolderInput" :label="lang.move_btn" />
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item v-for="f in group.destinations" :key="f.id" :command="f">{{
          f.name
        }}</el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>
