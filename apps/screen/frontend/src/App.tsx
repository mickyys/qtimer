import { CSSProperties, useCallback, useEffect, useRef, useState } from "react";
import { api, errorMessage } from "./api";
import Admin from "./Admin";
import BibView from "./BibView";
import FinishView from "./FinishView";
import Icon from "./Icon";
import Logo from "./Logo";
import RunnersView from "./RunnersView";
import { eventInitials, eventMark, formatClock, formatEventDate } from "./format";
import type { Runner, Settings, State, View } from "./types";

const DEFAULT_ARRIVAL_SEC = 15;
const BIB_IDLE_SEC = 20;
const CURSOR_HIDE_SEC = 4;

export default function App() {
  const [state, setState] = useState<State | null>(null);
  const [settings, setSettings] = useState<Settings | null>(null);
  const [version, setVersion] = useState("");
  const [loadError, setLoadError] = useState("");
  const [view, setView] = useState<View>("finish");
  const [pinned, setPinned] = useState<Runner | null>(null);
  const [featured, setFeatured] = useState<Runner | null>(null);
  const [bibSeed, setBibSeed] = useState("");
  const [adminOpen, setAdminOpen] = useState(false);
  const [cursorHidden, setCursorHidden] = useState(false);
  const lastActivity = useRef(Date.now());
  const viewRef = useRef<View>("finish");
  const hasShownRef = useRef(false);
  const adminOpenRef = useRef(false);
  adminOpenRef.current = adminOpen;
  viewRef.current = view;

  const arrivalSec = settings?.arrivalSec ?? DEFAULT_ARRIVAL_SEC;

  const reload = useCallback(async () => {
    const [nextState, nextSettings] = await Promise.all([api.getState(), api.getConfig()]);
    setState(nextState);
    setSettings(nextSettings);
  }, []);

  useEffect(() => {
    let active = true;
    const offState = api.onState((next) => active && setState(next));
    const offArrival = api.onArrival((runner) => {
      if (!active || adminOpenRef.current) return;
      if (viewRef.current === "runners" || (viewRef.current === "finish" && !hasShownRef.current)) {
        setFeatured(runner);
        setPinned(null);
        setView("finish");
      }
    });
    Promise.all([reload(), api.getVersion().then(setVersion)]).catch((err) => active && setLoadError(errorMessage(err)));
    return () => {
      active = false;
      offState();
      offArrival();
    };
  }, [reload]);

  useEffect(() => {
    if (state && !state.status.loaded) {
      setFeatured(null);
    }
  }, [state]);

  useEffect(() => {
    const touch = () => {
      lastActivity.current = Date.now();
      setCursorHidden(false);
    };
    const onKey = (event: KeyboardEvent) => {
      touch();
      if (event.key === "F11") {
        event.preventDefault();
        void api.toggleFullscreen();
      } else if (event.key === "Escape") {
        if (adminOpenRef.current) setAdminOpen(false);
        else void api.exitFullscreen();
      } else if (/^\d$/.test(event.key) && !event.ctrlKey && !event.metaKey && !event.altKey && !adminOpenRef.current) {
        const target = event.target as HTMLElement | null;
        if (viewRef.current !== "bib" && !(target && /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName))) {
          event.preventDefault();
          setBibSeed(event.key);
          setPinned(null);
          setView("bib");
        }
      } else if (event.ctrlKey && event.shiftKey && event.key.toLowerCase() === "c") {
        event.preventDefault();
        setAdminOpen(true);
      }
    };
    window.addEventListener("pointermove", touch);
    window.addEventListener("pointerdown", touch);
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("pointermove", touch);
      window.removeEventListener("pointerdown", touch);
      window.removeEventListener("keydown", onKey);
    };
  }, []);

  useEffect(() => {
    const timer = window.setInterval(() => {
      const idle = (Date.now() - lastActivity.current) / 1000;
      if (idle > CURSOR_HIDE_SEC) setCursorHidden(true);
      if (idle > BIB_IDLE_SEC && !adminOpenRef.current) {
        setView((current) => (current === "bib" ? "runners" : current));
      }
    }, 1000);
    return () => window.clearInterval(timer);
  }, []);

  const shownId = pinned ? pinned.id : state?.status.loaded ? featured?.id ?? state.recent[0]?.id ?? null : null;
  hasShownRef.current = shownId !== null;
  useEffect(() => {
    if (view !== "finish" || adminOpen || !shownId) return;
    const timer = window.setTimeout(() => {
      setPinned(null);
      setFeatured(null);
      setView("runners");
    }, arrivalSec * 1000);
    return () => window.clearTimeout(timer);
  }, [view, adminOpen, shownId, arrivalSec]);

  const showFound = (runner: Runner) => {
    setPinned(runner);
    setView("finish");
  };

  if (loadError) {
    return <main className="finish-page"><p className="boot-message">No se pudo iniciar la pantalla: {loadError}</p></main>;
  }
  if (!state || !settings) {
    return <main className="finish-page"><p className="boot-message">Cargando…</p></main>;
  }

  const mark = eventMark(state.event.name);
  const date = formatEventDate(state.event.date);
  const offline = !state.status.online && state.status.error !== "";
  const shown = pinned ?? (state.status.loaded ? featured ?? state.recent[0] ?? null : null);
  const eventImage = state.event.imageVersion ? `url("/event-image?v=${state.event.imageVersion}")` : "none";
  const customImage = settings.backgroundVersion ? `url("/custom-background?v=${settings.backgroundVersion}")` : "none";
  const defaultImage = 'url("/default-event.png")';
  const background =
    settings.backgroundMode === "none"
      ? { "--event-img": "none", "--default-img": "none" }
      : settings.backgroundMode === "custom"
        ? { "--event-img": customImage, "--default-img": defaultImage }
        : { "--event-img": eventImage, "--default-img": defaultImage };
  const style = background as CSSProperties;

  return (
    <main className={`finish-page ${cursorHidden ? "cursor-hidden" : ""}`}>
      <section className="finish-screen" style={style} aria-label={`Pantalla de resultados ${state.event.name}`}>
        <div className="ambient ambient-one" />
        <div className="ambient ambient-two" />
        <div className="speed-lines" />

        <header className="screen-header">
          {(offline || state.status.waiting) && view !== "finish" && (
            <div className="conn-badge" role="status"><span />{offline ? `Sin conexión · última actualización ${formatClock(state.status.lastUpdate)}` : "Esperando archivo de resultados"}</div>
          )}
          <div className="event-mark"><span className="event-mark-top">{mark.top}</span><span className="event-mark-bottom">{mark.bottom}</span></div>
        </header>

        {view === "finish" && <FinishView runner={shown} status={state.status} />}
        {view === "runners" && <RunnersView version={state.version} columns={settings.runnerColumns ?? []} />}
        {view === "bib" && <BibView onFound={showFound} seed={bibSeed} />}

        {view !== "runners" && (
          <footer className="screen-footer">
            <div className="sponsor"><span>Tecnología por</span><Logo /></div>
            <div className="event-details">
              <div className="event-icon" aria-hidden="true"><span>{eventInitials(state.event.name)}</span></div>
              <div><strong>{mark.top} {mark.bottom.split(" ")[0] ?? ""}</strong>{date && <span>{date}</span>}</div>
            </div>
          </footer>
        )}

        <nav className="screen-nav" aria-label="Vistas de resultados">
          <button className={view === "finish" ? "active" : ""} aria-current={view === "finish"} onClick={() => setView("finish")}><Icon name="flag" />Llegada</button>
          <button className={view === "runners" ? "active" : ""} aria-current={view === "runners"} onClick={() => setView("runners")}><Icon name="list" />Corredores</button>
          <button className={view === "bib" ? "active" : ""} aria-current={view === "bib"} onClick={() => setView("bib")}><Icon name="search" />Buscar dorsal</button>
          <span className="nav-divider" aria-hidden="true" />
          <button onClick={() => void api.toggleFullscreen()} title="Pantalla completa (F11)" aria-label="Pantalla completa"><Icon name="expand" /></button>
          <button onClick={() => setAdminOpen(true)} title="Configuración" aria-label="Configuración"><Icon name="settings" /></button>
        </nav>

        <div className="screen-index">QT / {new Date().getFullYear()}</div>

        {adminOpen && (
          <Admin
            initial={settings}
            version={version}
            onClose={() => {
              setAdminOpen(false);
              void reload();
            }}
            onSaved={() => {
              setAdminOpen(false);
              void reload();
            }}
          />
        )}
      </section>
    </main>
  );
}
