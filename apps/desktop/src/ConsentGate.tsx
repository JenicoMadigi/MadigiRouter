import { useState, type CSSProperties, type ReactNode } from "react";

import { getAppBranding } from "./app-branding";
import { trayAction } from "./bridge";
import DATA_RAW from "./consent-data.json";

/** First-run consent gate for MAR: Anthropic-style warm cream card in product amber. */
export const CONSENT_KEY = "mar.consent.v1";
export const CONSENT_VERSION = "2.0";

type Locale = "zh-CN" | "en-US" | "en-GB" | "de-DE" | "fr-FR" | "es-ES";
const IDS: Locale[] = ["zh-CN", "en-US", "en-GB", "de-DE", "fr-FR", "es-ES"];
interface Doc {
  language: string;
  termsTitle: string;
  privacyTitle: string;
  terms: string;
  privacy: string;
  ui: {
    kicker: string;
    title: string;
    intro: string;
    termsTab: string;
    privacyTab: string;
    agreeTerms: string;
    agreePrivacy: string;
    accept: string;
    decline: string;
    declineHint: string;
    language: string;
    effective: string;
    opensource: string;
  };
}
const DATA = DATA_RAW as unknown as Record<string, Doc>;
const LANG_KEY = "mar.consent.lang";

function detectLocale(): Locale {
  try {
    const saved = localStorage.getItem(LANG_KEY);
    if (saved && (IDS as string[]).includes(saved)) return saved as Locale;
  } catch { /* ignore */ }
  const list: readonly string[] =
    (typeof navigator !== "undefined" && navigator.languages && navigator.languages.length
      ? navigator.languages
      : [typeof navigator !== "undefined" ? navigator.language || "" : ""]) as readonly string[];
  for (const raw of list) {
    const l = String(raw || "").toLowerCase();
    if (l.startsWith("zh")) return "zh-CN";
    if (l === "en-gb" || l.startsWith("en-gb-")) return "en-GB";
    if (l.startsWith("en")) return "en-US";
    if (l.startsWith("de")) return "de-DE";
    if (l.startsWith("fr")) return "fr-FR";
    if (l.startsWith("es")) return "es-ES";
  }
  return "en-US";
}

function hasConsent(): boolean {
  try {
    const raw = localStorage.getItem(CONSENT_KEY);
    if (!raw) return false;
    const v = JSON.parse(raw) as { version?: string };
    return v?.version === CONSENT_VERSION;
  } catch {
    return false;
  }
}

