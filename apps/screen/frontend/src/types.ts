import type { config } from "../wailsjs/go/models";

export type Runner = {
  id: string;
  bib: number;
  name: string;
  modality: string;
  modalityShort: string;
  category: string;
  categoryLabel: string;
  sex: string;
  position: number;
  categoryPosition: number;
  timeMs: number;
  time: string;
  pace: string;
  tie: boolean;
};

export type Board = { name: string; short: string; total: number; top: Runner[] };

export type EventInfo = {
  name: string;
  slug: string;
  date: string;
  imageUrl: string;
  imageVersion: string;
};

export type EventSummary = {
  name: string;
  slug: string;
  date: string;
  imageUrl: string;
  recordsCount: number;
};

export type Status = {
  online: boolean;
  loaded: boolean;
  waiting: boolean;
  lastUpdate: string;
  error: string;
  source: string;
};

export type State = {
  event: EventInfo;
  modalities: Board[];
  recent: Runner[];
  status: Status;
  version: number;
};

export type LookupResult = { found: boolean; runner: Runner; message: string };
export type TestResult = { ok: boolean; message: string; count: number };
export type Settings = config.Public;
export type View = "finish" | "runners" | "bib";
