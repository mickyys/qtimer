# Uploader Desktop — Tareas

Evolución del agente Go (Windows Service) hacia una aplicación de escritorio para Windows con experiencia tipo OneDrive.

## Reglas globales (aplican a todas las tareas)

1. No reescribir el proyecto completo.
2. Reutilizar el código existente siempre que sea razonable.
3. No duplicar lógica entre Desktop y Service.
4. No crear un segundo uploader.
5. No agregar autenticación todavía.
6. No agregar multi-tenancy todavía.
7. No introducir Rust.
8. No utilizar Electron.
9. Utilizar Wails + React + TypeScript + Vite + Tailwind CSS + librería moderna de componentes UI.
10. Mantener Windows Service separado de Desktop.
11. No cambiar comportamiento de producción sin justificarlo.
12. No inventar información que no existe en el estado actual.
13. Mantener compatibilidad con la API actual (`https://api.quintatimer.cl/api/events/upload`).
14. Mantener configuración existente cuando sea posible.
15. Priorizar una experiencia sencilla para usuarios no técnicos.

## Índice de tareas

| # | Tarea | Estado |
|---|-------|--------|
| 01 | Análisis del repositorio y propuesta técnica | Completada |
| 02 | Base Desktop (Wails + React + UI + System Tray + Icono) | Completada |
| 03 | Comunicación Desktop ↔ Service | Completada |
| 04 | Dashboard (estado, actividad, métricas, errores) | Completada |
| 05 | Configuración visual y persistencia | Completada |
| 06 | Control del Windows Service (start/stop/restart/status) | Pendiente |
| 07 | Instalador Windows | Pendiente |
| 08 | Pruebas y validación | Pendiente |

## Fases ordenadas

El proyecto avanza por fases; cada fase requiere aprobación antes de pasar a la siguiente:

1. **Fase 1 — Análisis** (Tarea 01): no escribir código; entregar análisis y propuesta.
2. **Fase 2 — Base Desktop** (Tarea 02): sin modificar la lógica principal del uploader.
3. **Fase 3 — Integración con Service** (Tarea 03).
4. **Fase 4 — Dashboard** (Tarea 04).
5. **Fase 5 — Configuración** (Tarea 05).
6. **Fase 6 — Control del Windows Service** (Tarea 06).
7. **Fase 7 — Instalador** (Tarea 07).
8. **Fase 8 — Pruebas** (Tarea 08).