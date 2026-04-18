---
title: "Phase 2 — Benachrichtigungen (TUI + macOS Desktop)"
depends_on:
  - 04-review-column
status: proposed
---

# Phase 2 — Benachrichtigungen

## Ziel

Benachrichtigen, wenn der Agent auf den Menschen wartet (Status
`review` oder `blocked`) — sowohl in der TUI als auch systemweit auf
macOS.

## Arbeitsschritte

### 1. Event-Quelle

- Wiederverwendung des `status.md`-Watchers aus Plan 04.
- Bei jedem Zustandsübergang nach `review` **oder** bei Setzen
  von `blocked_on: human` wird ein internes
  `NotificationEvent{TaskID, Kind, Summary}` auf einen
  Channel gepusht.

### 2. TUI-Banner/Badge

- Persistentes Badge in der Review-Spalten-Überschrift
  (z.B. `Review (2 ●)`) für Anzahl offener Review-Items.
- Temporäre Toast-Meldung unten im Footer für ~4 Sekunden
  beim Eintreffen eines neuen Events („Task XY wartet auf
  Review").
- Globaler Indikator in der App-Titelzeile, damit die Info
  auch in anderen Views (Diff, Settings) sichtbar bleibt.

### 3. macOS-Desktop-Notification

- Via `exec.Command("osascript", "-e", "display notification
  ... with title ... sound name ...")`.
- Kapseln in `internal/notify/macos.go`; plattform-build-tags
  (`//go:build darwin`) — auf anderen Plattformen No-Op.
- Konfig-Schalter `notifications.desktop: true|false` in
  `config.yaml` (Default `true` auf Darwin).

### 4. Deduplizierung

- Pro Task nur eine Notification pro Übergang nach `review`
  (State merken, beim Verlassen von Review resetten), damit
  Watcher-Flapping keine Spam-Notifications verursacht.

### 5. Fehlerrobustheit

- `osascript`-Fehler werden geloggt, aber brechen nicht die
  TUI-Laufzeit.
- Wenn Sound deaktiviert / System-Focus aktiv ist, ist das
  kein Problem für den Flow — TUI-Badge bleibt Source of
  Truth.

## Betroffene Dateien / Pfade

- Neu: `internal/notify/notify.go` (Interface + Event).
- Neu: `internal/notify/macos.go` + `internal/notify/noop.go`.
- Geändert: TUI-Root-Model (Toast + Badge + Titel-Indikator).
- Geändert: Config-Loader.

## Akzeptanzkriterien

- [ ] Sobald ein Task in `status.md` den Status `review` bekommt:
      - Review-Header zeigt Count, Footer zeigt Toast, Titel zeigt
        einen kleinen Dot.
      - Auf macOS erscheint eine Desktop-Notification mit Task-Titel.
- [ ] Bei `notifications.desktop: false` bleibt die System-
      Notification aus, TUI-Indikatoren funktionieren weiterhin.
- [ ] Keine doppelten Notifications beim mehrfachen Neuschreiben
      derselben `status.md`.

## Out of scope

- Windows/Linux-Notifications (später, gleiche Schnittstelle).
- Pluggable externe Hooks (ntfy, Slack) — Idee parkt im
  Overview für später.
