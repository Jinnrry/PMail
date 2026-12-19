<script setup>
import PMIcon from './PMIcon.vue'
defineProps({ name: String, label: String, size: { type: Number, default: 18 } })
</script>
<template>
  <button type="button" class="ib" :title="label" :aria-label="label">
    <PMIcon :name="name" :size="size" />
  </button>
</template>
