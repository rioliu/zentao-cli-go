# zentao-cli-go

A Go implementation of a Zentao CLI with first-class comment support and a
contract test suite that detects server API drift across Zentao versions.

## Why this exists

The official `zentao-cli` (Node) generates its module schemas from an upstream
OpenAPI spec (`easysoft/zentao-api` -> `data/zentao-openapi.json`) that does
**not** match real server behavior. The resulting schema bugs (fields silently
dropped, `productID` rejected) had to be patched into a 1MB minified bundle
after every CLI update. Community fixes have been open and unreviewed for
months (easysoft/zentao-api#3, #6), so this project owns its own schema layer.

## Compatibility

Developed and regression-tested against **Zentao open source 22.4**
(`easysoft/zentao:22.4-20260729`). Behavior against other versions or
editions (biz / max / ipd) is not guaranteed - the contract suite exists
precisely because server behavior drifts between versions. Before pointing
this CLI at another Zentao version, run `make regression` against that
version's image (`make testenv-up IMAGE=...`) and expect the contract ring to
report exactly what changed.

## Core principle

**The OpenAPI spec is a hypothesis; the contract tests are the truth.**

```
specs/upstream.json   frozen upstream OpenAPI spec (hypothesis)
specs/overrides.yaml  verified per-version server deviations (client rules)
        |
        v  (generator, planned)
internal/gen          generated client + module registry
        |
        v  verified by
contract/             live contract tests against pinned server images
```

When a server upgrade changes behavior, `make test-contract` goes red and the
failing test names the exact drift. Update `specs/overrides.yaml`, regenerate,
ship.

## Layout

```
cmd/zentao/           entrypoint
internal/cmd/         subcommands (comment add/list, profile, login/logout, version)
internal/zclient/     REST v2 client + classic web routes (comments), session cache
internal/profile/     connection profiles (account@server keys, aliases)
contract/             contract tests (drift detectors)
contract/testenv/     disposable Zentao 22.4 test environment
specs/                upstream spec + verified overrides
```

## Step-by-step usage

### 1. Install

macOS/Linux (Homebrew):

```bash
brew install rioliu/tap/zentao-cli-go   # prebuilt binary
zentao version                          # -> 0.4.0
```

Windows (zip from GitHub releases):

```powershell
# PowerShell, amd64 example - pick the asset matching your architecture
# (asset names embed the version; grab the current URL from the releases page)
Invoke-WebRequest https://github.com/rioliu/zentao-cli-go/releases/download/v0.4.0/zentao-cli-go_v0.4.0_windows_amd64.zip -OutFile zentao.zip
Expand-Archive zentao.zip -DestinationPath $env:LOCALAPPDATA\Programs\zentao
# add that directory to your PATH, then:
zentao version
```

Or from source: `make build` gives you `bin/zentao`.

### 2. Login

One command authenticates, saves the target as a profile (`account@server`)
and warms the session cache - afterwards, commands need no credentials:

```bash
# password via stdin (recommended for scripts and agents)
zentao login -s http://zentao.corp/zentao -u admin --password-stdin

# or typed on the command line (visible in shell history)
zentao login -s http://zentao.corp/zentao -u admin -p 'password'

# token auth (CI-friendly): verified against the server, no password involved
zentao login -s http://zentao.corp/zentao -u admin --token "$TOKEN"

# HTTPS with a self-signed certificate
zentao login -s https://zentao.corp/zentao -u admin --password-stdin --insecure
```

`login` always verifies credentials **fresh** - a cached session never masks a
wrong password. Useful options: `--as prod` saves a short alias,
`--save-password` stores the password (0600) so expired sessions can renew
without prompting, and `--insecure` accepts self-signed/unknown TLS
certificates (remembered in the profile, so later commands and logins need
no flag).

**Token auth.** `--token TOKEN` (or the `ZENTAO_TOKEN` env var) replaces the
password with a REST API token: it is verified against the server, then stored
in the session cache (0600), and `ZENTAO_TOKEN` outranks the cache on every
run. Get a token with `zentao token` (see §9). Two limits: a token cannot be
renewed without a password source, and the classic web realm (comments) still
needs account+password - token-only setups get an explicit error there.

### 3. Create: story > task > bug

The development loop in Zentao terms: a **story** captures the requirement,
**tasks** are the development work under it, **bugs** are what testing finds.
Story/bug creation needs a product ID - discover it with `zentao product list`
(`--json` for scripts), or `zentao product get <id>` for the full object.

```bash
# Story: the requirement
zentao story create --product 1 --title 'Fix login timeout' \
  --spec '<p>Users are logged out after 5 minutes...</p>' \
  --verify '<p>Session survives 30 minutes of activity</p>' --reviewer admin

# Child story: --parent attaches it to a parent story (subtask breakdown)
zentao story create --product 1 --title 'Fix login timeout details' \
  --parent 14 --reviewer admin

# Task: the work, linked to the story (tasks live under an execution/sprint)
zentao task create --execution 2 --name 'Rework session handling' \
  --story 14 --assigned-to dev1 --estimate 8

# Subtask: --parent attaches a task under a parent task
zentao task create --execution 2 --name 'Write session tests' --parent 55

# Bug: what testing found (filed under the sprint; the project is resolved
# from the execution automatically and verified by read-back)
zentao bug create --product 1 --execution 2 --title 'Session dies on page refresh' \
  --severity 3 --type codeerror --steps '<p>1. login 2. refresh 3. logged out</p>'
```

Content is **HTML** (Zentao open source renders HTML only); use the
`--spec-file`/`--steps-file`/`--content-file` forms for large payloads (`-`
reads stdin). `story get` / `task get` / `bug get` print the full object JSON.

List your work any time (default scope is `--mine`; `--json` for raw objects):

```bash
zentao bug list                  # my open bugs
zentao task list --execution 2   # everything in the sprint
zentao story list --product 1 --json | jq '.[].title'
```

### 4. Comment as you work

```bash
zentao comment add story 14 --content '<p>MR: !11 merged</p>'
zentao comment add task 5 --content '<p>blocked on API keys</p>'
zentao comment add bug 12 --content-file note.html
zentao comment list story 14     # JSON: [{"id": N, "action": "commented", "comment": "<html>"}]
```

Works for any object type: `story`, `task`, `bug`, `epic`, `requirement`,
`testcase`, `execution`, `project`, ...

### 5. Update status

```bash
# Story: reviewing -> active -> closed
zentao story activate 14 --comment '<p>starting work</p>'
zentao story close 14 --reason done --comment '<p>shipped</p>'

# Task: wait -> doing -> done -> closed
zentao task start 5 --consumed 1 --left 4
zentao task finish 5 --consumed 2
zentao task close 5 --comment '<p>merged</p>'

# Bug: active -> resolved -> closed (confirm/activate reopen)
zentao bug resolve 12 --resolution fixed --comment '<p>fixed in !12</p>'
zentao bug close 12 --comment '<p>verified</p>'
```

Fields can be updated at any point (`zentao story update 14 --spec '...'`,
`zentao task update 5 --assigned-to dev2`, `zentao bug update 12 --severity 4`).
`bug create`/`bug update` take `--execution`/`--project` for iteration
placement - the server never derives project from execution, so the CLI
resolves the project from the execution, sends both and verifies the save
by read-back.
Notes passed with `--comment` land in the object's action stream alongside the
status change.

### 6. Plan: projects, sprints, links and dashboards

Projects hold products and stories; sprints (executions) are created under a
project. The REST API creates neither the default sprint nor any story links,
and a project created WITHOUT `--product` makes the server invent a new
product named after it - the CLI refuses that.

```bash
# Projects - the product binding is mandatory
zentao project create --name 'Apollo' --product 3 \
  --model scrum --begin 2026-10-10 --end 2027-01-09 --acl open
zentao project list                 # #id  name  type  status
zentao project get 11

# Story membership. The server silently skips stories in draft/reviewing/
# closed status and answers success anyway - link-story warns per story and
# verifies the result by reading the list back (nonzero exit if incomplete).
zentao project link-story 11 --stories 36,41
zentao story list --project 11
zentao project unlink-story 11 --story 36

# Sprint under a project (--product recommended: a product-less sprint
# cannot link stories)
zentao execution create --project 11 --name 'S1-1010' \
  --begin 2026-10-10 --end 2026-11-01 --product 3

# Related stories (关联需求): maintains BOTH the linkStories field and the
# relation rows the view tab reads - either alone is half a link
zentao story link 36 --with 41,52
zentao story unlink 36 --with 41

# Moving a task repairs two verified server bugs on the way
# (the move zeroes task.story; task.project goes stale)
zentao task move 5 --execution 13
zentao task delete 5

# Dashboards read precomputed metric records; installs without a scheduler
# never refresh them - recompute after bulk story/task changes
zentao metric update-dashboard
zentao metric update-lib           # warns about partial server-side errors
```

### 7. Test: builds, test cases and test runs

The test module's creation loop: a **build** (提测构建) is what a **testtask**
(测试单 / test run) executes against, and **testcases** (用例) are the cases it
runs. Steps and expects pair 1:1 by position.

```bash
# The build under test (a testtask without a build is rejected server-side)
zentao build create --product 3 --name 'v1.2-rc1' --system 1 --builder dev1
zentao build list --execution 13        # builds have no --mine scope

# Cases with paired steps/expects (file forms: one step per line)
zentao testcase create --product 3 --title 'AIR-ED-01 trigger happy path' \
  --type feature --story 41 --pri 1 \
  --step 'log in as editor' --expect 'dashboard loads' \
  --step 'trigger AI review' --expect 'task row appears'
zentao testcase update 12 --title 'AIR-ED-01 happy path' --pri 2
zentao testcase get 12
zentao testcase list --product 3

# The test run
zentao testtask create --product 3 --name 'M1 regression' --build 5 \
  --begin 2026-11-24 --end 2026-12-05 --type system --owner qa1
zentao testtask get 2
zentao testtask list --product 3

# The result-reporting loop (agentic e2e pipelines): link cases into the run,
# then record and verify results. Results are a WEB-realm action like
# comment add - a REST token alone is not enough.
zentao testtask link-cases 2 --cases 12,13    # idempotent (skips linked)
zentao testtask runs 2 --json                 # case, result, date, note, title
zentao testtask run-result 2 12 --result fail --note '<p>expected X, got Y</p>'
zentao testtask run-result 2 13 --result pass --attach shot.png
# batch: one round-trip (pass-with-note entries go individually, see quirks)
zentao testtask run-results 2 --file results.json
```

Server quirks (specs/overrides.yaml): productID travels in the query for
`testcase`/`testtask` creates but in the BODY for `build create`; `--system`
and `--status` are server-required although the spec marks them optional;
`build get` is unusable (server-side permission bug) - use `build list`.
Result recording quirks: the runCase route derives the case result from step
rows (so `--result n/a` rides the batch route which stores results verbatim),
the batch route drops notes on pass results (pass-with-note entries are sent
per case), re-linking a case resets its run state (link-cases is idempotent
client-side), and the runs page is denied for project-less testtasks (the
CLI falls back to the group view automatically). Case updates carrying
`--title`/`--precondition` wipe the step set server-side - the CLI
re-submits the current steps automatically.

### 8. Work with multiple Zentao instances

Profiles mirror the official zentao-cli semantics: the canonical key is
**`account@server`**, the *current* profile is the one switched to most
recently, and an optional short alias works anywhere a key is expected.

```bash
zentao profile add --server http://zentao.corp --account admin --as prod --save-password
zentao profile add --server http://localhost:8088 --account admin --as lab --save-password

zentao profile                 # list, current marked with *
zentao profile lab             # switch (or: zentao profile use lab)

zentao comment add story 14 --content '<p>hi</p>'     # runs against lab
zentao --profile prod comment list story 14           # one-off against prod
zentao profile remove lab                             # delete a profile
```

Target selection (highest wins): `--profile` flag > `ZENTAO_PROFILE` env >
`ZENTAO_URL`/`ZENTAO_ACCOUNT` env > current profile. Passwords:
`ZENTAO_PASSWORD` env wins over a profile's saved password. Tokens:
`ZENTAO_TOKEN` env wins over the session cache; profiles never store tokens
(adopted tokens live in the session cache). Profiles share
the session cache: entries are keyed `server|account`, so two profiles on the
same account reuse the same sessions, and adding the same `account@server`
twice updates one entry (alias and saved password are preserved).

### 9. Install the skill for a coding agent (optional)

```bash
zentao add-skill pi        # Pi         (~/.pi/agent/skills)
zentao add-skill claude    # Claude Code (~/.claude/skills)
zentao add-skill agents    # portable    (~/.agents/skills)
zentao add-skill --dir X   # any custom skills directory
```

The skill is a portable `SKILL.md` (agentskills.io spec). Restart the agent
after installing.

### 10. Manage sessions

```bash
zentao login               # verify the current target, re-auth on demand
zentao token               # print an authorized REST API token
                           # CI: TOKEN=$(zentao token)
zentao token --fresh       # mint a new token (needs a password source)
zentao logout              # drop cached sessions (the server session then
                           # expires on its own - it is not revocable via API)
```

## Command reference

| Command | Purpose |
|---|---|
| `zentao login [-s URL -u ACCOUNT [-p PASS \| --password-stdin \| --token TOKEN]] [--as A] [--save-password] [--insecure]` | authenticate, save profile, warm sessions |
| `zentao token [--fresh]` | print an authorized REST API token (for CI) |
| `zentao logout` | drop cached sessions |
| `zentao comment add <module> <id> --content HTML \| --content-file F` | add a comment (F = `-` reads stdin) |
| `zentao comment list <module> <id>` | list comment text as JSON (real comments + finish/close remarks) |
| `zentao story create \| update \| get \| list \| link \| unlink \| activate \| change \| close` | story lifecycle (link/unlink keeps field + relation rows in sync) |
| `zentao task create \| update \| get \| list \| move \| delete \| start \| finish \| close \| activate` | task lifecycle (`move` repairs the story-zeroing/stale-project server bugs) |
| `zentao bug create \| update \| get \| list \| resolve \| confirm \| close \| activate` | bug lifecycle |
| `zentao testcase create --product N --title T [options]` \| `update <id> [options]` \| `get <id> [--json]` \| `list` | test cases (steps/expects pair 1:1; `--step`/`--expect` repeatable, `--steps-file`/`--expects-file` one per line; `get` prints the JSON object with structured steps; updates keep the step set intact) |
| `zentao testtask create --product N --name T --build N --begin D --end D [options]` \| `get <id>` \| `list` | test runs (测试单; `--status` required by the server, defaults to `wait`) |
| `zentao testtask link-cases <id> --cases 1,2,3` \| `runs <id> [--json]` \| `run-result <id> <caseID> --result pass\|fail\|block\|n/a` \| `run-results <id> --file F` | run case linking and result recording (web realm; `--note`/`--note-file` evidence, `--attach` files) |
| `zentao build create --product N --name T --system N [options]` \| `list --execution N \| --project N` | builds (提测构建) a testtask runs against (`--system` = 所属应用 id) |
| `zentao product list [--page N] [--json]` \| `zentao product get <id>` | discover product IDs for `--product` on story/bug create |
| `zentao project create --name N --product 3[,4] [options]` \| `zentao project get <id>` \| `zentao project list [--page N] [--json]` | projects (product binding mandatory - prevents the server's auto-product path) |
| `zentao project link-story <id> --stories 36[,41]` \| `zentao project unlink-story <id> --story 36` | project story membership, verified by read-back |
| `zentao execution create --project N --name T --begin D --end D [--product 3]` | create a sprint under a project (no default sprint/story links via API) |
| `zentao metric update-dashboard \| update-lib` | recompute dashboard metrics (needs metric privilege; no scheduler on target installs) |
| `zentao <module> list [--mine \| --product N \| --execution N \| --project N] [--json]` | list objects in a scope (default: my work) |
| `zentao profile [list \| add \| use \| remove]` | manage/switch connection profiles |
| `zentao --profile <key\|alias> <command>` | run one command against a specific profile |
| `zentao add-skill [pi \| claude \| agents \| --dir X]` | install the bundled agent skill |
| `zentao version` | print version |

Exit codes: **0** success, **1** runtime/auth failure, **2** usage error.

## Session lifecycle

Both credentials (REST `Token`, web `zentaosid`) are server-side PHP sessions.
Their expiry is unknowable to the client, so the CLI follows **reuse until
proven dead, renew lazily**:

1. Sessions are cached in `~/.config/zentao-cli-go/sessions.json` (0600) and
   reused across invocations - a warm start performs zero logins
2. A call that fails with the expiry signature (REST: `302` empty body; web:
   login-timeout response) triggers a **transparent re-login and one retry**
   with the fresh session, which is then cached
3. Renewal needs a credential source (`ZENTAO_PASSWORD`, or a fresh token via
   `ZENTAO_TOKEN` / `zentao login --token`); without one the error says so
   explicitly instead of failing mysteriously

Controls: `ZENTAO_NO_CACHE=1` disables caching; `ZENTAO_SESSION_CACHE=<path>`
overrides the file location. v0 currently authenticates from
`ZENTAO_URL`/`ZENTAO_ACCOUNT`/`ZENTAO_PASSWORD` (or `ZENTAO_TOKEN`) env on
every run when no cache is warm - the cache simply removes those logins.

## Test environment

```bash
ADMIN_PASSWORD=... make testenv-up    # Zentao 22.4 in podman, ~20s, wizard automated
export ZENTAO_TEST_URL=http://localhost:8088 ZENTAO_TEST_ACCOUNT=admin ZENTAO_TEST_PASSWORD=...
make regression                       # the full gate
make testenv-down
```

Image pin: `hub.zentao.net/app/zentao:22.4-20260729` (official mirror of
`easysoft/zentao`; Docker Hub is unreachable from some networks). For the
version matrix, run `make testenv-up` with `IMAGE=...` for each pinned
version and compare failures.

## Regression suite

`make regression` is the gate for every change. Three rings, each catching a
different class of breakage:

| Ring | Command | Scope | Catches |
|------|---------|-------|---------|
| 1. Unit | `make test-unit` | `internal/...`, no server, <1s | protocol helpers (param order, URL building, response classification, credential redaction, realm separation) |
| 2. Contract | `make test-contract` | against testenv | server behavior drift: what the spec claims vs what the server does, known bugs/quirks, error-path behavior |
| 3. E2E | `make test-e2e` | compiled binary as subprocess | user-visible contract: command syntax, output formats, exit codes (0 ok / 1 runtime / 2 usage) |

Rules of the suite:

- Contract tests assert **observed** server behavior, including bugs. When a
  server upgrade flips one, the failing test name *is* the drift report.
- `TestSpecClaim_*` pins what the upstream spec says,
  `TestServerReality_*` pins what the server does - never let the two
  silently converge without updating `specs/overrides.yaml`.
- Error paths are pinned too (bad credentials, missing objects, PHP fatals,
  silent server quirks) - silent success is the failure mode this project
  exists to eliminate.

## Verified server quirks (22.4)

See `specs/overrides.yaml` for the full list. Highlights:

- `productID` placement on create differs **per module** (stories/bugs need
  it in the query string, epics/requirements/productplans accept the body),
  contradicting the upstream spec in both directions
- `productID` in both places: the body value silently shadows the query value
- `GET /epics?productID=N` returns an empty body (server bug)
- epic create returns no `id`; story create does
- comments have no REST endpoint at all - they live in the classic action
  module behind web-session auth and a mandatory `Referer` header

## Roadmap

- [x] v0: `comment` subcommand + contract suite + testenv automation
- [ ] M1: generator from spec + overrides -> typed client (238 operations)
- [ ] M2: `ls/get/create/update/delete/do` parity with official CLI syntax
- [ ] M3: `--spec-file`/stdin everywhere (no shell-escaping limits)
- [ ] M4: MCP server (modelcontextprotocol/go-sdk), drop-in for the AI skill
- [ ] M5: version matrix in CI (22.4 / 22.5 / 22.6, then biz/max/ipd)

## License

MITNC-1.0 (MIT + NO CLAUDE) - see [LICENSE](LICENSE).
