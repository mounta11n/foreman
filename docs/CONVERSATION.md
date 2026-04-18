# Foreman-KI-Bauleiter-Konzeption

## 🧑‍💻 User

Hallo, ich möchte gerne ein bestimmtes Programm schreiben und bräuchte vorher aber noch eine Art Brainstorming mit dir, also etwa Ideenaustausch, kritische Betrachtungen, Konkretisierung von vagen Ideen oder Pushback und alternative denkbare Optionen, Beratung bezüglich Umfang und Aufwand, Bewertung bestimmter Entscheidungen und Vorgehensweise im Sinne der Effektivität und Effizienz usw. usw...

Es geht konkret darum, dass ich derzeit eine angemessene Lösung suche, um **sinnvoll** mit sozusagen agentic LLMs arbeiten zu können. Das Problem, das ich derzeit sehe ist, dass sich die IT Welt momentan in einer Art Übergangsphase befindet. Das heißt ich merke z.B., wenn ich wie bisher mit VS Code weiterarbeite, dann ist so eine konventionelle IDE eigentlich ziemlich überholt und overbloated. Es schreibt kaum noch ein Entwickler alle Codezeilen alleine, sondern in der Regel hat man eher die Rolle eines Software-Architekten oder eines *Digitalen Bauleiters*: Man gibt dem Sprachmodell eine Instruktion, das Sprachmodell schreibt eigentlich den ganzen Code, und als Mensch schaut man dann drüber, entdeckt eventuelle Ungereimtheiten, Bugs, usw und iteriert und optimiert gemeinsam mit dem Sprachmodell. Das Sprachmodell ist also wie ein Mitarbeiter, der extrem schnell Code schreiben kann, während der Mensch so etwas wie ein Lehrer ist, und zwischendurch die Arbeit bewertet und die Richtung steuert.

DAFÜR ist eine traditionelle IDE wie gesagt inzwischen *too much*... Es gibt viel zu viele Funktionen, die man gar nicht mehr benötigt. Und viele Dinge, die man als "Bauleiter" bräuchte, fehlen oder sind nur ansatzweise implementiert.

Dagegen haben wir die reinen und CLI basierten agentic tools, wie claude-code, codex, gemini-cli, opencode usw.
Deren Stärke ist, dass sehr darauf ausgelegt sind, dass das Sprachmodell nicht nur ein Chatbot ist, sondern tatsächlich permanent *Chattet* aber auch gleichzeitig *agiert*, also Funktionen aufruft, Dateien und Text sucht, Text ersetzen, Datei speichern, Websuchen machen und und und. Diese cli tools sorgen dafür, dass das Ganze möglichst typisiert abläuft, fehlerfrei geparst wird usw.

ABER: Hier haben wir das Problem, dass diese CLI Tools, die den Sprachmodellen agentische Fähigkeiten verleihen, insgesamt **zu wenig** bieten und machen für das, was ein natürlicher Arbeitsablauf zwischen LLM und Mensch **eigentlich** für ein Potenzial zu bieten hätte.

Beispielsweise wäre es inzwischen eigentlich ohne Probleme möglich, dass man als menschlicher *Bauleiter* mehrere kleinere Projekte gleichzeitig laufen lassen könnte. In VS Code war es zb bisher so, dass ich einen Branch erstellt habe, wochenlang in nur diesem Branch drin war und an dieses eine Feature gearbeitet habe. Vor geraumer Zeit wandelte sich das dann schon eher zu: Man arbeitet zwar nach wie vor an einem Branch, aber man hat in der Seitenleiste ein Chatfenster und lässt sich in realtime von einem Sprachmodell beraten, konnte Codezeilen kopieren, einfügen, korrigieren lassen und zurück kopieren usw.
Das heißt der Prozess wurde sehr viel schneller. Man musste nicht mehr so viel manuell nach Fehlern suchen und man musste kein Google-Fu Großmeister sein.
Agentic Tools ersparen einem sogar das Copy & Paste und nehmen noch mehr Arbeit ab.
Aber deswegen habe ich das Gefühl, dass diese Vorgehensweise momentan immer noch viel Potential verschwendet, denn ich könnte als sogenannter Bauleiter ja auch sagen:

"Erstelle bitte einen Plan, um feature-a und feature-b zu entwickeln und parallel dazu Issue #123 debugen/fixen, und sobald #123 gelöst ist, kann auch an feature-c gearbeitet werden."

Das ist der agentischen-technischen Sicht überhaupt gar kein Problem. Es können mehrere Sprachmodelle gleichzeitig arbeiten, oder mehrere unterschiedliche API Calls stattfinden, mehrere 'Worktrees' erstellt werden, jedes einzelne kleine Projekt für sich könnte sogar in einem eigenen Container oder gar VM isoliert werden usw.

Aber warum ist das momentan nicht so der Fall oder warum ist das so schwer, das so umzusetzen? Warum arbeiten die Entwickler immer noch so sequenziell, anstatt diesen Flaschenhals zu umgehen?

Ich denke es liegt daran, dass das richtige UI/UX-Konzept dafür fehlt... oder wie siehst du das?

Denn schau mal, so wie ich hier den Bauleiter beschreibe, bräuchte er keinen LSP mehr, kein auto-completion, keine tollen Extensions, die Indentations farbig hervorheben uuund viel mehr. Alles überflüssig geworden. Stattdessen klingt das doch viel eher nach: Taskmanagement, Todo-Listen, Strikte Loop-Arbeitsweisen mit regelmäßigen Checkpoints und menschlichen Reviews (human-in-the-loop), zusätzlich zu Coding Agents unbedingt auch Orchestrierende Agents, deren Arbeit nicht blockiert werden kann (ESSENZIELL) und tatsächlich auch ein gut implementiertes Projektmanagement-Interface, zumindest ein simples, sodass man hauptsache umfängliche ÜberBLICKE hat. Ich betone *BLICKE*, weil ich fest daran glaube, dass ein solches Software Design unbedingt auch die menschliche visuelle Warhnehmung berücksichtigen muss. Denn es reicht nicht, dass ich in tmux mehrere Panes öffnen und in jedem Pane eine eigene neue claude-code Instanz oder ähnliches starte. Für so etwas findet die Arbeitsweise von Sprachmodellen nämlich einfach viel zu schnell in viel zu abstrakten *Universen* statt, für die der Mensch nicht gemacht ist.

