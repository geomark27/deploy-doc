# Bitácora de versiones — gtt (deploy-doc)

Historial de versiones con contexto de solicitud, decisiones técnicas e implementación.
Cada entrada sigue el formato: **Solicitud → Motivación → Diseño técnico → Archivos → Verificación**.

---

## Índice de versiones

| Versión | Fecha | Tipo | Descripción |
|---|---|---|---|
| [v1.0.x LTS](./v1.0.x-lts.md) | 2025 | **LTS** | Primera versión en producción — baseline del proyecto |
| [v1.1.0](./v1.1.0.md) | 2026-04-03 | Minor | BitbucketOrg dinámico, multi-commit, `--dry-run`, warning init, búsqueda x10 |
| [v1.1.1](./v1.1.1.md) | 2026-04-10 | Patch | Renombre a `gtt`, flags cortos, UI con colores y pasos, fix downgrade en update |
| [v1.1.5](./v1.1.5.md) | 2026-05-04 | **Security Patch** | Remediación DevSecOps: backdoor GTT_DEV, URLs/IDs hardcodeados, verificación de integridad en update |
| [v1.2.0](./v1.2.0.md) | 2026-05-04 | Minor | Eliminación total del legado deploy-doc: binarios, paths, instalador y migración automática de config |
| [v1.3.0](./v1.3.0.md) | 2026-09-21 | Minor | Preservación de "A Considerar" (issue #4), fix PATH Windows, `space-id` en v2, errores no silenciados en QA, escapado JQL/CQL, P-008 y primeros tests |
| [v1.4.0](./v1.4.0.md) | 2026-10-01 | Minor | `gtt backlog scan` (deuda técnica), `config.LoadLocal`, 7 bugs del conversor de `fetch`. **Publicado también como v1.3.1 y v1.4.1** (mismo contenido; referencia: v1.4.1) |
| [v1.4.2](./v1.4.2.md) | 2026-10-02 | Patch | Ayuda en dos niveles (`gtt help <comando>`, `-h`), `-h` que nunca ejecuta, skill `version-check` |
| [v1.5.0](./v1.5.0.md) | 2026-10-02 | Minor | Módulos en `backlog scan`: `modules` en la config, módulo por hallazgo, resumen por módulo y filtro `-m` |
| [v1.5.1](./v1.5.1.md) | 2026-10-05 | Patch | Skill `backlog-tareas` embebida en gtt: se instala y actualiza sola, cambios locales detectados y nunca sobrescritos, `gtt skill`, `local.md` |
| [v1.5.2](./v1.5.2.md) | 2026-10-24 | Patch | Licencia doble MIT o Apache 2.0: `LICENSE-MIT`, `LICENSE-APACHE` y sección del README. **Nunca se publicó como tag**: su contenido sale en v1.6.0 |
| [v1.6.0](./v1.6.0.md) | 2026-12-14 | Minor | **Fin de soporte**: gtt cede el paso a DRACO. Avisos por fecha (último día 31/12/2026, confirmación diaria desde 01/01/2027), `gtt draco`, `init` cerrado a usuarios nuevos |

---

## Formato de cada entrada

Secciones obligatorias:

1. **Solicitud** — qué pidió el usuario/equipo en lenguaje natural
2. **Motivación** — por qué era necesario el cambio
3. **Diseño técnico** — decisiones tomadas y sus razones
4. **Archivos modificados** — lista de archivos con descripción del cambio
5. **Cómo verificar** — comandos concretos para validar cada cambio
