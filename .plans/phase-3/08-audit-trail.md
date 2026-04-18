---
title: "Phase 3 — Audit-Trail (events.jsonl pro Task)"
depends_on:
  - 06-storage-migration
status: proposed
---

# Phase 3 — Audit-Trail

## Ziel

Pro Task alle relevanten Agent-Aktivitäten und Statusübergänge in
einem append-only Log nachvollziehbar machen.

## Kontext

- Foreman startet opencode als Subprocess — dessen stdout/stderr
  sowie Foreman-interne Zustandsübergänge sind die Primärquelle.
- Persistenz im gleichen Task-Ordner wie in Plan 06 vereinbart:
  `.foreman/tasks/<id>/events.jsonl`.

## Event-Schema (jede Zeile ein JSON-Objekt)

```json
{
  "ts": "2026-04-18T10:40:00Z",
  "kind": "status_change" | "agent_output" | "tool_call" | "human_action" | "error",
  "source": "foreman" | "opencode" | "human",
  "payload": { ... }
}
```

## Arbeitsschritte

### 1. Writer

- `internal/audit/Writer` mit `Append(event)`; nutzt
  `O_APPEND|O_CREATE|O_WRONLY` + Mutex pro TaskID.
- Writer wird beim Task-Start instanziert, beim Task-Ende
  geschlossen.

### 2. Quellen anzapfen

- **Status-Änderungen**: Watcher aus Plan 04 emittiert ein
  `status_change`-Event mit `from`, `to`.
- **Agent-Output**: opencode-Subprocess-stdout zeilenweise
  lesen. Wenn opencode strukturiertes JSON liefert (zu
  prüfen), als `tool_call` mit geparstem Payload loggen;
  sonst als `agent_output` mit Raw-Text.
- **Human-Actions**: TUI emittiert `human_action` für
  manuelle Spaltenwechsel, geplante Approvals (Plan 09),
  Stop/Start, Diff-Öffnen.
- **Errors**: alle gefangenen Fehler aus Subprocess oder
  Watcher.

### 3. TUI-Ansicht „Agent Log"

- Neues Panel, erreichbar aus dem Ticket per Keybinding `l`.
- Liest `events.jsonl` mit Tail-Modus: nachladen bei neuen
  Zeilen (fsnotify auf die Datei).
- Filter-Zeile: nach `kind` oder `source` filtern.
- Rendering: Zeitstempel dim, Kind als farbiges Tag,
  Payload kompakt; Details zu einem Event mit `enter`
  aufklappen.

### 4. Rotation / Größe

- Keine automatische Rotation im MVP. Hinweis im Plan,
  dass später pro Task eine Obergrenze + Rotation sinnvoll
  wäre.

### 5. Privacy

- Agent-Output kann Secrets enthalten — Default: so loggen,
  wie opencode es liefert. Konfig-Flag
  `audit.scrub_secrets: false` zur späteren Aktivierung,
  erstmal Doku-Hinweis.

## Betroffene Dateien / Pfade

- Neu: `internal/audit/writer.go`, `internal/audit/reader.go`.
- Geändert: Agent-Runner (opencode-Wrapper) → an Audit-Writer
  andocken.
- Geändert: Watcher (Plan 04) → `status_change`-Events liefern.
- Neu: `internal/tui/agentlog/` View.

## Akzeptanzkriterien

- [ ] Bei Start eines Tasks entsteht `events.jsonl` mit Start-Event.
- [ ] opencode-Outputs und Tool-Calls landen in `events.jsonl`.
- [ ] Status-Änderungen (inkl. Auto-Transitions aus Plan 04) sind
      als `status_change` nachvollziehbar.
- [ ] TUI-Agent-Log zeigt Live-Stream und unterstützt Filter.
- [ ] Datei-Format ist mit `jq` / `cat` lesbar.

## Out of scope

- Zentrales Projekt-weites Log (nur per Task).
- Secret-Scrubbing (Flag vorsehen, aber nicht implementieren).
- Exporter (z.B. nach OpenTelemetry).
