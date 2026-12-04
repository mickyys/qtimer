import { useEffect, useState } from "react";
import { api } from "./api";
import type { Runner } from "./types";
import { displayTime, positionLabel } from "./format";

function initials(name: string): string {
  return name.split(" ").filter(Boolean).map((part) => part[0]).join("").slice(0, 2).toUpperCase();
}

function RunnerRow({ runner, latest }: { runner: Runner; latest: boolean }) {
  return (
    <div className={`runner-row ${latest ? "recent" : ""}`}>
      <span className="runner-position">{positionLabel(runner.position, runner.tie)}</span>
      <span className="runner-name"><i>{initials(runner.name)}</i><strong>{runner.name}</strong></span>
      <span className="runner-bib">#{runner.bib}</span>
      <span>{runner.modalityShort} · {runner.categoryLabel}</span>
      <strong className="runner-time">{displayTime(runner.time)}</strong>
    </div>
  );
}

export default function RunnersView({ version }: { version: number }) {
  const [runners, setRunners] = useState<Runner[]>([]);
  useEffect(() => {
    let active = true;
    api.getRunners().then((list) => active && setRunners(list ?? [])).catch(() => undefined);
    return () => {
      active = false;
    };
  }, [version]);

  return (
    <div className="view-panel runners-view">
      <div className="view-heading">
        <div>
          <span>Últimos en llegar primero · {runners.length} corredores</span>
          <h1>Corredores</h1>
        </div>
      </div>
      <div className="results-table">
        <div className="table-head"><span>Pos.</span><span>Corredor</span><span>Dorsal</span><span>Categoría</span><span>Tiempo</span></div>
        <div className="results-scroll">
          {runners.length === 0 ? (
            <div className="table-empty">Aún no hay llegadas registradas</div>
          ) : (
            [...runners].reverse().map((item, i) => <RunnerRow key={item.id} runner={item} latest={i === 0} />)
          )}
        </div>
      </div>
    </div>
  );
}
