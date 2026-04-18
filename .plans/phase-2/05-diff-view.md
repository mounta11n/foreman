---
title: "Phase 2 — Diff-View im Review-Modus"
depends_on:
  - 04-review-column
status: proposed
---

# Phase 2 — Diff-View

## Ziel

Im Review-Modus einen integrierten, nativen Diff-Viewer zeigen, der die
Änderungen des Worktrees zum Base-Branch darstellt.

## Kontext

- Jede Task hat einen Git-Worktree (aus Phase 1 angenommen).
- Review bedeutet: Mensch sieht Diff und entscheidet (Approve/
  Reject/Iterate kommt erst in Plan 09 — hier nur Anzeige).
- Technische Entscheidung: native Bubble Tea Komponente,
  `lipgloss`-gefärbt; kein externes `delta`/`less`, um im TUI-
  Flow zu bleiben.

## Arbeitsschritte

### 1. Trigger

- Neues Keybinding `d` (Diff) bzw. `enter` auf einem Ticket in
  der Review-Spalte öffnet den Diff-Viewer als Vollbild-Modal.
- Rückweg: `esc` oder `q` zurück zum Board.

### 2. Daten beschaffen

- Neues Paket `internal/diff` (o.ä.):
  - `LoadDiff(worktreePath, baseRef string) ([]FileDiff, error)`
  - Intern: `exec.Command("git", "-C", worktree, "diff", "--no-color", baseRef)`
  - Base-Ref: Convention ist `main` bzw. Repo-Default; im
    Ticket-Frontmatter optional `base:` konfigurierbar.

### 3. Parser

- Einfacher unified-diff-Parser:
  - Pro Datei: Pfad, Hunks.
  - Pro Hunk: Header (`@@ ... @@`), Zeilen mit Typ
    (`add`, `del`, `context`).
- Kein vollständiger `git diff` Feature-Umfang, bewusst MVP
  (binary-Diffs werden als „binary changed" gerendert).

### 4. Rendering

- Layout: linke Sidebar mit Datei-Liste + Änderungs-Counter
  (`+12 / -3`), rechts Haupt-Panel mit Hunks der gewählten
  Datei.
- Farben: `+` grün, `-` rot, Header cyan, Kontext neutral,
  Zeilen-Präfix (Zeilennummer alt/neu) gedämpft.
- Scroll via `j/k` oder Pfeiltasten; `gg`/`G` Anfang/Ende;
  `]h`/`[h` nächster/vorheriger Hunk.

### 5. Performance-Leitplanken

- Diff komplett in Memory laden, aber bei > N MB einen
  Hinweis rendern statt alles zu zeichnen (`N` konfigurierbar,
  Default z.B. 2 MB).

### 6. Platzhalter für Phase 3

- Im Footer des Diff-Viewers Hints für `a` (approve),
  `r` (reject), `i` (iterate) anzeigen, aber mit Label
  „(coming soon)" / deaktiviert, damit die UX-Erwartung
  gesetzt ist, ohne dass hier schon Logik implementiert wird.

## Betroffene Dateien / Pfade

- Neues Package `internal/diff`.
- Neue Bubble-Tea-View-Komponente (`internal/tui/review`).
- Routing in der Top-Level-App, damit `d` auf Review-Ticket den
  Modal-State aktiviert.

## Akzeptanzkriterien

- [ ] In Review-Spalte öffnet `d`/`enter` den Diff-Viewer.
- [ ] Dateiliste zeigt alle veränderten Dateien des Worktrees vs.
      `base`.
- [ ] Adds/Dels sind farbig, scrollbar, Hunk-Navigation funktioniert.
- [ ] Rückkehr zum Board per `esc` ohne State-Verlust.
- [ ] Diff-Fehler (kein Worktree, kein Base-Ref) werden als lesbare
      Fehlermeldung angezeigt, die App crasht nicht.

## Out of scope

- Approve/Reject-Logik (Plan 09).
- Inline-Kommentare auf Diff-Zeilen.
- Side-by-side Diff (nur unified in MVP).
