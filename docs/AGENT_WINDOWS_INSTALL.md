# Manual de instalación del Agente en Windows

Este manual explica, paso a paso, cómo instalar y configurar el **agente de archivos** en un equipo con **Windows 10 o Windows 11 (64 bits)**.

El agente es un pequeño programa que corre en segundo plano, vigila una carpeta y **sube automáticamente** los archivos nuevos o modificados a un servidor (backend). También gestiona él mismo los reintentos y clasifica los archivos en carpetas de *completados* o de *error*.

---

## 1. Requisitos previos

- **Windows 10 u 11** (64 bits).
- Permisos de **administrador** en el equipo (para instalar el agente como servicio del sistema).
- La ruta donde irá el agente **no debe contener espacios** (por ejemplo, `C:\agent` en lugar de `C:\Program Files\agent`).

---

## 2. Obtener el ejecutable

### Usar el ejecutable ya compilado (recomendada)

1. Pide al equipo de desarrollo el archivo **`agent.exe`** (es el binario compilado para Windows).
2. Crea la carpeta `C:\agent` y copia `agent.exe` dentro:

   ```
   C:\agent\
   └── agent.exe
   ```

---

## 3. Estructura de carpetas

El agente **crea automáticamente al iniciar** todas las carpetas necesarias (la carpeta a vigilar, la de completados y la de errores), así como los archivos `logs` y `state.json`. Tú solo necesitas la carpeta base `C:\agent` donde va el ejecutable. La estructura final queda así:

```
C:\agent\
├── agent.exe
├── config\
│   └── config.json        <- Configuración (debes crearla)
├── logs\
│   └── app.log            <- Registro de actividad (se crea automáticamente)
├── state.json             <- Estado interno (se crea automáticamente)
├── completados\           <- Archivos subidos con éxito
├── errores\               <- Archivos que fallaron tras todos los reintentos
```

Además, el agente vigilará una **carpeta de entrada** donde tú (u otro proceso) depositas los archivos. Cada archivo debe tener un nombre que corresponda a un **evento ya creado en el sistema** por un administrador, ya que el servidor usa el nombre del archivo para asociar la subida con el evento.

---

## 4. Configuración

Crea el archivo `C:\agent\config\config.json` con el siguiente contenido y ajusta los valores:

```json
{
  "directory_to_watch": "C:\\agent\\entrada",
  "completed_directory": "C:\\agent\\completados",
  "error_directory": "C:\\agent\\errores",
  "upload_endpoint": "https://api.quintatimer.cl/api/events/upload",
  "check_interval_seconds": 60,
  "http_timeout_seconds": 15,
  "max_retries": 5,
  "retry_delay_seconds": 30
}
```

> **Nota importante:** En Windows las rutas se escriben con doble barra invertida `\\` (por ejemplo `C:\\agent\\entrada`).

### Descripción de los parámetros

| Parámetro                    | Descripción                                                                                                                              |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| `directory_to_watch`         | Carperta que el agente vigila en busca de archivos nuevos o modificados.                                                                 |
| `completed_directory`        | Carpeta donde se mueven los archivos subidos con éxito.                                                                                  |
| `error_directory`            | Carpeta donde se mueven los archivos que fallaron tras agotar los reintentos.                                                            |
| `upload_endpoint`            | URL del endpoint del backend donde se sube el archivo.                                                                                   |
| `check_interval_seconds`     | Cada cuántos segundos el agente revisa la carpeta.                                                                                       |
| `http_timeout_seconds`       | Tiempo máximo (segundos) de espera por cada intento de subida HTTP.                                                                     |
| `max_retries`                | Número máximo de reintentos antes de considerar un archivo como fallido.                                                                |
| `retry_delay_seconds`        | Segundos de espera entre cada intento de subida.                                                                                         |

---

## 5. Instalar el agente como servicio

El agente se instala como un **servicio de Windows** para que arranque automáticamente con el equipo y corra en segundo plano.

> **Lo importante:** una vez instalado de esta forma, el agente **queda corriendo de forma permanente** y **vuelve a arrancar solo cuando reinicies o apagues y enciendas el equipo**. No tienes que abrir nada, ejecutar ningún comando ni iniciar sesión para que siga funcionando.

> Ejecuta PowerShell **como administrador**. Haz clic derecho en "Windows PowerShell" y elige **"Ejecutar como administrador"**, o pulsa `Win + X` y selecciona **"Terminal (Administrador)"**.

