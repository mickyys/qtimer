import {Input} from '@/components/ui/input'
import {Label} from '@/components/ui/label'
import {Button} from '@/components/ui/button'
import {FolderOpen} from 'lucide-react'
import {PickFolder} from '../../wailsjs/go/main/App'

// Campo de carpeta con selector nativo (Task 05). El picker lo abre el
// binding PickFolder() con runtime.OpenDirectoryDialog del lado Go.
export function FolderField({label, value, error, disabled, onChange}: {
    label: string
    value: string
    error?: string
    disabled?: boolean
    onChange: (v: string) => void
}) {
    const pick = async () => {
        try {
            const p = await PickFolder()
            if (p) onChange(p)
        } catch {
            // El diálogo puede fallar en entornos restringidos; el usuario
            // siempre puede escribir la ruta a mano.
        }
    }

    return (
        <div className="grid gap-1.5">
            <Label>{label}</Label>
            <div className="flex gap-2">
                <Input
                    value={value}
                    placeholder="C:\ruta\a\la\carpeta"
                    aria-invalid={!!error}
                    disabled={disabled}
                    onChange={e => onChange(e.target.value)}
                />
                <Button type="button" variant="outline" disabled={disabled} onClick={pick}>
                    <FolderOpen/> Examinar
                </Button>
            </div>
            {error && <p className="text-xs text-destructive">{error}</p>}
        </div>
    )
}