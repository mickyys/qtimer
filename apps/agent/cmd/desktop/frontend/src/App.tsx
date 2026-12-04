import {useEffect, useState} from 'react'
import {Activity, Cloud, Settings, LayoutDashboard, RefreshCw, Pause, Play, FileText, FolderSync, Clock, Fingerprint, AlertTriangle, Save, Rocket} from 'lucide-react'
import {cn} from '@/lib/utils'
import {Button} from '@/components/ui/button'
import {Badge} from '@/components/ui/badge'
import {Separator} from '@/components/ui/separator'
import {Card, CardContent, CardDescription, CardHeader, CardTitle} from '@/components/ui/card'
import {Switch} from '@/components/ui/switch'
import {Onboarding} from '@/components/Onboarding'
import {ConfigForm} from '@/components/ConfigForm'
import {EventsOn} from '../wailsjs/runtime/runtime'
import {Config as GetConfig, Files as GetFiles, InstallService, Logs as GetLogs, RestartService, ServiceStatus, StartService, Status as GetStatus, StopService, ReadConfig, HasValidConfig, InstallationID, SaveConfig, GetAutostart, SetAutostart} from '../wailsjs/go/main/App'
import {formatBytes, formatDateTime, formatRelativeTime, fileExtension} from '@/lib/format'
import {FileStatus, STATUS_BADGE, STATUS_DOT, STATUS_LABEL, FileEntry} from '@/lib/status'
import {DEFAULT_CONFIG, FormState, FieldErrors, toForm, fromForm, validateForm} from '@/lib/config'
import './App.css'

type View = 'dashboard' | 'config' | 'activity'

interface SvcStatus {
    running: boolean
    state: string
    pid: number
    error?: string
    service_installed?: boolean
    service_error?: string
}

interface NavItem {
    id: View
    label: string
    icon: React.ReactNode
}

const NAV: NavItem[] = [
    {id: 'dashboard', label: 'Dashboard', icon: <LayoutDashboard className="size-4"/>},
    {id: 'config', label: 'Configuración', icon: <Settings className="size-4"/>},
    {id: 'activity', label: 'Actividad', icon: <Activity className="size-4"/>},
]

interface Snapshot {
    loading: boolean
    status?: { pending: number; processing: number; failed: number; completed: number; processing_files: string[]; last_sync?: string }
    config?: { directory_to_watch: string }
    files: FileEntry[]
    svc?: SvcStatus
}

async function refresh(): Promise<Snapshot> {
    const snap: Snapshot = {loading: false, files: []}
    let agent: Awaited<ReturnType<typeof GetStatus>> | null = null
    try {
        const [s, c, f] = await Promise.allSettled([GetStatus(), ReadConfig(), GetFiles()])
        if (s.status === 'fulfilled') {
            agent = s.value
            snap.status = {
                pending: s.value.pending,
                processing: s.value.processing,
                failed: s.value.failed,
                completed: s.value.completed,
                processing_files: s.value.processing_files,
                last_sync: s.value.last_sync || undefined,
            }
        }
        if (c.status === 'fulfilled') snap.config = {directory_to_watch: c.value.directory_to_watch}
        if (f.status === 'fulfilled') {
            snap.files = Object.entries(f.value).map(([path, fs]: [string, any]) => ({
                path,
                hash: fs.hash ?? '',
                file_name: fs.file_name || path.split(/[\\/]/).pop() || path,
                file_size: fs.file_size || 0,
                last_update: fs.last_update || '',
                processed_at: fs.processed_at || null,
                status: (fs.status as FileStatus) || 'Pending',
                retry_count: fs.retry_count || 0,
                error: fs.error || null,
            }))
        }
    } catch {
        // El servicio puede no estar corriendo; la UI degrada.
    }
    try {
        snap.svc = await ServiceStatus()
    } catch {
        snap.svc = {running: false, state: 'unavailable', pid: 0, error: 'sin conexión con el servicio'}
    }
    if (agent) {
        snap.svc.service_installed = agent.service_installed ?? false
        snap.svc.service_error = agent.service_error || undefined
    }
    return snap
}

function svcVariant(state?: string): 'good' | 'bad' | 'warn' {
    if (!state || state === 'unavailable') return 'warn'
    if (state === 'running' || state === 'started') return 'good'
    if (state === 'stopped' || state === 'paused') return 'bad'
    return 'warn'
}

