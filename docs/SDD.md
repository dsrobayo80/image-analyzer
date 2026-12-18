# SDD: image-analyzer

Documento de especificación y plan de implementación. Autocontenido: contiene todo
el contexto necesario para construir el proyecto. Las reglas de código, seguridad y
tests viven en `CLAUDE.md` (raíz del repo) y las de Git en `docs/COMMITS.md`. Ambas
son obligatorias.

---

## 1. Contexto
Prueba técnica de desarrollo full-stack con IA. El proyecto se evalúa por:
funcionalidad completa, calidad de código, manejo de errores, calidad del historial Git,
calidad del README y experiencia de usuario.

## 2. Objetivo
Aplicación web full-stack: el usuario sube una imagen, el backend la envía a una IA
pre-entrenada y el frontend muestra la imagen subida junto con una lista de tags y su
confianza.

## 3. Requisitos funcionales
- RF1. El usuario selecciona una imagen desde su computadora.
- RF2. Un botón "Analizar" envía la imagen al backend (deshabilitado sin imagen).
- RF3. Mientras se procesa, se muestra un indicador de carga.
- RF4. Se muestra la imagen subida y los tags con su confianza.
- RF5. Los errores se muestran con un mensaje claro y comprensible.

## 4. Requisitos no funcionales
- RNF1. Credenciales solo por variables de entorno, jamás en el código ni en Git.
- RNF2. Validación de tipo y tamaño en el backend.
- RNF3. Cobertura de tests >= 90% sobre `backend/internal/`.
- RNF4. UI responsiva (mobile-first).
- RNF5. Backend y frontend arrancan en local con un comando cada uno.
- RNF6. Un desarrollador nuevo puede correr el proyecto solo con el README.

## 5. Decisiones de diseño (ya tomadas, no re-discutir)
- Nombre del repo y proyecto: `image-analyzer`.
- Monorepo con `backend/` y `frontend/`. No microservicios: son dos piezas de una
  misma app, se despliegan juntas y comparten ciclo de vida.
- Backend: Go >= 1.26 (mínimo que exige el SDK de Vision v2.18.0), solo `net/http`
  estándar para rutas. Sin frameworks web.
- Frontend: React + JavaScript con Vite. Sin TypeScript.
- IA: Google Cloud Vision, solo Label Detection (sin OCR ni otras features), detrás de
  la interfaz `ImageAnalyzer`. Se usa el SDK oficial de Go:
  `cloud.google.com/go/vision/v2/apiv1`, autenticado con una service account
  (JSON) apuntada por `GOOGLE_APPLICATION_CREDENTIALS`. Decisión cerrada y validada
  con una prueba real (ver sección 7).
- Cliente del SDK: `NewImageAnnotatorRESTClient`. Es el mismo SDK sobre HTTP en lugar
  de gRPC, lo que permite probar el analyzer con un servidor `httptest`.
- Arquitectura en capas ligeras (hexagonal simplificada): handler -> service -> analyzer.
- Inyección de dependencias por constructor.
- Imagen enviada como `multipart/form-data` (binario), no en JSON/base64 (el base64
  pesa ~33% más y añade costo de codificación).

## 6. Arquitectura y estructura
```
image-analyzer/
├── backend/
│   ├── cmd/api/main.go        # solo wiring y arranque
│   ├── internal/
│   │   ├── handler/           # HTTP: parsea la request, llama al service, responde
│   │   ├── service/           # lógica: valida y orquesta
│   │   ├── analyzer/          # interfaz ImageAnalyzer + impl Google Vision
│   │   ├── validation/        # tipo (magic bytes) y tamaño
│   │   └── config/            # variables de entorno
│   └── go.mod
├── frontend/
│   └── src/ (components/, services/, App.jsx)
├── docs/
│   ├── SDD.md                 # este documento
│   └── COMMITS.md             # formato de commits, ramas y PRs
├── .env.example
├── .gitignore
├── CLAUDE.md
└── README.md
```

