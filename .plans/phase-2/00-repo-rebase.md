---
title: "Phase 2.0 — Repo auf mounta11n/foreman rebasen"
depends_on: []
status: done
---

# Phase 2.0 — Repo-Rebase auf den Fork

## Ziel

Dieses Arbeitsverzeichnis (`project-foreman`) deckungsgleich mit dem Fork
`mounta11n/foreman` aufsetzen, ohne die lokal angelegten Planungs- und
Agenten-Assets zu verlieren. Git-History des Forks beibehalten, damit
spätere Upstream-PRs gegen `TechDufus/openkanban` möglich sind.

## Kontext

- Aktuell liegt hier nur ein Platzhalter-Skeleton (Hello-World Bubble Tea,
  leere `docs/*.md`, Stub-Packages unter `internal/`).
- Der eigentliche Code lebt unter <https://github.com/mounta11n/foreman>
  (OpenKanban-Fork).
- Upstream ist <https://github.com/TechDufus/openkanban>.
- Kein Git ist in diesem Verzeichnis initialisiert — sauberer Neustart
  ist möglich.
- Folgende lokal erzeugten Assets müssen erhalten bleiben:
  - `.kilo/` (Agent- und Plugin-Konfiguration)
  - `.plans/` (diese Planungs-Sammlung)
  - `AGENTS.md`
  - `docs/CONVERSATION.md`

## Arbeitsschritte

### 1. Lokale Assets sichern

Außerhalb des Projektverzeichnisses (oder in einem `/tmp`-Ordner) eine
Kopie anlegen, z.B.:

```
BACKUP=$(mktemp -d -t foreman-bootstrap-XXXX)
cp -R .kilo "$BACKUP/"
cp -R .plans "$BACKUP/"
cp AGENTS.md "$BACKUP/"
cp -R docs "$BACKUP/"      # CONVERSATION.md + evtl. weitere
```

Wichtig: **`.kilo/node_modules/`** nicht mitsichern (wird von
`.gitignore` abgedeckt, spart Zeit).

### 2. Platzhalter-Dateien entfernen

Folgende Dateien/Ordner stammen aus dem Skeleton und werden vor dem
Fork-Import gelöscht, damit keine Merge-Konflikte mit den Fork-
Inhalten entstehen:

- `cmd/foreman/main.go` (und leerer `cmd/foreman/`-Ordner)
- `internal/agent/agent.go`
- `internal/core/task.go`
- `internal/config/doc.go`
- `internal/git/doc.go`
- `internal/tui/doc.go`
- gesamter `internal/`-Baum, sofern nach dem Löschen leer
- `.foreman/README.md` (und evtl. leerer `.foreman/`-Ordner)
- `Makefile`
- `README.md`
- `go.mod`
- leere `docs/ARCHITECTURE.md`, `docs/MVP.md`, `docs/VISION.md`
- `.DS_Store`

`.kilo/`, `.plans/`, `AGENTS.md`, `docs/CONVERSATION.md` bleiben
unberührt.

### 3. Git initialisieren und Fork einspielen

```
git init
git remote add origin git@github.com:mounta11n/foreman.git
git remote add upstream https://github.com/TechDufus/openkanban.git
git fetch origin
git fetch upstream
```

Default-Branch vom Fork ermitteln und lokal auschecken:

```
# Default-Branch herausfinden
git remote show origin | grep "HEAD branch"

# Beispiel: main
git checkout -b main origin/main
```

Falls der Default-Branch `master` heißt, entsprechend anpassen.

### 4. Gesicherte Assets zurückspielen

```
cp -R "$BACKUP/.kilo"   ./
cp -R "$BACKUP/.plans"  ./
cp    "$BACKUP/AGENTS.md" ./
# docs: nur CONVERSATION.md aus Backup rein, Fork-eigene docs
# nicht überschreiben
cp    "$BACKUP/docs/CONVERSATION.md" ./docs/  # falls docs/ im Fork existiert
```

Bei Konflikt in `docs/` (z.B. wenn der Fork bereits ein `docs/`
Verzeichnis hat): Fork-Inhalt behalten, `CONVERSATION.md` dazulegen.

### 5. `.gitignore` prüfen / ergänzen

Sicherstellen, dass folgende Einträge im Top-Level-`.gitignore`
vorhanden sind (Fork-Version ggf. erweitern — **nicht** überschreiben):

