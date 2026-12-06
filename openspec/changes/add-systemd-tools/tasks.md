# Tasks

## 1. El token sigue siendo de lectura

- [x] 1.1 Dejar `token.Issue` emitiendo solo `mcp:read`. Verificar con el test de ida y vuelta que el scope es `mcp:read`.
- [x] 1.2 El request de `internal/issuer` no acepta un scope de control. Verificar con un test que `{"scope":"mcp:admin"}` no cambia el scope emitido.
- [x] 1.3 `linux-mcp auth` no tiene flag `--control`. Verificar que `auth --help` no lo muestra y que `docs/commands/auth.md` tampoco.

## 2. Tool `journalctl`

- [x] 2.1 Definir `Runner` y el armado de argv de `journalctl` (`--no-pager`, `--lines`, flags opcionales de `design.md` D3, validación de `unit`, `since`, `until`, `grep` y `priority`). Verificar con tests de tabla: args válidos producen el argv esperado; metacaracteres, `lines` fuera de 1..1000 y un nombre de unit inválido no llaman al runner; el argv no incluye flags de vacuum, rotate, flush, file, directory ni root.
- [x] 2.2 Implementar `AddJournalctlTool` y llamarla desde `NewHandler` en todo arranque. Formato `[journalctl exit= truncated=]`, tope 64 KiB, exit distinto de 0 devuelto con la salida. Verificar con el runner falso: la tool está en la lista con la config por defecto; una salida mayor a 64 KiB queda truncada; un exit 1 no dispara otro transporte.
- [x] 2.3 Documentar la tool en `docs/tools/journalctl.md` (args, topes, validación, forma de la respuesta) incluyendo `## Prompt de ejemplo (agente)` con al menos un prompt en español neutro que empiece `Usa el tool linux-mcp `journalctl` para …`. Enlazarla en `docs/README.md` y en la tabla de tools de `README.md`. Verificar que los tres archivos mencionan la tool y que la sección de prompt existe.

## 3. Tool `systemctl`

- [x] 3.1 Implementar `AddSystemctlTool` con el enum de solo lectura de `design.md` D4, `--no-pager`, `unit` obligatoria en `status`, `is-active` e `is-enabled`, y el tope de 64 KiB. `start`, `stop`, `restart` y `reload` se rechazan sin ejecutar. Verificar con el runner falso.
- [x] 3.2 Afirmar en un test que estos paquetes solo ejecutan los nombres `journalctl` y `systemctl`, y que `ps.go` y `ss.go` siguen sin importar `os/exec`. Verificar que ese test pasa.
- [x] 3.3 Documentar la tool en `docs/tools/systemctl.md` (enum de lectura, unit, forma de la respuesta) incluyendo `## Prompt de ejemplo (agente)` con un prompt de consulta. Enlazarla en `docs/README.md` y en el `README.md`. Verificar que la sección de prompt existe y nombra `systemctl`.
- [x] 3.4 Documentar en `docs/runbooks/install-systemd.md` que las tools ejecutan `journalctl` y consultas de `systemctl`, que la unit de referencia no cambia y el grupo `systemd-journal`. Verificar que el runbook nombra el grupo y no instala polkit, y que `deploy/systemd/linux-mcp.service` no gana flags nuevos.

## 4. Integración

- [x] 4.1 Correr `go test ./...` y dejarlo en verde con el verifier de scopes y las dos tools cubiertos por los tests de los grupos anteriores.

## Workflow follow-up

- Implementar con `/opsx:apply` sobre `add-systemd-tools`.
- Dejar `add-extension-system` sin implementar.