function syncLabel(s?: {pending: number; processing: number; failed: number}): {text: string; dot: string} {
    if (!s) return {text: 'Verificando…', dot: 'animate-pulse bg-amber-400'}
    if (s.processing > 0) return {text: 'Sincronizando…', dot: 'animate-pulse bg-blue-500'}
    if (s.pending > 0) return {text: 'Hay archivos pendientes', dot: 'bg-amber-400'}
    if (s.failed > 0) return {text: 'Con errores', dot: 'animate-pulse bg-red-500'}
    return {text: 'Todo sincronizado', dot: 'bg-emerald-500'}
}

function App() {
    const [view, setView] = useState<View>('dashboard')
    const [snap, setSnap] = useState<Snapshot>({loading: true, files: []})
    const [paused, setPaused] = useState(false)
    const [svcBusy, setSvcBusy] = useState(false)
    const [svcMsg, setSvcMsg] = useState<string | null>(null)
    const [boot, setBoot] = useState<'pending' | 'onboarding' | 'ready'>('pending')

    const reload = async () => {
        const s = await refresh()
        setSnap(s)
    }

    const serviceAction = async (fn: () => Promise<void>, label: string) => {
        setSvcBusy(true)
        setSvcMsg(null)
        try {
            await fn()
            setSvcMsg(`${label}: OK`)
        } catch (e) {
            setSvcMsg(`${label}: ${String(e)}`)
        } finally {
            setSvcBusy(false)
            reload()
        }
    }

    useEffect(() => {
        let alive = true
        ;(async () => {
            try {
                const ok = await HasValidConfig()
                if (alive) setBoot(ok ? 'ready' : 'onboarding')
            } catch {
                if (alive) setBoot('onboarding')
            }
        })()
        return () => {
            alive = false
        }
    }, [])

    useEffect(() => {
        if (boot !== 'ready') return
        reload()
        const iv = setInterval(reload, 3000)
        const push = (label: string) => () => setView(label === 'Ver actividad' ? 'activity' : label === 'Configuración' ? 'config' : 'dashboard')
        const unsubs = [
            EventsOn('tray:open', push('Abrir Uploader')),
            EventsOn('tray:activity', push('Ver actividad')),
            EventsOn('tray:settings', push('Configuración')),
            EventsOn('tray:pause', () => setPaused(p => !p)),
            EventsOn('tray:restart', () => serviceAction(RestartService, 'Reiniciar servicio')),
        ]
        return () => {
            clearInterval(iv)
            unsubs.forEach(u => u())
        }
    }, [boot])

    if (boot === 'pending') {
        return (
            <div className="flex h-screen w-screen items-center justify-center bg-background">
                <RefreshCw className="size-6 animate-spin text-muted-foreground"/>
            </div>
        )
    }

    if (boot === 'onboarding') {
        return <Onboarding onDone={() => {
            setBoot('ready')
            reload()
        }}/>
    }

    return (
        <div className="flex h-screen w-screen overflow-hidden">
            <aside className="flex w-56 shrink-0 flex-col border-r bg-background">
                <div className="flex items-center gap-2 px-4 py-4">
                    <h1 className="text-xl font-black" style={{fontFamily: "'Righteous', sans-serif", lineHeight: 1.2}}>
                        <span className="text-red-600">QUINTA</span><span className="text-foreground">TIMER</span>
                    </h1>
                </div>
                <Separator/>
                <nav className="flex flex-col gap-1 p-2">
                    {NAV.map(item => (
                        <Button
                            key={item.id}
                            variant="ghost"
                            className={cn('justify-start gap-2', view === item.id && 'bg-accent text-accent-foreground')}
                            onClick={() => setView(item.id)}
                        >
                            {item.icon}
                            {item.label}
                        </Button>
                    ))}
                </nav>
                <div className="mt-auto p-4">
                    <div className="flex items-center gap-2 text-xs text-muted-foreground">
                        {paused ? <Pause className="size-3.5"/> : <Cloud className="size-3.5"/>}
                        {paused ? 'Pausado' : syncLabel(snap.status).text}
                    </div>
                </div>
            </aside>

            <main className="flex flex-1 flex-col overflow-y-auto">
                {view === 'dashboard' && <Dashboard snap={snap} svcBusy={svcBusy} svcMsg={svcMsg} onAction={serviceAction} onPause={setPaused} paused={paused}/>}
                {view === 'config' && <Config onSaved={reload} svcBusy={svcBusy} svcMsg={svcMsg} onAction={serviceAction}/>}
                {view === 'activity' && <Activity0 files={snap.files} lastSync={snap.status?.last_sync}/>}
            </main>
        </div>
    )
}

