// Home — the start page of the web app (ADR-0945). The two things a reader on a
// phone comes here for are Add and Search, so they are the page: a heading and
// two buttons. Nothing here fetches anything, so nothing here can fail to load.
//
// Add and Search are the same two doors the top bar and the dock carry, passed in
// by App so that every route into them stays one function. A wider screen has
// Add in the top bar a finger's width above, so the page draws its own only on a
// phone, where the top bar has none (#167).
import { t } from './i18n.js'
import { IconPlus, IconSearch, useIsMobileScreen } from './ui.jsx'

export default function Home({ onAdd, onSearch }) {
  const phone = useIsMobileScreen()
  return (
    <section className="home-start screen-top" aria-labelledby="home-start-title">
      {/* The bar above already prints "Home"; this one is for a screen reader. */}
      <h1 id="home-start-title" className="sr-only">{t('nav.tab.home.label')}</h1>
      <div className="home-start-actions">
        {phone && (
          <button type="button" className="tp-btn tp-btn-primary" onClick={onAdd}>
            <IconPlus />
            {t('common.action.add.label')}
          </button>
        )}
        <button type="button" className="tp-btn" onClick={onSearch}>
          <IconSearch />
          {t('nav.tab.search.label')}
        </button>
      </div>
    </section>
  )
}