Stattdessen bräuchte man als Mensch zunächst eine Art allgemeine Übersicht oder ein Dashboard, das einem zeigt visualisiert, wo sich die Sprachmodelle/Agents im Projekt aktuell befinden, oder ob gerade mehrere Projekte laufen, ob es *Benachrichtigungen* gibt (Beispiel: für Projekt-A, Feature-B ist der Agent in 'pending' übergegangen und wartet auf Rückmeldung vom Menschen. Oder ein anderes Beispiel für eine Meldung, die ein Bauleiter direkt als erstes erblicken können sollte: Projekt-C, feature-a und fix-issue-358 sind fertig und warten auf Bestätigung, um als *done* zu gelten = Pull-Request. Und so weiter, und so fort.)

Eine solche Software, die mir vorschwebt, sollte außerdem verschiedene Ansichten/Funktionen/Tabs haben. Oder sagen wir es sind einfach Menüpunkte in der linken Seitenleiste, zum Beispiel:

1. **Kanban** Übersicht mit so etwas wie backlog, triage, discuss, in progress, pending, done, error, archive.. (oder so ähnlich, das war jetzt nur ein Beispiel).

(A propos, ob die *Dashboard* Übersicht und die Kanban Übersicht immer nur für ein Projekt oder eher Projekt übergreifend gelten sollte, ist eine Design-Frage, für dich ich in diesem Moment noch keine Antwort habe. Aber so etwas könnte später überlegt werden. Für die kommenden Beispiele schreibe ich der Einfachheit halber so, dass es immer nur um EIN Git Repo geht mit MEHREREN möglichen Worktrees/Branches. Auf die Formulierung 'Projekt' verzichte ich jetzt erstmal, da sie missverständlich sein kann)

2. **Insights** ist ein unkompliziertes Chat-Interface, in dem man dem Sprachmodell Fragen zur Code-Base stellen kann. Idealerweise wird für diesen Zweck die Suche optimiert, bspw indem der Code vorher in vector database gespeichert und indiziert, oder AST genutzt wird, und weiteres. Es sollte eine Möglichkeit geben, den gesamten Code für den Menschen auch visuell fassbarer zu machen (etwa mithilfe von Mermaid, UML usw)

3. **Roadmap** wäre der übergeordnete Projekt-Management Part (optional; bspw sofern die aktuelle Arbeit umfangreich ist und mehrere worktrees benötigt und/oder zeitlich umfangreich ist). Dies sollte einfach ein Fahrplan dafür zu sein, dass man einerseits einen guten Über-Überblick und das Gefühl von Kontrolle bekommt, aber auch um einem roten Faden zu folgen, nicht abzudriften, sich zu sehr/zu lange mit zu kleinen Details aufhält etc.

4. **Ideation** (hohe Prio, aber keine Dringlichkeit. Muss nicht Teil des MVP sein). Ideation wäre auch optional, aber es wäre etwas, das ebenfalls genau darauf abzielt, dass wir nicht mehr in der VS Code und Editor Zeit leben, sondern dass wir dank LLMs die wundervolle Möglichkeit haben, sehr schnell, sehr variantenreiche und enorme Mengen an Ideen, kreativen Denkanstößen, Optimierungspfade, usw zu generieren. Da könnte dem User/Menschen zb angeboten werden: 'Auf Basis des gesamten Kontextes, auf Basis bereits bestehender Patterns, auf Basis des Ziel-Publikums u.Ä., wo möchtest du gerne Ideen generieren? ->

- Code Improvements
- UI/UX Improvements
- Dokumentation
- Security
- Performance
- Code Quality

Der User könnte eine Kategorie auswählen und auf einen Button klicken: "Generate Ideas". Das Besondere hier sollte sein, dass es nicht um nur ein einfaches Frage-Antwort Ding geht, sondern hier werden Ideen auf Basis eines Deep-Researchs gemacht. Es werden Recherchen gestartet, Marktforschung betrieben, Best-Practices für die Ideen-Findung angewendet, Sinnhaftigkeit, Aufwand, Umfand und Impact ermittelt und mehr. Eventuell sollten sogar mehrere unterschiedliche LLMs eine Art Konsil führen, diskutieren, debattieren und sich dabei Zeit lassen, **wirklich wertvolle** Vorschläge und Ideen zu generieren, für die es am Ende konkrete Berichte und erste grobe Planungen gibt.
Diese Ideenfindung stelle ich mir so vor, dass ihr Ablauf ähnlich wie eine 'normale' Arbeit im Kanban beobachtet werden kann, aber im Gegensatz zu einer normalen Aufgabe wäre der Workflow der Ideenfindung so, dass er wenig bis keine menschliche Interaktion braucht und dass er eigenständig *vor und zurück* gehen kann, was man dann auch im Kanban beobachten kann. Das heißt Anfangs steht da vielleicht nur im Todo Bereich des Kanbans 'Find Ideas to improve UI/UX', aber dann würden ja im Laufe des Prozesses selbst erstmal neue Ideen entstehen, die ins Backlog gehen (sagen wir zb es entsteht 'Add smooth Button Animation'), dann würde diese neuen Einträge vom Sprachmodell selbst nochmal genauer evaluiert werden... dann vielleicht weiter konkretisiert, zurück iteriert und genauer formuliert oder verworfen werden oder etwas anderes.. Das meine ich mit 'eigenständig vor und zurück'. Zum Verständnis: Reguläre Aufgaben stelle ich mir nämlich eher so vor, dass sie prinzipiell eine Einbahnstraße sein sollte (Beginn bei 'Backlog/Todo' und Ende bei 'Done'), sie würde nur bei Rückfragen and en Menschen oder bei Fehlern anhalten und nur dann iterieren, wenn der Mensch das selbst wünscht, nachdem er den Pull Request reviewt hat.

5. **Context** (Niedrige Prio, muss nicht unbedingt sein). Context wäre ein ähnlicher Bereich wie 'Insights', nur dass der Chat hier komplett fehlen würde. Hier könnte man zb unabhängig davon, ob vorher ein Chat gestartet wurde, auf Knopfdruck das gesamte Repo erstmal analysieren, indizieren und die gesamte Struktur (so wie vorhin unter Insights erwähnt) für den Menschen fassbar gemacht werden. Das heißt eine Art Wiki mit Text, Diagrammen/mermaid/..., kleine html/css/js Snippets, die eine Vorschau eines Layouts, eines Widgets, Buttons usw

