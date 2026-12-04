# Manual de operación (1 página)

**Antes del evento (con anticipación, no el mismo día)**
1. Copiar `quintatimer-screen.exe` a una carpeta con permisos de escritura. Al abrirlo crea `config.json`, `cache.json`, `respaldo.json` y `logs/`.
2. Abrir configuración (`Ctrl+Shift+C` o el ícono tenue abajo a la derecha). PIN inicial: `1234`.
3. Elegir la fuente y pulsar **Probar conexión**:
   - *QuintaTimer.cl*: elegir el evento de la lista (con buscador). Al elegirlo, el fondo pasa a *Automático* y se usa su imagen. Sin internet, usar **Escribir manualmente** e ingresar el slug.
   - *Archivo en red*: carpeta donde el cronometraje exporta el `.racecheck` (la que vigila el agente) y, si se puede, la carpeta de completados del agente. Botones **Carpeta…** / **Archivo…**.
4. **Cambiar el PIN** (campo "Nuevo PIN") y **Guardar configuración**.
5. En **Fondo de pantalla** elegir *Automático* (imagen del evento), *Imagen propia* (PNG, JPG o WebP de hasta 15 MB) o *Sin imagen*.
6. Ensayar con la fuente *Simulación* y volver a la real.
7. En Windows: desactivar suspensión, protector de pantalla, actualizaciones y notificaciones. Verificar resolución y escalado.
8. Tener un equipo de respaldo con la app y la configuración ya listas.

**El día del evento**
- `F11` pone pantalla completa. El botón inferior cambia entre *Llegada*, *Corredores* y *Buscar dorsal*.
- La pantalla *Llegada* muestra cada nueva llegada automáticamente.
- **"Esperando archivo de resultados"**: la carpeta es accesible pero aún no hay archivo. Es normal antes de la primera exportación. Si ya hubo lecturas, la pantalla sigue mostrando la copia propia (`respaldo.json`).
- **La pantalla conserva los corredores**: cada lectura del archivo se acumula en `respaldo.json`; los dorsales nuevos se agregan al final en orden de llegada y los ya vistos se actualizan sin moverse. Si un corredor deja de aparecer en el archivo original, no se borra de la copia.
- Si aparece **"Sin conexión"** en ámbar, la pantalla sigue mostrando el último resultado válido y reintenta sola. Revisar red o fuente.

- **Orden de llegada**: la vista *Corredores* es una sola tabla con todos en el orden en que fueron apareciendo en el archivo; el último en registrarse aparece primero en la tabla, sin importar su tiempo.
- **Nueva carrera**: Configuración → *Zona de riesgo* → **Reiniciar todo**. Borra corredores, llegadas y la copia propia; conserva la configuración y el PIN.

**Si algo falla**
- Configuración → **Abrir logs** y enviar el archivo `app-AAAA-MM-DD.log` al responsable técnico.
- Si la configuración quedó mal, borrar `config.json` y reiniciar (se restauran valores por defecto; el PIN vuelve a `1234`).
- Responsable técnico y plan ante falla: _completar antes del evento_.
