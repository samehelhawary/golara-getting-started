// A pretend shop system that receives Porter's webhooks, for development
// only (episode 62). golara dock runs it as the "shop" service on port 8084
// (compose.yaml). It checks each webhook's signature with the shared
// secret, the way a real receiver should, and its page at localhost:8084
// lists what arrived.
//
//   POST /hooks/porter       a webhook: 204 when the signature is right,
//                            401 when not; a delivery seen before: 200
//   GET  /                   the deliveries, newest first
//   GET  /_control?fail=2    the next 2 webhooks get 500, to see retries
import http from 'node:http'
import { createHmac, timingSafeEqual } from 'node:crypto'

const secret = process.env.WEBHOOK_SECRET || 'local-only-webhook-secret'
const port = Number(process.env.PORT || 8084)
const tolerance = 5 * 60 // seconds
const deliveries = [], seen = new Set()
let fail = 0

// verify checks "t=<unix>,v1=<hex>": HMAC-SHA256 of "<t>.<body>".
function verify(header, body) {
  const parts = Object.fromEntries((header || '').split(',').map((p) => p.trim().split('=')))
  const t = Number(parts.t), sig = parts.v1 || ''
  if (!t || !sig) return 'no signature'
  const age = Math.abs(Date.now() / 1000 - t)
  if (age > tolerance) return `signed ${Math.round(age)} s ago`
  const want = createHmac('sha256', secret).update(`${parts.t}.`).update(body).digest('hex')
  if (sig.length !== want.length || !timingSafeEqual(Buffer.from(sig), Buffer.from(want))) return "signature doesn't match"
  return ''
}

const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])

function page() {
  const rows = deliveries.map((d) => `<li style="padding:14px 0;border-bottom:1px solid #dfe7e3">
    <div style="display:flex;justify-content:space-between;gap:12px"><b>${esc(d.event)} &middot; ticket ${esc(d.ticket)}</b>
    <span style="color:${d.ok ? '#0f7557' : '#b42318'};font-weight:600">${d.ok ? 'Signed by Porter' : esc(d.problem)}</span></div>
    <div style="color:#5b6b66;font-size:14px">${esc(d.subject)} &middot; ${esc(d.email)}</div>
    <div style="color:#5b6b66;font-size:13px">${esc(d.at)} &middot; delivery ${esc(d.id)}${d.again ? ' &middot; seen before, skipped' : ''}</div></li>`)
  return `<!doctype html><meta name="viewport" content="width=device-width"><title>Lovelace Cycles: webhooks</title>
<body style="font:16px system-ui;max-width:640px;margin:40px auto;padding:0 16px;color:#12241f">
<h1 style="font-size:22px;margin:0">Lovelace Cycles</h1><p style="color:#5b6b66;margin:4px 0 20px">Webhooks from Porter, newest first</p>
<ul style="list-style:none;margin:0;padding:0">${rows.join('') || '<li style="color:#5b6b66">Nothing yet.</li>'}</ul>
<script>setTimeout(() => location.reload(), 2000)</script></body>`
}

http.createServer((q, r) => {
  const u = new URL(q.url, 'http://shop')
  if (u.pathname === '/_control') {
    fail = Number(u.searchParams.get('fail')) || 0
    return r.writeHead(200, { 'Content-Type': 'application/json' }).end(JSON.stringify({ fail }))
  }
  if (q.method === 'GET' && u.pathname === '/') return r.writeHead(200, { 'Content-Type': 'text/html' }).end(page())
  if (q.method !== 'POST' || u.pathname !== '/hooks/porter') return r.writeHead(404).end()
  const chunks = []
  q.on('data', (c) => chunks.push(c))
  q.on('end', () => {
    const body = Buffer.concat(chunks), id = q.headers['porter-delivery'] || ''
    if (fail > 0) {
      fail--
      console.log(`webhook ${id}: 500 (told to fail)`)
      return r.writeHead(500).end()
    }
    const problem = verify(q.headers['porter-signature'], body)
    let data = {}
    try { data = JSON.parse(body) } catch { /* shown as unknown */ }
    const again = !problem && seen.has(id)
    deliveries.unshift({ id, ok: !problem, problem, again, event: data.event || '?', ticket: data.ticket?.id ?? '?',
      subject: data.ticket?.subject || '', email: data.ticket?.customer_email || '', at: new Date().toISOString().slice(11, 19) })
    console.log(`webhook ${id}: ${problem || (again ? 'seen before' : 'ok')} ${data.event} ${data.ticket?.id}`)
    if (problem) return r.writeHead(401).end()
    seen.add(id)
    r.writeHead(again ? 200 : 204).end()
  })
}).listen(port, () => console.log(`shop webhooks on :${port}`))