const S: Record<string, CSSProperties> = {
  backdrop: {
    position: "fixed", inset: 0, zIndex: 2147483000, display: "flex",
    alignItems: "center", justifyContent: "center", padding: 24,
    background: "radial-gradient(1100px 560px at 50% -10%, rgba(240,140,0,.10), transparent 62%), linear-gradient(160deg, #FAF8F2 0%, #F3EEE3 100%)",
    fontFamily: '"IBM Plex Sans Variable","Segoe UI",-apple-system,"PingFang SC","Microsoft YaHei",sans-serif',
  },
  card: {
    width: "min(780px, 100%)", maxHeight: "min(92vh, 860px)", display: "flex", flexDirection: "column",
    background: "#FAF9F5", color: "#141413", border: "1px solid #E7E2D8", borderRadius: 22,
    padding: "26px 28px 22px", boxSizing: "border-box", boxShadow: "0 24px 70px rgba(20,20,19,.14)",
  },
  head: { display: "flex", alignItems: "center", gap: 14 },
  logo: { width: 46, height: 46, borderRadius: 12, flex: "none", boxShadow: "0 6px 18px rgba(240,140,0,.24)" },
  kicker: { fontSize: 11, letterSpacing: ".14em", textTransform: "uppercase", color: "#B0573A", fontWeight: 700 },
  title: { margin: "3px 0 0", fontSize: 23, lineHeight: 1.25, fontWeight: 650, letterSpacing: "-.015em", color: "#141413" },
  lang: { marginLeft: "auto", height: 34, padding: "0 10px", borderRadius: 10, border: "1px solid #DDD6C8", background: "#fff", color: "#141413", fontSize: 13, maxWidth: 160 },
  intro: { margin: "12px 0 14px", fontSize: 13.5, lineHeight: 1.6, color: "#5B574F" },
  tabs: { display: "inline-flex", gap: 4, padding: 4, background: "#F0EDE4", borderRadius: 12, alignSelf: "flex-start" },
  tab: { border: 0, background: "transparent", color: "#5B574F", fontSize: 13, fontWeight: 600, padding: "6px 14px", borderRadius: 9, cursor: "pointer", whiteSpace: "nowrap" },
  tabOn: { background: "#fff", color: "#141413", boxShadow: "0 1px 3px rgba(20,20,19,.12)" },
  doc: { marginTop: 12, flex: 1, minHeight: 140, overflow: "auto", border: "1px solid #E7E2D8", borderRadius: 14, background: "#fff" },
  pre: { margin: 0, padding: "18px 20px", whiteSpace: "pre-wrap", wordBreak: "break-word", font: '13px/1.75 "IBM Plex Sans Variable","Segoe UI",-apple-system,"PingFang SC","Microsoft YaHei",sans-serif', color: "#1F1D1A", background: "#FFFFFF", border: 0, borderRadius: 0, overflow: "visible" },
  checks: { display: "flex", flexDirection: "column", gap: 8, marginTop: 14 },
  check: { display: "flex", alignItems: "center", gap: 10, padding: "9px 12px", border: "1px solid #E7E2D8", borderRadius: 12, background: "#fff", cursor: "pointer", fontSize: 13, lineHeight: 1.35, color: "#2B2925" },
  box: { width: 18, height: 18, borderRadius: 6, flex: "none", display: "inline-flex", alignItems: "center", justifyContent: "center", accentColor: "#F08C00", cursor: "pointer" },
  foot: { display: "flex", alignItems: "center", justifyContent: "space-between", gap: 14, marginTop: 16, flexWrap: "wrap" },
  hint: { fontSize: 11.5, color: "#8A8478", flex: "1 1 220px", minWidth: 180 },
  btns: { display: "flex", gap: 8, alignItems: "center", marginLeft: "auto" },
  btnGhost: { height: 38, padding: "0 18px", borderRadius: 999, border: "1px solid transparent", background: "transparent", color: "#7A7468", fontWeight: 600, fontSize: 13.5, cursor: "pointer", whiteSpace: "nowrap" },
  btnPrimary: { height: 38, padding: "0 18px", borderRadius: 999, border: "1px solid #F08C00", background: "#F08C00", color: "#fff", fontWeight: 600, fontSize: 13.5, cursor: "pointer", whiteSpace: "nowrap", boxShadow: "0 8px 20px rgba(240,140,0,.28)" },
  meta: { marginTop: 12, paddingTop: 10, borderTop: "1px solid #ECE7DD", fontSize: 10.5, lineHeight: 1.5, color: "#9A9488" },
  closed: { position: "fixed", inset: 0, zIndex: 2147483000, display: "flex", alignItems: "center", justifyContent: "center", background: "#141413", color: "#FAF9F5", fontSize: 15, padding: 24, textAlign: "center" },
};

