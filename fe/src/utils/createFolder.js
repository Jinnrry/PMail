import { ElMessage, ElMessageBox } from 'element-plus'
import useGroupStore from '@/stores/group'
import { http } from '@/utils/axios'
import lang from '@/i18n/i18n'

export async function createFolder(parent = null) {
  const group = useGroupStore()
  const input = await ElMessageBox.prompt(
    lang.folder_name,
    parent ? lang.newChild + ' · ' + parent.label : lang.addFolder,
    {
      inputPattern: /^.{1,10}$/,
      inputErrorMessage: lang.folder_name,
      confirmButtonText: lang.save,
      cancelButtonText: lang.cancel,
    },
  ).catch(() => null)
  if (!input?.value?.trim()) return
  try {
    const res = await http.post('/api/group/add', {
      name: input.value.trim(),
      parent_id: parent?.id || 0,
    })
    if (res.errorNo !== 0) throw new Error(res.errorMsg)
    await group.refresh()
    ElMessage.success(lang.folderAdded)
    return true
  } catch (e) {
    ElMessage.error(e.message || lang.fail)
  }
}
