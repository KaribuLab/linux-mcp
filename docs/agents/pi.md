# Conectar Pi a linux-mcp

[Pi](https://pi.dev) (CLI `@earendil-works/pi-coding-agent`) habla MCP por stdio o Streamable HTTP. linux-mcp usa HTTP + bearer; no hace falta puente ni OAuth.

## 1. Preparar el acceso

En el host del servicio, como miembro del grupo `mcp-admin`:

```bash
linux-mcp auth --ttl 8h
```

Desde tu máquina, abre el túnel (el servidor solo escucha en loopback):

```bash
ssh -N -L 5000:127.0.0.1:5000 usuario@host-del-servicio
```

Exportá el token en la misma shell desde la que vas a lanzar Pi:

```bash
export LINUX_MCP_TOKEN=<token>
```

## 2. Configurar el servidor MCP

### Opción A — CLI (recomendado)

Usuario (`~/.pi/agent/mcp.json`):

```bash
pi mcp add linux-mcp \
  --url http://localhost:5000 \
  --bearer-token-env-var LINUX_MCP_TOKEN
```

Solo este proyecto (`.pi/mcp.json`), tras confiar el directorio:

```bash
pi mcp add -l linux-mcp \
  --url http://localhost:5000 \
  --bearer-token-env-var LINUX_MCP_TOKEN
```

### Opción B — archivo JSON

En `~/.pi/agent/mcp.json` (o `.pi/mcp.json` del proyecto):

```json
{
  "$schema": "https://pi.dev/schemas/mcp.schema.json",
  "mcpServers": {
    "linux-mcp": {
      "url": "http://localhost:5000",
      "headers": {
        "Authorization": "Bearer ${LINUX_MCP_TOKEN}"
      },
      "description": "Tools de filesystem y runtime Linux vía linux-mcp"
    }
  }
}
```

Pi expande `${LINUX_MCP_TOKEN}` desde el entorno. No escribas el JWT en el archivo.

Importante: con header `Authorization` (o `--bearer-token-env-var`) Pi **no** intenta OAuth ante un `401`. linux-mcp no tiene servidor de autorización; el token siempre sale de `linux-mcp auth`.

## 3. Verificar

```bash
pi mcp list
```

Debe mostrar `linux-mcp` conectado y listar tools (`cat`, `list`, …). Sale con código 1 si la entrada es inválida o el servidor no conecta.

Dentro de una sesión interactiva:

```text
/mcp
```

Seleccioná `linux-mcp` para ver tools, reconectar o deshabilitar. Si editaste `mcp.json` fuera de la sesión, `/reload`.

## Renovar el token

Cuando el token expira o el servicio se reinicia, las llamadas fallan con `401`. Volvé a ejecutar `linux-mcp auth`, exportá el valor nuevo en `LINUX_MCP_TOKEN` y reiniciá Pi (o `/mcp` → reconnect). El header se relee del entorno en cada llamada cuando usás `--bearer-token-env-var` / `${…}`.

## Notas

- `type` es opcional: con `url` Pi usa Streamable HTTP (`http` / `streamable-http`). No uses `sse`.
- Timeout por request: 60 s por defecto (`"timeout": <segundos>` si el túnel es lento).
- Preferí credenciales en el archivo de usuario (`~/.pi/agent/mcp.json`); el de proyecto solo tras trust.
- Docs oficiales MCP de Pi: https://docs.pi.dev/latest/mcp
- No hace falta `--cors`: Pi no es un browser y no manda `Origin`.

## Ver también

- [`linux-mcp auth`](../commands/auth.md)
- [Instalar con systemd](../runbooks/install-systemd.md)
- [Instalar con one-liner](../runbooks/install-one-line.md)
