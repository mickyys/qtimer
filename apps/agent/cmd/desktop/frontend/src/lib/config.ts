// Lógica de configuración del frontend. Los nombres y reglas reflejan las
// de internal/config/config.go (Task 05) para que el usuario vea los mismos
// errores tanto en la UI como en el guardado del Service.

export type ConfigShape = {
    directory_to_watch: string
    completed_directory: string
    error_directory: string
    upload_endpoint: string
    check_interval_seconds: number
    http_timeout_seconds: number
    max_retries: number
    retry_delay_seconds: number
    autostart: boolean
    incremental_upload: boolean
}

// FormKey son solo los campos editables del formulario (todos string). La
// preferencias booleanas (autostart, incremental_upload) se gestionan aparte con su propio switch.
export type FormKey = Exclude<keyof ConfigShape & string, 'autostart' | 'incremental_upload'>

export type FormState = { [K in FormKey]: string }

export type FieldErrors = Partial<Record<FormKey, string>>

export const DEFAULT_CONFIG: ConfigShape = {
    directory_to_watch: '',
    completed_directory: '',
    error_directory: '',
    upload_endpoint: 'https://api.quintatimer.cl/api/events/upload',
    check_interval_seconds: 60,
    http_timeout_seconds: 15,
    max_retries: 5,
    retry_delay_seconds: 30,
    autostart: true,
    incremental_upload: false,
}

export const EMPTY_STATE: FormState = {
    directory_to_watch: '',
    completed_directory: '',
    error_directory: '',
    upload_endpoint: '',
    check_interval_seconds: '',
    http_timeout_seconds: '',
    max_retries: '',
    retry_delay_seconds: '',
}

export function toForm(c: ConfigShape): FormState {
    return {
        directory_to_watch: c.directory_to_watch,
        completed_directory: c.completed_directory,
        error_directory: c.error_directory,
        upload_endpoint: c.upload_endpoint,
        check_interval_seconds: String(c.check_interval_seconds),
        http_timeout_seconds: String(c.http_timeout_seconds),
        max_retries: String(c.max_retries),
        retry_delay_seconds: String(c.retry_delay_seconds),
    }
}

function parseNum(s: string, fallback: number): number {
    const n = Number(s.trim())
    return Number.isFinite(n) ? Math.trunc(n) : fallback
}

export function fromForm(s: FormState): ConfigShape {
    return {
        directory_to_watch: s.directory_to_watch.trim(),
        completed_directory: s.completed_directory.trim(),
        error_directory: s.error_directory.trim(),
        upload_endpoint: s.upload_endpoint.trim(),
        check_interval_seconds: parseNum(s.check_interval_seconds, DEFAULT_CONFIG.check_interval_seconds),
        http_timeout_seconds: parseNum(s.http_timeout_seconds, DEFAULT_CONFIG.http_timeout_seconds),
        max_retries: parseNum(s.max_retries, DEFAULT_CONFIG.max_retries),
        retry_delay_seconds: parseNum(s.retry_delay_seconds, DEFAULT_CONFIG.retry_delay_seconds),
        autostart: DEFAULT_CONFIG.autostart,
        incremental_upload: DEFAULT_CONFIG.incremental_upload,
    }
}

function endpointError(v: string): string {
    const s = v.trim()
    const hostAllowList = ['localhost', '127.0.0.1', '::1']
    let u: URL
    try {
        u = new URL(s)
    } catch {
        return 'La URL del servidor debe tener el formato https://servidor/ruta'
    }
    if ((u.protocol !== 'http:' && u.protocol !== 'https:') || u.host === '')
        return 'La URL del servidor debe tener el formato https://servidor/ruta'
    if (u.protocol === 'http:' && !hostAllowList.includes(u.hostname))
        return 'El servidor remoto exige https:// (http:// solo está permitido para localhost)'
    return ''
}

function intError(s: string): string {
    if (s.trim() === '') return 'Debe ser un número entero'
    const n = Number(s.trim())
    if (!Number.isInteger(n)) return 'Debe ser un número entero'
    return ''
}

// validateForm devuelve los errores por campo aplicando las mismas reglas que
// config.Validate() en Go (rangos, carpetas distintas y http solo localhost).
export function validateForm(s: FormState): FieldErrors {
    const errors: FieldErrors = {}
    const w = s.directory_to_watch.trim()
    const c = s.completed_directory.trim()
    const e = s.error_directory.trim()

    if (!w) errors.directory_to_watch = 'La carpeta a monitorear no puede estar vacía'
    if (!c) errors.completed_directory = 'La carpeta de completados no puede estar vacía'
    if (!e) errors.error_directory = 'La carpeta de errores no puede estar vacía'

    if (w && w === c) errors.directory_to_watch = 'La carpeta a monitorear debe ser distinta de la de completados'
    if (w && w === e) errors.directory_to_watch = 'La carpeta a monitorear debe ser distinta de la de errores'
    if (c && c === e) errors.completed_directory = 'La carpeta de completados debe ser distinta de la de errores'

    const ep = endpointError(s.upload_endpoint)
    if (ep) errors.upload_endpoint = ep

    const fields: Array<{ key: FormKey; min: number; max: number; label: string }> = [
        { key: 'check_interval_seconds', min: 5, max: 3600, label: 'El intervalo de revisión' },
        { key: 'http_timeout_seconds', min: 1, max: 600, label: 'El tiempo de espera HTTP' },
        { key: 'max_retries', min: 0, max: 100, label: 'Los reintentos' },
        { key: 'retry_delay_seconds', min: 0, max: 3600, label: 'La espera entre reintentos' },
    ]
    for (const f of fields) {
        if (s[f.key].trim() === '') continue
        const badInt = intError(s[f.key])
        if (badInt) {
            errors[f.key] = badInt
            continue
        }
        const n = Number(s[f.key].trim())
        if (n < f.min || n > f.max) {
            errors[f.key] = `${f.label} debe estar entre ${f.min} y ${f.max}`
        }
    }

    return errors
}