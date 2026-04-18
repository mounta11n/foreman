---
title: "Phase 2 — Storage-Migration (JSON → Markdown) + Popup-Formular entschlacken"
depends_on:
  - 00-repo-rebase
status: proposed
---

# Phase 2 — Storage-Migration + Popup-Formular

## Ziel

Tasks von JSON auf Markdown + YAML-Frontmatter umstellen (Pfad:
`.foreman/tasks/`) und parallel das überladene Popup-Formular
entschlacken, da beide am Task-Schema hängen.

## Kontext

- OpenKanban speichert Board-Daten aktuell als JSON.
- Zielstruktur:

  ```
  .foreman/tasks/<id>/
    task.md        # Task-Definition + Beschreibung (YAML frontmatter + Body)
    status.md      # aktueller Status, Fragen, blocked_on
    events.jsonl   # (Plan 08, aber Pfad wird hier bereits reserviert)
  ```

- YAML-Frontmatter-Felder (Minimum, vom neuen Popup-Formular
  erfragt):
  - `id` (slug, auto-generiert)
  - `title`
  - `status` (`todo|in-progress|review|done`)
  - `worktree` (relativer Pfad, optional)
  - `agent` (z.B. `opencode`, optional, Default aus Config)
  - `base` (Git-Ref für Diff, optional)
  - `created_at`, `updated_at`
  - `tags` (Liste, optional)

## Arbeitsschritte

### 1. Schema definieren

- Go-Struct `Task` mit obigen Feldern + Body (`Description`).
- YAML-Marshalling via `gopkg.in/yaml.v3`.

### 2. Storage-Layer

- Interface `TaskStore` mit `List`, `Get`, `Create`,
  `Update`, `Delete`.
- Implementierung `MarkdownTaskStore` — liest/schreibt
  `.foreman/tasks/<id>/task.md`.
- Alte JSON-Implementierung bleibt temporär als `LegacyJSONTaskStore`
  hinter einem Feature-Flag, damit Migration verifizierbar ist.

### 3. Migration

- Einmal-Befehl `foreman migrate tasks` (oder Auto-Migration
  beim ersten Start, wenn alte JSON existiert):
  - JSON laden, pro Task Ordner anlegen, `task.md`
    schreiben, `status.md` mit aktuellem Status generieren.
  - Alte JSON-Datei nach `.foreman/_legacy/tasks.json` verschieben
    statt zu löschen.

### 4. Popup-Formular entschlacken

- Aktuell überladen → reduzieren auf absolut notwendige
  Felder beim Erstellen:
  - `title` (Pflicht)
  - `description` (optional, mehrzeilig)
  - `tags` (optional, Komma-separiert)
- Weitere Felder (`agent`, `base`, `worktree`) werden beim
  Start des Tickets / bei Übergang in „In Progress" erfragt,
  nicht beim Erstellen.
- Hilfetexte kürzen; wo ein Feldname selbsterklärend ist,
  Placeholder statt Beschreibungszeile nutzen.
- Tab-Order und Tastatur-Navigation auf das nötigste reduzieren;
  keine optischen Trennlinien zwischen jedem Feld.

### 5. Rendering & Parser

- `task.md` Rendering: Frontmatter + Body via einfacher
  Parser (erste `---`-Zeile, bis zweite `---`).
- Beim Schreiben: Frontmatter deterministisch sortieren,
  damit Git-Diffs klein bleiben.

### 6. Referenzen / Links

- Wo bisher Task-IDs hart in JSON verdrahtet waren, nun über
  den `TaskStore` auflösen.

## Betroffene Dateien / Pfade

- Neu: `internal/storage/markdown/*.go`.
- Neu: `internal/storage/legacy_json.go` (Umzug des bestehenden
  Codes).
- Geändert: alle Stellen, die bisher direkt JSON lasen/schrieben.
- Neu: `cmd/foreman/migrate.go` (Subcommand).
- Geändert: TUI-Popup-Komponente (Form-Felder).

## Akzeptanzkriterien

- [ ] Neue Tasks werden als `.foreman/tasks/<id>/task.md` angelegt.
- [ ] Bestehende JSON-Tasks werden beim ersten Start (oder per
      `foreman migrate tasks`) verlustfrei ins neue Schema
      überführt; alte Datei liegt unter `.foreman/_legacy/`.
- [ ] `go test ./internal/storage/...` deckt Roundtrip
      (Schreiben → Lesen) ab.
- [ ] Popup-Formular zeigt nur noch die drei Kern-Felder; visuell
      ruhiger, alle Felder in einem Viewport ohne Scrollen sichtbar.
- [ ] Git-Diffs beim Editieren eines Tasks sind minimal
      (Frontmatter-Sortierung stabil).

## Out of scope

- Event-Log / Audit (Plan 08).
- Multi-Board-Support (Zuordnung Ticket ↔ Board bleibt manuell).
