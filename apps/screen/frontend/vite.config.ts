import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// En `wails dev` Vite responde con index.html a cualquier ruta desconocida.
// Wails solo delega en sus handlers de imágenes cuando la respuesta es 404,
// así que en desarrollo forzamos 404 para que /event-image y
// /custom-background lleguen al backend.
const imageRoutes = ["/event-image", "/custom-background"];

function wailsDevImages(): Plugin {
  return {
    name: "wails-dev-images",
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const path = (req.url ?? "").split("?")[0];
        if (imageRoutes.includes(path)) {
          res.statusCode = 404;
          res.end();
          return;
        }
        next();
      });
    },
  };
}

export default defineConfig({
  plugins: [react(), tailwindcss(), wailsDevImages()],
});