export function ConsentGate({ children }: { children: ReactNode }) {
  const [accepted, setAccepted] = useState(hasConsent);
  const [locale, setLocale] = useState<Locale>(detectLocale);
  const [tab, setTab] = useState<"terms" | "privacy">("terms");
  const [agreeTerms, setAgreeTerms] = useState(false);
  const [agreePrivacy, setAgreePrivacy] = useState(false);
  const [declined, setDeclined] = useState(false);

  if (accepted) return <>{children}</>;
  if (declined) {
    const d = DATA[locale] || DATA["en-US"];
    return <div style={S.closed}>{d.ui.declineHint}</div>;
  }
  const d = DATA[locale] || DATA["en-US"];
  const ui = d.ui;
  const ready = agreeTerms && agreePrivacy;

  const changeLocale = (next: Locale) => {
    setLocale(next);
    try { localStorage.setItem(LANG_KEY, next); } catch { /* ignore */ }
  };
  const accept = () => {
    if (!ready) return;
    try {
      localStorage.setItem(CONSENT_KEY, JSON.stringify({ version: CONSENT_VERSION, locale, acceptedAt: new Date().toISOString() }));
      localStorage.setItem(LANG_KEY, locale);
      localStorage.setItem("astrlink:console-locale", locale === "zh-CN" ? "zh-CN" : locale === "en-GB" || locale === "en-US" ? "en" : locale === "de-DE" || locale === "fr-FR" || locale === "es-ES" ? "en" : "en");
    } catch { /* ignore */ }
    setAccepted(true);
  };
  const decline = () => {
    setDeclined(true);
    try { localStorage.removeItem(CONSENT_KEY); } catch { /* ignore */ }
    void trayAction({ kind: "quit" }).catch(() => { try { window.close(); } catch { /* ignore */ } });
  };

  return (
    <div style={S.backdrop}>
      <section role="dialog" aria-modal="true" aria-labelledby="marConsentTitle" lang={locale} style={S.card}>
        <header style={S.head}>
          <img src={getAppBranding().logo} alt="MAR" width={46} height={46} style={S.logo}
            onError={(e) => { (e.currentTarget as HTMLImageElement).style.visibility = "hidden"; }} />
          <div style={{ minWidth: 0, flex: 1 }}>
            <div style={S.kicker}>{ui.kicker}</div>
            <h1 id="marConsentTitle" style={S.title}>{ui.title}</h1>
          </div>
          <select aria-label={ui.language} value={locale} style={S.lang} onChange={(e) => changeLocale(e.target.value as Locale)}>
            {IDS.map((id) => <option key={id} value={id}>{DATA[id]?.language || id}</option>)}
          </select>
        </header>
        <p style={S.intro}>{ui.intro}</p>
        <div style={S.tabs} role="tablist">
          {(["terms", "privacy"] as const).map((k) => (
            <button key={k} type="button" role="tab" aria-selected={tab === k}
              style={{ ...S.tab, ...(tab === k ? S.tabOn : {}) }} onClick={() => setTab(k)}>
              {k === "terms" ? ui.termsTab : ui.privacyTab}
            </button>
          ))}
        </div>
        <div style={S.doc} tabIndex={0}>
          <pre style={S.pre}>{tab === "terms" ? d.terms : d.privacy}</pre>
        </div>
        <div style={S.checks}>
          <label style={S.check}>
            <input type="checkbox" checked={agreeTerms} onChange={(e) => setAgreeTerms(e.target.checked)} style={S.box} />
            <span>{ui.agreeTerms}</span>
          </label>
          <label style={S.check}>
            <input type="checkbox" checked={agreePrivacy} onChange={(e) => setAgreePrivacy(e.target.checked)} style={S.box} />
            <span>{ui.agreePrivacy}</span>
          </label>
        </div>
        <footer style={S.foot}>
          <div style={S.hint}>{ui.declineHint}</div>
          <div style={S.btns}>
            <button type="button" style={S.btnGhost} onClick={decline}>{ui.decline}</button>
            <button type="button" disabled={!ready} onClick={accept}
              style={{ ...S.btnPrimary, opacity: ready ? 1 : 0.38, cursor: ready ? "pointer" : "not-allowed", boxShadow: ready ? S.btnPrimary.boxShadow : "none" }}>
              {ui.accept}
            </button>
          </div>
        </footer>
        <div style={S.meta}>{ui.effective} · {ui.opensource}</div>
      </section>
    </div>
  );
}