6. **Issues** -> Wichtiger Punkt! Die Software stelle ich mir so vor, dass sie idealerweise mit der Github oder Gitlab API kommuniziert und die *echten* Issues synchronisiert. Aber die Software sollte auch unabhängig davon funktionieren können und quasi 'pseudo-Issues' erstellen, falls sie komplett offline arbeiten muss, also wenn es einfach kein Remote Repo gibt. Dafür wäre bspw. im root Verzeichnis ein Ordner './issues' und die Issues wären nach dem KISS Prinzip einfache markdown-Dateien, deren yaml Frontmatter das entsprechende label und andere metadaten enthält. Der Menüpunkt sollte jedenfalls alle Issues auflisten und man hätte einerseits die Möglichkeit, **allgemein** und auf Knopfdruck alle Issues zu analysieren und möglicherweise zu gruppieren und die wichtigste Funktion wäre: Man klickt auf ein Issue -> Es wird einem der Inhalt angezeigt und alle dazugehörigen Details und es gäbe ein Button "Create Task!" – Hier würde also überhaupt der Beginn einer Aufgabe sein, die erste Initiation.

7. **Pull Requests** ähnlich wie Punkt 6 **Issues**. Idealerweise synchron mit Github/Gitlab, aber agnostisch, also auch offline wird ein PRs System Analogon gepflegt -> kann im Nachhinein nahtlos mit remote integriert werden und vice versa.

8. **Worktrees** wäre der Ort, wo man die einzelnen isolierten Workspaces für die eigenen Tasks verwalten könnte. Prinzipiell wäre es aber so, dass worktrees/branches automatisch erstellt werden, sobald die Software mit dem Abarbeiten einer Aufgabe, eines Feautures, eines Fix usw beginnt.

- - -

So, das sind so bisher meine mehr oder weniger konkreteren Gedanken, wie eine zeitgemäße Entwicklungsumgebung heutzutage aussehen könnte. Einiges davon ist noch immer nur eine vage Idee. Und hier brauche ich deine Unterstützung – im Prinzip brauche ich dich in diesem Moment so *ähnlich*, wie ich den Punkt 4 **Ideation** beschrieben. Jetzt erstmal natürlich noch nicht so tief, also kein deepresearch usw, sondern erstmal wirklich ein schnelles hin und her Ideen austauschen, brainstormen und ich würde einfach gerne hören, was deine Gedanken zu meinem Vorhaben sind.

- Hast du irgendwo Bedenken?
- Siehst du irgendwo etwas, dem ich unnötig zu viel Gewicht gebe?
- Fällt dir etwas ein oder auf, das ich übersehen haben könnte?
- Oder etwas, das 'nice-to-have' wäre?
- ....

Dann, weitere Fragen, die mich sehr beschäftigen und **ganz aktuell** der Grund dafür sind, warum ich noch überhaupt gar nicht loslegen kann; sie betreffen die konkrete technische Umsetzung:

- Welche Programmiersprache am besten?
- Ich möchte dieses Vorhaben gerne intensiv pflegen und immer weiter entwickeln und verbessern
- Aber mir ist trotzdem sehr wichtig, dass ich so zügig wie möglich ein MVP hinbekomme
- Deshalb Frage, sollte der Plan sein: Langfristig, für in Zukunft irgendwann vornehmen, diese Software zu Swift/SwiftUI portieren (da ich mac nutze), aber die erste 'Ära' sollte JS/TS/Python sein, weil das schneller geht?
- Ich sympathisiere auch sehr mit Golang. Wie soll ich diese Sprache einordnen? Spielt sie in diesem Kontext eine wichtige Rolle?
- Vielleicht von Anfang bis Ende auf Go fokussieren? Oder auf Swift fokussieren? Oder JS/TS? Oder von Anfang an bis Ende Mix aus mehreren Sprachen (also ohne Port für Zukunft zu planen)?
- Sehr wichtige Frage auch im Sinne eines MVP: Lieber TUI oder GUI? Was ließe ich 'effizienter' und vor allem reibungsloser entwickeln, TUI oder GUI?
- Meine Idee wäre außerdem auch: Ich muss nicht das Rad neu erfinden. Zumindest wenn es um den agentic Harness geht, sollte ich das benutzen, was es bereits gibt (claude-code, codex, opencode, mistral vibe, gemini-cli etc). Dafür müsste man *nur* eine ACP-Schnittstelle implementieren (ACP ist ein Protokoll, über das man mit diesen agentic cli-tools kommunizieren kann). Denkbar wäre auch, das agent-tool einfach direkt via CLI zu starten (alle populären unterstützen heutzutage auch headless mode) - was sagst du dazu?
- Bezüglich des Rests, sei es TUI oder GUI, würde ich mich auch erstmal informieren, ob es opensource Lösungen gibt, die man forken und als Grundlage oder Gerüst nehmen könnte, anstatt alles von scratch neu zu erfinden (es gibt ein paar Kandidaten, die ich gefunden habe und die in Frage kommen würden).
- Wichtig ist mir auch, Prinzipien wie KISS, Unix-Philosophie und Modularität einzuhalten. Schon alleine aus dem Grund, weil ich gerne schnell ein MVP haben möchte – aber ich möchte nicht später bereuen müssen, dass es so schwierig werden würde, ganz neue Ideen zu implementieren, die mir aktuell bis jetzt noch nicht eingefallen sind. Also zum Motto sollte gehören: Lieber Textdateien statt Datenbanken, lieber Git statt Rocket-Science, lieber direkte Shell commands statt komplexe SDK oder MCP-Server u.Ä., enge Einbindung von SKILL.md/AGENTS.md etc

- - -

Also... Verstehst du irgendwie wie ich das alles meine? Konnte ich dir mein Vorhaben genau erklären? Und klar machen, **WAS** ich jetzt eigentlich von dir brauche, auch wenn ich es in meinen Fragen und Anmerkungen noch nicht so gut direkt ausdrücken konnte?
Generell habe ich das Gefühl, ich brauche deine Hilfe nicht nur in eins oder zwei Antworten, sondern dass du mich in meinem Vorhaben 'begleitest', dass du als eine Art Leader oder Guide mit mir das Ganze in die richtige Richtung steuerst, im richtigen Tempo und 'zeitlich-konsequent', also dass du mir auf eine sehr zielorientierte Weise hilfst.
Verständlich wie ich das alles meine? Oder sagen wir: Was schlägst du mir jetzt vor? Was sind deine Antworten? Deine Tipps, was Schritt für Schritt next action sein sollten? Oder hast du erstmal noch Rückfragen an mich?

---
## 🤖 Claude Opus 4.6

# Ja, ich verstehe dich — und ich finde das Vorhaben sehr durchdacht

