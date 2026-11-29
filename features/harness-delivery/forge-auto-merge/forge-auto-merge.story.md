---
lastUpdate: '2026-11-29'
feature: forge-auto-merge
infix: FORGEAUTOMERGE
status: SUBMITTED
statusDate: '2026-11-29'
commit: '4d34987'
---
# Story : Le Boss ouvre la pull request, demande l'auto-merge et la forge fusionne

## Story

En tant que Nicolas, je veux que le Boss ouvre la pull request après le push, puis demande l'auto-merge à la forge une fois la porte de merge passée (ou n'attendant plus que la CI), afin qu'une épique ATW arrive dans develop sans mon action, la forge restant la seule barrière qui ne dépend pas de l'agent.

## Contexte & objectif

Dernière étape de l'action 9 du plan, batch B12. Le Boss ouvre la pull request après `tidy push`, demande l'auto-merge après la porte (ou sur `ci: pending` seul) et s'arrête ; la forge fusionne. Cible : GitHub avec auto-merge, GitLab 17.7 ou plus. Le lecteur de CI de la forge détectée remplace le `CIReader` nil de `merge-gate`, qui ne lisait que GitHub.

## Livré

### Requirements

- R-FORGEAUTOMERGE-01: `DetectForge` reads the host of remote `origin`: `github.com` is GitHub, a host containing `gitlab` is GitLab; no `origin` or another host is an error.
- R-FORGEAUTOMERGE-02: `CheckForge` returns every missing or `unreadable` setting of develop for the given kind, else the detected one, in a fixed order, and writes nothing on the forge; a read error is never a pass.
- R-FORGEAUTOMERGE-03: GitHub settings are `auto-merge`, `protected-branch` (pull request required), `required-checks`, `admins` (`enforce_admins`), read from the classic protection only, a protection by rulesets alone being missing (D42); GitLab settings are `version` (17.7 or later), `protected-branch`, `pipelines-must-succeed`, `admins` (push No one).
- R-FORGEAUTOMERGE-21: The forge commands run only with `delivery.branch` in the state file, on that branch, never on develop, main, master or a detached HEAD.
- R-FORGEAUTOMERGE-22: `OpenPullRequest` reuses an open pull request of the branch to develop, refuses an open one to another base naming it, and otherwise opens a new one to develop; a closed or merged one is never reused.
- R-FORGEAUTOMERGE-23: The title is the epic's `# ` line; the body is exactly `Epic: <path>` and `Head: <sha>`, with no other line.
- R-FORGEAUTOMERGE-41: `RequestAutoMerge` arms a merge-commit auto-merge of the open pull request to develop for HEAD only; it never merges and never pushes.
- R-FORGEAUTOMERGE-42: It refuses with no open pull request, with a forge head other than HEAD, and on GitHub with a pull request mergeable now, the last without any merge call; on GitLab no such refusal, the forge merges at once (D43); an armed auto-merge answers `armed` and sends nothing.
- R-FORGEAUTOMERGE-43: `CancelAutoMerge` disarms the auto-merge; nothing armed answers `not armed`.
- R-FORGEAUTOMERGE-44: Both report the mergeable state the forge gives after the call; a request whose pull request is no longer open after the call reports `merged`.
- R-FORGEAUTOMERGE-45: Every forge call runs without shell, without handling a token, prompts disabled; a process or decode error is `forge error <detail>` on a write and `unreadable <detail>` on a setting.
- R-FORGEAUTOMERGE-61: `GitLabCI` implements `CIReader` like `GitHubCI`: the sha the pipeline ran on, one job per job of the head pipeline, pass, fail or pending; a merge request not open is `no open pull request (<STATE> #<n>)`; any error is an unreadable forge.
- R-FORGEAUTOMERGE-62: `GitLabCI` maps job statuses as the invariants say; an unknown status is fail.
- R-FORGEAUTOMERGE-63: `CheckGate` with no reader uses the reader of the detected forge; a detection error is `ci: unreadable`.
- R-FORGEAUTOMERGE-81: `check forge [github|gitlab]` exits 0 with an empty stdout, 1 with one setting line per missing or unreadable setting, 5 on invalid use.
- R-FORGEAUTOMERGE-82: `forge open-pr [--epic <path>]` and `forge auto-merge [--cancel]` exit 0 with one outcome line, 1 with one `refused:` line, 5 on invalid use.
- R-FORGEAUTOMERGE-83: `harnessCommand` carries a `Forge`; nil uses the adapter of the detected forge.
- R-FORGEAUTOMERGE-101: `boss-method` §Delivery runs `check forge`, `forge open-pr`, Phase 7 bis, the gate, then `forge auto-merge` on gate exit 0 or 2, cancels before every correction push, and ends without merging, as the skill block says.
- R-FORGEAUTOMERGE-102: `stop-list.md` names a failed `check forge` under motive 3, a classifier refusal of a forge command under motive 2, a refused forge command under motive 7.
- R-FORGEAUTOMERGE-121: A report in `features/harness-delivery/forge-auto-merge/` gives, for `harness forge auto-merge` in auto mode with and without an `allow` rule, passed or blocked, and the rule that suffices for `hooks/permissions.template.json`; it ships with the measured part to replay in an unattended session (D41 of `harness-mechanics`).

