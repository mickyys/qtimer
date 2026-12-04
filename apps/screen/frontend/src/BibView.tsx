import { FormEvent, useEffect, useRef, useState } from "react";
import { api, errorMessage } from "./api";
import Icon from "./Icon";
import type { Runner } from "./types";

const keys = ["1", "2", "3", "4", "5", "6", "7", "8", "9"];

export default function BibView({ onFound, seed = "" }: { onFound: (runner: Runner) => void; seed?: string }) {
  const [bib, setBib] = useState(seed);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);
  const touch = typeof window !== "undefined" && window.matchMedia("(pointer: coarse)").matches;

  const update = (value: string) => {
    setBib(value.replace(/\D/g, "").slice(0, 4));
    setMessage("");
  };

  const submit = async (event?: FormEvent) => {
    event?.preventDefault();
    const number = Number(bib);
    if (!bib || number <= 0 || busy) return;
    setBusy(true);
    try {
      const result = await api.lookup(number);
      if (result.found) onFound(result.runner);
      else setMessage(result.message);
    } catch (err) {
      setMessage(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const submitRef = useRef(submit);
  submitRef.current = submit;

  useEffect(() => {
    inputRef.current?.focus();
    const onKey = (event: KeyboardEvent) => {
      if (event.ctrlKey || event.metaKey || event.altKey) return;
      if (document.querySelector("[role=dialog]")) return;
      const focused = document.activeElement === inputRef.current;
      if (/^\d$/.test(event.key) && !focused) {
        event.preventDefault();
        setBib((current) => (current + event.key).slice(0, 4));
        setMessage("");
        inputRef.current?.focus();
      } else if (event.key === "Backspace" && !focused) {
        setBib((current) => current.slice(0, -1));
      } else if (event.key === "Enter" && !focused) {
        void submitRef.current();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <div className="view-panel bib-view">
      <div className="bib-card">
        <span className="bib-kicker">Consulta de resultado</span>
        <h1>Ingresa tu número<br />de corredor</h1>
        <p>Escribe el dorsal para visualizar el tiempo oficial de llegada.</p>
        <form onSubmit={submit}>
          <label htmlFor="bib">Número de dorsal</label>
          <div className="bib-input">
            <span>#</span>
            <input id="bib" ref={inputRef} inputMode="numeric" autoFocus autoComplete="off" maxLength={4} placeholder="0000" value={bib} onChange={(event) => update(event.target.value)} />
            <button type="submit" aria-label="Buscar corredor" disabled={!bib || busy}><Icon name="arrow" size={24} /></button>
          </div>
        </form>
        <p className="bib-message" role="alert">{message}</p>
        {touch && (
          <div className="numpad">
            {keys.map((key) => <button key={key} type="button" onClick={() => update(bib + key)}>{key}</button>)}
            <button type="button" aria-label="Borrar" onClick={() => update(bib.slice(0, -1))}><Icon name="backspace" size={22} /></button>
            <button type="button" onClick={() => update(bib + "0")}>0</button>
            <button type="button" className="go" aria-label="Buscar" onClick={() => void submit()}><Icon name="check" size={22} /></button>
          </div>
        )}
      </div>
    </div>
  );
}