Lass mich dir strukturiert antworten: erst Validierung, dann Pushback, dann blinde Flecken, dann technische Empfehlungen, und am Ende ein konkreter Vorschlag für die nächsten Schritte.

---

## 1. Was ich an deiner Analyse stark finde

Deine Kernbeobachtung ist **exakt richtig**: Wir befinden uns in einer Übergangsphase, in der die Werkzeuge weder zur alten noch zur neuen Arbeitsweise richtig passen. Die IDE ist zu viel, die CLI-Agents sind zu wenig. Dein "Bauleiter"-Bild trifft es sehr gut.

Besonders stark finde ich:

- **Parallelisierung als ungenutztes Potenzial** — Das ist der eigentliche Game-Changer. Nicht "Agent schreibt schneller Code", sondern "Mensch kann 5 Dinge gleichzeitig vorantreiben".
- **Visuelle Erfassbarkeit** — Dein Punkt über "BLICKE" ist extrem wichtig und wird von fast allen existierenden Tools ignoriert. `tmux`-Panes mit scrollendem Text sind keine Übersicht.
- **KISS, Textdateien, Git** — Die richtige Philosophie für ein solches Projekt. Gegen den Instinkt, alles in eine Datenbank zu packen.
- **Nicht-blockierende Orchestrierung** — Das ist der technische Kern, und dass du es als "ESSENZIELL" markierst, zeigt, dass du das Problem verstanden hast.

---

## 2. Pushback & kritische Punkte

### a) Scope — das ist dein größtes Risiko

Du beschreibst **8 Module**. Selbst wenn jedes "simpel" wäre, ist das für ein MVP katastrophal viel. Ich sage das nicht, weil die Module schlecht wären — sie sind alle sinnvoll — sondern weil du dir selbst eine Falle baust:

> Du baust ein Projektmanagement-Tool, um besser mit LLMs zu arbeiten... aber du kannst es nicht mit LLMs bauen, weil du das Tool noch nicht hast.

Das heißt: **Der MVP muss so klein sein, dass du ihn noch "auf die alte Art" bauen kannst**, und ab dann bootstrapst du — du benutzt dein eigenes Tool, um dein eigenes Tool weiterzubauen.

Mein Vorschlag für einen **echten MVP** (dazu unten mehr):
- Kanban (minimal)
- Agent-Orchestrierung (1 Agent = 1 Task = 1 Worktree)
- Status/Notifications
- Human-in-the-loop Checkpoints

Alles andere kommt **danach**, gebaut mit dem Tool selbst.

### b) Ideation (Punkt 4) — faszinierend, aber ein eigenes Produkt

Was du dort beschreibst (Multi-LLM-Konsil, Deep Research, eigenständiges Vor-und-Zurück im Kanban) ist im Grunde ein **autonomes Multi-Agent-Research-System**. Das ist nicht ein Feature, das ist ein eigenes Startup. Für die Vision ist es genial — für den MVP ist es Gift. Schieb das weit nach hinten. Sehr weit.

### c) Insights und Context überlappen stark

Punkt 2 (Insights) und Punkt 5 (Context) sind im Kern dasselbe: "Verstehe die Codebase und mach sie für den Menschen fassbar." Ich würde die zusammenlegen. Ein Tab "Codebase", der sowohl Visualisierung (Mermaid, Diagramme) als auch Chat-basierte Fragen erlaubt.

### d) Offline-Issues/PRs — clever, aber aufpassen

Die Idee mit Markdown-Dateien im `./issues`-Ordner ist KISS-konform und gut. **Aber**: Sobald du anfängst, Bidirektionale Synchronisation mit GitHub/GitLab zu bauen, wird das ein Alptraum (Konfliktauflösung, Webhook-Handling, Pagination der API, Rate-Limits...).

Mein Rat: **Für den MVP nur lokal.** Markdown-Dateien, fertig. GitHub-Sync ist ein Feature für Version 2.0. Du kannst Issues aus GitHub manuell importieren (`gh issue list --json | ...`), und das reicht erstmal völlig.

---

## 3. Blinde Flecken — was du möglicherweise übersiehst

### a) Merge Conflicts bei paralleler Arbeit
Wenn Agent-A an `feature-a` und Agent-B an `feature-b` arbeiten, und beide die gleiche Datei anfassen — was dann? Git Worktrees isolieren die Arbeit, aber beim Merge knallt es. Du brauchst eine Strategie dafür. Optionen:
- Der Orchestrator kennt die "Zuständigkeitsbereiche" (welcher Agent darf welche Dateien anfassen)
- Merge-Konflikte werden automatisch erkannt und als eigene Tasks an einen Agent delegiert
- Oder: Der Mensch wird benachrichtigt und entscheidet

Das muss nicht im MVP gelöst sein, aber es **muss** im Architektur-Design berücksichtigt werden.

### b) Kosten-Tracking
Parallele Agents = parallele API-Kosten. Wenn du 4 Claude-Instanzen gleichzeitig laufen lässt, die jeweils recherchieren, iterieren, testen... dann sind das schnell $50-100 pro Session. Du brauchst zumindest eine rudimentäre Anzeige: "Task X hat bisher $Y gekostet" und idealerweise Budget-Limits pro Task.

### c) Audit Trail / Nachvollziehbarkeit
Wenn ein LLM Code schreibt, will ich **nachvollziehen** können:
- Welche Instruktion hat der Agent bekommen?
- Welche Dateien hat er gelesen?
- Welche Tool-Calls hat er gemacht?
- Warum hat er sich für Ansatz X statt Y entschieden?

Das ist nicht nur nice-to-have — es ist **essentiell** für das Review. Als "Bauleiter" willst du nicht nur das Ergebnis sehen, sondern auch den Entscheidungsprozess.

### d) Testing / Validierung
Wo passt automatisches Testing rein? Ich würde sagen: Jeder Agent sollte nach Abschluss seiner Arbeit automatisch Tests laufen lassen (falls vorhanden). Der Status im Kanban sollte nicht direkt zu "Pending Review" gehen, sondern erst durch "Testing" laufen. Wenn Tests fehlschlagen, geht der Task zurück an den Agent.

### e) Kontextfenster-Management
Bei großen Codebases ist das Kontextfenster das eigentliche Bottleneck. Die agentic Tools handhaben das unterschiedlich gut. Dein Tool sollte dem Agenten **vorkuratierte Kontextpakete** mitgeben können: "Für diesen Task sind diese 5 Dateien relevant, hier ist die Architektur-Übersicht, hier sind die relevanten Tests."

