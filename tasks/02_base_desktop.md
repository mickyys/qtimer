# Tarea 02 — Base Desktop (Wails + React + UI + System Tray + Icono)

**Fase 2** · Sin modificar todavía la lógica principal del uploader.

## Objetivo

Crear la base de la aplicación de escritorio con Wails + React + TypeScript, sin tocar la lógica del agente.

## Stack obligatorio

- Wails
- React
- TypeScript
- Vite
- Tailwind CSS
- Una librería moderna de componentes/UI compatible con React

Backend/nativo en Go.
NO Electron. NO Tauri/Rust.

## Componentes a crear

### Wails + React + TypeScript + Vite + Tailwind

- Inicializar el proyecto Wails con la plantilla React + TypeScript.
- Integrar Vite y Tailwind CSS.
- Incluir una librería moderna de componentes compatible con React (definida en la Fase 1).

### System Tray

- Icono en el área de notificaciones de Windows (ej. `🟣 Uploader`).
- Menú contextual al hacer clic derecho:

```
🟢 Todo sincronizado

Abrir Uploader
Ver actividad
Configuración
────────────────
Pausar sincronización
Reiniciar servicio
────────────────
Salir
```

- Cerrar la ventana principal NO debe detener el Windows Service.
- La aplicación Desktop y el Windows Service deben tener ciclos de vida independientes.

### Icono de aplicación

- Soporte para un icono propio (`.ico` multi-resolución).
- Usado en: ejecutable, ventana, instalador, acceso directo, menú Inicio, System Tray.
- No usar un icono genérico de Windows.
- Dejar un recurso preparado para reemplazar fácilmente el icono definitivo de la marca.

### Estructura de carpetas propuesta (según convención Wails)

- Backend Go (Wails bindings) sin lógica duplicada del uploader.
- Frontend React/TS con estructura de vistas (Dashboard, Configuración, Actividad).
- Recursos (iconos, etc.).
- Ajustar según lo acordado en Fase 1.

## Criterios de aceptación

- La app compila y abre una ventana.
- Hay System Tray funcional con el menú requerido (los ítems pueden ser placeholders en esta fase).
- El icono multi-resolución está integrado y es reemplazable desde un único recurso.
- No se tocó la lógica del uploader (processor/state/sender).