function Dashboard({snap, svcBusy, svcMsg, onAction, paused, onPause}: {
    snap: Snapshot
    svcBusy: boolean
    svcMsg: string | null
    onAction: (fn: () => Promise<void>, label: string) => Promise<void>
    paused: boolean
    onPause: (v: boolean) => void
}) {
    const st = snap.status
    const sv = snap.svc
    const variant = svcVariant(sv?.state)
    const sync = syncLabel(st)
    const recent = [...snap.files]
        .sort((a, b) => (b.last_update || '').localeCompare(a.last_update || ''))
        .slice(0, 8)

    const metric = (label: string, value: React.ReactNode, tone: string) => (
        <Card>
            <CardHeader className="pb-2">
                <CardDescription>{label}</CardDescription>
                <CardTitle className={cn('text-2xl tabular-nums', tone)}>{value}</CardTitle>
            </CardHeader>
        </Card>
    )

    return (
        <div className="flex flex-col gap-6 p-6">
            <header>
                <h1 className="text-2xl font-semibold tracking-tight">Dashboard</h1>
                <p className="text-sm text-muted-foreground">Estado de la sincronización hacia QuintaTimer.</p>
            </header>

            <Card className="border-sky-100 bg-gradient-to-r from-slate-50 to-white">
                <CardContent className="flex flex-wrap items-center justify-between gap-4 py-5">
                    <div className="flex items-center gap-4">
                        <span className={cn('size-10 rounded-full', {
                            'bg-emerald-100': variant === 'good',
                            'bg-red-100': variant === 'bad',
                            'bg-amber-100': variant === 'warn',
                        })} />
                        <div>
                            <div className="flex items-center gap-2 text-lg font-semibold">
                                {variant === 'good' ? '🟢' : variant === 'bad' ? '🔴' : '⚠️'}{' '}
                                {variant === 'good' ? 'Servicio funcionando' : variant === 'bad' ? 'Servicio detenido' : 'Servicio con problemas'}
                                {svcBusy && <RefreshCw className="size-4 animate-spin text-muted-foreground"/>}
                            </div>
                            {sv?.error ? <p className="text-xs text-red-600">{sv.error}</p> : <p className="text-xs text-muted-foreground">{st?.processing_files?.length ? `${st.processing_files.length} en proceso` : 'Servicio disponible'}</p>}
                        </div>
                    </div>
                    <div className="flex gap-2">
                        {sv?.service_installed !== false && (
                            <Button size="sm" variant="outline" disabled={svcBusy} onClick={() => onAction(StopService, 'Detener servicio')}><Pause className="size-4"/> Detener</Button>
                        )}
                        {sv?.service_installed !== false && (
                            <Button size="sm" variant="outline" disabled={svcBusy} onClick={() => onAction(StartService, 'Iniciar servicio')}><Play className="size-4"/> Iniciar</Button>
                        )}
                        <Button size="sm" disabled={svcBusy} onClick={() => onAction(RestartService, 'Reiniciar servicio')}><RefreshCw className="size-4"/> Reiniciar</Button>
                        {sv?.service_installed === false && (
                            <Button size="sm" disabled={svcBusy} onClick={() => onAction(InstallService, 'Instalar servicio')}><RefreshCw className="size-4"/> Instalar</Button>
                        )}
                    </div>
                </CardContent>
                {svcMsg && <div className="border-t px-5 py-2 text-xs text-muted-foreground">{svcMsg}</div>}
            </Card>

            <div className="flex items-center gap-2 text-sm">
                <span className={cn('size-2.5 rounded-full', sync.dot)}/>
                <span className="font-medium">{sync.text}</span>
                {st?.last_sync && <span className="text-xs text-muted-foreground">· Última sincronización {formatRelativeTime(st.last_sync)}</span>}
            </div>

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                {metric('Pendientes', st ? st.pending : '–', 'text-amber-500')}
                {metric('Procesando', st ? st.processing : '–', 'text-blue-500')}
                {metric('Completados', st ? st.completed : '–', 'text-emerald-600')}
                {metric('Con error', st ? st.failed : '–', 'text-red-600')}
            </div>

            <Card>
                <CardHeader>
                    <CardTitle className="text-base">Carpeta sincronizada</CardTitle>
                    <CardDescription>Directorio que el servicio vigila.</CardDescription>
                </CardHeader>
                <CardContent className="flex items-center gap-2 text-sm">
                    <FolderSync className="size-4 text-muted-foreground"/>
                    <span className="font-mono text-xs">{snap.config?.directory_to_watch || 'Cargando…'}</span>
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="flex-row items-center justify-between space-y-0">
                    <CardTitle className="text-base">Actividad reciente</CardTitle>
                    <Button variant="outline" size="sm" onClick={() => onPause(!paused)}>
                        {paused ? <Play className="size-4"/> : <Pause className="size-4"/>}
                        {paused ? 'Reanudar' : 'Pausar'}
                    </Button>
                </CardHeader>
                <CardContent className="space-y-1">
                    {recent.length === 0 ?
                        <p className="text-sm text-muted-foreground">Sin actividad todavía.</p> :
                        recent.map(f => <FileRow key={f.path} f={f}/>)}
                </CardContent>
            </Card>
        </div>
    )
}