---

## 4. Technische Empfehlungen

### Sprache: **Go**

Meine klare Empfehlung. Hier ist warum:

| Kriterium | Go | TypeScript | Swift | Python |
|---|---|---|---|---|
| Parallelität (Goroutines) | ★★★★★ | ★★★ | ★★★★ | ★★ |
| CLI/System-Tools Ecosystem | ★★★★★ | ★★★ | ★★ | ★★★ |
| TUI-Libraries (Bubbletea) | ★★★★★ | ★★★ | ✗ | ★★★ |
| Single Binary, kein Runtime | ★★★★★ | ✗ | ★★★★ | ✗ |
| LLM-Tool-Ecosystem | ★★★★ | ★★★★★ | ★★ | ★★★★★ |
| Geschwindigkeit der Entwicklung | ★★★★ | ★★★★★ | ★★★ | ★★★★★ |
| Langfristige Wartbarkeit | ★★★★★ | ★★★ | ★★★★ | ★★★ |
| Cross-Platform | ★★★★★ | ★★★★ | ✗ | ★★★★ |

**Warum nicht Swift:** Du schränkst dich auf macOS ein. Dein Tool hat Potenzial, von anderen genutzt zu werden. Außerdem: SwiftUI für TUI existiert nicht, du müsstest also GUI machen, was den MVP erheblich verlangsamt.

**Warum nicht TypeScript:** Für die CLI/Orchestrierungs-Schicht ist Node.js nicht ideal. Und wenn du eine GUI damit baust, landest du bei Electron — und dann hast du genau das Bloat-Problem, das du bei VS Code kritisierst.

**Warum nicht Python:** Distribution ist ein Alptraum. "Installiere Python 3.11, erstelle ein venv, pip install..." — das ist kein gutes Erlebnis für ein Tool, das du täglich benutzen willst.

**Warum Go:**
- `goroutines` sind **perfekt** für parallele Agent-Orchestrierung
- `Bubbletea` ist die beste TUI-Library, die es gibt (siehe `opencode`, `lazygit`, `lazydocker` — alles Go+Bubbletea)
- Single binary: `go build` → fertig. Kein Runtime, kein Package-Manager
- Die meisten agentic CLI-Tools, die du als Unterbau nutzen willst, sind selbst in Go oder JS geschrieben und lassen sich trivial als Subprocess starten
- Go ist "langweilig" im besten Sinne — es zwingt dich zu einfachem, lesbarem Code, was perfekt zu KISS passt

**Gegen den Einwand "Go ist langsamer zu entwickeln als Python/TS":** Stimmt für die ersten 200 Zeilen. Stimmt **nicht** ab 2000 Zeilen. Go's Typsystem und explizite Fehlerbehandlung sparen dir später enorm viel Debugging-Zeit.

### TUI vs. GUI: **TUI-first mit optionalem Web-Dashboard**

Meine Empfehlung: **Beides**, aber zeitlich getrennt:

**Phase 1 (MVP):** TUI mit Bubbletea
- Kanban-Board im Terminal (gibt es bereits Beispiele für)
- Status-Dashboard
- Agent-Start/Stop/Review
- Das ist in Go+Bubbletea in Wochen machbar, nicht Monaten

**Phase 2:** Ergänzendes Web-Dashboard
- Ein lokaler HTTP-Server (in Go trivial: `net/http`)
- Liefert eine Single-Page-App aus (ein paar HTML/CSS/JS-Dateien)
- Zeigt Dashboard, Kanban, Mermaid-Diagramme
- Ist **nicht** die Hauptschnittstelle, sondern die "Übersichts-Schnittstelle"
- Kommuniziert mit dem gleichen Backend wie die TUI

Der Vorteil: Du hast sofort ein funktionierendes Tool (TUI), und das Web-Dashboard ergänzt die visuelle Übersicht, die du zu Recht als wichtig erachtest.

### Integration mit agentic Tools: **Subprocess/CLI, nicht ACP**

Für den MVP: Starte `claude-code` (oder `codex`, `gemini-cli`) im **headless/non-interactive Modus** als Subprocess. Lies stdout/stderr. Fertig.

Warum nicht ACP für den Anfang:
- ACP ist noch jung und im Fluss
- Du baust eine Abhängigkeit zu einem Protokoll auf, das sich noch ändern kann
- Subprocess-Management ist in Go trivial und robust
- Du kannst ACP **später** als Alternative hinzufügen, ohne die Architektur zu ändern

Konkret könnte die Abstraktionsschicht so aussehen:

```
type Agent interface {
    Start(task Task, worktree string) error
    Status() AgentStatus  // running, waiting, done, error
    Output() <-chan AgentEvent  // stream of events
    SendInput(msg string) error  // for human-in-the-loop
    Stop() error
}
```

Dann implementierst du `ClaudeCodeAgent`, `CodexAgent`, etc. — jeweils als Subprocess-Wrapper. Später kommt `ACPAgent` dazu.

### Datenmodell: **Dateisystem + YAML/Markdown**

Genau wie du sagst. Kein SQLite, keine Datenbank. Ein `.foreman/`-Verzeichnis (oder wie auch immer du es nennst) im Repo:

```
.foreman/
├── config.yaml           # Konfiguration
├── tasks/
│   ├── feat-a.yaml       # Task-Definition + Status
│   ├── feat-b.yaml
│   └── fix-123.yaml
├── logs/
│   ├── feat-a/
│   │   ├── agent.log     # Was hat der Agent getan?
│   │   └── events.jsonl  # Strukturierte Events
│   └── ...
├── context/
│   ├── ARCHITECTURE.md   # Für den Agent: Überblick
│   └── CONVENTIONS.md    # Für den Agent: Coding-Standards
└── roadmap.yaml          # Optional: Übergeordneter Plan
```

Alles in Git versionierbar. Alles mit `cat` lesbar. Alles KISS.

---

## 5. Kennst du diese existierenden Tools?

Bevor du loslegst, solltest du dir folgende unbedingt anschauen (falls nicht schon geschehen):

