# Design

## Context

Las tools se registran a mano en `internal/handler/server.go`. El claim `scope` es un solo string y `tokenVerifier` lo publica como un único elemento de `TokenInfo.Scopes`. `ps` y `ss` tienen prohibido `os/exec`. Ver `proposal.md` (Why). Este change es la excepción, acotada a dos binarios. `add-extension-system` no se implementa.

## Goals / Non-Goals

**Goals:**

- Tools `journalctl` y `systemctl` que ejecutan esos binarios con argv construido en código.
- `journalctl` y consultas de `systemctl` con el token de lectura que ya existe.
- Rechazar `start`, `stop`, `restart` y `reload` sin ejecutar el binario.

**Non-Goals:**

- Los de `proposal.md`. No hay API de systemd en proceso ni un argv que arme el cliente.

## Decisions

### D1. Dos tools, los comandos de verdad

`AddJournalctlTool` y `AddSystemctlTool` se llaman desde `NewHandler` siempre. `serve` no gana flags. No hay cliente D-Bus ni dependencia `godbus`.

`journalctl` es la tool principal. `systemctl` cubre el resto de los comandos pedidos, con el mismo estilo de argv cerrado.

Alternativa descartada: mapear métodos del manager. El usuario pidió los comandos, no esa integración.

### D2. Ejecutor inyectable, sin shell

Una interfaz `Runner` con `Run(ctx, name, args) (stdout, stderr, exit, err)`. Producción usa `exec.CommandContext` con `name` igual a `journalctl` o `systemctl` (el `PATH` del servicio resuelve el binario; no se acepta una ruta del caller). Tests usan un fake que registra el argv.

`exec.Command` recibe el nombre y el slice. No se usa `sh -c`.

El test de `ps`/`ss` sigue prohibiendo `os/exec` en esos archivos. Un test de estos dos archivos falla si el nombre ejecutado no es exactamente uno de los dos, o si el argv contiene `-c` de shell.

### D3. Argv de `journalctl`

Siempre: `journalctl --no-pager --lines=<n>`. `n` default 100, rango 1..1000.

| Arg JSON | Flag | Notas |
|---|---|---|
| `unit` | `--unit=<name>` | un nombre concreto |
| `since` | `--since=<text>` | texto corto, sin metacaracteres |
| `until` | `--until=<text>` | igual que `since` |
| `priority` | `--priority=<level>` | enum fijo |
| `grep` | `--grep=<text>` | texto corto, sin metacaracteres; va como un solo elemento de argv |
| `boot` | `--boot` | booleano, boot actual |

Salida: primera línea `[journalctl exit=<code> truncated=<bool>]`, después stdout y, si hubo, stderr. Tope 64 KiB sobre el texto devuelto. Exit distinto de 0 no se esconde.

`since` y `until` aceptan hasta 64 caracteres: dígitos, letras, espacio, `:+-.,`. `grep` hasta 200, sin controles ni `;|&$`\``. `unit` usa la misma regla de nombre concreto que `systemctl` (sufijo de tipo, instancia `getty@tty1.service` permitida, `foo@.service` no).

### D4. Argv de `systemctl`

Siempre `systemctl --no-pager <command>` y, si aplica, la unit como un argumento aparte.

| `command` | Unit |
|---|---|
| `list-units`, `list-unit-files` | no |
| `status`, `is-active`, `is-enabled` | sí |

`start`, `stop`, `restart`, `reload` y cualquier otro comando devuelven error de tool y no llaman a `Run`. No hay scope nuevo.

Salida: `[systemctl command=<cmd> exit=<code> truncated=<bool>]` más el texto capturado, tope 64 KiB. Listados no se reescriben a tabla: se devuelve la salida del comando, truncada.

### D5. El token no cambia

`auth` sigue emitiendo solo `mcp:read`. No hay flag `--control` ni claim combinado. El endpoint sigue exigiendo ese único scope.

### D6. Permisos del proceso, fuera del binario

La unit no cambia. `mcp-agent` lee el journal del sistema si está en el grupo `systemd-journal`. El runbook dice cómo agregarlo y que hay que reiniciar el servicio. Sin el grupo, `journalctl` devuelve la salida del comando.

### D7. Docs

`docs/tools/journalctl.md` es la fuente de verdad de esa tool e incluye `## Prompt de ejemplo (agente)` con un prompt `Usa el tool linux-mcp `journalctl` para …`. `docs/tools/systemctl.md` igual, con un prompt de consulta (`status` o `is-active`).

## Risks / Trade-offs

- **[Risk] `os/exec` abre un camino que el resto del servidor cerró** → Mitigación: solo dos nombres de binario, argv armado en código, tests del argv, sin shell.
- **[Risk] `journalctl` vuelca logs con secretos** → Mitigación: tope de 100 líneas y 64 KiB, token ya exigido, misma audiencia que puede leer archivos con `cat`.
- **[Risk] El modelo pide `stop` igual** → Mitigación: el comando no está en el enum y el handler no ejecuta.
- **[Risk] Sin el grupo, `journalctl` responde vacío o con permiso denegado** → Mitigación: esa salida se devuelve tal cual y el runbook documenta el grupo.

## Migration Plan

1. Desplegar el binario. La unit no se toca. `auth` sigue igual y ya puede llamar `journalctl` y las consultas de `systemctl`.
2. Para ver el journal del sistema: agregar `mcp-agent` a `systemd-journal` y reiniciar el servicio. El reinicio invalida tokens.
3. Rollback: binario anterior. No hay flag ni estado que retirar.

## Open Questions

Ninguna.
