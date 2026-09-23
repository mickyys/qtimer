export type FileStatus = 'Pending' | 'Processing' | 'Completed' | 'Failed'

export const STATUS_LABEL: Record<FileStatus, string> = {
    Pending: 'Pendiente',
    Processing: 'Procesando',
    Completed: 'Completado',
    Failed: 'Error',
}

export const STATUS_BADGE: Record<FileStatus, 'secondary' | 'default' | 'destructive'> = {
    Pending: 'secondary',
    Processing: 'default',
    Completed: 'default',
    Failed: 'destructive',
}

export const STATUS_DOT: Record<FileStatus, string> = {
    Pending: 'bg-muted-foreground',
    Processing: 'bg-blue-500',
    Completed: 'bg-emerald-500',
    Failed: 'bg-red-500',
}

export interface FileEntry {
    path: string
    hash: string
    file_name: string
    file_size: number
    last_update: string
    processed_at: string | null
    status: FileStatus
    retry_count: number
    error: string | null
}