- **[claude-squad](https://github.com/smtg-ai/claude-squad)** — Das ist dem, was du beschreibst, am nächsten. Verwaltet mehrere parallele Claude-Code-Instanzen mit tmux. Go-basiert. Aber: Kein Kanban, kein Projektmanagement, keine visuelle Übersicht. **Könnte ein guter Startpunkt oder zumindest eine Inspirationsquelle sein.**

- **[opencode](https://github.com/opencode-ai/opencode)** — TUI für LLM-Coding in Go+Bubbletea. Hat eine schöne UI. Aber: Single-Agent, nicht parallel, kein Orchestrierungs-Konzept.

- **[aider](https://github.com/paul-gauthier/aider)** — Python, aber hervorragende Git-Integration. Gute Ideen für automatische Commits, Diff-Handling etc.

- **[task-master-ai](https://github.com/eyaltoledano/claude-task-master)** — Task-Management für LLM-Projekte. Eher high-level, aber ähnliche Philosophie.

- **[plandex](https://github.com/plandex-ai/plandex)** — Go-basiert, plant und implementiert über mehrere Dateien. Hat ein Konzept von "Plans" und "Changes", die reviewed werden können.

Die Frage, die du dir stellen musst: **Forke ich etwas, oder baue ich von Grund auf?**

Mein Rat: **Schau dir claude-squad und opencode genau an.** Nicht unbedingt zum Forken, aber um zu verstehen, wie sie Subprocess-Management, TUI-Rendering und Git-Worktree-Handling gelöst haben. Dann bau dein eigenes Ding, aber stiehl die guten Patterns.

---

## 6. Vorschlag: MVP-Scope und Architektur

### Name (Arbeitstitel): **"foreman"** (der Bauleiter)

### MVP-Features (nur diese, nichts anderes):

1. **Task-Board** (TUI): Spalten: `backlog → in_progress → review → done`
2. **Task erstellen**: Aus Kommandozeile oder aus Markdown-Datei
3. **Task starten**: Erstellt automatisch Git-Worktree + startet Agent (claude-code headless)
4. **Agent-Monitor**: Zeigt live, was jeder Agent gerade tut (letzte Aktion, aktuelle Datei, Status)
5. **Review-Modus**: Wenn Agent fertig → Notification → Mensch reviewed Diff → approve/reject/iterate
6. **Parallele Agents**: Mindestens 2-3 gleichzeitig

### Was NICHT im MVP ist:
- GitHub/GitLab-Integration
- Ideation
- Roadmap
- Codebase-Analyse/Visualisierung
- Web-Dashboard
- Multi-LLM-Konsil
- Kosten-Tracking
- ACP-Protokoll

### Architektur-Skizze:

```
┌─────────────────────────────────────────────┐
│                   TUI (Bubbletea)            │
│  ┌──────────┐ ┌──────────┐ ┌──────────────┐ │
│  │ Task     │ │ Agent    │ │ Review/Diff  │ │
│  │ Board    │ │ Monitor  │ │ View         │ │
│  └──────────┘ └──────────┘ └──────────────┘ │
└───────────────────┬─────────────────────────┘
                    │
┌───────────────────┴─────────────────────────┐
│              Core (Go)                       │
│  ┌──────────┐ ┌──────────┐ ┌──────────────┐ │
│  │ Task     │ │ Agent    │ │ Git/Worktree │ │
│  │ Manager  │ │ Orchestr.│ │ Manager      │ │
│  └──────────┘ └──────────┘ └──────────────┘ │
└───────────────────┬─────────────────────────┘
                    │
┌───────────────────┴─────────────────────────┐
│           Agent Subprocess Layer             │
│  ┌──────────┐ ┌──────────┐ ┌──────────────┐ │
│  │ claude   │ │ codex    │ │ gemini-cli   │ │
│  │ --headl. │ │ --quiet  │ │ ...          │ │
│  └──────────┘ └──────────┘ └──────────────┘ │
└─────────────────────────────────────────────┘
                    │
        ┌───────────┴────────────┐
        │  Dateisystem (.foreman/) │
        │  Git Worktrees           │
        └──────────────────────────┘
```

---

## 7. Meine konkreten nächsten Schritte für dich

Hier ist, was ich dir vorschlage — in Reihenfolge:

**Phase 1:**
1. **Schau dir claude-squad und opencode an** — Installiere sie, benutze sie kurz, schau in den Source. Verstehe ihre Stärken und Schwächen.
2. **Schreib ein 1-seitiges Dokument: `VISION.md`** — Nicht für andere, für dich. Was ist das Tool? Was ist es nicht? Was ist der MVP? (Ich helfe dir dabei.)
3. **Entscheide dich final für Go** (oder dagegen, aber dann brauche ich deine Argumente).

**Phase 2:**
4. **Prototyp: Go + Bubbletea "Hello World"** — Ein simples TUI mit einem Kanban-artigen Layout. Nur UI, keine Logik. Damit du ein Gefühl für Bubbletea bekommst.
5. **Prototyp: Agent-Subprocess** — Starte `claude-code` headless aus Go heraus, fange den Output ab, parse ihn.
6. **Prototyp: Git-Worktree-Management** — Erstelle/lösche Worktrees programmatisch aus Go.

**Phase 3:**
7. **Zusammenbauen** — Die drei Prototypen verbinden. Task erstellen → Worktree erstellen → Agent starten → Output in TUI anzeigen → Agent fertig → Diff anzeigen → Approve.

Das wäre ein funktionsfähiger MVP in ~4 Wochen.

---

## 8. Meine Rückfragen an dich

Bevor wir weitermachen, ein paar Dinge, die ich von dir wissen muss:

1. **Welche agentic CLI-Tools benutzt du aktuell?** Claude Code? Codex? Was sind deine Erfahrungen damit im Headless-Modus?

2. **Wie groß sind die Codebases, mit denen du arbeitest?** Ein Hobby-Projekt mit 50 Dateien oder ein Monorepo mit 10.000 Dateien? Das beeinflusst, wie wichtig das Kontextfenster-Management wird.

3. **Arbeitest du alleine oder im Team?** "Bauleiter" klingt nach Solo — ist das so? Das beeinflusst, ob Multi-User-Szenarien relevant sind.

4. **Hast du Go-Erfahrung?** Oder wäre das neu für dich?

5. **Kennst du Bubbletea?** Hast du schon mal damit gearbeitet?

6. **Wie viel Zeit pro Woche kannst du realistisch investieren?** Das beeinflusst, wie aggressiv der Zeitplan sein kann.

7. **Die Tools, die du als "Kandidaten zum Forken" gefunden hast** — welche sind das? Ich würde gerne wissen, was du schon gesichtet hast.

---

Mein Angebot: Ich begleite dich da gerne Schritt für Schritt durch. Der nächste sinnvolle Schritt wäre, dass du meine Rückfragen beantwortest, und dann schreiben wir zusammen das `VISION.md` und die `ARCHITECTURE.md`. Daraus leiten wir dann die konkreten Implementierungs-Tasks ab. Einverstanden?

---
## 🧑‍💻 User

Okay perfekt und danke fürs Feedback!

Also ich antworte mal auf deine Nachricht und beantworte im Anschluss deine Fragen.

Du hast recht mit Go und ich bin sehr überzeugt davon, dass das der richtige Weg ist. Also lass uns auf Go fokussieren.

Ich stimme dir auch zu bezüglich was zu MVP gehören sollte und was später kommt.

Die blinden Flecken sind sehr gut. Lass uns die schriftlich im Plan festhalten, um nicht Gefahr zu laufen, sie später zu vergessen.

---

Ich möchte gerne kurz etwas zwischenschieben, vor allem weil wir uns jetzt für Golang entscheiden.

In einem anderen Projekt hatte ich tatsächlich sogar schon angefangen mein ganz eigenes agentic CLI Tool zu entwickeln – und zwar mit Go!
Der Grund ist, dass ich mit den bisherigen populären Lösungen insgesamt unzufrieden bin und auf lange Sicht wollte ich etwas haben, dass meine Anforderungen erfüllt.

Wenn du möchtest, kann ich dir das Projekt und dessen Stand auch zeigen und wir könnten ja überlegen, ob es möglicherweise sinnvoller wäre, aus den beiden Projekten (foreman und mein cli-tool) einfach ein einziges und einheitliches Projekt zu machen?

Denn was mir bei den Blinden Flecken aufgefallen ist: Das meiste davon wären ja eigentlich Aspekte, die sowieso bereits das zugrundeliegende cli-tool erledigt (claude-code, codex, aider, etc). Diese tools machen bereits Kontext-Verwaltung, Kosten-Tracking, Audit Trail usw.

Das heißt deine erwähnten blinden Flecken würden tatsächlich eher mein go agentic cli-tool betreffen; weniger das Projekt foreman an sich, oder wie siehst du das?

Ich gehe deshalb jetzt auf deine Punkte ein – aber unter der hypothetischen Annahme, wir würden beide Projekte von mir fusionieren:

a) Was Merge-konflikte angeht, da hatte ich mir das ohnehin genau so überlegt, wie du es mit dem Orchestrator beschrieben hast.

Der Orchestrator, dessen Arbeitsweise NICHT blockiert werden darf, ist ja der, der die Aufgaben plant und delegiert. Also ist es seine Aufgabe darauf zu achten, suquenzielle und parallele Aufgaben natürlich im Sinne einer konfliktfreien Entwicklung zu planen und zu delegieren.

b) Kosten-Tracking ist erstmal unwichtig und kann ganz auf der zeitlichen Ebene niedrig priorisiert werden. Denn ich möchte die Software zuerst privat testen, mit alternativen und vor auch allem mit lokalen Modellen.

c) Audit Trail -> Sehr guter, sehr wichtiger Punkt!

d) Testing / Validierung: Auch wichtiger Punkt, aber vielleicht noch nicht zwingend im MVP notwendig?

e) Kontext-Management: Wichtiger Punkt, aber für später aufheben. Allerdings deutlich höhere Prio als Kostentracking.