### Acceptance Criteria

- AC-FORGEAUTOMERGE-1 : Given une livraison explicite dont `tidy push` a réussi, When le Boss poursuit la livraison, Then il ouvre la pull request vers develop avant la porte de merge, avec le titre de l'épique et un corps fixe nommant le fichier d'épique et le sha de tête, sans ligne d'attribution IA ; une pull request ouverte vers develop est reprise sans doublon, une pull request ouverte vers une autre base est refusée en nommant la base trouvée, une pull request fermée ou déjà fusionnée n'est jamais reprise : une nouvelle est ouverte
- AC-FORGEAUTOMERGE-2 : Given la porte de merge passée, ou ne répondant que `ci: pending` (code 2) alors que toutes les autres conditions passent, When le Boss termine la livraison, Then il demande l'auto-merge (`gh pr merge --auto --merge` sur GitHub, `glab` sur GitLab, aucune option de push), rapporte l'état de fusionnabilité lu à ce moment et s'arrête sans fusionner lui-même ; avant chaque push de correction il annule l'auto-merge, puis le redemande après la porte sur la nouvelle tête. Réf : D36, D38, D39
- AC-FORGEAUTOMERGE-3 : Given un dépôt dont un réglage manque (auto-merge du dépôt, branche protégée, checks requis, règles appliquées aux administrateurs, « Pipelines must succeed », GitLab 17.7 ou plus) ou illisible (droit de lecture absent, `gh` ou `glab` absent), When la vérification des réglages tourne, Then elle liste chaque réglage manquant ou `unreadable`, sort en erreur sans jamais passer par défaut et ne modifie rien sur la forge ; et le Boss s'arrête sur le motif 3 avec cette liste dans le détail, sans demande d'auto-merge. Réf : D35, D37
- AC-FORGEAUTOMERGE-4 : Given un dépôt dont tous les réglages sont posés, When la demande est faite, Then la forge fusionne dans develop dès que CI et règles sont satisfaites, sans action de Nicolas, et un push direct sur develop est refusé, administrateur compris
- AC-FORGEAUTOMERGE-5 : Given un dépôt GitLab, When la porte de merge lit la CI, Then le lecteur GitLab répond comme le lecteur GitHub (sha, un job par check, état pass, fail ou pending), et toute erreur de lecture est une forge illisible
- AC-FORGEAUTOMERGE-6 : Given le mode auto de Claude Code, When la demande d'auto-merge est lancée avec puis sans règle `allow`, Then le compte rendu dit pour chaque cas si elle passe ou est bloquée, et quelle règle suffit pour le modèle de `permission-guard` ; le code est livré, la mesure reste à rejouer en session non surveillée (précédent : D41 de `harness-mechanics`)
- AC-FORGEAUTOMERGE-7 : Given les cas limites rejoués, When ils surviennent, Then GitHub refuse d'armer car la pull request est déjà fusionnable : arrêt sur le motif 7 avec le détail `mergeable now`, aucune fusion directe ; demande refusée par le classifieur : refus journalisé, arrêt motivé ; pull request en conflit après la demande : la forge ne fusionne pas, et le compte rendu de la demande a nommé l'état lu ; check requis qui ne tourne jamais sur la pull request : la CI reste `pending`, arrêt sur le motif 7, jamais de fusion ; pipeline rouge après la demande : retour à la boucle Fixman, pas de fusion. Réf : D38

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin.

  package `boss-method` [modified: forge-auto-merge]
      │ CLI
      ↓
  package `harness` [modified: forge-auto-merge]
      │ process (gh, glab, git)
      ↓
  forge (GitHub, GitLab)
