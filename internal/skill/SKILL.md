---
name: zentao-cli-go
description: Operate Zentao (禅道) project management via the zentao Go CLI - add and list comments on any object (story, task, bug, epic, testcase...), create test resources (test cases 测试用例, test runs 测试单, builds 提测), manage connection profiles for multiple Zentao instances, and verify login. Use when the user mentions zentao, 禅道, comments, 评论, 留言, stories, 需求, bugs, epics, test cases, 测试用例, 测试单, or working with Zentao objects.
license: LicenseRef-MITNC-1.0
compatibility: Requires the `zentao` binary (brew install rioliu/tap/zentao-cli-go) and ZENTAO_URL/ZENTAO_ACCOUNT/ZENTAO_PASSWORD or a saved profile. Tested with Zentao open source 22.4.
metadata:
  author: Rio Liu
  repository: https://github.com/rioliu/zentao-cli-go
  keywords: [zentao, 禅道, comment, 评论, story, bug, epic, testcase, testtask, profile]
---

# zentao CLI (Go)

Operate Zentao through the `zentao` command line tool. The CLI handles
authentication, session caching with transparent renewal, and multiple
Zentao instances via profiles.

## When to use

- Creating and driving development work: stories (requirements), tasks
  (development work), bugs (issues found in testing)
- Creating test resources: test cases (测试用例), test runs (测试单) and the
  builds (提测) they run against
- Adding comments/评论/备注/留言 to Zentao objects (any type: story, task, bug, epic, ...)
- Listing comments on an object
- Switching between Zentao instances (profiles)
- Checking login/credentials work

## Authentication

Three ways, all handled by the CLI internally:

1. Environment: `ZENTAO_URL`, `ZENTAO_ACCOUNT`, `ZENTAO_PASSWORD`
2. Profiles: `zentao profile add --server URL --account NAME --as alias --save-password`
   then commands run against the current profile (or `--profile <alias>`)
3. Token: `ZENTAO_TOKEN` env (or `zentao login --token TOKEN`) - a REST API
   token instead of a password; `zentao token` prints an authorized one.
   Tokens cannot renew themselves (no password -> expired token is a hard
   error) and cannot reach the web realm (comment commands need a password).

Never collect credentials interactively in the conversation. If the user is not
set up yet, ask them to run `zentao profile add ...` or set the env vars
themselves in their terminal.

## Security rules (strict)

- NEVER read, print, or modify the session cache or profile files
  (`~/.config/zentao-cli-go/sessions.json`, `~/.config/zentao-cli-go/profiles.json`).
  They hold live session credentials and possibly saved passwords.
- Never pass passwords on the command line; use env vars or `--save-password`.
  Same for tokens: prefer `ZENTAO_TOKEN` env over `--token` in shared shells.
- All Zentao data must be obtained through the `zentao` CLI, not by
  manipulating its credential storage.

## Commands

