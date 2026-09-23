# Tarea 04 — Dashboard (estado, actividad, métricas, errores)

**Fase 4** · Implementar la pantalla principal de la aplicación.

## Objetivo

Mostrar el estado de sincronización con una experiencia tipo OneDrive/Dropbox/Google Drive. Interfaz profesional y simple, orientada a usuarios no técnicos. NO copiar visualmente ninguna aplicación.

## Requisitos

### Estado del servicio

- `🟢 Servicio funcionando`
- `🔴 Servicio detenido`
- `⚠️ Servicio con problemas`
- Acciones: iniciar, detener, reiniciar (usa la capa de la Tarea 03).

### Pantalla principal (Dashboard)

- Indicador "Todo sincronizado" / en proceso / con errores.
- Carpeta sincronizada (ruta).
- Última sincronización (fecha/hora).
- Actividad reciente (lista con icono de archivo, nombre y estado).
- Métricas útiles:
  - archivos pendientes
  - archivos procesando
  - archivos completados
  - archivos con error
  - última sincronización
  - estado del servicio

### Estados

Usar los estados reales existentes, NO inventar otros:

- `Pending` → visualmente "Pendiente"
- `Processing` → visualmente "Procesando"
- `Completed` → visualmente "Completado"
- `Failed` → visualmente "Error"

La traducción visual NO modifica el modelo interno.

### Actividad / Historial

Vista de archivos procesados mostrando, cuando la información esté disponible:

- nombre
- extensión
- tamaño
- fecha
- estado
- cantidad de reintentos
- error
- fecha de procesamiento

IMPORTANTE: no inventar información que actualmente no exista. Si `state.State` no tiene campos suficientes (p. ej. tamaño, fecha de procesamiento), documentar qué campos convendría agregar y proponerlos ANTES de modificar el modelo.

### Consideraciones sobre el modelo de estado

El `state.go` actual guarda por archivo: `hash`, `last_update`, `status`, `retry_count`, `error`.
Identificar qué información falta para la UI (por ejemplo tamaño del archivo, fecha de completado, ruta destino) y proponer los campos nuevos de forma acotada y con preservación de compatibilidad (`state.json` debe seguir cargando únicamente con los campos existentes).

### Propuesta de campos (implementada)

Gaps identificados entre el modelo y la UI, y la propuesta acordada:

| UI necesita | No existe en `state.go` | Propuesta |
| --- | --- | --- |
| Nombre del archivo (historial) | Los estados se indexan por ruta completa; el nombre se puede derivar en UI, pero ante archivo movido/eliminado se pierde en historial. | `file_name` (string, `omitempty`) en `FileState`, rellenado por `processor`. |
| Tamaño del archivo | No se guarda. | `file_size` (int64, `omitempty`) en `FileState`, rellenado por `processor`. |
| Fecha de procesamiento (completado/fallo) | Solo existe `last_update` (última transición). Se podía **derivar**: al pasar a `Completed`/`Failed`, `last_update` ≈ fecha de procesamiento. | `processed_at` (time.Time, `omitempty`) en `FileState`, cargado al alcanzar estado terminal (`Completed`/`Failed`). |
| Última sincronización (dashboard) | No existe; se podía derivar de `last_update` máximo. | `last_sync` (time.Time, `omitempty`) a nivel de `State`, actualizado al final de cada ciclo de escaneo/procesamiento. |

Compatibilidad: todos los campos nuevos son `omitempty` con valor cero como default. Un `state.json` escrito sin estos campos sigue cargando sin cambios.

## Criterios de aceptación

- Dashboard muestra estado, carpeta, última sincronización, actividad reciente y métricas.
- Estados reales traducidos visualmente sin alterar el modelo.
- Vista de historial completa con la información disponible.
- No se inventó información inexistente; si hay gaps, quedaron documentados como propuesta de campos.