Flujo:
1. Front: `POST /api/analyze` con `FormData` (campo `image`).
2. Handler: limita el tamaño, extrae el archivo, llama al service.
3. Service: valida con `validation`, llama a `ImageAnalyzer.Analyze(ctx, image)`.
4. Analyzer: llama a Google Vision y mapea la respuesta al contrato propio.
5. Handler: responde JSON.

Interfaz (referencia):
```go
type ImageAnalyzer interface {
    Analyze(ctx context.Context, image []byte) ([]Tag, error)
}

type Tag struct {
    Label      string  `json:"label"`
    Confidence float64 `json:"confidence"`
}
```

## 7. Contrato de la API
`POST /api/analyze`
- Request: `multipart/form-data`, campo `image`.
- 200: `{ "tags": [ { "label": "Dog", "confidence": 0.98 } ] }`
- Error: `{ "error": "mensaje claro" }`

| Caso | Código |
|---|---|
| Archivo ausente, vacío o cuyo contenido no es una imagen (PDF, texto) | 400 |
| Archivo demasiado grande | 413 |
| Es una imagen, pero de formato no permitido (GIF, BMP) | 415 |
| La IA falla | 502 |
| Timeout de la IA | 504 |
| Error interno inesperado | 500 |

Las etiquetas de Google Vision llegan en inglés; devolver tal cual (traducir es opcional
y fuera de alcance).

Respuesta real de Vision (prueba previa con una foto de un auto). Cada etiqueta trae
`description` (texto) y `score` (`float32`, entre 0 y 1), ordenadas de mayor a menor:
```
Car 0.99154454
Land vehicle 0.9883012
Vehicle 0.98522395
Motor vehicle 0.9743266
Automotive lighting 0.92946136
Car door 0.8888652
Auto show 0.8818134
Concept car 0.85553396
Alloy wheel 0.8514511
Personal luxury car 0.8382287
```
Mapeo a nuestro contrato: `description` -> `label`, `score` (float32) -> `confidence`
(float64). Devuelve ~10 etiquetas por defecto. Usar esta respuesta como fixture en los
tests del analyzer, sin llamar a la IA real.

Vision también puede responder HTTP 200 con un error dentro de `responses[0].error`;
se trata como fallo de la IA (502).

## 8. Validación y seguridad
- Tipo real por magic bytes: `http.DetectContentType` con los primeros 512 bytes.
  Nunca confiar solo en la extensión ni en el header `Content-Type`.
- Formatos permitidos: JPEG, PNG, WEBP.
- Límite de tamaño con `http.MaxBytesReader` (5 MB por defecto, configurable).
- Timeout en la llamada a la IA con `context`.
- CORS limitado al origen del front.
- No exponer errores internos al cliente; el detalle va a logs (sin claves ni imágenes).
- Secretos: las credenciales NUNCA se hardcodean ni se commitean. `.env` y
  `credentials/` en `.gitignore`; `.env.example` versionado con valores vacíos.
  El backend falla al arrancar si falta una variable requerida o el archivo de
  credenciales no existe. El front jamás recibe credenciales.
- Credenciales de Google: el JSON de la service account vive en
  `credentials/service-account.json` (fuera de Git) y se referencia con
  `GOOGLE_APPLICATION_CREDENTIALS`. El SDK lo lee solo; el código no lo parsea.
  Nunca pegar su contenido en chats, issues ni logs.
- Quien evalúa no recibe la credencial del autor: el README explica cómo crear una propia.
- Si una clave se filtra a un commit: revocar y rotar (borrar el commit no basta).

Variables de entorno:

| Variable | Descripción | Requerida |
|---|---|---|
| `GOOGLE_APPLICATION_CREDENTIALS` | Ruta al JSON de la service account de Google Cloud | Sí |
| `PORT` | Puerto del backend (default 8080) | No |
| `MAX_UPLOAD_MB` | Tamaño máximo (default 5) | No |
| `ANALYZE_TIMEOUT_SECONDS` | Timeout de la IA (default 15) | No |
| `ALLOWED_ORIGIN` | Origen permitido por CORS | Sí |

