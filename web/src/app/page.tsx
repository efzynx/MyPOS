"use client";

import { FormEvent, useMemo, useState } from "react";
import { brandPresets, defaultBrand } from "@/lib/brand";
import { dictionaries, Locale } from "@/lib/i18n";
import { getBrand, listMasterData, login, Website } from "@/lib/api";

type MasterCounts = Record<string, number>;
const resources = ["categories", "units", "suppliers", "products", "raw-materials"] as const;

export default function HomePage() {
  const [locale, setLocale] = useState<Locale>("en");
  const [presetId, setPresetId] = useState<string>(defaultBrand.id);
  const [navOpen, setNavOpen] = useState(false);
  const [email, setEmail] = useState("owner@demo.mypos.local");
  const [password, setPassword] = useState("");
  const [websites, setWebsites] = useState<Website[]>([]);
  const [counts, setCounts] = useState<MasterCounts>({});
  const [status, setStatus] = useState("");
  const t = dictionaries[locale];
  const preset = brandPresets.find((item) => item.id === presetId) ?? defaultBrand;

  const navGroups = useMemo(
    () => [
      { title: t.overview, links: [[t.roadmapMap, t.allPhases]] },
      {
        title: t.accessCashier,
        links: [
          [t.login, t.foundation],
          [t.posCashier, t.mvp],
          [t.paymentReceipt, t.mvp],
          [t.transactionHistory, t.mvp],
          [t.cashierShift, t.mvp],
        ],
      },
      {
        title: t.warehouseProduction,
        links: [
          [t.warehouseDashboard, t.mvp],
          [t.products, t.foundation],
          [t.rawMaterials, t.foundation],
          [t.recipesCost, t.mvp],
          [t.production, t.later],
          [t.categoriesUnits, t.foundation],
          [t.stockMutations, t.mvp],
          [t.purchasing, t.mvp],
          [t.suppliers, t.foundation],
          [t.stockOpname, t.later],
        ],
      },
      {
        title: t.ownerReports,
        links: [
          [t.ownerDashboard, t.mvp],
          [t.salesReport, t.mvp],
          [t.profitLoss, t.later],
          [t.cashFlow, t.later],
          [t.receivablesPayables, t.later],
          [t.journal, t.later],
        ],
      },
      {
        title: t.systemBrand,
        links: [
          [t.users, t.foundation],
          [t.settings, t.foundation],
          [t.brandWebsite, t.foundation],
          [t.offlineSync, t.later],
          [t.profile, t.mvp],
        ],
      },
    ],
    [t],
  );

  const labels = useMemo(
    () => ({
      categories: t.categories,
      units: t.units,
      suppliers: t.suppliers,
      products: t.products,
      "raw-materials": t.rawMaterials,
    }),
    [t],
  );

  async function onLogin(event: FormEvent) {
    event.preventDefault();
    setStatus(t.loading);
    try {
      const session = await login(email, password);
      setWebsites(session.websites);
      const website = session.websites[0];
      if (website) {
        await getBrand(website.id, session.access_token);
        const entries = await Promise.all(
          resources.map(async (resource) => {
            try {
              const result = await listMasterData(website.id, resource, session.access_token);
              return [resource, result.data.length] as const;
            } catch {
              return [resource, 0] as const;
            }
          }),
        );
        setCounts(Object.fromEntries(entries));
      }
      setStatus("");
    } catch {
      setStatus(t.error);
    }
  }

  const shellStyle = {
    "--brand-accent": preset.accentColor,
    "--brand-accent-strong": preset.accentStrong,
    "--brand-accent-soft": preset.accentSoft,
  } as React.CSSProperties;

  return (
    <div className="app-shell" style={shellStyle}>
      <a className="skip-link" href="#content">{t.skipToContent}</a>
      {navOpen ? <button className="scrim" aria-label={t.menu} onClick={() => setNavOpen(false)} /> : null}
      <aside className={navOpen ? "sidebar open" : "sidebar"}>
        <div className="brand-block">
          <span className="brand-mark">{preset.initials}</span>
          <div>
            <div className="brand-name">{preset.name}</div>
            <div className="brand-domain">{preset.domain}</div>
          </div>
        </div>
        <div className="brand-picker">
          <label htmlFor="brand-preset">{t.brandPreset}</label>
          <select id="brand-preset" value={presetId} onChange={(event) => setPresetId(event.target.value)}>
            {brandPresets.map((item) => (
              <option key={item.id} value={item.id}>{item.name}</option>
            ))}
          </select>
          <p className="caption muted">{t.activeBrand}: <strong>{preset.name}</strong></p>
        </div>
        <nav aria-label={t.menu}>
          {navGroups.map((group) => (
            <section key={group.title} className="nav-group" aria-label={group.title}>
              <h2 className="nav-group-title">{group.title}</h2>
              <ul className="nav-list">
                {group.links.map(([title, phase]) => (
                  <li key={title}>
                    <a
                      className="nav-link"
                      href="#content"
                      aria-current={title === t.login ? "page" : undefined}
                      onClick={() => setNavOpen(false)}
                    >
                      <span>{title}</span>
                      <span className="nav-phase">{phase}</span>
                    </a>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </nav>
      </aside>

      <div className="main-column">
        <header className="topbar">
          <button className="menu-button" aria-expanded={navOpen} onClick={() => setNavOpen(!navOpen)}>
            {t.menu}
          </button>
          <div className="topbar-context">
            <strong>{preset.name}</strong>
            <span>{preset.domain}</span>
          </div>
          <label className="topbar-language">
            {t.language}
            <select value={locale} onChange={(event) => setLocale(event.target.value as Locale)}>
              <option value="en">{t.english}</option>
              <option value="id">{t.indonesian}</option>
            </select>
          </label>
        </header>

        <main className="content" id="content">
          <p className="eyebrow">{t.foundation} / P0</p>
          <h1>{t.login}</h1>
          <p className="lead">{t.tagline}</p>
          <ul className="tag-row">
            <li><span className="tag">{t.phase} <strong>{t.foundation}</strong></span></li>
            <li><span className="tag">{t.priority} <strong>P0</strong></span></li>
            <li><span className="tag">{t.roleAccess} <strong>{t.cashier}, {t.warehouseAdmin}, {t.owner}</strong></span></li>
          </ul>

          <dl className="meta-grid">
            <div className="meta-item"><dt>{t.phase}</dt><dd>{t.foundation}</dd></div>
            <div className="meta-item"><dt>{t.priority}</dt><dd>P0</dd></div>
            <div className="meta-item"><dt>{t.roleAccess}</dt><dd>{t.cashier}, {t.warehouseAdmin}, {t.owner}</dd></div>
            <div className="meta-item"><dt>{t.brand}</dt><dd>{preset.name}</dd></div>
          </dl>

          <section className="section panel panel-accent">
            <h2>{t.foundationTitle}</h2>
            <p>{t.foundationBody}</p>
            <p className="muted">{t.dummyNotice}</p>
            <form onSubmit={onLogin} className="form">
              <div className="field">
                <label htmlFor="email">{t.email}</label>
                <input id="email" value={email} onChange={(event) => setEmail(event.target.value)} type="email" required />
              </div>
              <div className="field">
                <label htmlFor="password">{t.password}</label>
                <input id="password" value={password} onChange={(event) => setPassword(event.target.value)} type="password" required />
              </div>
              <button className="button" type="submit">{t.login}</button>
              <p className="form-hint">{t.signInHint}</p>
              {status ? <p role="status">{status}</p> : null}
            </form>
          </section>

          <section className="section">
            <h2>{t.website}</h2>
            <div className="panel">
              {websites.length === 0 ? (
                <p className="muted">{t.empty}</p>
              ) : (
                <ul>
                  {websites.map((website) => (
                    <li key={website.id}>{website.name} ({website.slug})</li>
                  ))}
                </ul>
              )}
            </div>
          </section>

          <section className="section">
            <h2>{t.masterData}</h2>
            <div className="page-grid">
              {resources.map((resource) => (
                <article key={resource} className="card page-card">
                  <h3>{labels[resource]}</h3>
                  <p className="muted">{t.foundation}</p>
                  <div className="page-card-meta">
                    <span>{t.masterData}</span>
                    <strong>{counts[resource] ?? 0}</strong>
                  </div>
                </article>
              ))}
            </div>
          </section>
        </main>

        <footer className="footer">
          <span>{preset.name}</span>
          <span className="muted">{preset.domain}</span>
        </footer>
      </div>

      <nav className="bottom-bar" aria-label={t.menu}>
        <a className="bottom-bar-link" href="#content" aria-current="page">{t.login}</a>
        <a className="bottom-bar-link" href="#content">{t.posCashier}</a>
        <a className="bottom-bar-link" href="#content">{t.products}</a>
        <a className="bottom-bar-link" href="#content">{t.ownerDashboard}</a>
        <button className="bottom-bar-menu" onClick={() => setNavOpen(true)}>{t.menu}</button>
      </nav>
    </div>
  );
}
