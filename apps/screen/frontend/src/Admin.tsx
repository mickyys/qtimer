import { FormEvent, useCallback, useEffect, useState } from "react";
import { api, errorMessage } from "./api";
import { formatEventDate } from "./format";
import Icon, { IconName } from "./Icon";
import type { EventSummary, Settings } from "./types";

type Step = "pin" | "config";
type Notice = { kind: "ok" | "error"; text: string } | null;

const sources: { id: string; icon: IconName; title: string; detail: string }[] = [
  { id: "quintatimer", icon: "cloud", title: "QuintaTimer.cl", detail: "Sincronizar con un evento publicado" },
  { id: "netfile", icon: "folder", title: "Archivo en red", detail: "Carpeta o archivo .racecheck, CSV o JSON (ruta UNC o local)" },
  { id: "mock", icon: "network", title: "Simulación", detail: "Carrera de ensayo sin fuente real" },
];

const columnOptions: { id: string; label: string; example: string }[] = [
  { id: "position", label: "Posición", example: "#12" },
  { id: "name", label: "Corredor", example: "Nombre y apellido" },
  { id: "bib", label: "Dorsal", example: "#123" },
  { id: "modality", label: "Modalidad", example: "21K" },
  { id: "category", label: "Categoría", example: "Élite Varones" },
  { id: "pace", label: "Ritmo", example: "4:35 min/km" },
  { id: "time", label: "Tiempo", example: "01:35:12" },
];

const backgrounds = [
  { id: "auto", title: "Automático", detail: "La imagen del evento; si no hay, la de respaldo" },
  { id: "custom", title: "Imagen propia", detail: "Se mantiene aunque cambie el evento" },
  { id: "none", title: "Sin imagen", detail: "Solo el fondo oscuro" },
];

