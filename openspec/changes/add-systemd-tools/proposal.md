## Why

Lo que hace falta es correr los comandos de systemd, sobre todo `journalctl`, desde tools fijas del binario. Una integración con el manager (D-Bus, propiedades, jobs) no sirve: el agente tiene que ver la misma salida que el operador ve en la terminal, con argumentos acotados.

## What Changes

- Dos tools MCP, registradas siempre en `NewHandler`, sin flag para apagarlas ni sustituirlas: `journalctl` (la principal) y `systemctl`.
- Cada tool arma un argv fijo y ejecuta solo ese binario. No hay shell, no hay string de comando libre y no hay cliente D-Bus.
- `journalctl` es de solo lectura. Args tipados: `unit`, `lines`, `since`, `until`, `priority`, `grep`, `boot`. Siempre `--no-pager`. Tope de líneas y de bytes. Quedan fuera los flags que modifican el journal (`--vacuum-*`, `--rotate`, `--flush`, `--file`, `--directory`, `--root`).
- `systemctl` de solo lectura, enum cerrado: `status`, `list-units`, `list-unit-files`, `is-active`, `is-enabled`. `start`, `stop`, `restart`, `reload` y cualquier otro comando se rechazan sin ejecutar el binario. Siempre `--no-pager`. El servidor no gana un scope de escritura.
- Documentación: `docs/tools/journalctl.md`, `docs/tools/systemctl.md`, filas en `docs/README.md` y en el `README.md`, y una sección en `docs/runbooks/install-systemd.md`. La unit de referencia no cambia. El runbook explica el grupo `systemd-journal` para que `mcp-agent` pueda leer el journal.

### Non-goals

- Integración con systemd por D-Bus, `sd-journal` u otra API del manager.
- Registro de extensiones, flag `--extensions`, plugins o scripts.
- Pasar un argv libre o una línea de shell.
- `start`, `stop`, `restart`, `reload`, `enable`, `disable`, `mask`, `daemon-reload`, `isolate`, `edit`, `cat` de units, ni flags de `journalctl` que borran, rotan o eligen archivos del journal.
- Un scope distinto de `mcp:read`, o un flag de `auth` para concederlo.
- Cambiar la unit de referencia, los contratos de las tools actuales, o el scope que el endpoint exige a toda request.

## Capabilities

### New Capabilities

- `systemd-commands`: tools MCP `journalctl` y `systemctl` de solo lectura, argv cerrado, topes de salida, docs y prompts de ejemplo.

### Modified Capabilities

- (ninguno). `auth` sigue emitiendo solo `mcp:read`.

## Impact

- Código nuevo: `internal/tool/journalctl.go`, `internal/tool/systemctl.go`. Únicos archivos de tool que importan `os/exec`, y solo para esos dos binarios. Tests con un ejecutor falso.
- Código modificado: `internal/handler/server.go` (dos `Add*Tool`). El test que prohíbe `os/exec` en `ps`/`ss` sigue vigente; un test aparte afirma que el ejecutable es solo `journalctl` o `systemctl`.
- Sin dependencia D-Bus.
- Docs nuevas: `docs/tools/journalctl.md`, `docs/tools/systemctl.md`.
- Docs tocadas: `docs/README.md`, `README.md`, `docs/runbooks/install-systemd.md`.
- Runtime: sin el grupo `systemd-journal` (o `adm`), `journalctl` no ve el journal del sistema y la tool devuelve esa salida de error.
- Breaking: ninguno. `auth` sigue emitiendo solo `mcp:read`.
- `add-extension-system` no se implementa.
