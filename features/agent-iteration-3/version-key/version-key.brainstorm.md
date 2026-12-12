---
feature: version-key
epic: agent-iteration-3
infix: VERSIONKEY
status: ACTIVE
---

# Brainstorm: la clé `rbc`, version de RB Compound en tête des documents YAML

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/agent-iteration-3/version-key/version-key.story.md`.

---

## Acceptance Criteria challenge

- AC-VERSIONKEY-1: testable (lecture de la première clé), en langage métier. Insuffisant sur un point: "frontmatter d'un document Markdown créé ou réécrit, écrit par le Go". Aujourd'hui les agents créent les `.story.md`, `.design.md`, etc.; le Go ne fait que migrer et rafraîchir (`rbc frontmatter`). Voir Gap-VERSIONKEY-1.
- AC-VERSIONKEY-2: testable (`go run ./cmd/build build`, puis `rbc version`). Le format de sortie remplace le préfixe de hash des sources; voir OQ-VERSIONKEY-3.
- AC-VERSIONKEY-3: testable, mais négatif (aucun refus); se vérifie par des cas: document sans clé, clé d'une autre version, `rbc.yaml` sans clé. Suffisant.
- AC-VERSIONKEY-4: testable. "le reste du document n'est pas modifié" couvre l'ordre des clés, les commentaires YAML et les fins de ligne.
- AC-VERSIONKEY-5: quatre cas dans une seule AC; chacun est testable, mais le verdict est global. Proposition à storyman: les scinder si le design les teste séparément.

Cas limites métier manquants, proposés à storyman:

- Given un document dont la clé `rbc` n'est pas en première position (écrit à la main), When le Go le réécrit, Then la clé passe en première position avec la version du réécrivant, sans autre changement.
- Given un document réécrit par une version plus ancienne que celle qui l'a écrit, When le Go le réécrit, Then la clé reçoit la version du réécrivant (pas de garde contre la régression), cohérent avec AC-VERSIONKEY-4.
- Given un exécutable construit depuis un clone sans tags (clone superficiel), When il écrit un document, Then la version de développement est écrite (couvert par AC-VERSIONKEY-5, à nommer).
- Given un exécutable construit après le tag `v0.1.0-rc.3` avec des commits en plus, When il écrit, Then la version est `0.1.0-rc.3`, le dernier tag, sans suffixe de commit.
- Given un bulk réécrit par `bulker resolve` (frontmatter Markdown ou YAML), When la clé existe déjà avec une autre version, Then elle est mise à jour (AC-VERSIONKEY-4), jamais dupliquée.

---

## 1. Product Role

**Problem:** Un outil externe (Rooftop) doit savoir quelle version de RB Compound a écrit un document, sans que le plugin vérifie.

**Decision (autonomous):** La clé `rbc` est une étiquette en écriture seule pour le plugin: écrite par le Go, lue seulement par les outils externes. Ce n'est ni un schéma versionné ni un mécanisme de migration.

**Rationale:** Le Gap-BULKERYAML-3 a déjà tranché la portée; une vérification viendra si le besoin apparaît.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas, et les outils qui lisent les documents: Rooftop en premier. Les agents ne sont pas des lecteurs de la clé.

**Rationale:** AC-VERSIONKEY-3 interdit aux agents de s'en servir.

---

## 3. Core Problem

**Problem:** Sans version dans le document, un outil ne sait pas distinguer un format ancien d'un format récent et ne peut pas migrer.

**Decision (autonomous):** Poser la version à l'écriture, à un seul endroit du Go, depuis une seule source.

**Rationale:** Le coût est une clé de plus; l'absence de source de version dans le dépôt est le vrai manque.

---

## 4. Unique Value Proposition

**Options considered:**
- Une clé par format (`bulkFormat`, etc.): écartée par Gap-BULKERYAML-3, une clé par document multiplie les sources de vérité.
- Une clé `rbc` unique: un seul mot, une seule source.

**Decision (autonomous):** Clé `rbc` unique, version semver `0.1.0-rc.3`.

**Rationale:** Un tag git est déjà la version de release; le Go n'a rien à synchroniser.

---

## 5. Functional Scope

In:
- Le Go écrit `rbc` en première clé: bulk YAML, `rbc.yaml`, frontmatter Markdown écrit ou réécrit par le Go.
- `rbc version` affiche la version.
- `cmd/build` injecte le dernier tag.

Out:
- Migration des documents existants.
- Toute vérification de version par un agent ou le harness.
- Journal d'audit (JSON): son champ `v` reprend la version, sans clé `rbc`.
- Documents Markdown sans bloc.

**Decision (autonomous):** Périmètre de la story, sans extension.

**Rationale:** Le périmètre est déjà décidé et borné par la story.

---

## 6. Core Features

### Feature: Source unique de version

**Capability:** `cmd/build` lit le dernier tag git (`git describe --tags --abbrev=0`), retire le `v`, l'injecte dans l'exécutable avec le hash des sources déjà injecté (`-X main.sources=`); hors tag, une version de développement explicite.

**Acceptance Criteria:** AC-VERSIONKEY-2, AC-VERSIONKEY-5
- Proposed to storyman: Given un clone sans tag, When `cmd/build` construit, Then la construction réussit et la version est la valeur de développement, jamais vide.

**Test Approach:** Test de `cmd/build` avec une fonction de lecture de tag substituable (comme `compileFunc`); test d'intégration: construire, lancer `rbc version`.

---

### Feature: Écriture de la clé

**Capability:** Un point d'écriture unique dans le Go pose `rbc` en première clé des YAML entiers et des frontmatters que le Go écrit ou réécrit; une valeur existante est remplacée par la version du réécrivant, le reste est conservé octet pour octet.

**Acceptance Criteria:** AC-VERSIONKEY-1, AC-VERSIONKEY-4, AC-VERSIONKEY-5
- Proposed to storyman: Given un document dont la clé `rbc` est absente ou ailleurs qu'en tête, When le Go le réécrit, Then la clé est en première position, une seule fois.

**Test Approach:** Tests golden sur bulk, `rbc.yaml` et frontmatter: sans clé, clé ancienne, clé inconnue, clé mal placée; vérification que le reste est inchangé.

---

### Feature: Tolérance à la lecture

**Capability:** Aucun lecteur du plugin (agents, harness, `rbc config check`) ne regarde la clé; la grammaire de frontmatter l'admet en première position.

**Acceptance Criteria:** AC-VERSIONKEY-3
- Proposed to storyman: Given un `.story.md` dont le frontmatter commence par `rbc`, When `rbc frontmatter` vérifie le projet, Then il l'accepte sans avertissement.

**Test Approach:** Tests de non-régression: les vérifications existantes passent sur des documents avec et sans clé, versions mélangées.

---

## 7. Critical Edge Cases

Voir la section Acceptance Criteria challenge. Les trois plus coûteux:

- Document créé par un agent sans passage du Go: pas de clé (Gap-VERSIONKEY-1).
- Clé inconnue ou valeur non semver: conservée telle quelle (AC-VERSIONKEY-5).
- Binaire plus ancien réécrivant un document plus récent: la clé recule; accepté, la clé dit qui a écrit en dernier.

**Decision (autonomous):** Aucun garde-fou de régression de version.

**Rationale:** Un garde-fou serait une vérification de version, interdite par AC-VERSIONKEY-3.

---

## 8. Non-Functional Constraints

- Sécurité: aucune; la version n'est pas un secret.
- Reproductibilité: `cmd/build` construit avec `-trimpath -buildvcs=false` et une empreinte des sources; l'ajout du tag ne doit pas rendre deux constructions des mêmes sources différentes sans changement de tag.
- Performance: négligeable.

**Decision (autonomous):** Lire le tag une fois par construction, via `git`, sans dépendance nouvelle.

**Rationale:** `git` est déjà requis par le projet.

---

## 9. External Dependencies

- `git` disponible à la construction (`git describe`).
- Rooftop: consommateur externe, hors dépôt; il lit la première clé.

**Decision (autonomous):** Aucune dépendance runtime; `git` seulement à la construction.

**Rationale:** L'exécutable livré n'appelle pas git.

---

## 10. Major Risks

- Dérive de version: la version est le dernier tag, pas le commit; un document écrit après `rc.3` mais avant `rc.4` dit `rc.3`. Acceptable, c'est la version de release en cours.
- Oubli du tag avant de construire le binaire distribué: le binaire écrit la version précédente. Atténuation: l'ordre de release est une étape humaine, hors périmètre de la story.
- Documents sans clé qui subsistent longtemps: voulu (pas de migration).

**Decision (autonomous):** Risques acceptés tels quels.

**Rationale:** Aucun ne casse un consommateur; Rooftop sait lire un document sans clé.

---

## 11. Boundaries

```likec4
specification {
  element app
  element module
  element package
  element external
  tag new
  tag modified
}
model {
  user = external 'Nicolas, Rooftop'
  rbc = app 'cmd/rbc' {
    #modified
    description 'version-key'
  }
  build = app 'cmd/build' {
    #modified
    description 'version-key'
  }
  bulker = package 'internal/bulker' {
    #modified
    description 'version-key'
  }
  frontmattercmd = package 'internal/frontmattercmd' {
    #modified
    description 'version-key'
  }
  rbcversion = package 'internal/rbcversion' {
    #new
    description 'version-key'
  }
  user -> rbc 'CLI'
  rbc -> bulker 'library'
  rbc -> frontmattercmd 'library'
  bulker -> rbcversion 'library'
  frontmattercmd -> rbcversion 'library'
  rbc -> rbcversion 'library'
}
```

Le zoom est celui des packages du module Go. `cmd/build` n'a pas de flèche: il injecte la valeur à la construction par l'éditeur de liens, sans appel de code.

- CLI API of app `rbc` — modified

```
rbc version   exit 0   stdout: rbc <os>/<arch> <version de RB Compound> <préfixe de hash des sources>
```

- library API of package `rbcversion` — new

```ts
type Version

