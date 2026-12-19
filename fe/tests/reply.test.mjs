/* eslint-env node */
import assert from 'node:assert/strict'
import {test} from 'node:test'
import {buildReplyDraft, formatReplySubject, getReplyTargets} from '../src/utils/reply.js'

test('reply uses Reply-To when present and falls back to from_address', () => {
  const withReplyTo = getReplyTargets({
    type: 0,
    from_address: 'noreply@example.com',
    reply_to: JSON.stringify([{Name: 'Support', EmailAddress: 'support@example.com'}]),
    to: JSON.stringify([{Name: 'Me', EmailAddress: 'me@mydomain.com'}]),
  }, {account: 'me', domains: ['mydomain.com'], is_admin: false})
  assert.deepEqual(withReplyTo.to, ['support@example.com'])
  assert.deepEqual(withReplyTo.replyAllCc, [])

  const fallback = getReplyTargets({
    type: 0,
    from_address: 'alice@example.com',
    to: JSON.stringify([{Name: 'Me', EmailAddress: 'me@mydomain.com'}]),
  }, {account: 'me', domains: ['mydomain.com'], is_admin: false})
  assert.deepEqual(fallback.to, ['alice@example.com'])
})

test('reply all excludes self and primary recipients and deduplicates case-insensitively', () => {
  const detail = {
    type: 0,
    from_address: 'alice@example.com',
    to: JSON.stringify([
      {Name: 'Me', EmailAddress: 'me@second.org'},
      {Name: 'Bob', EmailAddress: 'bob@example.com'},
    ]),
    cc: JSON.stringify([
      {Name: 'Alice', EmailAddress: 'ALICE@example.com'},
      {Name: 'Carol', EmailAddress: 'carol@example.com'},
      {Name: 'Bob Dup', EmailAddress: 'BOB@example.com'},
    ]),
  }
  const user = {account: 'me', domains: ['first.com', 'second.org'], is_admin: false}
  const targets = getReplyTargets(detail, user)

  assert.deepEqual(targets.to, ['alice@example.com'])
  assert.deepEqual(targets.replyAllCc, ['bob@example.com', 'carol@example.com'])
  assert.deepEqual(targets.replySender, {sender: 'me', pickDomain: 'second.org'})
})

test('admin reply matches receiving alias and excludes it from reply all cc', () => {
  const detail = {
    type: 0,
    from_address: 'customer@external.com',
    to: JSON.stringify([
      {Name: 'Support', EmailAddress: 'support@second.org'},
      {Name: 'Partner', EmailAddress: 'partner@external.com'},
    ]),
  }
  const admin = {account: 'admin', domains: ['first.com', 'second.org'], is_admin: true}
  const targets = getReplyTargets(detail, admin)

  assert.deepEqual(targets.replySender, {sender: 'support', pickDomain: 'second.org'})
  assert.deepEqual(targets.replyAllCc, ['partner@external.com'])
})

test('admin replying to multi-recipient email prioritizes own account and keeps other recipients in reply-all cc', () => {
  const detail = {
    type: 0,
    from_address: 'alice@test.com',
    to: JSON.stringify([
      {Name: 'User', EmailAddress: 'user@example.com'},
      {Name: 'Admin', EmailAddress: 'admin@example.com'},
    ]),
  }
  for (const admin of [
    {account: 'admin', domains: ['example.com'], is_admin: 1},
    {account: 'admin', domains: ['example.com'], is_admin: true},
  ]) {
    const targets = getReplyTargets(detail, admin)
    assert.deepEqual(targets.to, ['alice@test.com'])
    assert.deepEqual(targets.replySender, {sender: 'admin', pickDomain: 'example.com'})
    assert.deepEqual(targets.replyAllCc, ['user@example.com'])
  }
})

test('domain-scoped admin replies as self and keeps other recipients in cc', () => {
  const targets = getReplyTargets({
    type: 0,
    from_address: 'alice@test.com',
    to: [{EmailAddress: 'user@example.com'}, {EmailAddress: 'admin@example.com'}],
  }, {account: 'admin@example.com', domains: ['example.com'], is_admin: true})

  assert.deepEqual(targets.replySender, {sender: 'admin', pickDomain: 'example.com'})
  assert.deepEqual(targets.replyAllCc, ['user@example.com'])
})

test('reply all only excludes the bound address for a domain-scoped account', () => {
  const targets = getReplyTargets({
    type: 0,
    from_address: 'alice@test.com',
    to: [{EmailAddress: 'me@first.org'}, {EmailAddress: 'ME@second.org'}],
  }, {account: 'me@second.org', domains: ['first.org', 'second.org'], is_admin: false})

  assert.deepEqual(targets.replySender, {sender: 'me', pickDomain: 'second.org'})
  assert.deepEqual(targets.replyAllCc, ['me@first.org'])
})