```
.DS_Store
.kilo/node_modules/
```

Nicht ignorieren:

- `.kilo/` selbst (Agent- und Command-Definitionen sollen getrackt sein)
- `.plans/` (Planungs-Sammlung gehört ins Repo)

### 6. `AGENTS.md` aktualisieren

Text anpassen, sodass sowohl `docs/CONVERSATION.md` als auch
`.plans/README.md` als zentrale Einstiegsdokumente referenziert werden.
Der aktuelle Hinweis, dass alle anderen Dateien nur Platzhalter sind,
wird entfernt (nach diesem Schritt stimmt er nicht mehr).

Vorgeschlagener Inhalt (einzeilig zu erweitern, sobald der Fork
importiert ist):

```
# foreman

Zentrale Dokumente:
- docs/CONVERSATION.md — Ursprüngliche Konzeption und Brainstorming
- .plans/README.md     — Phasen-Übersicht und Detailpläne

Agentic backend: opencode (Subprocess). vibe ist derzeit nicht
kompatibel und kommt später.
```

### 7. Build-Smoke-Test

```
go build ./...
# oder, falls der Fork ein Makefile-Target bereitstellt:
make build
```

Muss grün laufen, bevor committet wird. Scheitert der Build, **nicht**
committen — Ursache klären (fehlende Dependency, Go-Version, etc.).

### 8. Bootstrap-Commit auf eigenem Branch

```
git checkout -b foreman/bootstrap
git add .kilo .plans AGENTS.md docs/CONVERSATION.md .gitignore
git status            # Kontrolle: nur obige Pfade + ggf. AGENTS.md
git commit -m "chore: import local kilo/plans assets into fork"
```

**Nicht pushen**, bis der User explizit „push“ sagt.

## Betroffene Dateien / Pfade

- Entfernt: `cmd/`, `internal/`, `Makefile`, `README.md`, `go.mod`,
  `.foreman/`, leere `docs/*.md`, `.DS_Store`
- Neu (aus Fork-History übernommen): OpenKanban-Codebase
- Behalten: `.kilo/`, `.plans/`, `AGENTS.md`, `docs/CONVERSATION.md`
- Geändert: `.gitignore`, `AGENTS.md`

## Akzeptanzkriterien

- [ ] `git log` zeigt die OpenKanban-/Fork-History (mehrere Commits,
      nicht nur unser Bootstrap).
- [ ] `git remote -v` zeigt:
      - `origin   git@github.com:mounta11n/foreman.git`
      - `upstream https://github.com/TechDufus/openkanban.git`
- [ ] `go build ./...` (oder `make build`) erfolgreich.
- [ ] `.kilo/`, `.plans/`, `AGENTS.md`, `docs/CONVERSATION.md` sind im
      Tree vorhanden und Teil des Bootstrap-Commits.
- [ ] Keine der alten Foreman-Skeleton-Dateien
      (`cmd/foreman/main.go` etc.) mehr vorhanden.
- [ ] Aktueller Branch: `foreman/bootstrap`, basierend auf `origin/main`.
- [ ] Nichts wurde zum Remote gepusht.

## Out of scope

- Code-Änderungen an OpenKanban-Funktionalität (kommt ab Plan 04).
- Erstellen eines Upstream-PRs gegen `TechDufus/openkanban`.
- Einrichten von CI/Workflows im Fork.
- Umbenennungen innerhalb der OpenKanban-Codebase
  (Module-Pfad, Binary-Name etc.) — separat entscheiden, sobald
  klar ist, welche Pfade der Fork bereits nutzt.

## Offene Punkte

- **Module-Pfad**: Falls der Fork in `go.mod` noch `TechDufus/openkanban`
  stehen hat, müssen wir uns entscheiden, ob wir den Pfad auf
  `mounta11n/foreman` umstellen (macht den Upstream-PR-Flow
  aufwändiger) oder vorerst beibehalten. Vorschlag: **beibehalten**,
  bis ein konkreter Grund dagegen spricht.
- **Binary-Name**: `openkanban` vs. `foreman` — kosmetische Frage,
  kann in Plan 04 oder 06 mitbehandelt werden.
- **Docs-Kollision**: Falls der Fork eigene `docs/ARCHITECTURE.md`
  o.ä. enthält, wie mergen? Vorschlag: Fork-Doku Vorrang,
  `CONVERSATION.md` einfach dazu.
