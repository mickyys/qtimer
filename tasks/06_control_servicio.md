# Tarea 06 — Control del Windows Service

**Fase 6** · Implementar el control de ciclo de vida del servicio desde la Desktop.

## Objetivo

Permitir iniciar, detener, reiniciar y consultar el estado del Windows Service desde la UI, usando los mecanismos estándar de Windows — no duplicar la lógica del servicio.

## Requisitos

### Detección de estado

Mostrar en la UI (y en el System Tray si aplica):

- `🟢 Servicio funcionando`
- `🔴 Servicio detenido`
- `⚠️ Servicio con problemas`

Según el estado real del servicio de Windows.

### Acciones

- Iniciar
- Detener
- Reiniciar

Usar la API de control de servicios de Windows (SCM) / el mecanismo definido en Fase 1. Debe soportar permisos elevados cuando sea necesario (petición de elevación de forma limpia para el usuario no técnico).

## Directrices

- El servicio (`GoAgent` / "Go File Agent") sigue siendo la única entidad que procesa archivos.
- La Desktop solo controla y observa; nunca procesa archivos por su cuenta.
- Cerrar la ventana Desktop NO debe detener el servicio.
- Después de cambiar config (`UPDATE config` de la Tarea 03/05), el servicio debe aplicar los cambios (p. ej. releyendo config al reiniciar) — documentar el mecanismo.

## Criterios de aceptación

- Estado del servicio correcto en los 3 escenarios.
- Start/Stop/Restart funcionan desde la UI.
- El manejo de elevación de permisos no rompe la UX.
- La Desktop no procesa archivos; solo controla el servicio.