# Tool: `systemctl`

Ejecuta el binario `systemctl` con un enum cerrado de comandos. No usa shell ni una API de systemd.

| Campo | Valor |
|-------|-------|
| Nombre MCP | `systemctl` |
| Código | `internal/tool/systemctl.go` |
| Registro | `AddSystemctlTool` → `NewHandler` (siempre) |
| Descripción MCP | Contrato en `tool.SystemctlToolDescription` |

## Parámetros

| Nombre | Tipo | Requerido | Descripción |
|--------|------|-----------|-------------|
| `command` | `string` | sí | `status`, `list-units`, `list-unit-files`, `is-active`, `is-enabled` |
| `unit` | `string` | según el comando | Obligatoria en `status`, `is-active` e `is-enabled`. Un nombre concreto de unit |

El argv es `systemctl --no-pager <command>` y, si aplica, la unit como argumento aparte. `start`, `stop`, `restart`, `reload` y cualquier otro comando se rechazan sin ejecutar el binario. El servidor sigue siendo de solo lectura.

## Respuesta

```text
[systemctl command=<cmd> exit=<code> truncated=<bool>]
<stdout y stderr del comando>
```

Tope 64 KiB. Un exit distinto de 0 se informa en la meta.

## Prompt de ejemplo (agente)

```text
Usa el tool linux-mcp `systemctl` para ver si nginx.service está active.
```

## Notas

- No arranca, para ni reinicia units. La unit de referencia de linux-mcp no cambia. Ver el [runbook de instalación](../runbooks/install-systemd.md).
