import {Input} from '@/components/ui/input'
import {FolderField} from './FolderField'
import {FormState, FieldErrors, FormKey} from '@/lib/config'

// Formulario de configuración compartido entre el onboarding (modo "basic"):
// carpetas + endpoint, y la vista Configuración (modo "full"): las ocho
// opciones. La validación corre en el padre con validateForm().
export function ConfigForm({state, errors, mode, disabled, onChange}: {
    state: FormState
    errors: FieldErrors
    mode: 'basic' | 'full'
    disabled?: boolean
    onChange: (next: FormState) => void
}) {
    const set = (k: FormKey) => (v: string) => onChange({...state, [k]: v})

    return (
        <div className="grid gap-4">
            <FolderField
                label="Carpeta a monitorear"
                value={state.directory_to_watch}
                error={errors.directory_to_watch}
                disabled={disabled}
                onChange={set('directory_to_watch')}
            />
            <FolderField
                label="Carpeta de completados"
                value={state.completed_directory}
                error={errors.completed_directory}
                disabled={disabled}
                onChange={set('completed_directory')}
            />
            <FolderField
                label="Carpeta de errores"
                value={state.error_directory}
                error={errors.error_directory}
                disabled={disabled}
                onChange={set('error_directory')}
            />

            <div className="grid gap-1.5">
                <label className="text-sm leading-none font-medium">URL del servidor</label>
                <Input
                    value={state.upload_endpoint}
                    placeholder="https://api.quintatimer.cl/api/events/upload"
                    aria-invalid={!!errors.upload_endpoint}
                    disabled={disabled}
                    onChange={e => set('upload_endpoint')(e.target.value)}
                />
                {errors.upload_endpoint && <p className="text-xs text-destructive">{errors.upload_endpoint}</p>}
            </div>

            {mode === 'full' && (
                <>
                    <NumberField
                        label="Intervalo de revisión (segundos)"
                        value={state.check_interval_seconds}
                        error={errors.check_interval_seconds}
                        hint="Los cambios en este valor se aplican al reiniciar el servicio."
                        disabled={disabled}
                        onChange={set('check_interval_seconds')}
                    />
                    <NumberField
                        label="Tiempo de espera HTTP (segundos)"
                        value={state.http_timeout_seconds}
                        error={errors.http_timeout_seconds}
                        disabled={disabled}
                        onChange={set('http_timeout_seconds')}
                    />
                    <NumberField
                        label="Reintentos"
                        value={state.max_retries}
                        error={errors.max_retries}
                        disabled={disabled}
                        onChange={set('max_retries')}
                    />
                    <NumberField
                        label="Espera entre reintentos (segundos)"
                        value={state.retry_delay_seconds}
                        error={errors.retry_delay_seconds}
                        disabled={disabled}
                        onChange={set('retry_delay_seconds')}
                    />
                </>
            )}
        </div>
    )
}

function NumberField({label, value, error, hint, disabled, onChange}: {
    label: string
    value: string
    error?: string
    hint?: string
    disabled?: boolean
    onChange: (v: string) => void
}) {
    return (
        <div className="grid gap-1.5">
            <label className="text-sm leading-none font-medium">{label}</label>
            <Input
                type="number"
                value={value}
                aria-invalid={!!error}
                disabled={disabled}
                onChange={e => onChange(e.target.value)}
            />
            {error ? (
                <p className="text-xs text-destructive">{error}</p>
            ) : hint ? (
                <p className="text-xs text-muted-foreground">{hint}</p>
            ) : null}
        </div>
    )
}