test('admin replying to sent email uses original from_address and targets original recipients', () => {
  const ownSent = getReplyTargets({
    type: 1,
    from_address: 'admin@example.com',
    to: JSON.stringify([{Name: 'User', EmailAddress: 'user@example.com'}]),
  }, {account: 'admin', domains: ['example.com'], is_admin: true})
  assert.deepEqual(ownSent.replySender, {sender: 'admin', pickDomain: 'example.com'})
  assert.deepEqual(ownSent.to, ['user@example.com'])
  assert.deepEqual(ownSent.replyAllCc, [])

  const aliasSent = getReplyTargets({
    type: 1,
    from_address: 'support@second.org',
    to: JSON.stringify([{Name: 'User', EmailAddress: 'user@first.com'}]),
  }, {account: 'admin', domains: ['first.com', 'second.org'], is_admin: true})
  assert.deepEqual(aliasSent.replySender, {sender: 'support', pickDomain: 'second.org'})
  assert.deepEqual(aliasSent.to, ['user@first.com'])
  assert.deepEqual(aliasSent.replyAllCc, [])
})

test('admin bcc domain match picks sender without leaking bcc into reply-all cc', () => {
  const targets = getReplyTargets({
    type: 0,
    from_address: 'alice@test.com',
    to: JSON.stringify([{Name: 'User', EmailAddress: 'user@first.com'}]),
    bcc: JSON.stringify([{Name: 'Admin', EmailAddress: 'admin@second.org'}]),
  }, {account: 'admin', domains: ['first.com', 'second.org'], is_admin: true})

  assert.deepEqual(targets.replySender, {sender: 'admin', pickDomain: 'second.org'})
  assert.deepEqual(targets.to, ['alice@test.com'])
  assert.deepEqual(targets.replyAllCc, ['user@first.com'])
})

test('sent email reply targets original recipients', () => {
  const targets = getReplyTargets({
    type: 1,
    from_address: 'me@mydomain.com',
    to: JSON.stringify([{Name: 'Bob', EmailAddress: 'bob@example.com'}]),
    cc: JSON.stringify([{Name: 'Carol', EmailAddress: 'carol@example.com'}]),
  }, {account: 'me', domains: ['mydomain.com'], is_admin: false})

  assert.deepEqual(targets.to, ['bob@example.com'])
  assert.deepEqual(targets.replyAllCc, ['carol@example.com'])
})

test('formatReplySubject avoids duplicating Re: prefix', () => {
  assert.equal(formatReplySubject('Hello'), 'Re: Hello')
  assert.equal(formatReplySubject('Re: Hello'), 'Re: Hello')
  assert.equal(formatReplySubject('RE:  Hello'), 'RE:  Hello')
  assert.equal(formatReplySubject(''), 'Re:')
})

test('buildReplyDraft escapes HTML payloads in quoted body and preserves msg_id', () => {
  const draft = buildReplyDraft({
    type: 0,
    subject: 'Security Report',
    from_name: 'Alice <Admin>',
    from_address: 'alice@example.com',
    send_date: '2026-12-10 10:00:00',
    msg_id: 'msg-123@example.com',
    text: '',
    html: '<style>.x{color:red}</style><script>alert(1)</script><p>Hello <b>World</b></p><p><img src=x onerror=alert(2)>Next line</p>',
  }, {mode: 'reply'})

  assert.equal(draft.subject, 'Re: Security Report')
  assert.equal(draft.inReplyTo, 'msg-123@example.com')
  assert.deepEqual(draft.references, ['msg-123@example.com'])
  assert.ok(!draft.html.includes('<script>'))
  assert.ok(!draft.html.includes('onerror='))
  assert.ok(!draft.html.includes('.x{color:red}'))
  assert.ok(draft.html.includes('Alice &lt;Admin&gt; &lt;alice@example.com&gt;'))
  assert.ok(draft.html.includes('Hello World'))
  assert.ok(draft.html.includes('Next line'))
})

test('repeated replies extend References, falling back only to a single parent', () => {
  const first = buildReplyDraft({msg_id: 'b@test.com', in_reply_to: '<a@test.com>'})
  assert.deepEqual(first.references, ['a@test.com', 'b@test.com'])
  const next = buildReplyDraft({
    msg_id: 'c@test.com',
    in_reply_to: '<b@test.com>',
    references: first.references.map(id => `<${id}>`).join(' '),
  })
  assert.equal(next.inReplyTo, 'c@test.com')
  assert.deepEqual(next.references, ['a@test.com', 'b@test.com', 'c@test.com'])
  const multi = buildReplyDraft({msg_id: 'c@test.com', in_reply_to: '<a@test.com> <b@test.com>'})
  assert.deepEqual(multi.references, ['c@test.com'])
})
