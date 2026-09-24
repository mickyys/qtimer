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

## Despliegue y firma (decisión)

- El `.exe` sin firmar **sí se ejecuta**; la firma no es obligatoria para correr. El bloqueo real es SmartScreen/MOTW:
  - Descargado por internet (navegador/email) → advertencia "Windows protegió su PC" (pasable con "Ejecutar de todos modos").
  - Ejecutado desde disco local, USB, red corporativa o extraído de un ZIP → sin advertencia.
  - Servicios Windows se instalan sin firma si el ejecutor es admin.
- **No se sube el instalador a ningún portal de administración de quintatimer.cl**; el portal/API solo recibe config y eventos de subida vía `https://api.quintatimer.cl/api/events/upload` (header `X-Installation-Id`).
- Modalidades de despliegue recomendadas por caso:
  - **Interno/controlado** (intranet, USB, ZIP descargado y extraído localmente, o política de empresa/GPO): sin costo, sin advertencias.
  - **Distribución pública por internet**: adquirir certificado de firma de código OV (Sectigo/GlobalSign/DigiCert) y firmar el instalador NSIS (`build/windows/installer/project.nsi`) y los ejecutables; publicar luego en el portal de reputación de SmartScreen de Microsoft para acelerar la confianza.
- Pendiente: integrar la firma y el paso de reputación al workflow de build antes del lanzamiento público.