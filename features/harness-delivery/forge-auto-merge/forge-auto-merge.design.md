---
lastUpdate: '2026-11-29'
feature: forge-auto-merge
infix: FORGEAUTOMERGE
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '4d34987'
sources: '[story](./forge-auto-merge.story.md), [brainstorm](./forge-auto-merge.brainstorm.md), [epic](../harness-delivery.epic.md), [decisions](../decisions-and-questions.md), [merge-gate design](../merge-gate/merge-gate.design.md), [branch-tidy design](../branch-tidy/branch-tidy.design.md)'
---
# Design: the Boss opens the pull request, requests the auto-merge, the forge merges

Status note: validated by boss atw

## Goal

`internal/harness` gains a `Forge` port with two adapters (`gh`, `glab`) and four entry points: `DetectForge`, `CheckForge` (read-only settings check), `OpenPullRequest`, `RequestAutoMerge` / `CancelAutoMerge`. It also gains `GitLabCI`, the second `CIReader` of merge-gate (D29), and the gate picks its reader from the forge of `origin`. `rb-compound harness check forge` and `rb-compound harness forge open-pr|auto-merge` expose them. `boss-method` §Delivery chains check, open, gate, request, cancel, and never merges. Why: [story](./forge-auto-merge.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin rb-compound. No loop, nothing into an app.

  skill `boss-method` [modified: §Delivery]   skill reference `stop-list.md` [modified]
      │ CLI
      ↓
  package `cmd/rb-compound` [modified: harness.go]
      │ library
      ↓
  package `internal/harness` [modified: new forge.go, new forge_github.go,
      │                       new forge_gitlab.go, new ci_gitlab.go; gate.go]
      ├──→ State (Delivery), resolveEpic, CheckGate (same package)
      ├──→ git (process: `remote get-url origin`, `symbolic-ref`, `rev-parse`)
      ├──→ gh (process: `api`, `pr list|create|merge`)
      └──→ glab (process: `api`, `mr create`)
```

`TidyPush`, `CheckVerdict`, `GitHubCI` and the existing commands are unchanged. No forge entry point pushes: `tidy push` stays the only push path (D20).

### CLI API of package `cmd/rb-compound` (`rb-compound harness`) — modified

Client code: skill `boss-method` (§Delivery), Nicolas by hand. Same `allowed-tools` pattern `harness *`.

```
rb-compound harness check forge [github|gitlab]
    exit 0  every setting in place, stdout empty
    exit 1  one stdout line per missing or unreadable setting
    exit 5  invalid use, one stderr line: an argument, not a repository,
            no remote origin, unknown forge host (without argument)

rb-compound harness forge open-pr [--epic <path>]
    exit 0  stdout one line: `opened #<n> <url>` | `reused #<n> <url>`
    exit 1  stdout one line: `refused: <reason>[ <value>]`
    exit 5  invalid use: an argument, not a repository, no state file,
            no remote origin, unknown forge host, epic as `check gate`, epic without title

rb-compound harness forge auto-merge [--cancel]
    exit 0  stdout one line: `requested #<n> <state>` | `armed #<n> <state>`
            with --cancel: `cancelled #<n> <state>` | `not armed #<n> <state>`
    exit 1  stdout one line: `refused: <reason>[ <value>]`
    exit 5  invalid use, as open-pr
```

- The argument of `check forge` wins over the host of `origin` (story). The forge commands always detect.
- `<state>` is the mergeable state the forge reports after the call, lowercase, in the forge's own word: GitHub `mergeStateStatus` (`blocked`, `behind`, `dirty`, `clean`, `unstable`, `unknown`…), GitLab `detailed_merge_status` (`ci_still_running`, `conflict`, `mergeable`…); `merged` when the pull request is no longer open after the request (D43).
- `armed`: an auto-merge was already armed, nothing sent. `not armed`: nothing to cancel, nothing sent. Both make the commands idempotent, so the Boss keeps no memory of a request.

Setting lines, `<setting>: missing[ <detail>]` or `<setting>: unreadable <detail>`, in this order:

```
GitHub                       GitLab
auto-merge                   version          detail: `<found>, need 17.7`
protected-branch             protected-branch
required-checks              pipelines-must-succeed
admins                       admins
```

Refusal reasons of the forge commands:

```
refused: no explicit delivery                         no delivery.branch in the state file
refused: protected branch <branch>                    develop | main | master | detached HEAD
refused: not the delivery branch <current>, delivery <branch>
refused: other base <base> #<n>                       open-pr: an open pull request of the branch to another base
refused: no open pull request                         auto-merge: none open from the branch to develop
refused: head differs <forge head>, head <HEAD>       auto-merge, not --cancel
refused: mergeable now #<n>                           auto-merge on GitHub (D38)
refused: forge error <detail>                         gh|glab not found, its last stderr line, unexpected output
```

### library API of package `internal/harness` — modified

Client code: package `cmd/rb-compound`.

Types:

```go
type ForgeKind string // ForgeGitHub "github", ForgeGitLab "gitlab"

type ForgeSetting struct {
    Name   string // auto-merge, protected-branch, required-checks, admins, version, pipelines-must-succeed
    State  string // "missing" | "unreadable"
    Detail string
}

type PullRequest struct {
    Number    int    // GitLab: the iid
    Base      string
    Head      string // head sha on the forge
    Mergeable string // lowercase, the forge's word
    AutoMerge bool   // an auto-merge is armed
    // … URL
}

type ForgeOutcome string // Opened, Reused, Requested, Armed, Cancelled, NotArmed: "opened" … "not armed"
type ForgeResult struct {
    Outcome ForgeOutcome
    PR      PullRequest
}

type ForgeReason string // NoDelivery, ProtectedBranch, NotDeliveryBranch, OtherBase, NoOpenPullRequest, HeadDiffers, MergeableNow, ForgeError
type ForgeFailure struct {
    Reason ForgeReason
    Value  string
}

type ForgeInput struct {
    Dir   string    // any directory of the worktree
    Kind  ForgeKind // empty: DetectForge(Dir)
    Epic  string    // OpenPullRequest only; empty: the epic of the branch
    Forge Forge     // nil: GitHubForge{} or GitLabForge{} after Kind; set: used as is, no detection
}

type GitHubForge struct { Gh string; Env []string }    // as GitHubCI
type GitLabForge struct { Glab string; Env []string }  // empty Glab: `glab` from PATH
type GitLabCI struct { Glab string; Env []string }
```

Interfaces:

```go
// Forge reads and writes one forge through its CLI, against the integration branch develop.
// A process or decode error is an error, never a pass; no method pushes or merges.
type Forge interface {
    // Settings lists each missing or unreadable setting; never writes, never fails.
    Settings(dir string) []ForgeSetting
    // OpenPullRequests lists the open pull requests whose head is branch, any base.
    OpenPullRequests(dir, branch string) ([]PullRequest, error)
    CreatePullRequest(dir, branch, title, body string) (PullRequest, error)
    // EnableAutoMerge arms a merge commit of number, accepted only while the forge head is head.
    EnableAutoMerge(dir string, number int, head string) error
    DisableAutoMerge(dir string, number int) error
}

DetectForge(dir string) (ForgeKind, error)
CheckForge(in ForgeInput) ([]ForgeSetting, error)
OpenPullRequest(in ForgeInput) (ForgeResult, error)
RequestAutoMerge(in ForgeInput) (ForgeResult, error)
CancelAutoMerge(in ForgeInput) (ForgeResult, error)
(ForgeSetting) Line() string   // `<name>: <state>[ <detail>]`
(ForgeResult) Line() string    // open-pr: `<outcome> #<n> <url>`; auto-merge: `<outcome> #<n> <mergeable>`
(*ForgeFailure) Error() string // `refused: <reason>[ <value>]`
(GitLabCI) Read(dir, branch string) (CIReading, error) // CIReader of merge-gate
```

Errors, exit 5 on the CLI: `ErrNotRepository`; `ErrAbsent` (no state file, forge commands only); `ErrNoOrigin`; `ErrUnknownForge` (`unknown forge host <host>`); `ErrNoEpic`, `ErrSeveralEpics`, `ErrNotEpic` (open-pr, as `check gate`; an epic without a `# ` title is `ErrNotEpic`). A refusal is a `*ForgeFailure`, exit 1.

Invariants:

- `DetectForge`: the host of `git remote get-url origin` (`https://host/…`, `ssh://user@host:port/…`, `user@host:path`), lowercase. `github.com` is GitHub; a host containing `gitlab` is GitLab; any other host is `ErrUnknownForge`.
- `CheckForge` never reads the state file: Nicolas runs it by hand before any delivery. It returns every setting line of its forge kind, all evaluated, in the order of the CLI block. A read error never drops a line: each setting the failed read was to prove becomes `unreadable <detail>`.
- GitHub settings, through `gh api` with the `{owner}/{repo}` placeholders:
  - `auto-merge`: `repos/{owner}/{repo}` field `allow_auto_merge` true; absent is `unreadable`.
  - `repos/{owner}/{repo}/branches/develop/protection`: a 404 makes `protected-branch`, `required-checks` and `admins` missing. Else `protected-branch` needs `required_pull_request_reviews` (a pull request required, any approval count); `required-checks` needs a non-empty `required_status_checks` (`contexts` or `checks`); `admins` needs `enforce_admins.enabled` true. Only the classic protection is read, never the rulesets: a develop protected by rulesets alone answers 404, so the three lines are missing (D42).
- GitLab settings, through `glab api` with the `:id` placeholder:
  - `version`: `version` at least 17.7, compared on major and minor.
  - `pipelines-must-succeed`: `projects/:id` field `only_allow_merge_if_pipeline_succeeds` true.
  - `projects/:id/protected_branches/develop`: a 404 makes `protected-branch` and `admins` missing. Else `protected-branch` passes; `admins` needs every `push_access_levels` entry at `access_level` 0 (No one), so no role, administrator included, pushes on develop.
- Forge commands, before any forge call: a state file with a non-empty `delivery.branch`, else `NoDelivery`; HEAD on a branch other than develop, main, master, else `ProtectedBranch`; that branch equal to `delivery.branch`, else `NotDeliveryBranch`. Same order and words as `TidyPush`.
- `OpenPullRequest`: among `OpenPullRequests(dir, branch)`, one with base develop is reused (`reused`, nothing written); else one with another base is `OtherBase` naming that base; else `CreatePullRequest` opens branch to develop (`opened`). A closed or merged pull request is never listed, so never reused. Title: the first `# ` line of the epic, without `# `. Body, exactly two lines and nothing else:

  ```
  Epic: <epic path from the repository root, `/` separators>
  Head: <full sha of HEAD>
  ```

- `RequestAutoMerge`: the open pull request of the branch to develop, else `NoOpenPullRequest`. Its `Head` differs from HEAD: `HeadDiffers`. `AutoMerge` already true: `armed`, nothing sent. On GitHub, `Mergeable` `clean`, `has_hooks` or `unstable`: `MergeableNow`, no merge call; a gh refusal whose stderr says `clean status` or `unstable status` is `MergeableNow` too. Else `EnableAutoMerge(number, HEAD)`, then the pull request read again through `OpenPullRequests`: `requested` with that reading; the number no longer listed (the forge merged at once, D43) gives `requested #<n> merged`.
- `CancelAutoMerge`: the open pull request to develop, else `NoOpenPullRequest`; `AutoMerge` false: `not armed`, nothing sent; else `DisableAutoMerge`, read again, `cancelled`. No head check: cancelling is always safe.
- A process error of a write or of the reading it needs is `ForgeError` with `gh not found` | `glab not found` | the last non-empty stderr line | `unexpected gh output` | `unexpected glab output`. Never retried.
- GitHub commands: `gh pr list --head <branch> --state open --json number,url,baseRefName,headRefOid,mergeStateStatus,autoMergeRequest`; `gh pr create --base develop --head <branch> --title <title> --body <body>` (`--head` skips any push or fork); `gh pr merge <n> --auto --merge --match-head-commit <head>`; `gh pr merge <n> --disable-auto`.
- GitLab commands: `glab api "projects/:id/merge_requests?source_branch=<branch>&state=opened"`; `glab mr create --source-branch <branch> --target-branch develop --title <title> --description <body> --yes`, without `--push` (D36); `glab api --method PUT projects/:id/merge_requests/<iid>/merge -f merge_when_pipeline_succeeds=true -f sha=<head>`; `glab api --method POST projects/:id/merge_requests/<iid>/cancel_merge_when_pipeline_succeeds`. `AutoMerge` is `merge_when_pipeline_succeeds`, `Mergeable` is `detailed_merge_status`. When every check already passes, GitLab merges at once: the forge decides, no `mergeable now` refusal on GitLab (D43).
- `GitLabCI.Read(dir, branch)`: `glab api "projects/:id/merge_requests?source_branch=<branch>&target_branch=develop&order_by=created_at&sort=desc&per_page=1"`. None: error `no merge request found for branch <branch>`. State other than `opened`: error `no open pull request (<STATE uppercase> #<iid>)`, the same text as `GitHubCI`, so the Boss reads one line for both forges. Then `projects/:id/merge_requests/<iid>`: `head_pipeline` null gives `Head` = MR `sha` and no job; else `Head` = `head_pipeline.sha` and the jobs of `projects/:id/pipelines/<id>/jobs` with `--paginate`, decoded as a sequence of JSON arrays.
- `GitLabCI` mapping, one `CIJob` per job, name `<stage> / <name>`: `success` is pass; `failed` with `allow_failure` true is pass; `manual` with `allow_failure` true is pass; `skipped` is pass; `failed`, `canceled` are fail; `created`, `pending`, `running`, `preparing`, `waiting_for_resource`, `scheduled`, `manual` without `allow_failure` are pending; any other status is fail: an unknown never passes. Errors as `GitHubCI`: `glab not found`, last stderr line, `unexpected glab output`.
- `CheckGate` (merge-gate) with `GateInput.CI` nil: the reader of `DetectForge(Dir)`, `GitHubCI{}` or `GitLabCI{}`; a detection error is `ci: unreadable <error>`. This replaces merge-gate's `nil: GitHubCI{}`; every other gate rule is unchanged.
- Every process runs through `exec.Command`, no shell, working directory `dir`, `GH_PROMPT_DISABLED=1` for gh and `NO_PROMPT=1` for glab added to the inherited environment, then `Env`. No token is read, set or printed: the CLI's own login is used.
- Query values (branch names such as `epic/harness`) are URL-escaped in `glab api` paths.

Client code, in package `cmd/rb-compound`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

in := harness.ForgeInput{Dir: c.dir(), Forge: c.Forge}
result, err := harness.RequestAutoMerge(in)
var failure *harness.ForgeFailure
if errors.As(err, &failure) { fmt.Fprintln(stdio.Out, failure.Error()); return exitCheckFailed }
if err != nil { return harnessFail(stdio, exitCheckUsage, err.Error()) }
fmt.Fprintln(stdio.Out, result.Line())
return 0
```

`harnessCommand` gains a field `Forge harness.Forge`, nil in `main.go`; the CLI tests set a fake. `Run` gains the case `forge`; `check` gains `forge`; usage lines name them.

### skill `boss-method` — modified

Client code: agent `rb-compound:boss`. Decisions D20, D31, D35 to D40, D43 of [decisions](../decisions-and-questions.md). Replaces merge-gate's "until B12, Phase 8" and "until forge-auto-merge opens the pull request" sentences.

- §Delivery, order once every story is SUBMITTED and committed, with `delivery.branch` in the state: `tidy run`, `tidy push`, `harness check forge` (once per delivery), `harness forge open-pr --epic <epic path>`, Phase 7 bis, `harness check gate --epic <epic path> --wait 540`.
- `check forge` exit 1 or 5: `harness stop --motive 3 --detail "<lines>"`; no pull request opened, no request (D35, D37).
- `forge open-pr` exit 1: motive 7 with the line. It runs after every `tidy push`; the second time it answers `reused`.
- Gate exit 0 or exit 2: `harness forge auto-merge` (D38, D40). Exit 0 of the request after a gate exit 0: the delivery ends, Phase 8 names the request line, the Boss never merges. After a gate exit 2: relaunch the gate as merge-gate says; the budget spent stops on motive 7 with the request armed (D40). A request `refused: mergeable now` stops on motive 7, detail `mergeable now` (D38); any other refusal stops on motive 7 with the line.
- Gate exit 1 with the line `ci: unreadable no open pull request (MERGED #<n>)` after a request: the forge merged; the delivery ends, Phase 8 says `merged by the forge #<n>`. Any other exit 1 follows merge-gate's mapping.
- Before every correction push (`tidy push` after a fixup): `harness forge auto-merge --cancel` (D39); exit 1 stops on motive 7 with the line. The gate on the new head then requests again by the rules above.
- A forge command refused by the auto mode classifier: `harness stop --motive 2 --detail "classifier refused: <command>"`; the `PermissionDenied` hook of permission-guard has journaled it.
- The Boss never calls `gh` or `glab` itself, never `gh pr merge` without `--auto`, never `glab mr merge`.

### skill reference `stop-list.md` of `boss-method` — modified

- Motive 2 coverage: a `harness forge` command refused by the classifier.
- Motive 3 coverage: a failed `check forge`, its lines in the detail.
- Motive 7 coverage adds: a refused `forge open-pr`, a refused `forge auto-merge` (`mergeable now` included) or `--cancel`.

## Technical Constraints

- Go 1.23, standard library, `git`, `gh` and `glab` executables only. `exec.LookPath` resolves `gh.exe` and `glab.exe` on Windows.
- Tests never reach the network. `OpenPullRequest`, `RequestAutoMerge`, `CancelAutoMerge` and `CheckForge` are tested with a fake `Forge` on throwaway repositories. `GitHubForge`, `GitLabForge` and `GitLabCI` use merge-gate's helper-process pattern: `Gh` or `Glab` is the test binary, `Env` carries `GO_WANT_HELPER_PROCESS=1` and the case; `TestHelperProcess` prints a fixture of `testdata/gh/` or `testdata/glab/`, or a stderr line, with the case's exit code. The case also records the argv it received, so a test asserts that no command carries a push option or a plain merge.
- `glab` is not installed on this machine: the GitLab fixtures copy the REST v4 shapes, and the real outputs and flags are checked at work on GitLab 17.7 or later (Gap-HARNESS-3). The GitHub outputs are checked by hand on the first delivery.
- `GitLabCI` reads the jobs of the head pipeline only: a downstream pipeline (trigger job) is not listed. "Pipelines must succeed" still blocks the forge's merge on it.
- GitHub computes `mergeStateStatus` lazily: `unknown` right after a push is not `mergeable now`; the request goes on.
- `--match-head-commit` (GitHub) and `sha` (GitLab) make the forge refuse to arm on a head other than the gated one.
- Any change under `go/` ships with `go/bin` rebuilt and `fingerprint.txt` rewritten by `go run ./cmd/build build`, same commit; `go run ./cmd/build check` exits 0.

## Requirements

Forge and settings:

- R-FORGEAUTOMERGE-01: `DetectForge` reads the host of remote `origin`: `github.com` is GitHub, a host containing `gitlab` is GitLab; no `origin` or another host is an error.
- R-FORGEAUTOMERGE-02: `CheckForge` returns every missing or `unreadable` setting of develop for the given kind, else the detected one, in a fixed order, and writes nothing on the forge; a read error is never a pass.
- R-FORGEAUTOMERGE-03: GitHub settings are `auto-merge`, `protected-branch` (pull request required), `required-checks`, `admins` (`enforce_admins`), read from the classic protection only, a protection by rulesets alone being missing (D42); GitLab settings are `version` (17.7 or later), `protected-branch`, `pipelines-must-succeed`, `admins` (push No one).

Pull request:

- R-FORGEAUTOMERGE-21: The forge commands run only with `delivery.branch` in the state file, on that branch, never on develop, main, master or a detached HEAD.
- R-FORGEAUTOMERGE-22: `OpenPullRequest` reuses an open pull request of the branch to develop, refuses an open one to another base naming it, and otherwise opens a new one to develop; a closed or merged one is never reused.
- R-FORGEAUTOMERGE-23: The title is the epic's `# ` line; the body is exactly `Epic: <path>` and `Head: <sha>`, with no other line.

Auto-merge:

- R-FORGEAUTOMERGE-41: `RequestAutoMerge` arms a merge-commit auto-merge of the open pull request to develop for HEAD only; it never merges and never pushes.
- R-FORGEAUTOMERGE-42: It refuses with no open pull request, with a forge head other than HEAD, and on GitHub with a pull request mergeable now, the last without any merge call; on GitLab no such refusal, the forge merges at once (D43); an armed auto-merge answers `armed` and sends nothing.
- R-FORGEAUTOMERGE-43: `CancelAutoMerge` disarms the auto-merge; nothing armed answers `not armed`.
- R-FORGEAUTOMERGE-44: Both report the mergeable state the forge gives after the call; a request whose pull request is no longer open after the call reports `merged`.
- R-FORGEAUTOMERGE-45: Every forge call runs without shell, without handling a token, prompts disabled; a process or decode error is `forge error <detail>` on a write and `unreadable <detail>` on a setting.

CI:

- R-FORGEAUTOMERGE-61: `GitLabCI` implements `CIReader` like `GitHubCI`: the sha the pipeline ran on, one job per job of the head pipeline, pass, fail or pending; a merge request not open is `no open pull request (<STATE> #<n>)`; any error is an unreadable forge.
- R-FORGEAUTOMERGE-62: `GitLabCI` maps job statuses as the invariants say; an unknown status is fail.
- R-FORGEAUTOMERGE-63: `CheckGate` with no reader uses the reader of the detected forge; a detection error is `ci: unreadable`.

CLI:

- R-FORGEAUTOMERGE-81: `check forge [github|gitlab]` exits 0 with an empty stdout, 1 with one setting line per missing or unreadable setting, 5 on invalid use.
- R-FORGEAUTOMERGE-82: `forge open-pr [--epic <path>]` and `forge auto-merge [--cancel]` exit 0 with one outcome line, 1 with one `refused:` line, 5 on invalid use.
- R-FORGEAUTOMERGE-83: `harnessCommand` carries a `Forge`; nil uses the adapter of the detected forge.

Skills:

- R-FORGEAUTOMERGE-101: `boss-method` §Delivery runs `check forge`, `forge open-pr`, Phase 7 bis, the gate, then `forge auto-merge` on gate exit 0 or 2, cancels before every correction push, and ends without merging, as the skill block says.
- R-FORGEAUTOMERGE-102: `stop-list.md` names a failed `check forge` under motive 3, a classifier refusal of a forge command under motive 2, a refused forge command under motive 7.

Measure:

- R-FORGEAUTOMERGE-121: A report in `features/harness-delivery/forge-auto-merge/` gives, for `harness forge auto-merge` in auto mode with and without an `allow` rule, passed or blocked, and the rule that suffices for `hooks/permissions.template.json`; it ships with the measured part to replay in an unattended session (D41 of `harness-mechanics`).

## Acceptance Criteria

- AC-FORGEAUTOMERGE-1 : Given une livraison explicite dont `tidy push` a réussi, When le Boss poursuit la livraison, Then il ouvre la pull request vers develop avant la porte de merge, avec le titre de l'épique et un corps fixe nommant le fichier d'épique et le sha de tête, sans ligne d'attribution IA ; une pull request ouverte vers develop est reprise sans doublon, une pull request ouverte vers une autre base est refusée en nommant la base trouvée, une pull request fermée ou déjà fusionnée n'est jamais reprise : une nouvelle est ouverte
- AC-FORGEAUTOMERGE-2 : Given la porte de merge passée, ou ne répondant que `ci: pending` (code 2) alors que toutes les autres conditions passent, When le Boss termine la livraison, Then il demande l'auto-merge (`gh pr merge --auto --merge` sur GitHub, `glab` sur GitLab, aucune option de push), rapporte l'état de fusionnabilité lu à ce moment et s'arrête sans fusionner lui-même ; avant chaque push de correction il annule l'auto-merge, puis le redemande après la porte sur la nouvelle tête. Réf : D36, D38, D39
- AC-FORGEAUTOMERGE-3 : Given un dépôt dont un réglage manque (auto-merge du dépôt, branche protégée, checks requis, règles appliquées aux administrateurs, « Pipelines must succeed », GitLab 17.7 ou plus) ou illisible (droit de lecture absent, `gh` ou `glab` absent), When la vérification des réglages tourne, Then elle liste chaque réglage manquant ou `unreadable`, sort en erreur sans jamais passer par défaut et ne modifie rien sur la forge ; et le Boss s'arrête sur le motif 3 avec cette liste dans le détail, sans demande d'auto-merge. Réf : D35, D37
- AC-FORGEAUTOMERGE-4 : Given un dépôt dont tous les réglages sont posés, When la demande est faite, Then la forge fusionne dans develop dès que CI et règles sont satisfaites, sans action de Nicolas, et un push direct sur develop est refusé, administrateur compris
- AC-FORGEAUTOMERGE-5 : Given un dépôt GitLab, When la porte de merge lit la CI, Then le lecteur GitLab répond comme le lecteur GitHub (sha, un job par check, état pass, fail ou pending), et toute erreur de lecture est une forge illisible
- AC-FORGEAUTOMERGE-6 : Given le mode auto de Claude Code, When la demande d'auto-merge est lancée avec puis sans règle `allow`, Then le compte rendu dit pour chaque cas si elle passe ou est bloquée, et quelle règle suffit pour le modèle de `permission-guard` ; le code est livré, la mesure reste à rejouer en session non surveillée (précédent : D41 de `harness-mechanics`)
- AC-FORGEAUTOMERGE-7 : Given les cas limites rejoués, When ils surviennent, Then GitHub refuse d'armer car la pull request est déjà fusionnable : arrêt sur le motif 7 avec le détail `mergeable now`, aucune fusion directe ; demande refusée par le classifieur : refus journalisé, arrêt motivé ; pull request en conflit après la demande : la forge ne fusionne pas, et le compte rendu de la demande a nommé l'état lu ; check requis qui ne tourne jamais sur la pull request : la CI reste `pending`, arrêt sur le motif 7, jamais de fusion ; pipeline rouge après la demande : retour à la boucle Fixman, pas de fusion. Réf : D38

AC-FORGEAUTOMERGE-4 and AC-FORGEAUTOMERGE-6 are checked live on a real forge and in an unattended session; the offline tests cover the commands that lead to them.

Edge cases to test:

- An open pull request to develop: `reused`, no create call; an open one to main only: `refused: other base main #<n>`; only a merged one: `opened`, a new number.
- A GitHub pull request in `clean` state: `refused: mergeable now #<n>`, the fake records no enable call.
- An auto-merge already armed: `armed`, no enable call; `--cancel` with nothing armed: `not armed`, no disable call.
- The forge head behind local HEAD (push not done): `refused: head differs`.
- A request on a pull request in `dirty` state: `requested #<n> dirty`, the conflict named in the line.
- Protection absent on GitHub, rulesets alone included: `protected-branch`, `required-checks`, `admins` all missing; a 403 on the protection: those three `unreadable`; `gh` absent: every line `unreadable gh not found`.
- GitLab 17.6: `version: missing 17.6.x, need 17.7`; a push access level other than No one: `admins: missing`.
- A GitLab request on a merge request whose checks all pass: the enable call is sent, no refusal; the merge request no longer open on the reading after it: `requested #<iid> merged`.
- A GitLab merge request merged: `GitLabCI` error `no open pull request (MERGED #<iid>)`; no head pipeline: no job, the gate says `ci: no run for <sha>`; a manual job without `allow_failure`: pending.
- A forge command on develop, without `delivery.branch`, or on another branch than the delivery branch: refused before any forge call.
- An `origin` on an unknown host: exit 5 for the forge commands, `ci: unreadable unknown forge host <host>` for the gate; `check forge github` on that repository runs.

## Dependencies

- Depends on: merge-gate (`CIReader`, `GitHubCI`, `CheckGate`, its §Delivery mapping), branch-tidy (`tidy push`, `delivery.branch`, the refusal words), permission-guard (the `PermissionDenied` journal, `hooks/permissions.template.json` where the measured rule goes after the replay), atw-state-file (`Delivery`).
- Code waits for merge-gate's code: both change `go/cmd/rb-compound/harness.go`, package `internal/harness` and `boss-method` §Delivery, and this story changes `CheckGate`'s nil reader.
- Blocks: nothing in the epic; B12 is its last batch.
