import { ErrorText } from './ui.jsx'
import { t } from './i18n.js'

// ProxyNotice — what the sign-in screen says when the reverse proxy (forward-auth, ADR-0965) vouched for a name Tippani has
// no account for. Without it the reader meets a plain sign-in form with no hint why the proxy's sign-in did not carry
// over. `fwd` is /auth/status's `forward_auth`; nothing is drawn unless it says state "unknown".
export default function ProxyNotice({ fwd }) {
  if (fwd?.state !== 'unknown') return null
  return <div className="mt-3"><ErrorText>{t('shell.login.proxy.unknown', { name: fwd.user })}</ErrorText></div>
}