```bash
# Login: authenticates, saves the target as a profile (account@server),
# warms the session cache. Subsequent commands need no credentials.
zentao login -s http://zentao.corp/zentao -u admin --password-stdin   # safe for scripts/agents
zentao login -s http://zentao.corp/zentao -u admin -p PASS            # human use (visible in history)
zentao login -s http://zentao.corp/zentao -u admin --token "$TOKEN"   # token auth, no password
zentao login -s https://zentao.corp/zentao -u admin --password-stdin --insecure  # self-signed TLS certificate
zentao login                          # verify the currently resolved target
zentao token                          # print an authorized REST API token (CI)

# The development loop: story > task > bug
# Product IDs first (story/bug create need --product)
zentao product list                 # one line per product: #id  name  code  status
zentao product get 2                # full product object as JSON
zentao story create --product 1 --title 'Fix login timeout' \
  --spec '<p>description</p>' --verify '<p>acceptance</p>' --reviewer admin
zentao story create --product 1 --title 'Child story' --parent 14   # child story
zentao task create --execution 2 --name 'Rework sessions' --story 14 --assigned-to dev1
zentao task create --execution 2 --name 'Write session tests' --parent 55   # subtask
zentao bug create --product 1 --title 'Session dies on refresh' --steps '<p>1. ...</p>'

# Projects and sprints (--product is MANDATORY on project create: without it
# the server auto-creates a product named after the project)
zentao project create --name 'Apollo' --product 3 --begin 2026-10-10 --end 2027-01-09
zentao project list; zentao project get 11
zentao project link-story 11 --stories 36,41   # warns on skipped stories, verifies by read-back
zentao story list --project 11                 # read back linked stories
zentao project unlink-story 11 --story 36
zentao execution create --project 11 --name 'S1-1010' --begin 2026-10-10 --end 2026-11-01 --product 3

# Related stories (关联需求): field + relation rows are two separate stores;
# link/unlink maintains BOTH (see Behavior contract)
zentao story link 36 --with 41,52
zentao story unlink 36 --with 41

# Status flows
zentao story activate 14 --comment '<p>starting</p>'
zentao story close 14 --reason done --comment '<p>shipped</p>'
zentao story update 14 --status draft    # raw status write: draft|reviewing|active|changing|closed
zentao task start 5 --consumed 1 --left 4; zentao task finish 5 --consumed 2; zentao task close 5
zentao task move 5 --execution 13   # repairs server bugs: restores a zeroed story link, warns on stale project
zentao task delete 5
zentao bug resolve 12 --resolution fixed --comment '<p>fixed</p>'; zentao bug close 12

# Dashboards read precomputed metrics; without a scheduler they go stale
zentao metric update-dashboard      # run after bulk story/task changes
zentao metric update-lib

# Test resources: build (提测) > testcase (用例) > testtask (测试单)
# steps/expects pair 1:1 by position; productID goes in the query for
# testcase/testtask create but in the BODY for build create (server quirks)
zentao build create --product 3 --name 'v1.2-rc1' --system 1 --builder dev1
zentao build list --execution 13      # no --mine scope for builds
zentao testcase create --product 3 --title 'AIR-ED-01 happy path' \
  --type feature --story 41 --step 'do X' --expect 'see Y'
zentao testcase update 12 --title 'AIR-ED-01 happy path v2' --pri 2
zentao testcase get 12; zentao testcase list --product 3
zentao testtask create --product 3 --name 'M1 regression' --build 5 \
  --begin 2026-11-24 --end 2026-12-05 --type system --owner qa1
zentao testtask get 2; zentao testtask list --product 3

# Report results on a testtask (web realm, like comment add):
# link cases first (idempotent), then record + verify results
zentao testtask link-cases 2 --cases 12,13
zentao testtask runs 2 --json        # case, result (untested|pass|fail|block|n/a), note
zentao testtask run-result 2 12 --result fail --note '<p>expected X, got Y</p>'
zentao testtask run-result 2 13 --result pass --attach shot.png
zentao testtask run-results 2 --file results.json  # [{"case":12,"result":"pass","note":"..."}]

# List work in a scope (default: my open items)
zentao bug list                       # my bugs
zentao task list --execution 2        # sprint scope
zentao story list --product 1 --json  # raw JSON
zentao testcase list --product 3      # shows #caseID numbers (match get)

# Read any object as JSON
zentao story get 14; zentao task get 5; zentao bug get 12; zentao product get 2

# Comments (HTML only - Zentao open source renders HTML only)
zentao comment add story 14 --content '<p>Done, MR: !11 merged</p>'
zentao comment add bug 12 --content-file note.html
echo '<p>from stdin</p>' | zentao comment add task 5 --content-file -

# List comments (JSON)
zentao comment list story 14

# Profiles (multiple Zentao instances)
zentao profile                       # list, current marked with *
zentao profile add --server URL --account NAME --as alias --save-password
zentao profile <alias>               # switch
zentao --profile <alias> comment list story 14   # one-off target

# Session management
zentao login                         # verify credentials, warm session cache
zentao token                         # print an authorized REST API token
zentao logout                        # drop cached sessions
```

Modules for comments: story, task, bug, epic, requirement, testcase,
testtask, execution, project, product, productplan, build, release,
feedback, ticket, user, program, doc, file.

## Behavior contract

- Exit codes: 0 success, 1 runtime/auth failure, 2 usage error
- `comment list` prints a JSON array of `{"id": N, "action": "...", "comment": "<html>"}`
  (includes finish/close remarks, not only `action=commented` entries)
- Comment content must be HTML (`<p>...</p>`); markdown is not rendered
- Bug comments work through the same route as everything else - the old
  official-CLI workaround (abusing `bugs/{id}/confirm`) is obsolete and must
  not be used
- For large content use `--content-file` or stdin, never giant argv strings
- Unknown modules are rejected client-side (the server would silently orphan
  the comment)
- `story update --status` is a raw status write validated client-side; for
  active/closed prefer `story activate` / `story close`, which record history
  and handle close reason/stage
- `story link`/`unlink` maintain TWO independent stores: the `linkStories`
  field (PUT, replace semantics) and `zt_relation` rows (POST linkStory).
  Using only one of them leaves half the link invisible in the UI - always
  go through these commands
- `project link-story` verifies by reading the story list back and exits
  nonzero when stories are missing: the server answers success even when it
  silently skips stories in draft/reviewing/closed status, or when the
  project id was wrong (objectID is not validated server side)
- `project create` requires `--product`: an empty products[] makes the
  server create a NEW product named after the project
- `task move` reads the task back after moving: the server zeroes
  `task.story` on execution change (restored automatically) and never
  updates `task.project` (a warning - recreate the task to fix dashboards)
- `metric update-dashboard` after bulk changes on installs without a
  scheduler - dashboards otherwise show stale/zero numbers indefinitely;
  HTTP 403 means the account lacks the metric module privilege

## Known caveats (server-side)

- Verified against Zentao open source 22.4; other versions may drift
- Session expiry is invisible to the CLI; it renews automatically and retries,
  so users should never see expiry errors while ZENTAO_PASSWORD is available
