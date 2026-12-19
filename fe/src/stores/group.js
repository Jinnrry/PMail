import { ref } from 'vue'
import { defineStore } from 'pinia'
import lang from '../i18n/i18n';
import { http } from '@/utils/axios'

const useGroupStore = defineStore('group', () => {
  const tag = ref("")
  const name = ref(lang.inbox)
  const keyword = ref("")
  const tree = ref([])
  const destinations = ref([])
  let request = 0

  function select(group) {
    tag.value = group.tag
    name.value = group.label
    keyword.value = ""
  }

  async function refresh() {
    const id = ++request
    const [groups, folders] = await Promise.all([http.get('/api/group'), http.get('/api/group/list')])
    if (id !== request || groups.errorNo !== 0 || folders.errorNo !== 0) return
    tree.value = groups.data || []
    destinations.value = folders.data || []

    // Deleting a folder can also remove the currently selected child.
    const current = tag.value && JSON.parse(tag.value).group_id
    if (current > 0 && !destinations.value.some(folder => folder.id === current) && tree.value.length) {
      select(tree.value[0])
    }
  }

  return { tag, name, keyword, tree, destinations, select, refresh }
})

export default useGroupStore
