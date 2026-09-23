# Tarea 01 — Análisis del repositorio y propuesta técnica

**Fase 1** · No escribir código todavía. Después de presentar el análisis, esperar aprobación antes de cambios estructurales.

## Objetivo

Analizar TODO el repositorio antes de modificar nada y entregar una propuesta técnica de arquitectura.

## Archivos a revisar (no asumir su funcionamiento interno)

- `apps/agent/cmd/agent/main.go`
- `apps/agent/internal/config/config.go`
- `apps/agent/internal/state/state.go`
- `apps/agent/internal/processor/processor.go`
- `apps/agent/internal/sender/sender.go`
- `apps/agent/internal/logger/logger.go`
- `apps/agent/internal/utils/file_utils.go` y `hash_utils.go`
- `apps/agent/config/config.json`
- `docs/AGENT_WINDOWS_INSTALL.md`

## Preguntas a responder

1. Cómo se representa actualmente el estado de cada archivo.
2. Qué información está disponible para mostrar en la UI.
3. Cómo se guarda `state.json`.
4. Cómo se detectan los archivos.
5. Cómo se manejan los archivos que están siendo copiados.
6. Cómo se manejan los reintentos.
7. Cómo se manejan los errores.
8. Cómo se controla actualmente el Windows Service.
9. Qué partes pueden reutilizarse directamente.
10. Qué partes necesitan refactorización.
11. Qué problemas potenciales existen actualmente.

## Revisión de posibles problemas en el agente existente (documentar, no corregir aún)

Evaluar y registrar (Problema · Impacto · Severidad · Propuesta) al menos:

- Condiciones de carrera.
- Guardado concurrente de `state.json`.
- Corrupción del archivo de estado.
- Shutdown.
- Goroutines.
- Retries.
- `time.Sleep`.
- Archivos parcialmente copiados.
- Archivos modificados durante procesamiento.
- Procesamiento duplicado.
- Recuperación después de un crash.
- Archivos que quedan en `Processing`.
- Comportamiento al reiniciar Windows.
- Logs.
- Manejo de errores.
- Reinicio del servicio.

Luego decidir cuáles realmente deben corregirse. NO modificar simplemente porque podrían mejorarse.

## Evaluaciones requeridas

- **Polling vs fsnotify**: el agente usa `check_interval_seconds`. Evaluar si es necesario reemplazarlo; si no, no hacerlo. Si se considera `fsnotify`, analizar también: archivos en copia, eventos duplicados, eventos perdidos, archivos grandes, fallback mediante polling.
- **Comunicación Desktop ↔ Service**: evaluar al menos:
  1. HTTP localhost
  2. Windows Named Pipes
  3. otro mecanismo apropiado para Windows
  Considerar: seguridad, simplicidad, mantenimiento, rendimiento, facilidad de implementación en Go, compatibilidad con Windows, facilidad para controlar el servicio. NO elegir automáticamente; explicar la decisión.
- **Persistencia de configuración**: determinar si conviene (1) mantener `config/config.json`, (2) moverlo a una ubicación estándar de Windows, o (3) crear una nueva capa de configuración. Considerar instalación, permisos, Windows Service, Desktop, actualizaciones, múltiples versiones, compatibilidad.

## Entregables

- Arquitectura actual.
- Arquitectura propuesta.
- Dependencias.
- Problemas detectados.
- Propuesta de comunicación Desktop ↔ Service (con justificación).
- Propuesta de estructura de carpetas.
- Propuesta de UI.
- Estrategia de instalación.
- Riesgos.
- Decisiones que necesitan aprobación.

## Criterios de aceptación

- No se modificó código del proyecto.
- Análisis cubre las 11 preguntas y los problemas listados.
- Las decisiones de comunicación y de polling/fsnotify están justificadas, no asumidas.