import * as Backend from "../wailsjs/go/main/App";
import { EventsOn } from "../wailsjs/runtime/runtime";
import type { EventSummary, LookupResult, Runner, Settings, State, TestResult } from "./types";

export const api = {
  getState: () => Backend.GetState() as unknown as Promise<State>,
  getConfig: () => Backend.GetConfig() as Promise<Settings>,
  getVersion: () => Backend.GetVersion(),
  listEvents: (pin: string, apiBase: string) => Backend.ListEvents(pin, apiBase) as Promise<EventSummary[]>,
  getRunners: () => Backend.GetRunners() as unknown as Promise<Runner[]>,
  resetAll: (pin: string) => Backend.ResetAll(pin),
  lookup: (bib: number) => Backend.Lookup(bib) as unknown as Promise<LookupResult>,
  verifyPin: (pin: string) => Backend.VerifyPIN(pin),
  saveConfig: (pin: string, settings: Settings, newPin: string) => Backend.SaveConfig(pin, settings, newPin),
  testConnection: (pin: string, settings: Settings) => Backend.TestConnection(pin, settings) as Promise<TestResult>,
  pickDirectory: (pin: string) => Backend.PickDirectory(pin),
  pickFile: (pin: string) => Backend.PickFile(pin),
  pickBackground: (pin: string) => Backend.PickBackground(pin),
  setBackground: (pin: string, path: string) => Backend.SetBackground(pin, path),
  openLogs: () => Backend.OpenLogsFolder(),
  toggleFullscreen: () => Backend.ToggleFullscreen(),
  exitFullscreen: () => Backend.ExitFullscreen(),
  onState: (fn: (state: State) => void) => EventsOn("state", fn),
  onArrival: (fn: (runner: Runner) => void) => EventsOn("arrival", fn),
};

export function errorMessage(err: unknown): string {
  if (typeof err === "string") return err;
  if (err instanceof Error) return err.message;
  return "Ocurrió un error inesperado";
}
