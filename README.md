# image-analyzer

Aplicación web que reconoce qué hay en una imagen. Subes una foto, el backend la envía a
Google Cloud Vision y la página muestra las etiquetas encontradas con su nivel de confianza.

![Resultado del análisis de una imagen](docs/captura.png)

## Tecnologías

| Parte | Tecnología |
|---|---|
| Backend | Go 1.26, `net/http` |
| Frontend | React 19, JavaScript, Vite 8, CSS propio |
| IA | Google Cloud Vision (detección de etiquetas), SDK oficial de Go v2.18 |

## Requisitos previos

- Go 1.26 o superior.
- Node.js 22.12 o superior, con npm.
- Una API key de Google Cloud Vision (ver el siguiente punto).

## Obtener la API key

1. Entra a [Google Cloud Console](https://console.cloud.google.com/) y crea un proyecto.
2. Activa la facturación del proyecto. Vision la exige, aunque las primeras 1000 imágenes
   de cada mes son gratis ([precios](https://cloud.google.com/vision/pricing)).
3. En **APIs y servicios > Biblioteca**, busca **Cloud Vision API** y habilítala.
4. En **APIs y servicios > Credenciales**, elige **Crear credenciales > Clave de API**.
5. Edita la clave y, en **Restricciones de API**, permite solo **Cloud Vision API**.

## Configuración

Clona el repositorio y crea el archivo `.env` a partir del ejemplo:

```bash
git clone https://github.com/dsrobayo80/image-analyzer.git
cd image-analyzer
cp backend/.env.example backend/.env
```

Abre `backend/.env` y completa las dos variables requeridas:

```
VISION_API_KEY=tu-clave
ALLOWED_ORIGIN=http://localhost:5173
```

| Variable | Descripción | Requerida | Por defecto |
|---|---|---|---|
| `VISION_API_KEY` | API key de Google Cloud Vision | Sí | |
| `ALLOWED_ORIGIN` | Dirección del frontend, permitida por CORS | Sí | |
| `PORT` | Puerto del backend | No | `8080` |
| `MAX_UPLOAD_MB` | Tamaño máximo de la imagen, en MB | No | `5` |
| `ANALYZE_TIMEOUT_SECONDS` | Tiempo máximo de espera por la IA, en segundos | No | `15` |

`.env` está en `.gitignore`: la clave nunca se sube al repositorio ni llega al navegador.

El frontend no necesita configuración. Si cambias el puerto del backend, indícalo al
arrancarlo: `VITE_API_URL=http://localhost:9090 npm run dev`. Al compilar para producción,
define `VITE_API_URL` con la dirección del backend; si falta, la página apuntará a
`http://localhost:8080`.

## Ejecución

Usa dos terminales, ambas desde la raíz del proyecto.

**Backend**, en http://localhost:8080:

```bash
cd backend
go run ./cmd/api
```

**Frontend**, en http://localhost:5173:

```bash
cd frontend
npm install
npm run dev
```

Abre http://localhost:5173, elige una imagen y pulsa **Analizar**.

## Tests

Los tests no llaman a Google ni necesitan una API key.

```bash
cd backend
go test ./... -cover
```

La cobertura de cada paquete de `backend/internal/` supera el 90 %. El frontend se revisa con
`npm run lint` y `npm run build`, desde `frontend/`.

## API

`POST /api/analyze` recibe un `multipart/form-data` con la imagen en el campo `image`.

```bash
curl -F "image=@foto.jpg" http://localhost:8080/api/analyze
```

Respuesta correcta (200):

```json
{ "tags": [{ "label": "Car", "confidence": 0.99 }] }
```

Las etiquetas llegan en inglés, tal como las devuelve Google. Los errores tienen siempre la
forma `{ "error": "mensaje" }`:

| Código | Cuándo ocurre |
|---|---|
| 400 | Falta la imagen, está vacía o el archivo no es una imagen compatible |
| 413 | La imagen supera el tamaño máximo |
| 415 | Es una imagen de un formato no soportado, como GIF o BMP |
| 502 | Google Vision falló |
| 504 | Google Vision tardó demasiado |

## Arquitectura

```
React  ->  handler  ->  service  ->  ImageAnalyzer  ->  Google Vision
           (HTTP)       (reglas)     (interfaz)
```

- **`handler`** recibe la petición y traduce los errores a códigos HTTP.
- **`service`** valida la imagen y pide el análisis.
- **`analyzer`** define la interfaz `ImageAnalyzer` y su implementación con Google Vision.
- **`validation`** y **`config`** revisan la imagen y las variables de entorno.

Decisiones principales:

- **La IA está detrás de una interfaz.** Cambiar de proveedor no afecta al resto del código, y
  los tests usan un reemplazo.
- **El tipo de archivo se revisa por su contenido**, no por la extensión, que se puede falsificar.
- **El cliente de Vision usa gRPC.** El cliente REST envía la clave en la URL y puede dejarla
  visible en los errores de red.
- **Un solo tiempo límite para la IA.** El SDK ya reintenta los fallos temporales; el backend
  solo limita la espera total.
- **La imagen viaja como binario**, porque en base64 pesaría cerca de un 33 % más.

La especificación completa está en [`docs/SDD.md`](docs/SDD.md).

## Para producción

Quedó fuera del alcance de esta prueba, pero lo agregaría antes de publicar la aplicación:

- Límite de peticiones por usuario, para controlar el costo de Vision.
- HTTPS y autenticación.
- La clave en el gestor de secretos de la plataforma, distinta de la de desarrollo y
  restringida por IP.
- Métricas, trazas e integración continua.

## Uso de IA

Este proyecto se desarrolló con ayuda de Claude Code. Las reglas con las que trabajó están en
[`CLAUDE.md`](CLAUDE.md), y cada commit se revisó y aprobó antes de hacerlo.
