export function normalizeEmailAddress(raw) {
  let str = String(raw || '').trim();
  if (!str) return '';

  const bracketMatch = str.match(/<([^<>@\s]+@[^<>@\s]+)>/);
  if (bracketMatch) {
    str = bracketMatch[1].trim();
  } else {
    str = str.replace(/^<+|>+$/g, '').trim();
  }

  if (!str || /\s/.test(str)) return '';
  const atIndex = str.lastIndexOf('@');
  if (atIndex <= 0 || atIndex === str.length - 1) return '';
  return str;
}

export function parseAddressList(raw) {
  let list = raw;
  if (typeof raw === 'string') {
    const trimmed = raw.trim();
    if (!trimmed) return [];
    try {
      list = JSON.parse(trimmed);
    } catch {
      return [];
    }
  }
  if (!Array.isArray(list)) return [];

  return list
    .map((item) => {
      if (!item || typeof item !== 'object') return null;
      const email = normalizeEmailAddress(item.EmailAddress || item.email || '');
      const name = String(item.Name || item.name || '').trim();
      if (!email) return null;
      return { name, email };
    })
    .filter(Boolean);
}

function dedupeEmails(emails, excludeSet = new Set()) {
  const seen = new Set(excludeSet);
  const result = [];
  for (const raw of emails) {
    const email = normalizeEmailAddress(raw);
    if (!email) continue;
    const key = email.toLowerCase();
    if (seen.has(key)) continue;
    seen.add(key);
    result.push(email);
  }
  return result;
}

function splitManagedAddress(rawEmail, domainMap) {
  const email = normalizeEmailAddress(rawEmail);
  if (!email) return null;
  const atIndex = email.lastIndexOf('@');
  if (atIndex <= 0) return null;
  const prefix = email.slice(0, atIndex);
  const domain = email.slice(atIndex + 1).toLowerCase();
  const matchedDomain = domainMap.get(domain);
  if (!matchedDomain) return null;
  return {
    prefix,
    matchedDomain,
    emailLower: `${prefix}@${matchedDomain}`.toLowerCase(),
  };
}

export function getSenderIdentity(user) {
  const [prefix, boundDomain] = String(user?.account || '').trim().split('@');
  const domains = Array.isArray(user?.domains) ? user.domains.filter(Boolean) : [];
  const isAdmin = Boolean(user?.is_admin);
  if (!boundDomain) return { prefix, domains, isAdmin };

  const domain = domains.find(d => d.toLowerCase() === boundDomain.toLowerCase());
  return { prefix, domains: [domain || boundDomain], isAdmin };
}

function pickReplySender(detail, { tos, ccs, bccs, primaryToLowerSet }, identity) {
  const { prefix: account, domains, isAdmin } = identity;
  if (!domains.length) return null;
  const domainMap = new Map(
    domains.map(domain => [domain.toLowerCase(), domain])
  );
  const accountLower = account.toLowerCase();

  if (Number(detail.type) === 1) {
    const fromMatch = splitManagedAddress(detail.from_address, domainMap);
    if (!fromMatch) return null;
    if (accountLower && fromMatch.prefix.toLowerCase() === accountLower) {
      return { sender: account, pickDomain: fromMatch.matchedDomain };
    }
    if (isAdmin) {
      return { sender: fromMatch.prefix, pickDomain: fromMatch.matchedDomain };
    }
    return null;
  }

  const candidates = [...tos, ...ccs, ...bccs];
  for (const recipient of candidates) {
    const match = splitManagedAddress(recipient.email, domainMap);
    if (!match) continue;
    if (accountLower && match.prefix.toLowerCase() === accountLower) {
      return { sender: account, pickDomain: match.matchedDomain };
    }
  }

  if (isAdmin) {
    let fallbackMatch = null;
    for (const recipient of candidates) {
      const match = splitManagedAddress(recipient.email, domainMap);
      if (!match) continue;
      if (!primaryToLowerSet.has(match.emailLower)) {
        return { sender: match.prefix, pickDomain: match.matchedDomain };
      }
      if (!fallbackMatch) {
        fallbackMatch = { sender: match.prefix, pickDomain: match.matchedDomain };
      }
    }
    return fallbackMatch;
  }

  return null;
}

