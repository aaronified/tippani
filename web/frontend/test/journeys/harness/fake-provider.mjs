// A sign-on provider for a journey about single sign-on: the three addresses an
// OpenID Connect provider answers, on this machine, with one person behind it.
//
// NOBODY IS ASKED ANYTHING THERE. The authorize address sends the browser
// straight back, as a provider does for somebody already signed in to it. The
// server does not check the token's signature (it takes the token from the
// provider directly, over its own connection), so none is made.

import { createServer } from 'node:http'

export async function startProvider({ clientID = 'tippani', subject = 'u-123', username = 'somebody-else' } = {}) {
  let issuer = ''
  const server = createServer((req, res) => {
    const url = new URL(req.url, issuer)
    const json = (body) => {
      res.setHeader('Content-Type', 'application/json')
      res.end(JSON.stringify(body))
    }
    if (url.pathname === '/.well-known/openid-configuration') {
      return json({ issuer, authorization_endpoint: `${issuer}/authorize`, token_endpoint: `${issuer}/token` })
    }
    if (url.pathname === '/authorize') {
      const back = new URL(url.searchParams.get('redirect_uri'))
      back.searchParams.set('state', url.searchParams.get('state'))
      // The code carries the nonce, so the token can answer with it.
      back.searchParams.set('code', url.searchParams.get('nonce'))
      res.writeHead(302, { Location: back.href })
      return res.end()
    }
    if (url.pathname === '/token' && req.method === 'POST') {
      let form = ''
      req.on('data', (b) => { form += b })
      req.on('end', () => {
        const part = (o) => Buffer.from(JSON.stringify(o)).toString('base64url')
        json({
          id_token: [
            part({ alg: 'RS256' }),
            part({ iss: issuer, sub: subject, aud: clientID, exp: Math.floor(Date.now() / 1000) + 3600, nonce: new URLSearchParams(form).get('code'), preferred_username: username }),
            'unsigned',
          ].join('.'),
          access_token: 'access',
        })
      })
      return undefined
    }
    res.statusCode = 404
    return res.end()
  })
  await new Promise((r) => server.listen(0, '127.0.0.1', r))
  issuer = `http://127.0.0.1:${server.address().port}`
  return { issuer, stop: () => new Promise((r) => { server.closeAllConnections(); server.close(() => r()) }) }
}