### 5.1 Instalar el servicio

```powershell
cd C:\agent
.\agent.exe install
```

### 5.2 Iniciar el servicio

```powershell
.\agent.exe start
```

> Si usas **cmd** en lugar de PowerShell, los comandos son los mismos pero se escriben así:
> ```
> cd C:\agent
> agent.exe install
> agent.exe start
> ```

---

## 6. Gestión del servicio

| Acción                  | Comando (PowerShell) |
| ----------------------- | -------------------- |
| Instalar el servicio    | `.\agent.exe install`  |
| Iniciar el servicio     | `.\agent.exe start`    |
| Detener el servicio     | `.\agent.exe stop`     |
| Reiniciar el servicio   | `.\agent.exe restart`  |
| Desinstalar el servicio | `.\agent.exe uninstall`|

También puedes gestionarlo desde la interfaz gráfica:

1. Pulsa `Win + R`, escribe `services.msc` y presiona Enter.
2. Busca el servicio **"Go File Agent"**.
3. Desde ahí puedes iniciarlo, detenerlo, reiniciarlo o cambiar su tipo de arranque.

---

## 7. Verificar su funcionamiento

1. Comprueba que el servicio está en ejecución:
   ```powershell
   Get-Service GoAgent
   ```
   Debe aparecer con estado `Running`.

2. Coloca un archivo de prueba en la carpeta `entrada`:
   ```powershell
   Copy-Item C:\Windows\System32\drivers\etc\hosts C:\agent\entrada\evento-prueba.txt
   ```

3. Espera un ciclo de revisión (el intervalo configurado, por defecto 60 segundos) y comprueba la carpeta `completados`:
   ```powershell
   Get-ChildItem C:\agent\completados
   ```
   Si todo fue bien, el archivo debe aparecer ahí.

4. Si algo falla, revisa el registro de actividad:
   ```powershell
   Get-Content C:\agent\logs\app.log -Tail 50
   ```

---

## 8. Solución de problemas (FAQ)

| Problema                                                            | Solución                                                                                                                                                 |
| ------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `install` pide permisos o falla                                      | Ejecuta PowerShell **como administrador**.                                                                                                               |
| El servicio arranca pero no procesa archivos                         | Revisa que `directory_to_watch` apunte a una carpeta que exista y esté bien escrita (con `\\`). Comprueba `logs\app.log`.                              |
| `upload_endpoint` no responde (errores de conexión o de red)        | Confirma que el backend esté accesible y que la URL sea correcta. Verifica que el **firewall de Windows** permita la conexión saliente (ver sección 9).  |
| Los archivos se van a `errores` repetidamente                       | Revisa el log: indica el motivo (URL incorrecta, servidor caído, nombre de archivo sin evento asociado, etc.).                                            |
| El servicio no aparece en `services.msc`                            | Verifica que ejecutaste `install` como administrador y que el comando terminó sin errores.                                                              |
| Quiero que el agente no arranque con Windows                        | Abre `services.msc`, doble clic en "Go File Agent" y cambia "Tipo de inicio" a **Manual**.                                                              |

---

## 9. Notas sobre el firewall y la red

- El agente **realiza conexiones salientes** hacia el `upload_endpoint`. Si el backend está en **otra máquina** (no en `localhost`), asegúrate de que el firewall de Windows o el de tu red no bloquee la conexión saliente.
- Si el backend está en una máquina remota, usa su **IP o nombre de host** real en `upload_endpoint` (por ejemplo `http://192.168.1.50:8080/events/upload`).
- No es necesario abrir puertos de entrada en el equipo del agente: este solo **envía** datos.
- Para que el agente funcione sin que el usuario cierre sesión, déjalo instalado como **servicio** (no lo ejecutes como aplicación normal a mano).

---

## 10. Desinstalación

```powershell
cd C:\agent
.\agent.exe uninstall
```

Después puedes eliminar la carpeta `C:\agent` por completo (incluye los archivos de configuración, logs y estado).

---

## 11. Referencia rápida

```powershell
cd C:\agent
.\agent.exe install      # Instala el servicio
.\agent.exe start        # Inicia el servicio
.\agent.exe restart      # Reinicia el servicio
.\agent.exe stop         # Detiene el servicio
Get-Service GoAgent      # Verifica el estado
.\agent.exe uninstall    # Desinstala el servicio
```
