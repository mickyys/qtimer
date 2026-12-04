import type { Runner, Status } from "./types";
import { displayTime, formatClock, formatPace } from "./format";

function LiveStatus({ status }: { status: Status }) {
  const offline = !status.online && status.error !== "";
  const text = offline
    ? `Sin conexión · última actualización ${formatClock(status.lastUpdate)}`
    : status.waiting
      ? "Esperando archivo de resultados"
      : "Resultados en vivo";
  return (
    <div className={`live-status finish-live-status ${offline || status.waiting ? "offline" : ""}`} role="status">
      <span className="live-dot" />
      <span>{text}</span>
    </div>
  );
}

export default function FinishView({ runner, status }: { runner: Runner | null; status: Status }) {
  if (!runner) {
    return (
      <div className="view-panel finish-view">
        <LiveStatus status={status} />
        <div className="finish-content">
          <h1 className="finish-time waiting">--:--</h1>
          <div className="finish-rule"><span className="waiting-rule" /></div>
          <div className="finish-lower">
            <div className="athlete-block">
              <p className="athlete-kicker">Esperando la próxima llegada</p>
            </div>
          </div>
        </div>
      </div>
    );
  }

  const kicker = [runner.modalityShort, `Dorsal ${runner.bib}`, runner.categoryLabel].filter(Boolean).join(" · ");
  return (
    <div className="view-panel finish-view" key={`${runner.id}-${runner.time}`}>
      <LiveStatus status={status} />
      <div className="finish-content">
        <h1 className="finish-time">{displayTime(runner.time)}</h1>
        <div className="finish-rule"><span /></div>
        <div className="finish-lower">
          <div className="athlete-block">
            <p className="athlete-kicker">{kicker}</p>
            <h2>{runner.name}</h2>
            <div className="stat-row">
              <div className="position-card">
                <span>Posición {runner.modalityShort}</span>
                <strong>#{runner.position}{runner.tie ? "=" : ""}</strong>
              </div>
              {runner.categoryPosition > 0 && (
                <div className="position-card">
                  <span>Pos. categoría</span>
                  <strong>#{runner.categoryPosition}</strong>
                </div>
              )}
              {runner.pace && (
                <div className="position-card">
                  <span>Ritmo min/km</span>
                  <strong>{formatPace(runner.pace)}</strong>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