Nach meiner Vorstellung sollte insgesamt das Design so sein, dass Unix und KISS Prinzipien befolgt werden. Das heißt, was wäre beispielsweise Kontext-Management genau? Eigentlich einfach durch Pipes! Zb könnte man Allgemein einstellen, dass wenn eine Konversation 60k Zeichen erreicht, die Konversation (bspw namens conversation-a-00) einfach als markdown Datei an einen günstigeren sub-agent übergeben wird, der sie zusammenfasst und 'beginnt' eine neue Konversation 'conversation-a-01'... erreicht diese ebenfalls den cut-off Wert, wird sie zu conversation-a-02 zusammengefasst usw

Sub-agents und Sub-Prozesse sollten generell eine große Rolle spielen und wie Pipes behandelt werden.

---


- Ich stimme dir außerdem vollkommen zu zum Thema ACP. Du hast völlig recht, warum ein noch so junges Protokoll implementieren, wenn Unix und Go ohnehin schon triviale und robuste Lösungen bieten?

- TUI mit Bubbletea gefällt mir sehr gut! Bin ein großer Fan von Bubbletea und freue mich schon, selber damit etwas zu entwickeln.

- Japp, dann bleiben wir bei Dateisystem + Markdown. Allerdings wäre ich dafür, dass man wirklich Markdown nutzt und yaml im frontmatter nutzt anstatt eigenständige yaml Dateien. Oder was denkst du dazu?

---

Die Tools, auf die du mich hingewiesen: Wirklich klasse! Und es gab zwei Überraschungen für mich:


- claude-squad: Das sieht SUPER interessant aus und hat verdammt große Ähnlichkeiten mit dem, wie ich es mir vorstelle! Ein Fork als Start sollte ernsthaft in Betracht gezogen werden. Fork und dann drum herum *basteln* wäre doch etwas. Was meinst du?

- opencode: Ja kenne ich, dachte ich zumindest! ABER: Was du mit opencode meinst, wird offenbar nicht mehr weiter entwickelt. Das Projekt wurde archiviert mit diesem Hinweis:

```markdown
Archived: Project has Moved
===========================

[][1]

This repository is no longer maintained and has been archived for provenance.

The project has continued under the name [Crush][2], developed by the original author and the Charm team.

Please follow [Crush][3] for ongoing development.

[1]: https://github.com/opencode-ai/opencode?tab=readme-ov-file#archived-project-has-moved
[2]: https://github.com/charmbracelet/crush
[3]: https://github.com/charmbracelet/crush
```

