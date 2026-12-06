# Tool: `journalctl`

Ejecuta el binario `journalctl` con un argv cerrado. No usa shell ni habla con una API de systemd. La salida queda acotada.

| Campo | Valor |
|-------|-------|
| Nombre MCP | `journalctl` |
| Código | `internal/tool/journalctl.go` |
| Registro | `AddJournalctlTool` → `NewHandler` (siempre) |
| Descripción MCP | Contrato en `tool.JournalctlToolDescription` |
| Scope | El token de lectura que ya emite `auth` |

## Parámetros

| Nombre | Tipo | Requerido | Descripción |
|--------|------|-----------|-------------|
| `unit` | `string` | no | Nombre concreto de unit, por ejemplo `nginx.service`. Se pasa como `--unit=` |
| `lines` | `int` | no | Líneas. Default `100`. Fuera de `1..1000` la tool rechaza la llamada |
| `since` | `string` | no | Valor de `--since` (hasta 64 caracteres: letras, dígitos, espacio, `:+-.,`) |
| `until` | `string` | no | Valor de `--until`, mismas reglas que `since` |
| `priority` | `string` | no | `emerg`, `alert`, `crit`, `err`, `warning`, `notice`, `info` o `debug` |
| `grep` | `string` | no | Texto de `--grep`, un solo argumento, hasta 200 caracteres, sin metacaracteres de shell |
| `boot` | `bool` | no | Si es `true`, agrega `--boot` (boot actual) |

El argv siempre empieza con `journalctl --no-pager --lines=<n>`. Un parámetro omitido no aparece como flag. Quedan fuera `--vacuum-*`, `--rotate`, `--flush`, `--file`, `--directory` y `--root`.

## Respuesta

```text
[journalctl exit=<code> truncated=<bool>]
<stdout y stderr del comando>
```

`truncated=true` cuando el texto supera 64 KiB. Un exit distinto de 0 se informa en la meta y la salida capturada se devuelve igual.

## Prompt de ejemplo (agente)

```text
Usa el tool linux-mcp `journalctl` para mostrar las últimas 50 líneas de la unit nginx.service con prioridad err.
```

## Notas

- Sin el grupo `systemd-journal` en `mcp-agent`, el comando puede responder que no hay journal o que falta permiso. Esa salida se devuelve tal cual. Ver el [runbook de instalación](../runbooks/install-systemd.md).
