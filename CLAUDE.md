# Reglas del proyecto

Qué se construye: `docs/SDD.md`. Cómo se hacen los commits: `docs/COMMITS.md`.
Leer ambos antes de trabajar.

## Aprobación
- Nunca hacer commit, merge ni PR sin el "ok" explícito del autor para esa acción.
- El "ok" a un commit incluye su push a la rama de la fase.
- Proponer un plan breve de cada fase y esperar aprobación antes de implementarla.
- Trabajar una tarea de la sección 11 del SDD por vez.
- Ante la duda entre simple y sofisticado, elegir simple.
- Commits y PRs sin `Co-Authored-By` ni otra atribución a IA.

## Idioma
- Código, identificadores, comentarios, logs y commits: inglés.
- Textos de la interfaz, mensajes de error de la API y README: español.

## Go
- Formato con `gofmt`; `go vet` y `golangci-lint` sin avisos.
- Solo `net/http` para rutas. Toda dependencia nueva se justifica en una frase.
- Dependencias entre capas en un solo sentido: handler -> service -> analyzer.
- Inyección por constructor; sin estado global ni `init()`.
- `context.Context` como primer parámetro en todo lo que haga I/O.
- Errores envueltos con `%w` y comparados con `errors.Is` o `errors.As`. Solo el handler
  los traduce a códigos HTTP. Se registran una sola vez.
- `cmd/api/main.go` solo conecta piezas y arranca; sin lógica de negocio.
- Comentar el porqué, no lo que el código ya dice.

## React
- JavaScript, componentes de función pequeños y `useState`. Sin librerías de estado ni de UI.
- `fetch` solo en `src/services/api.js`.
- Liberar las URLs de preview con `URL.revokeObjectURL`.
- Accesible: `label` en inputs, `alt` en imágenes, errores con `role="alert"`.

## Seguridad
- Ningún secreto en código, logs, tests ni Git.
- No abrir, imprimir ni copiar el contenido de `.env`. La clave nunca se registra en logs.
- `os.Getenv` solo en `internal/config`; el resto del código recibe `Config`.
- Validar tipo y tamaño en el backend aunque el cliente ya lo haga.
- El cliente recibe mensajes genéricos; el detalle del error va al log.

## Tests
- Sin table-driven: un `_test.go` por archivo de código y una función por caso. Solo casos
  que comprueben un comportamiento distinto, de éxito y de error. Cobertura >= 90% en `backend/internal/`.
- Nunca llamar a Google Vision real: mock de `ImageAnalyzer` o servidor gRPC local.
- Solo claves falsas en los tests.
- Un test debe poder fallar por una razón concreta; nada para inflar el número.

## Verificación antes de proponer un commit
Backend (desde `backend/`):
```
gofmt -l .
go vet ./...
golangci-lint run
go test ./... -cover
```
Frontend (desde `frontend/`):
```
npm run lint
npm run build
```
