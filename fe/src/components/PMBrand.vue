<script setup>
import lang from '@/i18n/i18n'

defineEmits(['inbox'])
</script>
<template>
  <RouterLink
    class="brand"
    :to="{ name: 'list' }"
    replace
    :aria-label="'PMail · ' + lang.inbox"
    :title="lang.inbox"
    @click.exact="$emit('inbox')"
  >
    <img src="/mark.svg" alt="" />PMail
  </RouterLink>
</template>
