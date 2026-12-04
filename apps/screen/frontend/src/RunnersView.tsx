import { CSSProperties, useEffect, useState } from "react";
import { api } from "./api";
import type { Runner } from "./types";
import { displayTime, formatPace, positionLabel } from "./format";

type Column = { label: string; width: string; cell: (runner: Runner) => React.ReactNode; className?: string };

export const runnerColumns: Record<string, Column> = {
  position: { label: "Pos.", width: "7fr", className: "runner-position", cell: (r) => positionLabel(r.position, r.tie) },
  name: { label: "Corredor", width: "34fr", className: "runner-name", cell: (r) => <strong>{r.name}</strong> },
  bib: { label: "Dorsal", width: "13fr", className: "runner-bib", cell: (r) => `#${r.bib}` },
  modality: { label: "Modalidad", width: "14fr", cell: (r) => r.modalityShort },
  category: { label: "Categoría", width: "20fr", cell: (r) => r.categoryLabel },
  pace: { label: "Ritmo", width: "12fr", cell: (r) => (r.pace ? formatPace(r.pace) : "—") },
  time: { label: "Tiempo", width: "18fr", className: "runner-time", cell: (r) => displayTime(r.time) },
};

export default function RunnersView({ version, columns }: { version: number; columns: string[] }) {
  const [runners, setRunners] = useState<Runner[]>([]);
  useEffect(() => {
    let active = true;
    api.getRunners().then((list) => active && setRunners(list ?? [])).catch(() => undefined);
    return () => {
      active = false;
    };
  }, [version]);

  const cols = columns.filter((id) => runnerColumns[id]);
  const style = { "--cols": cols.map((id) => runnerColumns[id].width).join(" ") } as CSSProperties;

  return (
    <div className="view-panel runners-view" style={style}>
      <div className="view-heading">
        <div>
          <span>Últimos en llegar primero · {runners.length} corredores</span>
          <h1>Corredores</h1>
        </div>
      </div>
      <div className="results-table">
        <div className="table-head">
          {cols.map((id) => <span key={id} className={id === "time" ? "head-time" : ""}>{runnerColumns[id].label}</span>)}
        </div>
        <div className="results-scroll">
          {runners.length === 0 ? (
            <div className="table-empty">Aún no hay llegadas registradas</div>
          ) : (
            [...runners].reverse().map((runner, i) => (
              <div key={runner.id} className={`runner-row ${i === 0 ? "recent" : ""}`}>
                {cols.map((id) => <span key={id} className={runnerColumns[id].className}>{runnerColumns[id].cell(runner)}</span>)}
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