export default function Admin({ initial, version, onClose, onSaved }: { initial: Settings; version: string; onClose: () => void; onSaved: () => void }) {
  const [step, setStep] = useState<Step>("pin");
  const [pin, setPin] = useState("");
  const [form, setForm] = useState<Settings>(initial);
  const [newPin, setNewPin] = useState("");
  const [notice, setNotice] = useState<Notice>(null);
  const [busy, setBusy] = useState(false);
  const [events, setEvents] = useState<EventSummary[] | null>(null);
  const [eventsError, setEventsError] = useState("");
  const [loadingEvents, setLoadingEvents] = useState(false);
  const [eventFilter, setEventFilter] = useState("");
  const [manualSlug, setManualSlug] = useState(false);
  const [confirmReset, setConfirmReset] = useState(false);

  const set = <K extends keyof Settings>(key: K, value: Settings[K]) => setForm((current) => ({ ...current, [key]: value }));
  const num = (key: "intervalSec" | "idleReturnSec" | "rotationSec" | "arrivalSec" | "mockStepSec") => (event: { target: { value: string } }) => set(key, Number(event.target.value));

  const toggleColumn = (id: string) =>
    setForm((current) => {
      const cols = current.runnerColumns ?? [];
      if (cols.includes(id)) return cols.length > 1 ? { ...current, runnerColumns: cols.filter((c) => c !== id) } : current;
      const order = columnOptions.map((c) => c.id);
      return { ...current, runnerColumns: [...cols, id].sort((a, b) => order.indexOf(a) - order.indexOf(b)) };
    });

  const selectSource = (id: string) =>
    setForm((current) => ({ ...current, source: id, intervalSec: id === "netfile" && current.intervalSec > 3 ? 2 : current.intervalSec }));

  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    setNotice(null);
    try {
      await action();
    } catch (err) {
      setNotice({ kind: "error", text: errorMessage(err) });
    } finally {
      setBusy(false);
    }
  };

  const verify = (event: FormEvent) => {
    event.preventDefault();
    void run(async () => {
      await api.verifyPin(pin);
      setStep("config");
    });
  };

  const loadEvents = useCallback(
    async (apiBase: string) => {
      setLoadingEvents(true);
      setEventsError("");
      try {
        setEvents(await api.listEvents(pin, apiBase));
      } catch (err) {
        setEventsError(errorMessage(err));
      } finally {
        setLoadingEvents(false);
      }
    },
    [pin],
  );

  useEffect(() => {
    if (step !== "config" || form.source !== "quintatimer" || events !== null || loadingEvents || eventsError) return;
    void loadEvents(form.apiBase);
  }, [step, form.source, form.apiBase, events, loadingEvents, eventsError, loadEvents]);

  const refreshEvents = () => {
    setEvents(null);
    setEventsError("");
  };

  const toggleManualSlug = () => {
    if (manualSlug || eventsError) {
      setManualSlug(false);
      refreshEvents();
    } else {
      setManualSlug(true);
    }
  };

  const filterText = eventFilter.trim().toLowerCase();
  const filteredEvents = (events ?? []).filter(
    (ev) => !filterText || ev.name.toLowerCase().includes(filterText) || ev.slug.toLowerCase().includes(filterText),
  );
  const selectedEvent = events?.find((ev) => ev.slug === form.eventSlug);

  const selectEvent = (ev: EventSummary) => {
    set("eventSlug", ev.slug);
    if (form.backgroundMode !== "auto") {
      set("backgroundMode", "auto");
      setNotice({ kind: "ok", text: "Fondo en Automático para mostrar la imagen del evento" });
    } else {
      setNotice(null);
    }
  };

  const pick = (kind: "dir" | "file", key: "netFilePath" | "netFileBackup") =>
    run(async () => {
      const path = kind === "dir" ? await api.pickDirectory(pin) : await api.pickFile(pin);
      if (path) set(key, path);
    });

  const chooseBackground = () =>
    run(async () => {
      const path = await api.pickBackground(pin);
      if (!path) return;
      await api.setBackground(pin, path);
      setForm(await api.getConfig());
      setNotice({ kind: "ok", text: "Imagen de fondo actualizada" });
    });

  const backgroundThumb = (id: string) => {
    if (id === "auto") return selectedEvent?.imageUrl ? `url("${selectedEvent.imageUrl}")` : 'url("/default-event.png")';
    if (id === "custom" && form.backgroundVersion) return `url("/custom-background?v=${form.backgroundVersion}")`;
    return "none";
  };

  const test = () =>
    run(async () => {
      const result = await api.testConnection(pin, form);
      setNotice({ kind: result.ok ? "ok" : "error", text: result.message });
    });

  const save = () =>
    run(async () => {
      await api.saveConfig(pin, form, newPin);
      onSaved();
    });

  const reset = () =>
    run(async () => {
      await api.resetAll(pin);
      setConfirmReset(false);
      onSaved();
    });

  return (
    <div className="config-backdrop" role="dialog" aria-modal="true" aria-label="Administración">
      <div className="config-modal">
        <div className="config-header">
          <div><span>Administración</span><h2>{step === "pin" ? "Ingresa el PIN" : "Origen de los resultados"}</h2></div>
          <button onClick={onClose} aria-label="Cerrar"><Icon name="close" /></button>
        </div>

        {step === "pin" && (
          <form className="pin-form" onSubmit={verify}>
            <label htmlFor="pin">PIN de administrador</label>
            <input id="pin" type="password" inputMode="numeric" autoFocus autoComplete="off" maxLength={8} value={pin} onChange={(event) => setPin(event.target.value.replace(/\D/g, ""))} />
            {notice && <p className={`notice ${notice.kind}`} role="alert">{notice.text}</p>}
            <button type="submit" className="primary" disabled={busy || pin.length < 4}>Continuar</button>
          </form>
        )}

        {step === "config" && (
          <>
            <div className="config-body">
              <div className="source-options">
                {sources.map((option) => (
                  <button key={option.id} className={form.source === option.id ? "selected" : ""} onClick={() => selectSource(option.id)}>
                    <i><Icon name={option.icon} size={22} /></i>
                    <span><strong>{option.title}</strong><small>{option.detail}</small></span>
                    {form.source === option.id && <b><Icon name="check" size={14} /></b>}
                  </button>
                ))}
              </div>

              {form.source === "quintatimer" && (
                <div className="field-grid">
                  <label className="wide">URL de la API<input value={form.apiBase} onChange={(event) => set("apiBase", event.target.value)} spellCheck={false} /></label>
                  <div className="wide event-picker">
                    <div className="event-picker-head">
                      <span>Evento</span>
                      {!manualSlug && events !== null && (
                        <input aria-label="Buscar evento" placeholder="Buscar por nombre…" value={eventFilter} onChange={(event) => setEventFilter(event.target.value)} />
                      )}
                      <div className="event-picker-actions">
                        {!manualSlug && <button type="button" disabled={loadingEvents} onClick={refreshEvents}>Actualizar</button>}
                        <button type="button" onClick={toggleManualSlug}>{manualSlug ? "Ver lista" : "Escribir manualmente"}</button>
                      </div>
                    </div>

                    {manualSlug || eventsError ? (
                      <>
                        {eventsError && <p className="notice error" role="alert">{eventsError}</p>}
                        <label className="wide">Identificador del evento (slug)<input value={form.eventSlug} onChange={(event) => set("eventSlug", event.target.value)} spellCheck={false} /></label>
                        {eventsError && <button type="button" className="event-retry" onClick={refreshEvents}>Reintentar</button>}
                      </>
                    ) : events === null ? (
                      <p className="event-hint">{loadingEvents ? "Cargando eventos…" : "Sin eventos"}</p>
                    ) : (
                      <>
                        <div className="event-list" role="listbox" aria-label="Eventos publicados">
                          {filteredEvents.map((ev) => (
                            <button key={ev.slug} role="option" aria-selected={form.eventSlug === ev.slug} className={form.eventSlug === ev.slug ? "selected" : ""} onClick={() => selectEvent(ev)}>
                              {ev.imageUrl ? <img src={ev.imageUrl} alt="" loading="lazy" /> : <i className="event-thumb-empty" />}
                              <span>
                                <strong>{ev.name}</strong>
                                <small>{[formatEventDate(ev.date), ev.recordsCount > 0 ? `${ev.recordsCount} corredores` : ""].filter(Boolean).join(" · ")}</small>
                              </span>
                              {form.eventSlug === ev.slug && <b><Icon name="check" size={14} /></b>}
                            </button>
                          ))}
                          {filteredEvents.length === 0 && <p className="event-hint">Ningún evento coincide con «{eventFilter}».</p>}
                        </div>
                        {form.eventSlug && !filteredEvents.some((ev) => ev.slug === form.eventSlug) && (
                          <p className="event-hint">Seleccionado: {form.eventSlug} (no aparece en la lista)</p>
                        )}
                      </>
                    )}
                  </div>
                </div>
              )}
              {form.source === "netfile" && (
                <div className="field-grid">
                  <div className="wide file-picker">
                    <label>Carpeta o archivo de resultados<input value={form.netFilePath} placeholder={"\\\\servidor\\carpeta  (toma el .racecheck más reciente)"} onChange={(event) => set("netFilePath", event.target.value)} spellCheck={false} /></label>
                    <button type="button" disabled={busy} onClick={() => void pick("dir", "netFilePath")}><Icon name="folder" size={16} />Carpeta…</button>
                    <button type="button" disabled={busy} onClick={() => void pick("file", "netFilePath")}>Archivo…</button>
                  </div>
                  <div className="wide file-picker">
                    <label>Carpeta de completados del agente (opcional, evita perder cambios)<input value={form.netFileBackup} onChange={(event) => set("netFileBackup", event.target.value)} spellCheck={false} /></label>
                    <button type="button" disabled={busy} onClick={() => void pick("dir", "netFileBackup")}><Icon name="folder" size={16} />Carpeta…</button>
                  </div>
                  <label className="wide">Nombre del evento (opcional; si se omite se toma del archivo)<input value={form.netFileEvent} onChange={(event) => set("netFileEvent", event.target.value)} /></label>
                </div>
              )}
              {form.source === "mock" && (
                <div className="field-grid">
                  <label>Segundos entre llegadas<input type="number" min={1} max={60} value={form.mockStepSec} onChange={num("mockStepSec")} /></label>
                </div>
              )}

              <div className="field-grid">
                <label>Actualizar cada (s)<input type="number" min={form.source === "netfile" ? 1 : 3} max={300} value={form.intervalSec} onChange={num("intervalSec")} /></label>
                <label>Volver a Llegada tras (s)<input type="number" min={5} max={120} value={form.idleReturnSec} onChange={num("idleReturnSec")} /></label>
                <label>Rotar modalidad cada (s)<input type="number" min={5} max={120} value={form.rotationSec} onChange={num("rotationSec")} /></label>
                <label>Segundos por llegada<input type="number" min={3} max={60} value={form.arrivalSec} onChange={num("arrivalSec")} /></label>
                <label>Nuevo PIN (opcional)<input type="password" inputMode="numeric" maxLength={8} autoComplete="off" value={newPin} onChange={(event) => setNewPin(event.target.value.replace(/\D/g, ""))} /></label>
                <label className="check"><input type="checkbox" checked={form.kiosk} onChange={(event) => set("kiosk", event.target.checked)} />Iniciar en pantalla completa</label>
              </div>

              <div className="bg-section">
                <span className="bg-title">Columnas de la vista Corredores <small>· se muestran en este orden · mínimo 1</small></span>
                <div className="column-options">
                  {columnOptions.map((col) => {
                    const active = (form.runnerColumns ?? []).includes(col.id);
                    const last = active && (form.runnerColumns ?? []).length === 1;
                    return (
                      <button key={col.id} type="button" aria-pressed={active} disabled={last} className={active ? "selected" : ""} onClick={() => toggleColumn(col.id)}>
                        <strong>{col.label}</strong>
                        <small>{col.example}</small>
                        {active && <b><Icon name="check" size={14} /></b>}
                      </button>
                    );
                  })}
                </div>
              </div>

              <div className="bg-section">
                <span className="bg-title">Fondo de pantalla</span>
                <div className="source-options bg-options">
                  {backgrounds.map((option) => (
                    <button key={option.id} className={form.backgroundMode === option.id ? "selected" : ""} onClick={() => set("backgroundMode", option.id)}>
                      <i className="bg-thumb" style={{ backgroundImage: backgroundThumb(option.id) }} />
                      <span><strong>{option.title}</strong><small>{option.detail}</small></span>
                      {form.backgroundMode === option.id && <b><Icon name="check" size={14} /></b>}
                    </button>
                  ))}
                </div>
                {form.backgroundMode === "custom" && (
                  <div className="bg-actions">
                    <button type="button" disabled={busy} onClick={() => void chooseBackground()}><Icon name="image" size={16} />{form.backgroundVersion ? "Cambiar imagen…" : "Elegir imagen…"}</button>
                    <span>PNG, JPG o WebP · hasta 15 MB</span>
                  </div>
                )}
              </div>
              <div className="danger-zone">
                <span>Zona de riesgo</span>
                {confirmReset ? (
                  <>
                    <p>Se borrarán corredores, tiempos, llegadas y la copia propia. La configuración se conserva. Esta acción no se puede deshacer.</p>
                    <div className="danger-actions">
                      <button type="button" className="danger" disabled={busy} onClick={() => void reset()}>Sí, reiniciar</button>
                      <button type="button" disabled={busy} onClick={() => setConfirmReset(false)}>Cancelar</button>
                    </div>
                  </>
                ) : (
                  <div className="danger-actions">
                    <button type="button" disabled={busy} onClick={() => setConfirmReset(true)}>Reiniciar todo</button>
                  </div>
                )}
              </div>
              {notice && <p className={`notice ${notice.kind}`} role="alert">{notice.text}</p>}
            </div>
            <div className="config-footer">
              <span>v{version}</span>
              <div className="footer-actions">
                <button onClick={() => void api.openLogs().catch((err) => setNotice({ kind: "error", text: errorMessage(err) }))}>Abrir logs</button>
                <button onClick={() => void test()} disabled={busy}>Probar conexión</button>
                <button className="primary" onClick={() => void save()} disabled={busy}>Guardar configuración</button>
              </div>
            </div>
          </>
        )}
      </div>
    </div>
  );
}