function FileRow({f}: { f: FileEntry }) {
    return (
        <div className="flex items-center gap-3 rounded border bg-muted/20 px-3 py-2">
            <FileIcon name={f.file_name}/>
            <div className="min-w-0 flex-1">
                <div className="truncate text-sm font-medium">{f.file_name}</div>
                <div className="truncate text-xs text-muted-foreground">{f.path}</div>
            </div>
            <Badge variant={STATUS_BADGE[f.status]} className="gap-1">
                <span className={cn('size-1.5 rounded-full', STATUS_DOT[f.status])}/>
                {STATUS_LABEL[f.status]}
            </Badge>
        </div>
    )
}

function FileIcon({name}: { name: string }) {
    const icons: Record<string, React.ReactNode> = {
        png: <FileText className="size-4 text-sky-500"/>,
        jpg: <FileText className="size-4 text-sky-500"/>,
        jpeg: <FileText className="size-4 text-sky-500"/>,
        pdf: <FileText className="size-4 text-red-500"/>,
        zip: <FileText className="size-4 text-amber-500"/>,
    }
    return icons[fileExtension(name).toLowerCase()] || <FileText className="size-4 text-muted-foreground"/>
}

function Config({onSaved, svcBusy, svcMsg, onAction}: {
    onSaved: () => void
    svcBusy: boolean
    svcMsg: string | null
    onAction: (fn: () => Promise<void>, label: string) => Promise<void>
}) {
    const [state, setState] = useState<FormState>(toForm(DEFAULT_CONFIG))
    const [errors, setErrors] = useState<FieldErrors>({})
    const [installId, setInstallId] = useState<string | null>(null)
    const [msg, setMsg] = useState<{kind: 'ok' | 'err'; text: string} | null>(null)
    const [saving, setSaving] = useState(false)
    const [startupAutostart, setStartupAutostart] = useState(DEFAULT_CONFIG.autostart)
    const [incremental, setIncremental] = useState(DEFAULT_CONFIG.incremental_upload)
    const [autoMsg, setAutoMsg] = useState<{kind: 'ok' | 'err'; text: string} | null>(null)

    useEffect(() => {
        let alive = true
        ;(async () => {
            try {
                const cfg = await ReadConfig()
                if (alive) setState(toForm(cfg ?? DEFAULT_CONFIG))
                if (alive) setStartupAutostart(cfg?.autostart ?? DEFAULT_CONFIG.autostart)
                if (alive) setIncremental(cfg?.incremental_upload ?? DEFAULT_CONFIG.incremental_upload)
            } catch {
                // Sin configuración leíble: el formulario queda en blanco.
            }
            try {
                const id = await InstallationID()
                if (alive) setInstallId(id)
            } catch {
                if (alive) setInstallId(null)
            }
        })()
        return () => {
            alive = false
        }
    }, [])

    const toggleAutostart = async (v: boolean) => {
        setStartupAutostart(v)
        setAutoMsg({kind: 'ok', text: v ? 'Activando…' : 'Desactivando…'})
        try {
            await SetAutostart(v)
            setAutoMsg({kind: 'ok', text: v ? 'Se iniciará con Windows al encender el equipo.' : 'Ya no se iniciará con Windows.'})
        } catch (e) {
            setStartupAutostart(!v)
            setAutoMsg({kind: 'err', text: String(e)})
        }
    }

    const save = async () => {
        const fieldErrors = validateForm(state)
        setErrors(fieldErrors)
        if (Object.keys(fieldErrors).length > 0) {
            setMsg({kind: 'err', text: 'Revisa los campos marcados.'})
            return
        }
        setSaving(true)
        setMsg(null)
        try {
            const payload = fromForm(state)
            payload.autostart = startupAutostart
            payload.incremental_upload = incremental
            await SaveConfig(payload)
            setMsg({kind: 'ok', text: 'Configuración guardada. El servicio la aplica en su próxima revisión.'})
            onSaved()
        } catch (e) {
            setMsg({kind: 'err', text: String(e)})
        } finally {
            setSaving(false)
        }
    }

    return (
        <div className="flex flex-col gap-6 p-6">
            <header>
                <h1 className="text-2xl font-semibold tracking-tight">Configuración</h1>
                <p className="text-sm text-muted-foreground">
                    La misma configuración que usa el Windows Service. Se guarda de forma segura y se comparte automáticamente.
                </p>
            </header>

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2"><Settings className="size-4"/> Parámetros</CardTitle>
                    <CardDescription>Carpetas y comportamiento de la subida.</CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <ConfigForm state={state} errors={errors} mode="full" disabled={saving} onChange={setState}/>
                    <div className="flex items-center justify-between gap-4 rounded-md border p-3">
                        <div>
                            <p className="text-sm font-medium">Subir solo registros nuevos</p>
                            <p className="text-xs text-muted-foreground">
                                Envía únicamente los corredores nuevos o modificados (identificados por chip y dorsal) en lugar del archivo completo. Se aplica al guardar.
                            </p>
                        </div>
                        <Switch
                            checked={incremental}
                            onCheckedChange={setIncremental}
                            disabled={saving}
                            aria-label="Subir solo registros nuevos"
                        />
                    </div>
                    <div className="flex items-center gap-2">
                        <Button disabled={saving} onClick={save}>
                            <Save/> {saving ? 'Guardando…' : 'Guardar cambios'}
                        </Button>
                        {msg && <span className={cn('text-xs', msg.kind === 'ok' ? 'text-emerald-600' : 'text-red-600')}>{msg.text}</span>}
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2"><Rocket className="size-4"/> Tipo de inicio</CardTitle>
                    <CardDescription>Comportamiento de la aplicación al iniciar sesión en Windows.</CardDescription>
                </CardHeader>
                <CardContent>
                    <div className="flex items-center justify-between gap-4">
                        <div>
                            <p className="text-sm font-medium">Iniciar con Windows</p>
                            <p className="text-xs text-muted-foreground">
                                Al activarla, la aplicación arranca automáticamente oculta en el System Tray cuando inicias sesión.
                            </p>
                        </div>
                        <Switch
                            checked={startupAutostart}
                            onCheckedChange={toggleAutostart}
                            disabled={saving}
                            aria-label="Iniciar con Windows"
                        />
                    </div>
                    {autoMsg && <p className={cn('mt-2 text-xs', autoMsg.kind === 'ok' ? 'text-emerald-600' : 'text-red-600')}>{autoMsg.text}</p>}
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2"><Fingerprint className="size-4"/> ID de instalación</CardTitle>
                    <CardDescription>Identificador único de este equipo. Se envía en cada subida como header X-Installation-Id.</CardDescription>
                </CardHeader>
                <CardContent>
                    <span className="font-mono text-xs">{installId || 'Cargando…'}</span>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2"><AlertTriangle className="size-4"/> Reiniciar servicio</CardTitle>
                    <CardDescription>Necesario para aplicar cambios en el intervalo de revisión.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Button variant="outline" disabled={svcBusy} onClick={() => onAction(RestartService, 'Reiniciar servicio')}>
                        <RefreshCw className="size-4"/> Reiniciar
                    </Button>
                    {svcMsg && <p className="mt-2 text-xs text-muted-foreground">{svcMsg}</p>}
                </CardContent>
            </Card>
        </div>
    )
}