interface VersionStamper {
  /** version de RB Compound de l'exécutable, jamais vide */
  current(): Version;
  /** pose rbc en première clé d'un document YAML ou d'un frontmatter, le reste inchangé */
  stamp(document: string): string;
}
```

Client code: packages `bulker` et `frontmattercmd`. Le nom `rbcversion` est proposé, sans code existant à citer; la variable injectée existe déjà sous la forme `sources` dans `cmd/rbc/main.go`, la version en serait une sœur.

Sens des dépendances: `rbc`, `bulker`, `frontmattercmd` dépendent de `rbcversion`; rien ne dépend d'une app. L'écriture de `rbc.yaml` n'a pas encore de code dans `go/` (story `project-config`): son client de `VersionStamper` est à confirmer par cette story.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update version-key with brainstorm`: reprendre les cas limites proposés, trancher Gap-VERSIONKEY-1, scinder AC-VERSIONKEY-5 si besoin, corriger la sortie de `rbc version` selon OQ-VERSIONKEY-3.
- `rbc:designman` ensuite: package `rbcversion`, lecture du tag dans `cmd/build`, point d'écriture partagé par `bulker`, `frontmattercmd` et `rbc.yaml`.
- Coordonner avec les stories `bulker-yaml` et `project-config`, qui écrivent les YAML porteurs de la clé.
