# Commits, ramas y PRs

## Formato
```
tipo: descripción

Body: qué cambia y por qué.

Footer opcional.
```

- **Título:** en inglés, imperativo (`add`, no `added`), minúscula, sin punto final.
  Ideal 50 caracteres, máximo 72.
- **Body:** en inglés y obligatorio. Separado del título por una línea en blanco, de 1 a 3
  frases o viñetas, con líneas de hasta 72 caracteres. Explica el qué y, sobre todo, el
  porqué; el cómo ya está en el diff.
- **Footer:** solo si hace falta: `BREAKING CHANGE: ...` o `Refs #n`.
- Sin scope y sin `Co-Authored-By` ni otra atribución a IA.

## Tipos
| Tipo | Uso |
|---|---|
| `feat` | Funcionalidad nueva, con sus tests básicos |
| `fix` | Corrección de un error |
| `test` | Tests que amplían cobertura, sin cambiar comportamiento |
| `docs` | Solo documentación |
| `chore` | Configuración, herramientas, dependencias |
| `refactor` | Cambio interno sin alterar comportamiento |

## Ejemplo
```
feat: validate file size and type via magic bytes

Reject empty, oversized and unsupported files before calling Vision.
The type is read from the content because the extension and the
Content-Type header are set by the client and can be forged.
```

Evitar: `update code`, `fix stuff`, `WIP`, o un título que necesite "and" para unir dos
cambios sin relación.

## Atomicidad
- Un commit tiene un solo propósito y equivale a una tarea de la sección 11 del SDD.
- Compila y pasa los tests por sí mismo, sin depender del siguiente.

## Flujo de cada commit
1. Implementar una sola tarea.
2. Correr formato, linters y tests (comandos en `CLAUDE.md`).
3. Revisar que no haya secretos ni archivos ajenos a la tarea.
4. Mostrar al autor los archivos, el resumen del diff y el mensaje completo.
5. Hacer commit solo con su "ok" explícito, que incluye el push a la rama de la fase.
   PR y merge a `main` se aprueban aparte.

## Ramas y PRs
- `main` siempre funciona. La fase 0 va directo a `main`; después, una rama por fase.
- Nombres: `feature/<tema>` o `docs/<tema>`, en kebab-case y en inglés.
- Cada fase se integra con un PR y **merge commit**. Sin squash: borraría los commits
  atómicos que se evalúan.
- Título del PR con el mismo formato que un commit. Descripción breve: qué, por qué y
  cómo se probó.
- No reescribir historial ya publicado.
