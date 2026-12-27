import { useEffect, useState } from "react";
import { FiArrowDown, FiArrowUpRight, FiBookOpen, FiGithub } from "react-icons/fi";
import profile from "../profile/profile.json";
import { labels, type Locale } from "./i18n";

type Theme = "system" | "light" | "dark";

function readLocale(): Locale {
  const query = new URLSearchParams(location.search).get("lang");
  if (query === "ko" || query === "en") return query;
  return localStorage.getItem("profile_locale") === "en" ? "en" : "ko";
}

function readTheme(): Theme {
  const value = localStorage.getItem("theme_mode_v1");
  return value === "light" || value === "dark" ? value : "system";
}

const sectionIDs = ["about", "projects", "career", "timeline", "contact"] as const;
const isCredential = ({ kind }: { kind: string }) => kind === "certification" || kind === "award";
const milestones = profile.timeline.filter(event => !isCredential(event));
const credentials = profile.timeline.filter(isCredential).reverse();
const years = [...new Set(milestones.map(({ year }) => year))];

function ExternalLink({ label, url }: { label: string; url: string }) {
  return <a className="text-link" href={url}>{label}<FiArrowUpRight aria-hidden="true" /></a>;
}

function Download({ locale, kind, label }: { locale: Locale; kind: "cv" | "portfolio"; label: string }) {
  const filename = profile.documents[locale][kind];
  return <a className="action" data-kind={kind} href={`${import.meta.env.BASE_URL}downloads/${filename}`} download={filename}>
    <FiArrowDown aria-hidden="true" />{label}
  </a>;
}

