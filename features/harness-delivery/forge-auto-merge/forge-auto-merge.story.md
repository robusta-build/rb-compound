---
lastUpdate: '2026-11-29'
feature: forge-auto-merge
infix: FORGEAUTOMERGE
status: ACTIVE
---
# Story : Le Boss ouvre la pull request, demande l'auto-merge et la forge fusionne

## Story

En tant que Nicolas, je veux que le Boss ouvre la pull request après le push, puis demande l'auto-merge à la forge une fois la porte de merge passée (ou n'attendant plus que la CI), afin qu'une épique ATW arrive dans develop sans mon action, la forge restant la seule barrière qui ne dépend pas de l'agent.

## Contexte & objectif

Dernière étape de l'action 9 du plan. Le Boss ouvre la pull request juste après `tidy push` (D31, avant la porte de merge, qui lit la CI de cette pull request), puis, la porte passée ou seulement en attente de la CI, il ne fusionne pas : il demande la fusion automatique et s'arrête. La forge fusionne quand ses règles sont satisfaites. Trois pièges : GitHub refuse d'armer l'auto-merge sur une pull request déjà fusionnable (d'où la demande dès `ci: pending`), un auto-merge armé survit à un push sur GitHub (d'où l'annulation avant chaque correction), et le classifieur du mode auto juge peut-être la demande comme une fusion non approuvée.

Cible de forge : GitHub avec auto-merge, GitLab 17.7 ou plus vérifié au boulot (Gap-HARNESS-3 de l'épique). Le seul chemin de push est `tidy push` de `branch-tidy`, sur la branche de feature nommée par `delivery.branch` du fichier d'état (mot `deliver`, D20 ; Gap-HARNESS-1 de l'épique). Cette story ne pousse rien d'autre.

## Part code, part prompt

- Code, dans `go/internal/harness` : la vérification des réglages de forge, en lecture seule, l'ouverture de la pull request, la demande d'auto-merge et son annulation, par `gh` (GitHub) ou `glab` (GitLab) sans shell, aucun jeton lu ; le lecteur GitLab de la CI derrière le port `CIReader` de `merge-gate` (D29). La forge se lit dans l'hôte du remote `origin` (`github.com` : GitHub, un hôte contenant `gitlab` : GitLab), l'argument de `check forge` l'emporte, un hôte inconnu est un usage invalide. Exposé par `rb-compound harness …`.
- Prompt, dans `skills/boss-method/` : quand ouvrir, quand demander, annuler avant chaque push de correction, redemander après la porte, et s'arrêter après la demande.
- Mesure : la demande passe-t-elle le classifieur, avec et sans règle `allow` ? Le résultat alimente `hooks/permissions.template.json` et le journal livrés par `permission-guard` (B10).

## Acceptance Criteria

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

## Documentation updates

- create la liste des réglages de forge à poser à la main (dont les règles appliquées aux administrateurs) et la commande de vérification in `README.md` — why: Nicolas les pose hors du dépôt
- change la phase de livraison in `skills/boss-method/SKILL.md` — why: ouverture, demande, annulation avant correction et arrêt remplacent tout geste de fusion
- change `go/internal/harness/README.md` : sections `check forge` et `forge open-pr|auto-merge`, commandes et codes de sortie, et la protection classique à poser sur GitHub (D42) — why: le README du package est la référence des commandes de `harness`
- change `skills/boss-method/references/stop-list.md` : motifs 2, 3 et 7 pour les cas de forge — why: le Boss s'arrête sur ces motifs (réglage manquant, demande refusée, `mergeable now`)
- create le compte rendu de la mesure du classifieur in `features/harness-delivery/forge-auto-merge/` — why: il alimente `permission-guard`

## Dependencies

- Dep 1: `merge-gate` (B11), le port `CIReader`, et la porte lancée après l'ouverture de la pull request ; la demande peut suivre un `ci: pending` seul (D38)
- Dep 2: `branch-tidy` (B10), `tidy push` et la livraison explicite `deliver` (D20)
- Dep 3: `permission-guard` (B10), le gabarit de permissions et le journal où entre la règle `allow` mesurée
- Dep 4: `atw-state-file` (B6), le champ `delivery` du fichier d'état
