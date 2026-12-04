# Quinta Timer · Pantalla de resultados

App de escritorio (Go + Wails v2, frontend React) que muestra resultados de carrera en vivo.
Diseño basado en el prototipo `../Finish Screen`. Objetivo: Windows, un único `.exe` portable.

## Qué muestra

- **Llegada**: tiempo, nombre, dorsal, modalidad, categoría, posición, posición en categoría y ritmo. Las llegadas nuevas se encolan y se muestran `arrivalSec` segundos cada una.
- **Corredores**: una sola tabla con **todos los corredores en orden de llegada** (el último en registrarse aparece primero, resaltado). La columna Pos. es la posición oficial por modalidad.
- **Buscar dorsal**: tarjeta con el resultado, o "aún no registra llegada". Vuelve a Llegada tras `idleReturnSec` de inactividad.
- Si la fuente falla: se mantiene el último estado válido y aparece "Sin conexión · última actualización hh:mm:ss". Nunca queda en blanco.

## Reglas de negocio

- La posición (`POSICION`) **se respeta tal como la entrega la fuente**, y es **por modalidad**. Si falta, se calcula por tiempo dentro de la modalidad.
- **Top 7**: los 7 primeros por posición de cada modalidad. Los empates de tiempo se marcan con `=`.
- **Últimas llegadas**: la API no entrega hora de cruce, por lo que el orden de llegada es el **orden de aparición** entre consultas. Si varios aparecen juntos, se agregan en el orden en que aparecen en el archivo. Quien ya fue visto nunca cambia de lugar ni se elimina, aunque el archivo lo reordene por tiempo; solo el Top 7 va por tiempo/posición. La primera lectura tras instalar es línea base y no se anuncia; el estado vista/recientes se persiste y sobrevive a reinicios.
- La identidad de un corredor es **modalidad + dorsal**, no el `id` de la API: el backend borra y reinserta todos los participantes en cada subida del agente, y los ids cambian cada vez.
- Se descartan registros sin dorsal o sin tiempo válido, y se omiten dorsales duplicados dentro de la misma modalidad. Nombres sin texto se muestran como "Sin nombre". Los nombres en MAYÚSCULAS se pasan a formato título y se colapsan espacios.

## Fuentes de datos

| Fuente | Notas |
|---|---|
| **QuintaTimer.cl** | `GET {apiBase}/events/{slug}` y `/events/{slug}/participants?page&limit=1000`. Sin autenticación. Baja la imagen del evento a disco para funcionar sin internet. |
| **Archivo en red** | Una **carpeta** (toma el `.racecheck` más reciente) o un archivo `.racecheck` / `.csv` / `.json`; ruta UNC o local, solo lectura. Opcionalmente una segunda carpeta: la de *completados* del agente. Formato `.racecheck` (el del backend de QuintaTimer): `1\|Evento`, `;N\|Modalidad`, `;SEXO\|NOMBRE\|…`, filas con `\|`; las filas con distinto nº de columnas se descartan. UTF-8, o Latin-1 si no lo es. |
| **Simulación** | Reproduce los 123 corredores reales de Trail Chena 2026 de a uno. Para ensayar. |

Columnas del archivo (mismos nombres que la API): `DORSAL`, `NOMBRE`, `MODALIDAD`, `CATEGORIA`, `POSICION`, `POS.CAT.`, `TIEMPO` (`HH:MM:SS`), `RITMO`, `SEXO`. JSON: `{"participants":[{"id":"..","data":{...}}]}` o un arreglo de objetos con esas claves.

### Escucha de la carpeta (otro PC por red)

El agente sube el `.racecheck` y lo **mueve a la carpeta de completados**, así que la ruta de un archivo único desaparece y reaparece. Por eso la pantalla escucha la carpeta:

- Sondeo cada 1–3 s (por defecto 2 s). No se usa `fsnotify`: en unidades de red no es fiable.
- Se lee el `.racecheck` más reciente entre la carpeta del agente y la de completados; el contenido se compara por hash, así que mover el archivo no cuenta como cambio.
- Solo se lee un archivo terminado de escribir (tamaño y fecha estables entre dos mediciones). Un archivo con menos de la mitad de corredores que el anterior se aplica solo si se confirma en la lectura siguiente.
- Carpeta vacía o archivo ya movido: se conserva el último estado y se muestra "Esperando archivo de resultados". Solo una carpeta inalcanzable muestra "Sin conexión".
- En Windows el archivo se abre permitiendo que el agente lo mueva mientras se lee.
- Nuevo participante = aparece un dorsal con tiempo válido que no estaba. La primera lectura es la línea base. Si cambia el nombre del evento del archivo, se reinicia la línea base.

