// A pretend company sign-in (OpenID Connect) for development only: pick a
// colleague, no password. golara dock runs it as the "login" service on
// port 8082 (compose.yaml). Nothing here talks to a real company.
import http from 'node:http'
import { createHash, randomUUID } from 'node:crypto'

const issuer = 'http://login.localhost:8082'
const people = {
  'grace.hopper': 'Grace Hopper',
  'alan.turing': 'Alan Turing',
  'annie.easley': 'Annie Easley', // new on the team: no account in the help desk yet
}
const codes = new Map(), tokens = new Map()
const page = (body) => `<!doctype html><meta name="viewport" content="width=device-width"><title>Northlight sign-in</title>
<body style="font:16px system-ui;max-width:360px;margin:60px auto;color:#12241f"><h1 style="font-size:22px">Northlight Bikes</h1>
<p>Sign in as</p>${body}</body>`

http.createServer(async (q, r) => {
  const u = new URL(q.url, issuer)
  const json = (v, s = 200) => r.writeHead(s, { 'Content-Type': 'application/json' }).end(JSON.stringify(v))
  if (u.pathname === '/.well-known/openid-configuration') {
    return json({ issuer, authorization_endpoint: issuer + '/authorize', token_endpoint: issuer + '/token', userinfo_endpoint: issuer + '/userinfo' })
  }
  if (u.pathname === '/authorize') {
    const who = u.searchParams.get('who')
    if (!people[who]) {
      const links = Object.entries(people).map(([k, n]) => {
        u.searchParams.set('who', k)
        return `<p><a style="color:#0f7557;font-weight:600" href="${u.href.replaceAll('&', '&amp;')}">${n}</a></p>`
      })
      return r.writeHead(200, { 'Content-Type': 'text/html' }).end(page(links.join('')))
    }
    const code = randomUUID(), back = new URL(u.searchParams.get('redirect_uri'))
    codes.set(code, { who, challenge: u.searchParams.get('code_challenge') })
    back.searchParams.set('code', code)
    back.searchParams.set('state', u.searchParams.get('state'))
    return r.writeHead(302, { Location: back.href }).end()
  }
  if (u.pathname === '/token') {
    let body = ''
    for await (const d of q) body += d
    const f = new URLSearchParams(body), c = codes.get(f.get('code'))
    codes.delete(f.get('code')) // a code works once
    if (!c || createHash('sha256').update(f.get('code_verifier') ?? '').digest('base64url') !== c.challenge) {
      return json({ error: 'invalid_grant' }, 400)
    }
    const t = randomUUID()
    tokens.set(t, c.who)
    return json({ access_token: t, token_type: 'Bearer', expires_in: 3600 })
  }
  const who = tokens.get((q.headers.authorization ?? '').slice(7))
  if (u.pathname === '/userinfo' && who) {
    return json({ sub: who, name: people[who], email: who + '@northlight.test', email_verified: true })
  }
  return json({ error: 'not found' }, 404)
}).listen(8082, '0.0.0.0')
