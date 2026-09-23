# Tarea 08 — Pruebas y validación

**Fase 8** · Validar el producto completo antes de considerarlo terminado.

## Objetivo

Verificar que la experiencia de usuario final funciona en los escenarios reales de Windows.

## Escenarios a probar

- Instalación limpia.
- Instalación sobre versión existente (actualización).
- Reinicio de Windows (el servicio debe arrancar solo).
- Servicio detenido (la Desktop lo detecta: 🔴).
- Servicio reiniciado (la Desktop recupera estado).
- Desktop cerrado (el servicio continúa).
- Desktop abierto nuevamente (recupera estado de la UI).
- Archivos grandes.
- Archivos duplicados.
- Errores de red.
- API caída.
- Recuperación después de error.
- Configuración inválida.
- Permisos de carpetas.

## Regresión del agente

- Verificar que el comportamiento de producción del agente (procesamiento, reintentos, mover a completed/error, estado) no cambió respecto al actual.
- Confirmar que no hay segundo uploader ni lógica duplicada en la Desktop.

## Criterios de aceptación

- Todos los escenarios tienen resultado documentado (pass/fail + notas).
- El usuario no técnico puede instalar, configurar, usar y controlar desde la UI sin miga administrativa.
- Estado final esperado para un caso feliz:

```
🟣 Uploader
🟢 Todo sincronizado
Carpeta: C:\Documentos\Enviar
125 archivos sincronizados
0 pendientes
0 errores
Actividad reciente (documento.pdf ✓, informe.pdf ✓, contrato.pdf ✓)
```

con `🟣 Uploader` visible como app instalada y en el System Tray.