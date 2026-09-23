export function formatBytes(bytes: number): string {
    if (!bytes || bytes <= 0) return '—'
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
    const value = bytes / Math.pow(1024, i)
    return `${value.toFixed(value >= 10 || i === 0 ? 0 : 1)} ${units[i]}`
}

export function formatDateTime(iso?: string): string {
    if (!iso) return '—'
    const d = new Date(iso)
    if (isNaN(d.getTime())) return '—'
    return d.toLocaleString(undefined, {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    })
}

export function formatRelativeTime(iso?: string): string {
    if (!iso) return 'Nunca'
    const d = new Date(iso)
    if (isNaN(d.getTime())) return '—'
    const diff = Date.now() - d.getTime()
    if (diff < 0) return 'en el futuro'
    const sec = Math.floor(diff / 1000)
    const min = Math.floor(sec / 60)
    const hr = Math.floor(min / 60)
    const day = Math.floor(hr / 24)
    if (sec < 45) return 'ahora mismo'
    if (min < 60) return `hace ${min} min`
    if (hr < 25) return `hace ${hr} h`
    return `hace ${day} días`
}

export function fileExtension(name: string): string {
    const idx = name.lastIndexOf('.')
    return idx > 0 ? name.slice(idx + 1).toUpperCase() : '—'
}