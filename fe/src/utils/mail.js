import { http } from './axios'
import lang from '../i18n/i18n'

export const systemFolders = {
  inbox: 2000000000,
  sent: 2000000001,
  draft: 2000000002,
  trash: 2000000003,
  junk: 2000000004,
}
export const inboxTag = JSON.stringify({ type: 0, status: -1, group_id: 0 })
export function sourceFolder(mail) {
  if (mail.status === 3) return systemFolders.trash
  if (mail.status === 4) return systemFolders.draft
  if (mail.status === 5) return systemFolders.junk
  return mail.group_id || (mail.type === 1 ? systemFolders.sent : systemFolders.inbox)
}
export function identity(name, address) {
  const email = address?.trim() || ''
  const label = name?.trim() || email || lang.senderMissing
  return { label, email: label.toLowerCase() === email.toLowerCase() ? '' : email }
}
export function dateLabel(value) {
  if (!value) return ''
  const d = new Date(value.replace(' ', 'T'))
  if (isNaN(d)) return value
  return d.toDateString() === new Date().toDateString()
    ? d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: false })
    : d.toLocaleDateString([], {
        month: 'short',
        day: 'numeric',
        year: d.getFullYear() !== new Date().getFullYear() ? 'numeric' : undefined,
      })
}
export async function mailAPI(endpoint, data = {}) {
  const res = await http.post('/api/email/' + endpoint, data)
  if (res.errorNo !== 0) throw new Error(res.errorMsg || lang.fail)
  return res.data
}