```

### CLI API of package `harness` — modified

Client code: package `boss-method` (le Boss) et Nicolas, à la main. Names are sketches.

```
rb-compound harness check forge <github|gitlab>
    exit 0 all settings in place, 1 otherwise
    stdout: one line per missing setting; reads the forge, writes nothing

rb-compound harness forge open-pr
    opens the pull request of delivery.branch, reuses an open one

rb-compound harness forge auto-merge [--cancel]
    requests the auto-merge (or cancels it), never merges
```

### library API of package `harness` — modified

Le lecteur GitLab implémente le port `CIReader` de `merge-gate` ; deux adaptateurs (GitHub par `gh`, GitLab par `glab`) pour la lecture des réglages et pour l'écriture sur la forge. Aucun type de plus côté client.

### library API of skill `boss-method` — modified

Phase de livraison : ouverture de la pull request après `tidy push`, demande d'auto-merge après la porte (ou `ci: pending` seul), annulation avant chaque push de correction, nouvelle demande après la porte. Aucun type nouveau : elle lit `Delivery` du fichier d'état (`merge: "auto-to-develop"`).

## Décisions

- 2026-11-29 — D42 : sur GitHub, `check forge` lit la protection classique de develop seulement ; une protection par rulesets seules est lue comme manquante. Why: un seul lecteur, le plus léger.
- 2026-11-29 — D43 : sur GitLab, la demande sur une merge request déjà verte laisse GitLab fusionner aussitôt, pas d'arrêt `mergeable now`. Why: la forge applique ses règles, le Boss n'appelle aucune fusion.
- 2026-11-29 — D45 : soumise sur son code (checker vert, tests hors ligne) ; AC-FORGEAUTOMERGE-4 et -6 et les sorties réelles de `gh` et `glab` restent à rejouer en direct. Why: il faut une vraie forge et une session non surveillée, au choix de Nicolas.

## Open Questions & Gaps

- Gap : le compte rendu de la mesure du classifieur (AC-FORGEAUTOMERGE-6, R-FORGEAUTOMERGE-121) n'est pas écrit, en attente du rejeu (D45).

## Documentation updates

- created la liste des réglages de forge à poser à la main et la commande de vérification in `README.md`
- changed la phase de livraison in `skills/boss-method/SKILL.md`
- changed `go/internal/harness/README.md` : sections `check forge` et `forge open-pr|auto-merge`, codes de sortie, protection classique (D42)
- changed `skills/boss-method/references/stop-list.md` : motifs 2, 3 et 7 pour les cas de forge
- create le compte rendu de la mesure du classifieur in `features/harness-delivery/forge-auto-merge/` — why: il alimente `permission-guard` ; en attente du rejeu (D45)

## Dependencies

- Dep 1: `merge-gate` (B11), le port `CIReader` — lifted
- Dep 2: `branch-tidy` (B10), `tidy push` et `deliver` — lifted
- Dep 3: `permission-guard` (B10), le gabarit de permissions et le journal — lifted
- Dep 4: `atw-state-file` (B6), le champ `delivery` — lifted
