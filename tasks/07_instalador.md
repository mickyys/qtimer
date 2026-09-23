# Tarea 07 — Instalador Windows

**Fase 7** · Generar un instalador que permita instalar todo sin conocimientos técnicos.

## Objetivo

Un usuario final instala y configura todo sin abrir CMD, sin ejecutar comandos Go, sin modificar JSON, sin instalar Go y sin registrar manualmente el Windows Service.

## Flujo deseado

```
Instalador
   ↓
Instala Uploader Desktop
   ↓
Instala Windows Service
   ↓
Configura servicio
   ↓
Crea directorios necesarios
   ↓
Crea configuración inicial
   ↓
Crea acceso directo
   ↓
Opcionalmente inicia Uploader
```

## Requisitos

- Evaluar y elegir una tecnología apropiada para el instalador Windows (justificar la elección).
- El ejecutable, el icono, el acceso directo y la entrada del menú Inicio deben usar el icono de la marca.
- El instalador debe crear la estructura de carpetas del agente y la configuración inicial (valores por defecto) sin intervención manual.
- Registrar el Windows Service con arranque automático (config recuperable sin técnico a través del Desktop en Fase 5/6).
- Soportar instalación limpia y actualización sobre una versión existente.
- Opcionalmente lanzar Uploader al finalizar.

## Consideraciones

- Compatibilidad con el flujo actual de la Fase 1: la decisión de ubicación de configuración afecta a lo que el instalador debe generar.
- Manejar permisos de administrador (el instalador es la vía para esto).
- Preparar el reemplazo del icono definitivo de la marca.

## Criterios de aceptación

- Instalación completa desde el instalador sin intervención técnica.
- Service instalado y funcional sin `agent.exe install`.
- Configuración inicial creada y directorios creados.
- Icono correcto en ejecutable, ventana, instalador, acceso directo, menú Inicio y System Tray.
- Actualización sobre instalación existente sin perder configuración (salvo que se decida lo contrario justificadamente).