# Tarea 05 — Configuración visual y persistencia

**Fase 5** · Reemplazar la edición manual de `config.json` por una pantalla amigable.

## Objetivo

Que un usuario no técnico configure el agente desde la UI, con validación de valores, sin tocar JSON.

## Campos configurables

- **Carpeta a monitorear** — selector de carpeta de Windows.
- **Carpeta de completados** — selector de carpeta.
- **Carpeta de errores** — selector de carpeta.
- **Endpoint** — campo de texto (default `https://api.quintatimer.cl/api/events/upload`).
- **Intervalo de revisión** — número (default 60 segundos).
- **Timeout HTTP** — número (default 15 segundos).
- **Máximo de reintentos** — número (default 5).
- **Tiempo entre reintentos** — número (default 30 segundos).

## Validación

- Todos los valores deben validarse.
- No permitir guardar una configuración inválida.
- Definir reglas mínimas (rutas no vacías, endpoint URL válida/https según criterio acordado, números dentro de rangos razonables) y mostrarlas al usuario de forma clara.

## Persistencia

Según lo decidido en la Fase 1:

1. Mantener `config/config.json`, o
2. Mover a ubicación estándar de Windows, o
3. Nueva capa de configuración.

No romper compatibilidad sin razón. El Service debe seguir leyendo la misma configuración que la Desktop escribe.

## Installation ID

- Preparar la arquitectura para generar un identificador único por instalación (`installation_id = UUID`).
- NO es autenticación. No implementar login, usuarios, cuentas, roles ni multi-tenancy.
- Guardarlo de forma persistente y estable entre reinicios/actualizaciones.

## Primera ejecución (onboarding)

- Pantalla de bienvenida: seleccionar carpeta a sincronizar, carpeta de completados, carpeta de errores y servidor.
- Botón "Guardar y comenzar".
- Pantalla de confirmación: "🟢 Uploader está funcionando. Tus archivos serán enviados automáticamente."
- Si ya hay configuración válida, saltar el onboarding.

## Criterios de aceptación

- La UI permite configurar los 8 campos con selectores y validación.
- No se puede guardar configuración inválida (valida y muestra error claro).
- La configuración guardada es la que efectivamente usa el Service (compatibilidad verificada).
- `installation_id` se genera una vez y persiste.
- El onboarding funciona para una instalación limpia y se omite si ya existe configuración válida.

## Implementación (estado actual)

### Ubicación de archivos

Decisión Fase 1 (#4) implementada en `apps/agent/internal/apppaths`:

| Archivo | Ruta Windows | Uso |
|---|---|---|
| `config.json` | `%ProgramData%\QuintaTimer\Uploader\config.json` | Compartida Service ↔ Desktop |
| `state.json` | `%ProgramData%\QuintaTimer\Uploader\state.json` | Estado de archivos |
| `logs/app.log` | `%ProgramData%\QuintaTimer\Uploader\logs\app.log` | Log del servicio |
| `installation_id` | `%ProgramData%\QuintaTimer\Uploader\installation_id` | UUID v4 estable |

En plataformas no-Windows (dev macOS) los cuatro archivos caen junto al ejecutable para poder probar localmente.

- El `installation_id` vive en el directorio compartido, no en LOCALAPPDATA: el Service lo necesita para las subidas y debe ser estable entre reinicios. Las prefs de UI del Desktop (aún sin campo) irán a `%LOCALAPPDATA%\QuintaTimer\Uploader\`; decisión documentada aquí, no implementada (sin código muerto).
- `MigrateLegacy()` migra idempotentemente `config/config.json`, `state.json` y `logs/app.log` del layout legacy junto al ejecutable a la ubicación nueva; solo copia si el destino no existe.

### Reglas de validación (espejo Go ↔ TypeScript)

- Las 3 carpetas no vacías y distintas entre sí.
- Endpoint: scheme http/https con host no vacío; `http://` solo para `localhost`, `127.0.0.1`, `::1` (el resto exige https).
- `check_interval_seconds` 5..3600 (default 60); `http_timeout_seconds` 1..600 (default 15); `max_retries` 0..100 (default 5); `retry_delay_seconds` 0..3600 (default 30).
- Mensajes en español, user-facing: Go junta todos con `"; "`; el frontend los muestra por campo (`src/lib/config.ts`).
- `config.Validate()` en Go es la fuente de verdad; el guardado falla si la config no valida.

### Service: aplicación de cambios sin reiniciar

- Al inicio de cada ciclo del ticker el Service re-lee `config.json` con `reloadConfig()`. Si falla la lectura o no cambió, conserva la anterior (log solo si cambia).
- El intervalo de revisión y el timeout se leen al arrancar, así que cambiar `check_interval_seconds` requiere reiniciar el servicio (la UI lo sugiere explícitamente en el campo y en la tarjeta "Reiniciar servicio").
- `LoadConfig` sigue siendo fatal al arrancar: el onboarding del Desktop crea la configuración antes de iniciar el service (orden: instalar → onboarding/guardar → iniciar).
- `installation_id` se carga en cada arranque del Service y se envía como header `X-Installation-Id` en cada subida (`internal/sender`).

### Desktop

- Bindings nuevos en `cmd/desktop/config.go`: `ReadConfig()` (devuelve defaults si no existe), `HasValidConfig()`, `SaveConfig()` (valida + guarda), `InstallationID()`, `PickFolder()` (selector nativo vía `runtime.OpenDirectoryDialog`).
- Frontend: onboarding en 3 pasos (bienvenida → formulario básico con 4 campos → confirmación con ID de instalación). El botón "Guardar y comenzar" llama a `SaveConfig` + `StartService` best-effort.
- Al boot, el Desktop pregunta `HasValidConfig()`: si es falsa muestra onboarding; si es válida entra directo.
- Vista Configuración: `ConfigForm` modo completo (8 campos), tarjeta con el ID de instalación y tarjeta de reinicio del servicio.

### Verificación realizada

- `go test ./...`, `go vet ./...`, `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...`, `npm run build`, `wails build` (macOS dev).
- Pendiente en Windows real: selección de carpetas nativa, reload de config del Service en vivo y onboarding completo.