function App() {
  const [locale, setLocale] = useState(readLocale);
  const [theme, setTheme] = useState(readTheme);
  const t = labels[locale];

  useEffect(() => {
    document.documentElement.lang = locale;
    document.title = `${profile.name[locale]} — ${profile.direction}`;
    localStorage.setItem("profile_locale", locale);
  }, [locale]);

  useEffect(() => {
    const media = matchMedia("(prefers-color-scheme: dark)");
    const updateTheme = () => {
      const resolved = theme === "system" ? (media.matches ? "dark" : "light") : theme;
      document.documentElement.dataset.theme = resolved;
      document.documentElement.style.colorScheme = resolved;
      document.querySelector('meta[name="theme-color"]')?.setAttribute("content", getComputedStyle(document.documentElement).getPropertyValue("--bg").trim());
    };
    updateTheme();
    localStorage.setItem("theme_mode_v1", theme);
    media.addEventListener("change", updateTheme);
    return () => media.removeEventListener("change", updateTheme);
  }, [theme]);

  useEffect(() => {
    const showAnchor = () => {
      const target = document.getElementById(location.hash.slice(1));
      const details = target?.querySelector("details");
      if (details) details.open = true;
      target?.scrollIntoView();
    };
    const frame = requestAnimationFrame(showAnchor);
    window.addEventListener("hashchange", showAnchor);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("hashchange", showAnchor);
    };
  }, []);

  function changeLocale(value: Locale) {
    const url = new URL(location.href);
    url.searchParams.set("lang", value);
    history.replaceState(history.state, "", url);
    setLocale(value);
  }

  return (
    <>
      <a className="skip-link" href="#content">{t.skip}</a>
      <header className="site-header">
        <div className="shell toolbar">
          <a className="brand" href="#about">inchoi<span aria-hidden="true">/</span></a>
          <nav className="main-nav" aria-label={t.nav}>
            {sectionIDs.map(id => <a key={id} href={`#${id}`}>{t.sections[id]}</a>)}
          </nav>
          <div className="toolbar-controls">
            <div className="language" role="group" aria-label={t.language}>
              <button lang="ko" aria-label="한국어" aria-pressed={locale === "ko"} onClick={() => changeLocale("ko")}>KO</button>
              <button lang="en" aria-label="English" aria-pressed={locale === "en"} onClick={() => changeLocale("en")}>EN</button>
            </div>
            <select aria-label={t.theme} className="theme" value={theme} onChange={event => setTheme(event.target.value as Theme)}>
              <option value="system">{t.system}</option>
              <option value="light">{t.light}</option>
              <option value="dark">{t.dark}</option>
            </select>
          </div>
        </div>
      </header>

      <main id="content" className="shell">
        <section id="about" className="hero" aria-labelledby="profile-name">
          <div className="hero-copy">
            <h1 id="profile-name">{profile.name[locale]}</h1>
            <p className="direction" lang="en">{profile.direction}</p>
            <p className="tagline" lang="en">{profile.tagline}</p>
            <div className="actions">
              <Download locale={locale} kind="cv" label="CV" />
              <Download locale={locale} kind="portfolio" label="Portfolio" />
              <a className="action" href={profile.links[0].url}><FiGithub aria-hidden="true" />GitHub</a>
              <a className="action" href={profile.links[1].url}><FiBookOpen aria-hidden="true" />Blog</a>
            </div>
          </div>
          <div className="summary">
            {profile.webIntro[locale].map(paragraph => <p key={paragraph}>{paragraph}</p>)}
          </div>
          <div id="skills" className="skills" aria-label={t.skills}>
            <p className="command"><span aria-hidden="true">$ </span>cat skills</p>
            <dl>
              {profile.skills.map(skill => <div className="skill-row" key={skill.label}>
                <dt>{skill.label}</dt><dd>{skill.value}</dd>
              </div>)}
            </dl>
            <p className="command"><span aria-hidden="true">$ </span>cat interests</p>
            <p className="interests">{profile.interests[locale]}</p>
          </div>
        </section>

        <section id="projects" className="content-section" aria-labelledby="projects-title">
          <h2 id="projects-title" className="section-title">{t.sections.projects}</h2>
          <div className="project-grid">
            {profile.projects.map(project => <article className="project" id={project.id} key={project.id}>
              <div className="project-header">
                <h3>{project.title[locale]}</h3>
                <p className="period">{project.period[locale]}</p>
              </div>
              <p className="project-summary">{project.summary[locale]}</p>
              <p className="stack">{project.stack.join(" / ")}</p>
              <ul>
                {project.bullets[locale].map(bullet => <li key={bullet}>{bullet}</li>)}
              </ul>
              <div className="project-links">
                {project.links.map(link => <ExternalLink key={link.url} {...link} />)}
              </div>
            </article>)}
          </div>
        </section>

        <section id="career" className="content-section" aria-labelledby="career-title">
          <h2 id="career-title" className="section-title">{t.sections.career}</h2>
          <div id="experience" className="career">
            <h3>{profile.company[locale]}</h3>
            {profile.career.map(role => <article className="role" key={role.id}>
              <div className="role-heading">
                <h4>{role.title[locale]}</h4>
                <p className="period">{role.period[locale]}</p>
              </div>
              <p>{role.summary[locale]}</p>
              {role.cases.length > 0 && <ul className="case-grid">
                {role.cases.filter(item => !("portfolioOnly" in item && item.portfolioOnly)).map(item => <li key={item.id}>
                  <h5>{item.title[locale]}</h5>
                  {item.stack.length > 0 && <p className="stack">{item.stack.join(" / ")}</p>}
                  <p>{item.summary[locale]}</p>
                </li>)}
              </ul>}
            </article>)}
          </div>
        </section>

        <section id="timeline" className="content-section" aria-labelledby="timeline-title">
          <h2 id="timeline-title" className="section-title">{t.sections.timeline}</h2>
          <ol className="timeline">
            {years.map(year => <li className="timeline-year" key={year}>
              <h3>{year}</h3>
              {milestones.filter(event => event.year === year).map(event => (
                <article id={event.id} className="event" key={event.id}>
                  <p className="event-meta"><span className={`kind kind-${event.kind}`}>{t.kinds[event.kind as keyof typeof t.kinds]}</span><span>{event.period}</span></p>
                  <h4>{event.title[locale]}</h4>
                  <p>{event.detail[locale]}</p>
                  {event.more[locale].length > 0 && <details>
                    <summary>{t.details}</summary>
                    <ul>{event.more[locale].map(item => <li key={item}>{item}</li>)}</ul>
                  </details>}
                </article>
              ))}
            </li>)}
          </ol>
        </section>

        <section id="credentials" className="content-section" aria-labelledby="credentials-title">
          <h2 id="credentials-title" className="section-title">{t.credentials}</h2>
          <ul className="credentials">
            {credentials.map(item => <li id={item.id} key={item.id}>
              <span className="period">{item.period}</span>
              <span><strong>{item.title[locale]}</strong>{item.kind === "award" && <span className="credential-detail">{item.detail[locale]}</span>}</span>
            </li>)}
          </ul>
        </section>
      </main>

      <footer id="contact" className="footer">
        <div className="shell footer-inner">
          <h2 className="section-title">{t.sections.contact}</h2>
          <div className="footer-links">
            <a className="text-link" href={`mailto:${profile.email}`}>{profile.email}</a>
            {profile.links.slice(0, 2).map(link => <ExternalLink key={link.url} {...link} />)}
          </div>
        </div>
      </footer>
    </>
  );
}

export default App;