function Activity0({files, lastSync}: { files: FileEntry[]; lastSync?: string }) {
    const sorted = [...files].sort((a, b) => (b.last_update || '').localeCompare(a.last_update || ''))
    return (
        <div className="flex flex-col gap-6 p-6">
            <header>
                <h1 className="text-2xl font-semibold tracking-tight">Actividad</h1>
                <p className="text-sm text-muted-foreground">
                    Historial de archivos procesados.
                    {lastSync && <> · Última sincronización {formatDateTime(lastSync)}</>}
                </p>
            </header>

            <Card>
                <CardHeader><CardTitle className="text-base">Historial</CardTitle></CardHeader>
                <CardContent className="overflow-x-auto">
                    {sorted.length === 0 ?
                        <p className="text-sm text-muted-foreground">Sin actividad todavía.</p> :
                        <table className="w-full border-collapse text-sm">
                            <thead>
                            <tr className="border-b text-left text-xs text-muted-foreground">
                                <th className="py-2 pr-3 font-medium">Archivo</th>
                                <th className="py-2 pr-3 font-medium">Ext</th>
                                <th className="py-2 pr-3 font-medium">Tamaño</th>
                                <th className="py-2 pr-3 font-medium">Fecha</th>
                                <th className="py-2 pr-3 font-medium">Estado</th>
                                <th className="py-2 pr-3 font-medium">Reintentos</th>
                                <th className="py-2 font-medium">Error</th>
                            </tr>
                            </thead>
                            <tbody>
                            {sorted.map(f => (
                                <tr key={f.path} className="border-b last:border-0 align-top">
                                    <td className="py-2 pr-3">
                                        <div className="flex items-center gap-2">
                                            <FileIcon name={f.file_name}/>
                                            <div>
                                                <div className="font-medium">{f.file_name}</div>
                                                <div className="text-xs text-muted-foreground">{f.path}</div>
                                            </div>
                                        </div>
                                    </td>
                                    <td className="py-2 pr-3 text-xs text-muted-foreground">{fileExtension(f.file_name)}</td>
                                    <td className="py-2 pr-3 tabular-nums">{formatBytes(f.file_size)}</td>
                                    <td className="py-2 pr-3 text-muted-foreground">
                                        <div className="flex items-center gap-1.5"><Clock className="size-3.5"/> {formatDateTime(f.last_update)}</div>
                                    </td>
                                    <td className="py-2 pr-3">
                                        <Badge variant={STATUS_BADGE[f.status]} className="gap-1">
                                            <span className={cn('size-1.5 rounded-full', STATUS_DOT[f.status])}/>
                                            {STATUS_LABEL[f.status]}
                                        </Badge>
                                    </td>
                                    <td className="py-2 pr-3 tabular-nums">{f.retry_count}</td>
                                    <td className="py-2 max-w-[240px] truncate text-xs text-red-600" title={f.error || undefined}>
                                        {f.error || (f.status === 'Failed' ? 'Fallo de subida' : '—')}
                                    </td>
                                </tr>
                            ))}
                            </tbody>
                        </table>}
                </CardContent>
            </Card>

            <Card>
                <CardHeader><CardTitle className="flex items-center gap-2"><Activity className="size-4"/> Registro del servicio</CardTitle></CardHeader>
                <CardContent><LogsPanel/></CardContent>
            </Card>
        </div>
    )
}

function LogsPanel() {
    const [logs, setLogs] = useState<string[]>([])
    useEffect(() => {
        let alive = true
        const load = async () => {
            try {
                const l = await GetLogs(60)
                if (alive) setLogs(l)
            } catch {
                if (alive) setLogs([])
            }
        }
        load()
        const iv = setInterval(load, 5000)
        return () => {
            alive = false
            clearInterval(iv)
        }
    }, [])
    return (
        <pre className="max-h-64 overflow-auto rounded border bg-muted/30 p-3 text-xs leading-tight text-muted-foreground">
            {logs.length === 0 ? 'Sin registros disponibles.' : logs.map((l, i) => <div key={i}>{l}</div>)}
        </pre>
    )
}

export default App