Ich war nämlich überrascht und dachte, dass opencode in meiner Erinnerung doch in Typescript geschrieben ist und.. ja! Ein sehr erfolgreichen 'opencode' wird von 'anomalyco' entwickelt, hat auf GH 144k Sterne und ist hauptsächlich in TS geschrieben (https://github.com/anomalyco/opencode/).


**CRUSH** dagegen kenne ich auch sehr gut und bin von der Ästhetik dort sehr angetan, aber nach meinem letzten Kenntnis-stand waren agentic Funktionen nur rudimentär implementiert. Ich habe es immer wieder versucht mit mit Crush, einfach weil es so hübsch ist und eine visuelle 'todo-list' für die aktuellen agentic tasks hat, aber leider gab es bei den tool-calls und loops immer wieder Probleme. Weiß nicht wie das inzwischen ist.

Meine Idee ist aber: Je nachdem was du davon hältst, ob wir Projekt forman und mein agentic cli-tool fusionieren sollten oder nicht und nachdem du dir ein Bild gemacht haben solltest, dann könnte eigentlich doch auch in Erwägung gezogen werden, mein agentic-tool zu verwerfen und lieber Crush direkt als Fundament zu nehmen? Oder ähnlich. Es könnte ja sein, dass vielleicht das Umschreiben und Anpassen von Crush weniger Arbeit benötigt als meinen agent weiter zu entwickeln?! Schließlich bin ich dort noch recht am Anfang...

---

Lass mich jetzt erstmal nochmal festhalten, was du weiter oben schon vorgeschlagen hast, damit wir gleich weitermachen können.

```markdown
MVP-Scope und Architektur
-------------------------

### MVP-Features (nur diese, nichts anderes):

1.  **Task-Board** (TUI): Spalten: `backlog → in_progress → review → done`
2.  **Task erstellen**: Aus Kommandozeile oder aus Markdown-Datei
3.  **Task starten**: Erstellt automatisch Git-Worktree + startet Agent (claude-code headless)
4.  **Agent-Monitor**: Zeigt live, was jeder Agent gerade tut (letzte Aktion, aktuelle Datei, Status)
5.  **Review-Modus**: Wenn Agent fertig → Notification → Mensch reviewed Diff → approve/reject/iterate
6.  **Parallele Agents**: Mindestens 2-3 gleichzeitig

### Was NICHT im MVP ist:

-   GitHub/GitLab-Integration
-   Ideation
-   Roadmap
-   Codebase-Analyse/Visualisierung
-   Web-Dashboard
-   Multi-LLM-Konsil
-   Kosten-Tracking
-   ACP-Protokoll
````

Und jetzt noch deine Rückfragen an mich:

1.  **Welche agentic CLI-Tools benutzt du aktuell?** Claude Code? Codex? Was sind deine Erfahrungen damit im Headless-Modus?

- Ich nutze sehr viele verschiedene agentic CLI-Tools. Um ein paar zu nennen:
  Mistral's "Vibe" (Python), VT Code (Rust), Goose (Rust), OpenCode (TS), Claude Code (closed-source), OpenHands (Python), ZeroClaw (Rust), PicoClaw (Go), Crush (Go),... Sie haben alle ihre Stärken und Schwächen, aber bisher wie gesagt mit allen eigentlich unzufrieden.. Für Projekt foreman würde ich (sollten wir nicht mein agentic cli-tool oder Crush-Fork nehmen) sollten in Betracht gezogen werden vibe, opencode, claude-code, picoclaw

2.  **Wie groß sind die Codebases, mit denen du arbeitest?** Ein Hobby-Projekt mit 50 Dateien oder ein Monorepo mit 10.000 Dateien? Das beeinflusst, wie wichtig das Kontextfenster-Management wird.

- In der Regel kleinere Hobby-Projekte und eigentlich auch nicht nur reine Coding Projekte, sondern teilweise reine agentic Aufgaben wie etwa Aufgaben am Computer erledigen lassen, Task-Management, Dateien und Ordner sortieren lassen, Studien und Recherche Projekte usw.

3.  **Arbeitest du alleine oder im Team?** "Bauleiter" klingt nach Solo — ist das so? Das beeinflusst, ob Multi-User-Szenarien relevant sind.

- Ich arbeite alleine. "Team"-Arbeit sollte rein aus Agents/Sub-Agents und Sub-Prozessen bestehen.
    
4.  **Hast du Go-Erfahrung?** Oder wäre das neu für dich?

- Ich habe wenig Go Erfahrung und lerne derzeit mit dem Buch von Donovan und Kernighan. Das agentic-cli Tool ist unter anderem eigentlich auch ein learning-by-doing Projekt.
    
5.  **Kennst du Bubbletea?** Hast du schon mal damit gearbeitet?

- Ja, kenne Bubbletea und liebe es. Ich habe bisher allerdings nur mit gum sehr kleine Sachen geschrieben wie simple Auswahlmenüs usw.
    
6.  **Wie viel Zeit pro Woche kannst du realistisch investieren?** Das beeinflusst, wie aggressiv der Zeitplan sein kann.

- Ich bin freelancer und all das, was ich mache, mache ich auch mit dem Hintergedanken, dass ich damit meine beruflichen Positionen verbessern möchte. Ich habe derzeit keine Aufträge und somit sehr viel Zeit. Lass uns ehrgeizig und intensiv arbeiten, ohne konkrete Zeitpläne festzulegen.
    
7.  **Die Tools, die du als "Kandidaten zum Forken" gefunden hast** — welche sind das? Ich würde gerne wissen, was du schon gesichtet hast.

- Also cli-tools, die ich gefunden habe, die interessante TUIs oder interessante Konzepte haben sind 'openkanban' (ich ist sogar Go), tuios, tuidoscope, aoe ("agents of empire" -> noch nichts ausprobiert, aber glaub es geht um inter-agent communication, ideen-findung, konsil etc), hcom (multi-agent communication -> schon ausprobiert und ist interessant; fokus tmux; bspw pane mit claude-code stell frage an gemini-cli, dann sieht man im gemini-cli pane, wie dieser die frage erhält, beantwortet und antwort zurückliefert)

- GUI: "Aperant" (https://github.com/AndyMik90/Aperant) -> ist nahezu 1 zu 1 das, was ich ganz am Anfang mit meinen 8 Punkten beschrieben habe. Sehr vieles was ich beschreibe, habe ich auch direkt von dieser Software als Inspiration genommen. Aperant KÖNNTE perfekt sein. Das Problem ist nur, dass es in der Umsetzung noch einige Fehler gibt und dass es so aussieht, als würden die Entwickler nur noch einer Bezahlversion davon weiterarbeiten und den ursprünglichen opensource Code komplett vernachlässigen – es hat eine große Fan/Community Basis und viele diskutieren und fragen sich, warum die Entwickler seit etwa einem nicht mehr reagieren, keine Issues weiter bearbeiten usw. Ich denke aber, eben weil es einen großen Rückhalt von der Community gibt, wäre es nicht so abwegig, Aperant zu forken und weiter zu pflegen. Aber solltest du dir vielleicht auch erstmal genauer anschauen und deine Erkenntnisse in die Gesamt-Einschätzung einfließen lassen, wie wir ab jetzt weiter verfahren sollten.