### Copia propia (`respaldo.json`)

Además de leer el origen, la app mantiene en su carpeta un archivo propio, `respaldo.json`, con todos los corredores vistos. La pantalla muestra esa copia:

- Cada lectura del origen se fusiona con la copia conservando el **orden de llegada**. Un dorsal conocido actualiza sus datos (por ejemplo el tiempo) sin moverse de su posición; uno nuevo se agrega **al final**, aunque en el archivo original aparezca al principio o al medio.
- Nunca se borra un corredor de la copia. Si desaparece del origen, sigue en pantalla.
- La copia sobrevive a reinicios y se sigue completando. Si el archivo de resultados desaparece después de una lectura (por ejemplo, el agente lo movió a completados), se sigue mostrando la copia. Al arrancar sin archivo nuevo se muestra "Esperando archivo de resultados", para no confundirlo con la carrera anterior.
- La copia está ligada a la ruta de origen. Cambiar la carpeta empieza una copia nueva; si el nombre del evento cambia dentro del archivo y no hay uno fijado en la configuración, también se empieza de cero para no mezclar carreras. El botón **Probar conexión** no la modifica.
- `respaldo.json` es de solo lectura para el usuario; el original en red nunca se escribe.

## Reiniciar la carrera

En Configuración → **Zona de riesgo** → **Reiniciar todo** (pide confirmación). Borra corredores, llegadas, `cache.json` y `respaldo.json` y vuelve a leer el origen como línea base nueva (sin anunciar llegadas). Conserva la configuración, el PIN, las imágenes y los logs.

## Configuración

`config.json` junto al ejecutable (se crea solo; se escribe de forma atómica; si está dañado se guarda como `.bad` y se restauran los valores por defecto). Se edita desde la propia app: botón discreto abajo a la derecha o `Ctrl+Shift+C`.

**PIN por defecto: `1234`. Cámbialo antes del evento** (campo "Nuevo PIN"). Se guarda con sal y hash; 5 intentos fallidos bloquean 30 s.

Con el origen *QuintaTimer.cl* el evento se elige de una lista de eventos publicados (buscador por nombre). La imagen del evento se descarga sola cuando el fondo está en *Automático*.

Carpeta de datos (`config.json`, `cache.json`, `event-image`, `custom-background`, `logs/`): la del ejecutable, o la indicada en la variable `QTIMER_HOME`.

**Fondo de pantalla**: en Administración se elige entre *Automático* (imagen del evento y, si no hay, la de respaldo), *Imagen propia* (PNG, JPG o WebP de hasta 15 MB, guardada como `custom-background`) o *Sin imagen* (solo el fondo oscuro). El degradado se mantiene siempre para asegurar la legibilidad.

## Atajos

`F11` pantalla completa · `Esc` salir de pantalla completa / cerrar el panel · `Ctrl+Shift+C` configuración. El cursor se oculta tras 4 s sin mover el mouse.

## Desarrollo

Requisitos: Go ≥ 1.25, Node ≥ 20, Wails CLI v2 (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).

```
wails dev                                   # desarrollo con recarga
go vet ./... && go test -race ./internal/...
wails build -platform windows/amd64 -ldflags "-X main.version=1.0.0"
```

> En `wails dev`, `frontend/vite.config.ts` responde 404 a `/event-image` y `/custom-background` para que Wails use sus handlers y las imágenes se vean igual que en la app compilada.

Salida: `build/bin/quintatimer-screen.exe`. Requiere **WebView2** en el equipo destino (viene con Windows 11 y Edge actualizado). Se recomienda firmar el ejecutable para evitar alertas de SmartScreen.

### Publicar una versión para descargar

El tag y el Release se crean **solo a demanda**, ejecutando el script. No hay publicación automática por push:

```
scripts/release-windows.sh          # usa la versión de main.go
scripts/release-windows.sh 1.2.0    # versión explícita
```

El script corre los tests, compila para Windows, empaqueta `quintatimer-screen-windows-amd64-<versión>.zip` (solo el `.exe`) y crea el Release `screen-v<versión>` con `gh`. Requiere `gh` autenticado con permiso sobre el repo.

```
main.go, app.go        arranque Wails y métodos expuestos (sin lógica de negocio)
internal/model         Runner, EventInfo, State...
internal/source        quintatimer, netfile, mock + normalización
internal/ranking       Top 7 por modalidad y detección de llegadas (puro, con tests)
internal/service       ciclo de actualización, backoff, caché, recover
internal/cache|config|logging|eventimage|fsutil
frontend/              React + Vite + Tailwind (fuente Inter embebida, sin CDN)
```
