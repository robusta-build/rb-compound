---
feature: start-reminders
infix: START_REMINDERS
status: ACTIVE
dependsOn: cost-baseline
---

# Story : deux rappels au démarrage, rbc.yaml absent et KPI de la semaine

## Story

En tant qu'utilisateur de Compound, je veux qu'un démarrage de session me rappelle de temps en temps que `rbc.yaml` existe, et une fois par semaine de regarder mes KPI de coût, afin de configurer mes projets et de suivre le coût par story soumise sans y penser.

## Contexte & objectif

Aucun projet Compound de la machine n'a de `rbc.yaml` : les agents tournent au niveau de la session et le journal d'audit ne s'écrit pas, faute de `audit: true`. Le message de bienvenue en parle une fois, à l'installation, puis plus rien.

L'epic agent-cost vise −30 % sur le coût par story soumise. Nicolas veut regarder ses KPI chaque semaine KPI : du mercredi 07:00, heure locale, au mercredi suivant 07:00. La limite hebdomadaire de Claude se réinitialise le mercredi à 05:00.

Le hook `SessionStart` tire déjà un rappel au sort (licence, une fois sur 40) et montre un message une seule fois grâce à un marqueur dans le dossier de données du plugin (bienvenue). Les deux rappels reprennent ces mécanismes ; le rappel de licence et le message de bienvenue ne changent pas.

## Acceptance Criteria

- AC-START_REMINDERS-1 : Given un projet Compound (dossier `features/` à sa racine) sans `rbc.yaml`, When une session interactive démarre, Then environ une fois sur 10 un message d'une ligne rappelle que `rbc.yaml` existe, ce qu'il règle (niveaux d'agents, journal d'audit, défauts du harnais) et que `rbc config init` écrit son modèle.
- AC-START_REMINDERS-2 : Given un projet dont la racine porte un `rbc.yaml`, valide ou non, When une session démarre, Then le rappel `rbc.yaml` ne s'affiche jamais ; un fichier invalide garde son avertissement actuel.
- AC-START_REMINDERS-3 : Given une semaine KPI terminée et pas encore rappelée sur la machine, When la première session interactive démarre après le mercredi 07:00, dans n'importe quel projet, Then un message d'une ligne rappelle de regarder les KPI de la semaine écoulée et donne la commande de cost-baseline avec les bornes de cette semaine.
- AC-START_REMINDERS-4 : Given la semaine écoulée déjà rappelée, When d'autres sessions démarrent avant le mercredi 07:00 suivant, dans ce projet ou un autre, Then aucun rappel hebdomadaire.
- AC-START_REMINDERS-5 : Given un démarrage non interactif (`claude -p`, SDK, CI), une reprise de session, un `/clear` ou une compaction, When la session démarre, Then aucun des deux rappels ne s'affiche et la semaine KPI reste à rappeler.
- AC-START_REMINDERS-6 : Given le démarrage qui montre le message de bienvenue, When il est rejoué, Then les deux rappels se taisent et la semaine KPI en cours compte comme rappelée ; à tout autre démarrage, les messages tombés ensemble (licence, `rbc.yaml`, KPI, avertissement) s'affichent tous, un par ligne.
- AC-START_REMINDERS-7 : Given les cas limites, When ils sont rejoués, Then une machine éteinte du mercredi au vendredi montre le rappel au premier démarrage du vendredi, une fois ; après plusieurs semaines sans démarrage, un seul rappel, pour la dernière semaine écoulée ; un démarrage le mercredi à 06:59 appartient encore à la semaine précédente ; deux sessions démarrées à la même seconde montrent un seul rappel hebdomadaire ; une session ouverte dans un sous-dossier cherche `rbc.yaml` et `features/` à la racine du dépôt git ; un dossier de données du plugin inaccessible supprime le rappel hebdomadaire sans faire échouer le démarrage.

## Boundaries

Les noms et l'ordre des lignes sont des esquisses, fixés par designman.

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claude = external 'Claude Code'
  go = module 'go (rbc)' {
    #modified
    description 'start-reminders'
  }
  claude -> go 'CLI'
}
```

- CLI API of module `go` (`rbc hook`, event `SessionStart`) — modified

Client code : Claude Code, qui affiche `systemMessage` au démarrage.

```
rbc hook   stdin: SessionStart event   exit 0
    stdout: {"systemMessage": "<lines>", "hookSpecificOutput": {…unchanged}}
    <lines>: welcome, license reminder, rbc.yaml reminder (new), KPI week reminder (new), rbc.yaml warning; one per line, empty ones dropped
```

Le dossier de données du plugin (`CLAUDE_PLUGIN_DATA`) gagne un marqueur de la dernière semaine KPI rappelée, à côté de `welcome-shown` ; son format reste interne au package `hook`.

## Open Questions & Gaps

- OQ-START_REMINDERS-1 : Au démarrage qui montre le message de bienvenue, les deux nouveaux rappels (`rbc.yaml` absent, KPI hebdomadaires) se taisent-ils ?
- Proposition : oui, et la semaine en cours compte comme rappelée ; à tout autre démarrage, les messages tombés ensemble s'affichent tous, un par ligne, sans toucher au rappel de licence ni au message de bienvenue.
- Rationale : le message de bienvenue parle déjà de `rbc.yaml`, et un nouvel utilisateur n'a pas encore de semaine écoulée à regarder.
- Rloq : true
- Answer:

- OQ-START_REMINDERS-2 : Le rappel `rbc.yaml` s'affiche-t-il dans tout dépôt sans `rbc.yaml`, ou seulement dans un projet Compound, dont la racine a un dossier `features/` ?
- Proposition : seulement dans un projet Compound, racine avec un dossier `features/`.
- Rationale : le hook tourne dans toutes les sessions ; ailleurs, rappeler `rbc.yaml` une fois sur 10 n'est que du bruit.
- Rloq : true
- Answer:

## Documentation updates

- create le terme « KPI week » dans `skills/compound-routine/references/ubiquitous-language.md` — why: cost-baseline et le rappel hebdomadaire partagent ses bornes, mercredi 07:00 heure locale.
- change le paragraphe `rbc.yaml` de `README.md` §Six agents — why: le rappel d'un projet Compound sans `rbc.yaml`.
- change la ligne `SessionStart` de `docs/boss.md` — why: deux rappels de plus dans `systemMessage`, au démarrage interactif.
- change `go/internal/hook/hook.archi.md` — why: `SessionStart` tire aussi les deux rappels.

## Dependencies

- cost-baseline : le rappel hebdomadaire cite sa commande ; la forme des bornes (jours ou heures) suit son design. Décision « Ordre » de l'epic.
- Si cost-baseline lit le journal d'audit pour attribuer un agent à son lanceur, le rappel `rbc.yaml` le dit.
