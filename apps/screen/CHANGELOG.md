# Cambios

## 1.3.1

- Una llegada nueva ya no cambia automáticamente a la pantalla Llegada ni interrumpe la vista actual: la pantalla se queda en Corredores y la tabla se actualiza sola.
- La app abre en Corredores; la vista Llegada solo se muestra al buscar un dorsal o al pulsar su botón.
- La vista Llegada sigue disponible para ver el resultado al buscar un dorsal (vuelve sola a Corredores tras `arrivalSec`) y desde el botón Llegada.

## 1.3.0

- **Orden de llegada**: los corredores se mantienen en el orden en que aparecen en el archivo (el nuevo al final) aunque el origen los ordene por tiempo. Las llegadas de un mismo lote se anuncian en orden de aparición.
- La vista *Corredores* es una sola tabla con todos los corredores, los últimos en llegar primero (reemplaza al Top 7 y a las últimas llegadas).
- **Reiniciar todo** en Configuración (zona de riesgo, con confirmación): borra datos de la carrera, caché y `respaldo.json`, conservando la configuración.

## 1.2.0

- **Selector de eventos**: al elegir QuintaTimer.cl se listan los eventos publicados, con buscador, miniatura, fecha y cantidad de corredores. Se mantiene la opción de escribir el slug manualmente. Al elegir un evento, el fondo pasa a *Automático* para mostrar su imagen.
- **Fondo de pantalla configurable**: Automático (imagen del evento), Imagen propia (PNG, JPG o WebP de hasta 15 MB) o Sin imagen.
- La imagen propia se guarda como `custom-background` y no se borra al cambiar de evento.
- Las imágenes del evento y el fondo propio ahora se sirven también en `wails dev` (Vite responde 404 en esas rutas para que Wails use su handler).
- Reintento de descarga de la imagen del evento cada 30 s y timeout propio para imágenes.
- El bloque «Tecnología por» usa el logo de QuintaTimer en texto, con las fuentes Righteous y Orbitron embebidas.

## 1.1.0

- Archivo en red: escucha una **carpeta** (más la de completados del agente) y toma el `.racecheck` más reciente; selector de archivo y de carpeta.
- Soporte del formato `.racecheck` del backend de QuintaTimer.
- La identidad de un corredor es modalidad + dorsal (el backend cambia los ids en cada subida).
- Lectura solo de archivos terminados, protección ante archivos truncados, estado "Esperando archivo" y reinicio de línea base al cambiar de evento.
- Intervalo de actualización desde 1 s para archivo en red.
- Botones de pantalla completa y configuración en la barra; botón de maximizar en macOS.

## 1.0.0

- Primera versión: pantallas Llegada, Corredores y Buscar dorsal.
- Fuentes: QuintaTimer.cl, archivo en red (CSV/JSON) y simulación.
- Top 7 por modalidad con rotación y últimas 3 llegadas por detección de registros nuevos.
- Caché en disco, indicador de conexión, backoff y recuperación ante `panic`.
- Administración con PIN, "Probar conexión", modo kiosco y logs con rotación.
