# Guía de configuración — QuintaTimer Uploader

La pantalla **Configuración** de la aplicación permite definir todo lo que
necesita el equipo para subir eventos al servidor de QuintaTimer. La misma
configuración que se guarda aquí la usa el servicio de fondo (Windows Service)
en cada ciclo de revisión.

La configuración se guarda de forma segura en:

```
%ProgramData%\QuintaTimer\Uploader\config.json
```

Esto permite que el servicio pueda leerla aunque el equipo se reinicie o la
aplicación esté cerrada en el System Tray.

---

## 1. Parámetros (formulario principal)

Hay 8 opciones. Las 4 primeras son **obligatorias**: si faltan o son
inválidas, no podrás guardar y la aplicación marcará el campo con un error.

### Carpetas (obligatorias, deben ser 3 distintas)

| Campo | Qué es | Regla |
| --- | --- | --- |
| **Carpeta a monitorear** | Carpeta donde el servicio vigila continuamente los archivos nuevos por subir. | No vacía. Distinta de completados y de errores. |
| **Carpeta de completados** | Carpeta a la que se mueve un archivo después de subirse con éxito. | No vacía. Distinta de las otras dos. |
| **Carpeta de errores** | Carpeta a la que se mueve un archivo cuando ya no puede intentarse más (reintentos agotados). | No vacía. Distinta de las otras dos. |

Consejo: usa tres carpetas separadas. Si una carpeta coincide con otra, la
validación no deja guardar.

### URL del servidor (obligatoria)

- Dirección donde la aplicación envía los eventos.
- Debe tener el formato `https://servidor/ruta`.
- **http:// solo está permitido para `localhost`, `127.0.0.1` o `::1`** (pruebas locales). El servidor remoto exige HTTPS.
- Valor por defecto: `https://api.quintatimer.cl/api/events/upload`

### Opciones numéricas (opcionales, tienen rangos válidos)

| Campo | Qué es | Rango válido | Valor por defecto |
| --- | --- | --- | --- |
| **Intervalo de revisión (segundos)** | Cada cuánto revisa la carpeta de monitoreo. | 5 – 3600 | 60 |
| **Tiempo de espera HTTP (segundos)** | Tiempo máximo de espera para que el servidor responda. | 1 – 600 | 15 |
| **Reintentos** | Cuántas veces se vuelve a intentar un archivo fallido. | 0 – 100 | 5 |
| **Espera entre reintentos (segundos)** | Tiempo que se espera entre un intento y el siguiente. | 0 – 3600 | 30 |

Nota: el **intervalo de revisión** solo se aplica cuando se reinicia el
servicio (botón *Reiniciar servicio*, ver sección 4).

---

## 2. Tipo de inicio

Interruptor **"Iniciar con Windows"**:

- **Activado (recomendado):** la aplicación se abre automáticamente cuando
  inicias sesión en Windows, oculta en el System Tray (no interrumpe tu
  trabajo). Es el valor por defecto.
- **Desactivado:** solo se abrirá cuando la lances manualmente desde el acceso
  directo.

El cambio se aplica inmediatamente al alternar el interruptor; no hace falta
guardar.

---

## 3. ID de instalación

Identificador único de este equipo (solo lectura). Se envía en cada subida
como cabecera `X-Installation-Id`. No requiere ninguna acción.

---

## 4. Reiniciar servicio

Botón para reiniciar el servicio de fondo. **Necesario solo cuando cambias el
intervalo de revisión.** El resto de cambios se aplican solos en la próxima
revisión del servicio.

---

## Cómo guardar

1. Completa las 3 carpetas y la URL del servidor.
2. Ajusta las opciones numéricas si lo necesitas (o deja los valores por
   defecto).
3. Presiona **Guardar cambios**.
4. Si aparece "Revisa los campos marcados", corrige los errores señalados en
   rojo y vuelve a guardar.

Ejemplo mínimo de una configuración válida:

- Carpeta a monitorear: `C:\Tienda\Entrada`
- Carpeta de completados: `C:\Tienda\Completados`
- Carpeta de errores: `C:\Tienda\Errores`
- URL del servidor: `https://api.quintatimer.cl/api/events/upload`