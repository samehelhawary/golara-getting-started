// A pretend company directory for development only: for an email address,
// the company the person works for and their time zone, as services such
// as Clearbit or People Data Labs answer. golara dock runs it as the
// "directory" service on port 8083 (compose.yaml). Nothing here talks to a
// real company.
//
//   GET /v1/people/{email}   Authorization: Bearer <DIRECTORY_KEY>
//     200 {"email", "name", "company", "time_zone"}, 404 when nobody has
//     that address, 401 without the key.
//
// For the episodes, it can be made slow or unreliable:
//   GET /_control?slow=3000   each answer waits 3 seconds (0: no wait)
//   GET /_control?fail=2      the next 2 requests get 503
import http from 'node:http'
import { createHash } from 'node:crypto'

const key = process.env.DIRECTORY_KEY || 'local-only'
const port = Number(process.env.PORT || 8083)
let slow = 0, fail = 0

// The story's customers, as the episodes tell them.
const known = {
  'ada.lovelace@example.com': ['Lovelace Cycles', 'Europe/London'],
  'mary.jackson@example.com': ['Hampton Wheels', 'America/New_York'],
  'dorothy.vaughan@example.com': ['Vaughan & Daughters', 'America/Chicago'],
  'katherine.johnson@example.com': ['Johnson Trail Co.', 'America/Los_Angeles'],
  'jocelyn.bell@example.com': ['Bell Bikes', 'Europe/Dublin'],
}
// Everyone else at example.com gets a company and a zone from their address,
// the same each time; one in six is unknown, as in a real directory.
const companies = ['Northwind Traders', 'Pedal & Co.', 'Spoke Street', 'Fjord Fietsen', 'Ciclo Verde', 'Rad Werk', 'Velo Atelier', 'Tandem Labs']
const zones = ['Europe/Amsterdam', 'Europe/Berlin', 'Europe/Madrid', 'Europe/London', 'America/New_York', 'Asia/Tokyo', 'Australia/Sydney', 'Africa/Cairo']

function lookUp(email) {
  if (known[email]) return known[email]
  const h = createHash('sha256').update(email).digest()
  if (!email.endsWith('@example.com') || h[0] % 6 === 0) return null
  return [companies[h[1] % companies.length], zones[h[2] % zones.length]]
}

function nameOf(email) {
  return email.split('@')[0].split(/[._-]/).map((w) => w.charAt(0).toUpperCase() + w.slice(1)).join(' ')
}

http.createServer(async (q, r) => {
  const started = Date.now(), u = new URL(q.url, 'http://directory')
  const json = (v, s = 200) => {
    r.writeHead(s, { 'Content-Type': 'application/json' }).end(JSON.stringify(v))
    console.log(`${q.method} ${u.pathname} ${s} in ${Date.now() - started} ms`)
  }
  if (u.pathname === '/_control') {
    if (u.searchParams.has('slow')) slow = Number(u.searchParams.get('slow')) || 0
    if (u.searchParams.has('fail')) fail = Number(u.searchParams.get('fail')) || 0
    return json({ slow, fail })
  }
  if (u.pathname === '/up') return json({ ok: true })
  const m = u.pathname.match(/^\/v1\/people\/([^/]+)$/)
  if (!m) return json({ message: 'Not found.' }, 404)
  if (q.headers.authorization !== `Bearer ${key}`) return json({ message: 'A key is needed.' }, 401)
  if (slow) await new Promise((done) => setTimeout(done, slow))
  if (fail > 0) {
    fail--
    return json({ message: 'Busy, try again.' }, 503)
  }
  const email = decodeURIComponent(m[1]).toLowerCase(), found = lookUp(email)
  if (!found) return json({ message: 'Nobody with that address.' }, 404)
  return json({ email, name: nameOf(email), company: found[0], time_zone: found[1] })
}).listen(port, () => console.log(`company directory on :${port}`))
