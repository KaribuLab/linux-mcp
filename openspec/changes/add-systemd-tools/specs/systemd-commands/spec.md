# Spec Delta

## Purpose

Correr `journalctl` y consultas de `systemctl` desde tools MCP con argumentos acotados, sin cambiar el estado del sistema ni hablar con una API de systemd.

## ADDED Requirements

### Requirement: Journalctl and systemctl tools are always registered
Every successful server start MUST advertise MCP tools named `journalctl` and `systemctl`. The server MUST NOT provide a flag or file that omits either tool or loads a replacement implementation.

#### Scenario: Default start advertises both tools
- **WHEN** `serve` starts with no extra flags
- **THEN** the tool list MUST include `journalctl` and `systemctl` together with the existing core tools

### Requirement: Journalctl runs only the journalctl binary
The `journalctl` tool MUST execute the `journalctl` binary with an argument vector built only from the typed parameters `unit`, `lines`, `since`, `until`, `priority`, `grep`, and `boot`. It MUST pass `--no-pager`. It MUST NOT invoke a shell. It MUST NOT contact the systemd manager over D-Bus. A parameter that is omitted MUST NOT appear as a flag.

#### Scenario: Unit filter becomes a single flag
- **WHEN** `journalctl` is called with `unit` set to `nginx.service` and no other optional parameters
- **THEN** the executed argv MUST include `--no-pager` and `--unit=nginx.service` and MUST NOT include a shell

#### Scenario: Empty call uses the default line cap
- **WHEN** `journalctl` is called with no parameters
- **THEN** the command MUST run with `--no-pager` and a default of 100 lines

### Requirement: Journalctl cannot modify or retarget the journal
The tool MUST reject any attempt to vacuum, rotate, flush, or choose journal files, directories, or roots. The implemented parameter set MUST NOT include those operations.

#### Scenario: No vacuum flag is ever passed
- **WHEN** any successful `journalctl` call runs
- **THEN** the argv MUST NOT contain `--vacuum-size`, `--vacuum-time`, `--vacuum-files`, `--rotate`, `--flush`, `--file`, `--directory`, or `--root`

### Requirement: Journalctl output is capped
`lines` MUST default to 100 and MUST be rejected outside 1..1000. The returned text MUST include the command's exit status and MUST be truncated to at most 64 KiB, with the metadata marking truncation when the output exceeded that size.

#### Scenario: Lines above the max are rejected
- **WHEN** `lines` is 1001
- **THEN** the tool MUST return an error and MUST NOT execute `journalctl`

#### Scenario: Large output is truncated
- **WHEN** `journalctl` writes more than 64 KiB
- **THEN** the payload MUST stay within 64 KiB and MUST say that the output was truncated

### Requirement: Journalctl arguments are validated
`unit` MUST be a single concrete unit name. `priority` MUST be one of `emerg`, `alert`, `crit`, `err`, `warning`, `notice`, `info`, `debug`. `since`, `until`, and `grep` MUST be rejected when they contain whitespace control characters or shell metacharacters. Invalid input MUST NOT execute the binary.

#### Scenario: Metacharacters in grep
- **WHEN** `grep` contains `;`, `|`, `&`, `` ` ``, `$`, or a newline
- **THEN** the tool MUST return an error and MUST NOT execute `journalctl`

### Requirement: Systemctl runs only the systemctl binary
The `systemctl` tool MUST execute the `systemctl` binary with `--no-pager` and a `command` of exactly `status`, `list-units`, `list-unit-files`, `is-active`, or `is-enabled`. It MUST NOT invoke a shell and MUST NOT use D-Bus from this process. Any other command MUST be rejected without execution.

#### Scenario: Unknown systemctl command
- **WHEN** `command` is `daemon-reload`
- **THEN** the tool MUST return an error and MUST NOT execute `systemctl`

### Requirement: Systemctl unit commands require a valid unit
`status`, `is-active`, and `is-enabled` MUST require `unit`. `list-units` and `list-unit-files` MUST NOT. `unit` MUST be one concrete unit name; path separators, whitespace, and shell metacharacters MUST be rejected before execution.

#### Scenario: Status without a unit
- **WHEN** `command` is `status` and `unit` is empty
- **THEN** the tool MUST return an error and MUST NOT execute `systemctl`

### Requirement: Mutating systemctl commands are rejected
`start`, `stop`, `restart`, and `reload` MUST be rejected. The tool MUST NOT execute `systemctl` for those commands. The server MUST NOT issue a scope other than `mcp:read` for this feature.

#### Scenario: Stop is not executed
- **WHEN** `command` is `stop` and `unit` is `nginx.service`
- **THEN** the tool MUST return an error and MUST NOT execute `systemctl`

### Requirement: Command failure is returned as tool text
When either binary exits non-zero, the tool MUST still return the captured output and the exit status. It MUST NOT replace the command with another transport.

#### Scenario: journalctl exits non-zero
- **WHEN** `journalctl` exits with a non-zero status
- **THEN** the payload MUST include that status and the captured output

### Requirement: Command docs include an agent prompt
`docs/tools/journalctl.md` and `docs/tools/systemctl.md` MUST document each tool's parameters, caps, validation, and response shape. Each file MUST include `## Prompt de ejemplo (agente)` with at least one Spanish-neutral prompt starting with `Usa el tool linux-mcp ` followed by that tool's name. `docs/README.md` and the project `README.md` MUST link both documents.

#### Scenario: Journalctl doc has the prompt section
- **WHEN** an operator opens `docs/tools/journalctl.md`
- **THEN** the document MUST contain `## Prompt de ejemplo (agente)` and a prompt that names `journalctl`

### Requirement: Runbook explains journal access
`docs/runbooks/install-systemd.md` MUST state that these tools run `journalctl` and read-only `systemctl`, that the reference unit is unchanged, and that `mcp-agent` needs the `systemd-journal` group to read the system journal.

#### Scenario: Operator looks up journal access
- **WHEN** an operator reads the install runbook
- **THEN** the document MUST mention the `systemd-journal` group and MUST NOT install a polkit rule
