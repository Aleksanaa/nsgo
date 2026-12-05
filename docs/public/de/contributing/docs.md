---
title: Dokumentation und Website
description: Eine Seite dieser Dokumentation schreiben, sie übersetzen, die Website ausführen und den Skill der Agenten aktuell halten.
group: Mitwirken
order: 113
---

## Eine Seite

Diese Dokumentation ist das Markdown in `docs/public/`, so wie es ist auf GitHub lesbar. Der Ordner jeder Sprache spiegelt `en/` Pfad für Pfad; eine Seite, die in einer Sprache fehlt, zeigt die englische mit einem Hinweis. Jede Seite beginnt mit Front Matter:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` ist die Gruppe der Seite in der Seitenleiste, in der Sprache der Seite, und `order` platziert sie. Die Gruppen folgen dem Weg des Lesers: Tutorials, Kernkonzepte, Komponenten, Toolchain, Plattformfunktionen, Erstellen und Veröffentlichen, dann Komponenten schreiben und Mitwirken. Eine Seite ohne Gruppe, etwa die Einführung, kommt davor.
- Das Layout zeigt Titel und Beschreibung, also beginnt der Text bei `##`.

Verlinke Seiten mit relativen `.md`-Links (`[Testen](testing.md#auf-einer-plattform-ausführen)`); die Website macht daraus ihre URLs. Jede Seite beantwortet eine Frage; wie NSGo innen funktioniert, bleibt in `docs/architecture/`.

## Eine Seite schreiben

Leser überfliegen nach der Aufgabe, die vor ihnen liegt, also beginnt eine Seite mit dem, was die meisten brauchen, und lässt den Rest für später:

1. **Zuerst der übliche Fall.** Beginne mit dem kürzesten Befehl oder Code, der funktioniert, in ein oder zwei Sätzen Kontext; was experimentell oder erforderlich ist, sagt es hier.
2. **Eine Aufgabe pro Abschnitt.** Benenne jedes `##` danach, was der Leser tun will („Vorschau und Hochladen“), mit einem Satz dazu, was es tut, seinem Code und dann kurzen Stichpunkten.
3. **Tabellen und Listen statt Fließtext** für Optionen, Plattformen, Grenzen und was wo funktioniert. Ein Absatz enthält eine Idee, in wenigen Sätzen.
4. **Kurz und schlicht.** Kurze Sätze in Alltagswörtern; streiche, was der Leser nicht vermissen würde. Wie das Werkzeug entscheidet, Zeitgrenzen und seltene Randfälle bleiben in `docs/architecture/`, Code-Kommentaren und dem Skill.

Teile eine Seite, die zwei Dinge abdeckt, die ein Leser getrennt sucht, wie Miniprogramme und Minispiele. Behalte die Überschriften, auf die andere Seiten, der Skill oder die READMEs verlinken.

## Die Website

Die Website in `website/` wird von [nsgo-website](https://github.com/nsgo-dev/nsgo-website), einer Astro-Integration, aus den Einstellungen in `website/site.config.ts` gebaut. Sie braucht [Bun](https://bun.com) 1.4 oder neuer:

```sh
cd website
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

`website/README.md` beschreibt, wie die Website gebaut und veröffentlicht wird.

## Für Agenten

Die Website veröffentlicht die englischen Seiten auch für Sprachmodelle: `/llms.txt` listet sie, `/llms-full.txt` enthält alle und `/docs/<page>.md` eine, mit absoluten Links und ohne die Markierungen der Codeblöcke (`src/lib/llms.ts`). Sie folgen den Seiten ohne eigenen Schritt.

`skills/nsgo/` ist der Skill, den Agenten mit `bunx skills add nsgo-dev/nsgo` installieren: `SKILL.md` mit den Regeln, denen eine App folgt, und `references/`, die gelesen werden, wenn eine Aufgabe sie braucht. Ändere ihn in derselben Änderung wie die Dokumentation, wenn sich ändert, was eine App schreibt, die Befehle des Werkzeugs, das Testen oder das Paketieren; beschränke ihn auf das, dem ein Agent folgen muss, und verlinke die Dokumentation für den Rest. `go tool nsgo test -run TestSkills .` prüft sein Front Matter, seine Links und jeden NSGo-Namen, den er nennt.
