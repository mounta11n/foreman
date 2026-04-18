---
title: "Phase 2 — Review-Spalte + UX-Polish (Farben, Auto-Transitions)"
depends_on:
  - 00-repo-rebase
  - 06-storage-migration
status: proposed
---

# Phase 2 — Review-Spalte + UX-Polish

## Ziel

Vierte Spalte „Review" einfügen (zwischen „In Progress" und „Done")
und gleichzeitig die UX-Punkte zu Farben und automatischen
Statusübergängen mitabdecken.

## Kontext

- OpenKanban hat heute: `Backlog → In Progress → Done`.
- Neue Reihenfolge: `Todo → In Progress → Review → Done`.
  *Backlog wird zu Todo umbenannt (konsistent mit der User-
  Terminologie aus der Konversation).*
- Review-Spalte ist semantisch die Spalte, in der der Mensch als
  Bauleiter aktiv wird: entweder Diff reviewen oder offene Fragen
  eines Agents beantworten.

## Arbeitsschritte

### 1. Column-Modell erweitern

- In der OpenKanban-Codebasis den Column-Enum/Slice um `Review`
  erweitern und `Backlog` → `Todo` umbenennen.
- Key-Bindings für Bewegung (`h/l` oder Pfeiltasten) anpassen,
  damit 4 Spalten sauber navigierbar sind.
- Column-Header-Zeile auf 4 gleich breite Spalten layouten
  (lipgloss flex).

### 2. Ticket-Farben vereinheitlichen

- Eine zentrale Palette in `internal/.../theme.go` (genauer
  Pfad folgt aus dem Fork) definieren: je Spalte eine
  Akzentfarbe (Todo: neutral grau, In Progress: amber,
  Review: cyan/magenta, Done: grün).
- Ticket-Rahmen/Background nutzt ausschließlich diese Palette;
  Hover/Selection differenziert durch Helligkeitsstufe, nicht
  durch völlig neue Farbtöne.
- Selection-State bekommt dickeren Border + invertierte
  Foreground/Background, damit er in jeder Spalte gleich wirkt.

### 3. Auto-Transition Todo → In Progress

- Trigger: Sobald für ein Ticket ein Agent gestartet wird
  (bzw. ein zugehöriger Worktree existiert und
  `status.md` den State `in-progress` trägt).
- Implementierung: beim Starten eines Agents schreibt Foreman
  `.foreman/tasks/<id>/status.md` mit `status: in-progress` und
  aktualisiert das Board-Modell.

### 4. Auto-Transition In Progress → Review

- Trigger: `status.md` frontmatter `status: review` **oder**
  `status: completed`.
- Watcher: `fsnotify` auf `.foreman/tasks/*/status.md`.
  Bei Änderung Frontmatter parsen, State mappen, Kanban-Modell
  per `tea.Cmd` / Message aktualisieren.

### 5. Ticket-Render anreichern

- Wenn `status.md` ein Feld `questions:` oder ein Body mit
  offenen Fragen enthält, Ticket in der Review-Spalte einen
  kleinen Indikator anzeigen (z.B. `?` Badge), damit Fragen-
  Tickets optisch von „fertig zur Review"-Tickets
  unterscheidbar sind.

## Betroffene Dateien / Pfade

(zu konkretisieren nach Rebase)

- Board-/Column-Modell im OpenKanban-internal-Package.
- Theme/Style-Package.
- Neuer Watcher, vermutlich `internal/status/` o.ä.
- Konfiguration (`config.yaml` / equivalent) um ggf. Column-
  Labels und Farben überschreibbar zu machen (optional).

## Akzeptanzkriterien

- [ ] 4 Spalten sichtbar in Reihenfolge `Todo | In Progress | Review | Done`.
- [ ] Tickets lassen sich manuell in alle 4 Spalten verschieben.
- [ ] Legt man in `.foreman/tasks/<id>/status.md` den Status
      `review` oder `completed`, springt das zugehörige Ticket
      automatisch in die Review-Spalte (ohne TUI-Neustart).
- [ ] Ticket-Farben sind pro Spalte konsistent; Selection-State ist
      in jeder Spalte gleich lesbar.
- [ ] Review-Spalten-Ticket mit offenen Fragen hat sichtbares
      Badge `?`.

## Out of scope

- Diff-Rendering (→ Plan 05).
- Desktop-Notifications (→ Plan 07).
- JSON→Markdown-Migration (→ Plan 06) — dieser Plan setzt bereits
  auf dem neuen Schema auf, die reine Persistenz-Umstellung ist
  aber Thema von 06.
