export function displayTime(time: string): string {
  return time.replace(/^00:/, "");
}

export function formatPace(pace: string): string {
  return pace.replace(/^0/, "");
}

export function formatClock(iso: string): string {
  if (!iso) return "--:--:--";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "--:--:--";
  return date.toLocaleTimeString("es-CL", { hour: "2-digit", minute: "2-digit", second: "2-digit", hour12: false });
}

export function formatEventDate(iso: string): string {
  if (!iso) return "";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "";
  return date.toLocaleDateString("es-CL", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });
}

export function eventMark(name: string): { top: string; bottom: string } {
  const words = name.split(/\s+/).filter(Boolean);
  if (words.length === 0) return { top: "Quinta", bottom: "Timer" };
  return { top: words[0], bottom: words.slice(1).join(" ") };
}

export function eventInitials(name: string): string {
  const letters = name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0].toUpperCase());
  return letters.join("") || "QT";
}

export function positionLabel(position: number, tie: boolean): string {
  return `${position}${tie ? "=" : ""}`;
}
