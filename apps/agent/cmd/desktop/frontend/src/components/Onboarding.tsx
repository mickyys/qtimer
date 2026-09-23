import {useEffect, useState} from 'react'
import {Button} from '@/components/ui/button'
import {Card, CardContent, CardDescription, CardHeader, CardTitle} from '@/components/ui/card'
import {ConfigForm} from './ConfigForm'
import {FolderSync, CheckCircle2, ArrowRight, ShieldCheck} from 'lucide-react'
import {
    ReadConfig,
    SaveConfig,
    HasValidConfig,
    StartService,
    InstallationID,
} from '../../wailsjs/go/main/App'
import {DEFAULT_CONFIG, FormState, FieldErrors, toForm, fromForm, validateForm} from '@/lib/config'

// Onboarding de la primera ejecución (Task 05): bienvenida → formulario
// (solo carpetas y endpoint) → confirmación con el ID de instalación.
export function Onboarding({onDone}: { onDone: () => void }) {
    const [step, setStep] = useState<'welcome' | 'form' | 'done'>('welcome')
    const [state, setState] = useState<FormState>(toForm(DEFAULT_CONFIG))
    const [errors, setErrors] = useState<FieldErrors>({})
    const [formError, setFormError] = useState<string | null>(null)
    const [saving, setSaving] = useState(false)
    const [installId, setInstallId] = useState('')
    const [startWarning, setStartWarning] = useState<string | null>(null)

    useEffect(() => {
        let alive = true
        ;(async () => {
            try {
                const cfg = await ReadConfig()
                if (alive) setState(toForm(cfg ?? DEFAULT_CONFIG))
            } catch {
                if (alive) setState(toForm(DEFAULT_CONFIG))
            }
        })()
        return () => {
            alive = false
        }
    }, [])

    const save = async () => {
        const fieldErrors = validateForm(state)
        setErrors(fieldErrors)
        if (Object.keys(fieldErrors).length > 0) {
            setFormError('Revisa los campos marcados.')
            return
        }
        setSaving(true)
        setFormError(null)
        setStartWarning(null)
        try {
            await SaveConfig(fromForm(state))
        } catch (e) {
            setFormError(String(e))
            setSaving(false)
            return
        }
        try {
            await HasValidConfig()
        } catch {
            // Solo informativo: la configuración ya quedó guardada.
        }
        // Arranque best-effort del servicio: si aún no está instalado no debe
        // bloquear el onboarding; el usuario puede iniciarlo desde la UI.
        try {
            await StartService()
        } catch {
            setStartWarning('No se pudo iniciar el servicio automáticamente. Podrás iniciarlo desde el dashboard.')
        }
        try {
            setInstallId(await InstallationID())
        } catch {
            setInstallId('')
        }
        setSaving(false)
        setStep('done')
    }

    if (step === 'welcome') {
        return (
            <div className="flex min-h-screen items-center justify-center bg-background p-6">
                <Card className="w-full max-w-lg">
                    <CardHeader>
                        <CardTitle className="flex items-center gap-2 text-xl">
                            <ShieldCheck className="size-5 text-emerald-600"/> Bienvenido a QuintaTimer Uploader
                        </CardTitle>
                        <CardDescription>
                            Configura dónde mira el servicio tus archivos y hacia dónde los sube.
                            Esto se aplica una sola vez; después puedes cambiarlo desde Configuración.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-3">
                        <ul className="grid gap-2 text-sm text-muted-foreground">
                            <li className="flex items-center gap-2"><FolderSync className="size-4"/> Carpeta vigilada y dónde guardan los resultados.</li>
                            <li className="flex items-center gap-2"><ShieldCheck className="size-4"/> Un ID de instalación único identifica este equipo en cada subida.</li>
                        </ul>
                        <Button onClick={() => setStep('form')}>Comenzar <ArrowRight/></Button>
                    </CardContent>
                </Card>
            </div>
        )
    }

    if (step === 'form') {
        return (
            <div className="flex min-h-screen items-center justify-center bg-background p-6">
                <Card className="w-full max-w-xl">
                    <CardHeader>
                        <CardTitle>Configura tu primera sincronización</CardTitle>
                        <CardDescription>Elige las carpetas y revisa la URL del servidor.</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <ConfigForm state={state} errors={errors} mode="basic" disabled={saving} onChange={next => {
                            setState(next)
                        }}/>
                        {formError && <p className="text-sm text-destructive">{formError}</p>}
                        <div className="flex gap-2">
                            <Button variant="outline" disabled={saving} onClick={() => setStep('welcome')}>Atrás</Button>
                            <Button disabled={saving} onClick={save}>
                                {saving ? 'Guardando…' : 'Guardar y comenzar'}
                            </Button>
                        </div>
                    </CardContent>
                </Card>
            </div>
        )
    }

    return (
        <div className="flex min-h-screen items-center justify-center bg-background p-6">
            <Card className="w-full max-w-lg">
                <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-xl">
                        <CheckCircle2 className="size-5 text-emerald-600"/> ¡Listo!
                    </CardTitle>
                    <CardDescription>
                        La configuración quedó guardada en el equipo. El servicio la usará en su próxima revisión.
                    </CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-3">
                    {installId && (
                        <div className="rounded border bg-muted/30 p-3">
                            <div className="text-xs font-medium text-muted-foreground">ID de instalación</div>
                            <div className="font-mono text-xs">{installId}</div>
                        </div>
                    )}
                    {startWarning && <p className="text-sm text-amber-600">{startWarning}</p>}
                    <Button onClick={onDone}>Ir al dashboard <ArrowRight/></Button>
                </CardContent>
            </Card>
        </div>
    )
}