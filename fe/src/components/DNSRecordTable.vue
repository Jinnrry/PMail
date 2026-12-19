<script setup>
import { computed } from 'vue'
import { ElMessage } from 'element-plus'
import lang from '../i18n/i18n'
import IconButton from './IconButton.vue'

const props = defineProps({ records: { type: Array, required: true } })
async function copy(value) {
  try {
    await navigator.clipboard.writeText(value)
    ElMessage.success(lang.copied)
  } catch {
    ElMessage.error(lang.fail)
  }
}

// DNS TXT values longer than 255 bytes may require separate quoted chunks.
const rows = computed(() =>
  props.records.map((r) => ({
    ...r,
    splitValue:
      r.type === 'TXT' && r.value?.length > 255
        ? r.value
            .match(/.{1,255}/g)
            .map((s) => `"${s}"`)
            .join(' ')
        : '',
  })),
)
</script>
<template>
  <div class="dns-records">
    <table :aria-label="lang.dns_records">
      <thead>
        <tr>
          <th>{{ lang.type }}</th>
          <th>{{ lang.dnsHost }}</th>
          <th>{{ lang.dnsValue }}</th>
          <th>TTL</th>
          <th>
            <span class="visually-hidden">{{ lang.copy }}</span>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr class="dns-row" v-for="(row, i) in rows" :key="i">
          <td class="kind">{{ row.type }}</td>
          <td class="host">
            <span :title="!row.host || row.host === '@' ? lang.dns_root_desc : row.host">{{
              row.host || '@'
            }}</span>
          </td>
          <td class="value">
            <code :title="row.tips">{{ row.value }}</code>
            <div v-if="row.splitValue" class="split">
              <small>{{ lang.dns_txt_split_desc }}</small
              ><code>{{ row.splitValue }}</code>
            </div>
          </td>
          <td class="ttl"><span>TTL </span>{{ row.ttl }}</td>
          <td class="copy">
            <IconButton name="Copy" :label="lang.copy" :size="16" @click="copy(row.value)" />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
<style scoped>
.dns-records {
  container: dns / inline-size;
  border: 1px solid var(--line);
  border-radius: 12px;
  overflow: hidden;
}
table {
  border-collapse: collapse;
  width: 100%;
  table-layout: fixed;
  text-align: left;
  font-size: 13px;
}
thead {
  background: var(--grey);
  color: var(--sub);
}
th,
td {
  padding: 14px 12px;
  overflow-wrap: anywhere;
}
th {
  font-weight: 500;
}
th:first-child {
  width: 14%;
}
th:nth-child(2) {
  width: 22%;
}
th:nth-child(4) {
  width: 12%;
}
th:last-child {
  width: 58px;
}
td {
  border-top: 1px solid var(--line);
}
.kind {
  color: var(--blue);
  font-weight: 600;
}
.ttl {
  color: var(--sub);
}
.ttl span {
  display: none;
}
code {
  font-size: 12.5px;
  user-select: all;
  line-height: 1.65;
}
.split {
  margin-top: 12px;
}
.split small {
  display: block;
  margin-bottom: 6px;
}
.visually-hidden {
  position: absolute;
  clip-path: inset(50%);
  width: 1px;
  height: 1px;
  overflow: hidden;
}
@container dns (max-width:600px) {
  table,
  tbody {
    display: block;
  }
  thead {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
  .dns-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto 40px;
    gap: 6px 10px;
    align-items: center;
    padding: 10px 12px 16px;
  }
  .dns-row + .dns-row {
    border-top: 1px solid var(--line);
  }
  td {
    border: none;
    padding: 0;
  }
  .value {
    grid-column: 1/-1;
    grid-row: 2;
  }
  .ttl span {
    display: inline;
  }
  .ttl {
    font-size: 12px;
  }
  .copy {
    justify-self: end;
  }
}
</style>