export function getReplyTargets(detail, currentUser = null) {
  if (!detail || typeof detail !== 'object') {
    return { to: [], replyAllCc: [], replySender: null };
  }

  const tos = parseAddressList(detail.to);
  const ccs = parseAddressList(detail.cc);
  const bccs = parseAddressList(detail.bcc);
  const replyTos = parseAddressList(detail.reply_to);

  const identity = getSenderIdentity(currentUser);
  const selfEmails = new Set(
    identity.domains.map(domain => `${identity.prefix}@${domain}`.toLowerCase())
  );

  let primaryCandidates = [];
  if (Number(detail.type) === 1) {
    primaryCandidates = tos.map((item) => item.email);
  } else if (replyTos.length > 0) {
    primaryCandidates = replyTos.map((item) => item.email);
  } else if (detail.from_address) {
    primaryCandidates = [detail.from_address];
  }

  const to = dedupeEmails(primaryCandidates);
  const primaryToLowerSet = new Set(to.map((email) => email.toLowerCase()));
  const replySender = pickReplySender(detail, { tos, ccs, bccs, primaryToLowerSet }, identity);
  if (replySender) {
    selfEmails.add(`${replySender.sender}@${replySender.pickDomain}`.toLowerCase());
  }

  const ccExclude = new Set([...selfEmails, ...primaryToLowerSet]);
  const replyAllCc = dedupeEmails(
    [...tos, ...ccs].map((item) => item.email),
    ccExclude
  );

  return { to, replyAllCc, replySender };
}

export function formatReplySubject(subject) {
  const trimmed = String(subject || '').trim();
  if (!trimmed) return 'Re:';
  if (/^re\s*:/i.test(trimmed)) return trimmed;
  return `Re: ${trimmed}`;
}

export function escapeHtml(str) {
  return String(str || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

export function htmlToPlainText(html) {
  const raw = String(html || '');
  if (!raw.trim()) return '';

  if (typeof DOMParser !== 'undefined') {
    const doc = new DOMParser().parseFromString(raw, 'text/html');
    doc.querySelectorAll('script, style, noscript').forEach((node) => node.remove());
    doc.querySelectorAll('br').forEach((node) => node.replaceWith('\n'));
    doc.querySelectorAll('p, div, li, tr, h1, h2, h3, h4, h5, h6, blockquote').forEach((node) => {
      node.append('\n');
    });
    return (doc.body?.textContent || '')
      .replace(/\r\n?/g, '\n')
      .replace(/\n{3,}/g, '\n\n')
      .trim();
  }

  return raw
    .replace(/<(script|style|noscript)\b[^>]*>[\s\S]*?<\/\1>/gi, '')
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/(p|div|li|tr|h[1-6]|blockquote)>/gi, '\n')
    .replace(/<[^>]+>/g, '')
    .replace(/&nbsp;/gi, ' ')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>')
    .replace(/&quot;/gi, '"')
    .replace(/&#39;/gi, "'")
    .replace(/&amp;/gi, '&')
    .replace(/\r\n?/g, '\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
}

function formatQuoteHeader(detail, lang = {}) {
  const fromName = String(detail.from_name || '').trim();
  const fromAddress = normalizeEmailAddress(detail.from_address);
  const sender = fromName && fromAddress
    ? `${fromName} <${fromAddress}>`
    : (fromName || fromAddress);
  const date = String(detail.send_date || '').trim();

  if (date) {
    const tpl = lang.reply_quote_header || 'On {date}, {sender} wrote:';
    return tpl.replace('{date}', date).replace('{sender}', sender);
  }
  const tpl = lang.reply_quote_header_no_date || '{sender} wrote:';
  return tpl.replace('{sender}', sender);
}

export function buildQuotedHtml(detail, quoteHeader) {
  const textBody = String(detail?.text || '').trim();
  const plainBody = textBody || htmlToPlainText(detail?.html || '');

  const lines = [];
  if (quoteHeader) {
    lines.push(escapeHtml(quoteHeader));
  }
  if (plainBody) {
    const bodyHtml = plainBody
      .replace(/\r\n?/g, '\n')
      .split('\n')
      .map((line) => escapeHtml(line))
      .join('<br>');
    lines.push(bodyHtml);
  }

  if (lines.length === 0) {
    return '<p><br></p>';
  }
  // Keep an empty paragraph at top for immediate typing; quote stays plain escaped text to prevent XSS.
  return `<p><br></p><blockquote>${lines.join('<br>')}</blockquote>`;
}

function messageIds(header) {
  return String(header || '').trim().split(/\s+/).filter(Boolean)
    .map(id => id.replace(/^<|>$/g, ''));
}

export function buildReplyDraft(detail, { mode = 'reply', currentUser = null, lang = {} } = {}) {
  const targets = getReplyTargets(detail, currentUser);
  const quoteHeader = formatQuoteHeader(detail || {}, lang);
  const inReplyTo = String(detail?.msg_id || '').trim();
  const references = messageIds(detail?.references);
  if (!references.length) {
    // A single parent can stand in for a missing References field (RFC 5322).
    const parents = messageIds(detail?.in_reply_to);
    if (parents.length === 1) references.push(parents[0]);
  }
  if (inReplyTo && !references.includes(inReplyTo)) references.push(inReplyTo);

  return {
    receivers: targets.to,
    cc: mode === 'replyAll' ? targets.replyAllCc : [],
    subject: formatReplySubject(detail?.subject),
    html: buildQuotedHtml(detail, quoteHeader),
    inReplyTo,
    references,
    replySender: targets.replySender,
  };
}
