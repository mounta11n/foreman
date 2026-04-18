# Foreman — Planungs-Übersicht

## Kontext

**Foreman** ist eine TUI-Anwendung („Bauleiter") zur Verwaltung agenter
Coding-Sessions. Sie basiert auf einem Fork von
[OpenKanban](https://github.com/TechDufus/openkanban) und erweitert
dessen Kanban-Board um agent-spezifische Workflows.

- **Phase-1-Outcome**: Lauffähiger OpenKanban-Fork unter
  `mounta11n/foreman`.
- **Agentic-Backend**: `opencode` (Subprocess). `vibe` ist derzeit nicht
  kompatibel; andere CLI-Tools wurden nicht evaluiert und kommen später.
- **Assignment**: Tickets ↔ Kanban-Board-Zuordnung erfolgt derzeit
  manuell.

## Phasenübersicht

| Phase | Fokus | Pläne |
| --- | --- | --- |
| 2.0 | Prep | `phase-2/00-repo-rebase.md` |
| 2   | Anpassen | `phase-2/04-review-column.md`, `05-diff-view.md`, `06-storage-migration.md`, `07-notifications.md` |
| 3   | Foreman-spezifische Features | `phase-3/08-audit-trail.md` (Punkte 9 & 10 folgen) |

## Abhängigkeiten (DAG)

```
00-repo-rebase ──► alle anderen
06-storage-migration ──► 04-review-column  (neue Felder status, worktree, blocked_on)
04-review-column ──► 05-diff-view         (Diff läuft im Review-State)
04-review-column ──► 07-notifications     (Auto-Transition triggert Notification)
06-storage-migration ──► 08-audit-trail   (events.jsonl liegt im gleichen Task-Ordner)
```

Empfohlene Umsetzungs-Reihenfolge: `00 → 06 → 04 → 05 → 07 → 08`.
(`06` vor `04`, damit das neue Task-Schema steht und `04` den Watcher
direkt darauf aufsetzen kann.)

## Konventionen für alle Pläne

- Jede Plan-Datei hat YAML-Frontmatter: `title`, `depends_on`,
  `status` (`proposed` | `in_progress` | `done`).
- Abschnitte: *Ziel* · *Kontext* · *Arbeitsschritte* ·
  *Betroffene Dateien/Pfade* · *Akzeptanzkriterien* ·
  *Out of scope*.
- Keine Zeitangaben.
- Offene Fragen in einem abschließenden Abschnitt *Offene Punkte*.

## Zusatzpunkte aus der Nutzungs-Erfahrung mit OpenKanban

| Thema | Behandelt in |
| --- | --- |
| Auto-Transition Todo → In Progress → Review | Plan **04** |
| Popup-Formular entschlacken (nur title/description/tags) | Plan **06** |
| Konsistente Ticket-Farben pro Spalte | Plan **04** |
| `vibe`-Inkompatibilität | Notiz im Overview, nicht Teil der Pläne |

## Ausblick (Phase 3+)

- **Punkt 9**: Approve/Reject/Iterate-Workflow — eigener Plan, sobald
  Diff-Ansicht stabil ist.
- **Punkt 10**: Eigenes CLI-Tool als Agent — eigener Plan, wenn das Tool
  produktionsreif ist; die opencode-Subprocess-Abstraktion aus Plan 08
  dient als Blueprint.
