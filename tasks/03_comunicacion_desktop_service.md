# Tarea 03 — Comunicación Desktop ↔ Service

**Fase 3** · Implementar la comunicación local entre la app Wails y el Windows Service.

## Objetivo

Que la Desktop consuma estados y configuración del Service y le envíe comandos, sin duplicar la lógica del uploader. El mecanismo exacto (HTTP localhost, Named Pipes u otro) queda definido en la Fase 1 — esta tarea lo implementa según lo aprobado.

## Requisitos

La Desktop debe poder consultar/ejecutar conceptualmente:

- GET status
- GET config
- GET files
- GET logs
- START service
- STOP service
- RESTART service
- UPDATE config

Los nombres concretos y el transporte pueden variar según la arquitectura elegida. Sin embargo:

- **El control del servicio** (start/stop/restart/status) debe usar los mecanismos apropiados de Windows (p. ej. `services.msc` / API de SCM), NO duplicar la lógica del servicio.
- La Desktop NO debe implementar un segundo uploader.
- La comunicación local debe ser segura (solo acceso local), simple, mantenible y de buen rendimiento.

## Directrices de seguridad

- No exponer la interfaz de comunicación a la red (solo localhost / pipe local).
- No introducir autenticación de usuarios; no es parte del alcance actual.

## Criterios de aceptación

- La Desktop puede leer el estado del servicio y de los archivos desde el Service.
- La Desktop puede enviar comandos de control de servicio.
- La Desktop puede leer la configuración; la escritura de configuración se completa en la Tarea 05.
- No existe lógica duplicada de uploader en la Desktop.
- El mecanismo elegido está documentado (por qué se eligió tal mecanismo).

## Mecanismo elegido: Windows Named Pipes

Transporte de datos (Desktop → Service) e infraestructura (control de servicio) están separados por diseño:

- **Datos/consulta** → **Named Pipe local** `\\.\pipe\quintatimer-uploader`, protocolo JSON línea a línea (`Request`/`Response`, ver `apps/agent/internal/ipc`). El Service lo sirve; la Desktop lo consume.
- **Control de servicio** → **SCM** (Service Control Manager) vía `golang.org/x/sys/windows/svc/mgr` (ver `apps/agent/internal/svcctl`). La Desktop nunca "duplica" el arranque del service a mano; delega en el mecanismo nativo de Windows.

### Por qué Named Pipes (no HTTP localhost)

1. **Sin exposición de red.** Un pipe local no se puede alcanzar desde otras máquinas; un HTTP localhost sí es escaneable por cualquier proceso del host y requiere carta blanca al firewall. Se cumple la directriz "solo acceso local" de forma estructural.
2. **Seguridad por defecto.** Los pipes tienen ACLs nativos y permiten restringir conexiones al usuario local/SYSTEM, sin HTTP auth (fuera de alcance).
3. **Simple y cero config.** No hay puerto que elegir, ni bind, ni firewall, ni URLs; ambas partes conocen el nombre del pipe como contrato del binario.
4. **Windows-native.** Tanto el Service como la Desktop corren en el mismo host Windows: Named Pipes es el mecanismo IPC estándar del sistema (misma base que el SCM).
5. **Rendimiento suficiente.** El tráfico es de consultas pequeñas y poco frecuentes (estado, config, colas); un pipe sin búfer de red añade latencia local despreciable frente a un loopback TCP.

Alternativas descartadas: gRPC (sobredimensionado, requiere red + esquema), archivos compartidos (sin semántica de request/response), REST localhost (problemas de seguridad/firewall mencionados).

### Implementación

- `apps/agent/internal/ipc/protocol.go` — tipos `Request`/`Response`, acciones `status|config|files|logs|ping`, encode/decode JSON nueva línea. `PipeName` constante compartida.
- `apps/agent/internal/ipc/server_windows.go` (`//go:build windows`) — servidor del pipe con `github.com/Microsoft/go-winio`; acepta una conexión por petición y responde con datos tipados vía `Handler`. `server_other.go` = stub que compila/informa error en no-Windows.
- `apps/agent/internal/ipc/client_windows.go` (`//go:build windows`) — cliente del pipe usado por la Desktop (`DialPipe` + timeout). `client_other.go` = stub.
- `apps/agent/internal/svcctl/svcctl_windows.go` (`//go:build windows`) — `Query/Start/Stop/Restart` sobre SCM, con espera de transición de estado. `svcctl_other.go` = stub.
- `apps/agent/cmd/agent/main.go` — el Service arranca el pipe server tras cargar config/estado (`p.startIPCServer()`), exponiendo solo lecturas (`Config`, `Status` —contadores y archivos en proceso—, `Files`, `Logs` vía `utils.TailLog`). El pipe es **read-only**: las escrituras de config se reservan a la Tarea 05.
- `apps/agent/cmd/desktop/service.go` — bindings Wails del Desktop: `Status()` (fusión SCM + pipe, degrada a "servicio no disponible" si el pipe no responde), `Config()`, `Files()`, `Logs(n)`, `ServiceStatus()`, `StartService()`, `StopService()`, `RestartService()`.
- Build tags `_windows`/`_other` (patrón del tray) permiten compilar/verificar la full app en macOS mientras el runtime real es Windows.