## 9. Tests
- Cobertura >= 90% en `backend/internal/` (`go test ./... -cover`); sin tests vacíos
  para inflar el número. Table-driven. Nunca llamar a la IA real.
- Cada commit `feat` incluye sus tests básicos; los commits `test` amplían casos límite.
- validation: imagen válida, no imagen, muy grande, vacía, formato no soportado.
- service: éxito y fallo de la IA con mock de `ImageAnalyzer`.
- handler (`httptest`): 200, 400, 413, 415, 502, 504.
- analyzer: mapeo de la respuesta de Vision al contrato propio (con servidor HTTP de prueba).
- Frontend: tests básicos de componentes clave (carga, resultados, error).

## 10. Frontend (React + JavaScript)
- Componentes pequeños: `ImageUploader`, `ResultsView`, `Loader`, `ErrorMessage`.
- Estado con `useState`: archivo, preview, loading, resultados, error.
- Llamada HTTP aislada en `services/api.js` usando `fetch` + `FormData`.
- Preview con `URL.createObjectURL`.
- Validación ligera en el cliente solo por UX (la real está en el backend).
- Responsivo, sin librerías de UI pesadas.

## 11. Plan de implementación
Regla: 1 tarea = 1 commit (14 en total). No avanzar sin tests y linters en verde.
Prohibido juntar varias tareas en un commit. Cada fase se integra a `main` con un PR.
El formato de los mensajes y el flujo de aprobación están en `docs/COMMITS.md`.

Fase 0. `main`
1. `chore: init repo with gitignore and env example`
2. `docs: add SDD and contribution rules`

Fase 1. `feature/backend-api`

3. `feat: add config loading from environment variables`
4. `feat: add POST /api/analyze with stub response`

Fase 2. `feature/upload-validation`

5. `feat: validate file size and type via magic bytes`
6. `test: cover upload validation cases`

Fase 3. `feature/vision-integration`

7. `feat: add ImageAnalyzer interface and Google Vision implementation`
8. `test: add service tests with mock analyzer`

Fase 4. `feature/error-handling`

9. `feat: return consistent JSON errors and add AI call timeout`
10. `test: cover handler status codes`

Fase 5. `feature/frontend-uploader`

11. `chore: scaffold React app with Vite`
12. `feat: add image selection and preview`
13. `feat: add loading state, results view and error handling`

Fase 6. `docs/readme`

14. `docs: complete README with setup and environment variables`

Si falta tiempo, se recorta primero el pulido visual y los tests de frontend; nunca el
flujo completo, el manejo de errores ni el README.

## 12. README (entregable)
En español. Descripción, tecnologías con versiones, instalación y ejecución local (backend
y frontend), configuración de variables de entorno (incluyendo cómo crear la service
account propia), cómo correr tests. Verificar clonando en una carpeta limpia y siguiendo
el README tal cual.

## 13. Definición de terminado
- [ ] `POST /api/analyze` funciona de punta a punta con la IA real
- [ ] El front cumple RF1-RF5 y es responsivo
- [ ] Errores manejados con los códigos de la sección 7
- [ ] Cobertura >= 90% en `backend/internal/`; linters sin errores
- [ ] Ningún secreto en el repo ni en el historial
- [ ] Historial Git: commits atómicos, Conventional Commits, ramas por fase
- [ ] README probado en una carpeta limpia

## 14. Instrucciones para Claude Code
1. Leer `CLAUDE.md`, `docs/COMMITS.md` y este documento completos antes de empezar.
2. Proponer un plan breve de la fase actual y esperar aprobación antes de implementar.
3. Implementar una tarea por vez, siguiendo la sección 11, y mostrarla antes del commit.
   Ningún commit, push ni PR se hace sin aprobación explícita.
4. Ejecutar linters y tests antes de proponer cada commit.
5. No añadir dependencias, capas ni patrones sin justificarlo en una frase.
6. Ante la duda entre simple y sofisticado, elegir simple.
