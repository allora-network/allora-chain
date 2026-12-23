# AGENTS.md

Short, high-signal guidance for working in the `allora-chain` repo. Keep context small and only load extra docs when needed.

## Quick Rules (Apply To Most Changes)
- Worktree/branch names: descriptive, problem-named; never random word-pairs.
- Determinism: no `time.Now()`/`rand`, no map-order dependence, no floats in consensus; use `alloraMath.Dec`/`sdk.Int`/`sdk.Dec` and stable iteration.
- State access: keepers are the only state access point; no IO, goroutines, or non-determinism inside keepers.
- Validation: `ValidateBasic` + keeper stateful checks; use `sdkerrors/errorsmod` for typed errors.
- Events: emit events for all state transitions with consistent type/attribute keys.
- Event audit: a new event needs a rule in `test/integration/event_audit_test.go` or `test/integration/event_payload_audit_test.go`, or a `notAuditedEvents` entry with a reason in `test/integration/event_audit_completeness_test.go`; `TestEveryRegisteredEventIsAuditedOrExempt` enforces this. Changing an existing event also means updating its rule; that test does not catch it.
- Protos: never change field numbers; add new optional fields; use `Request/Response` for list queries; new versions for breaking changes.
- State layout: define keys/prefixes in `types/keys.go`; keep prefix types stable; add indexes for query-heavy data.
- Params/genesis: validate every param change + authority checks; genesis is deterministic with round-trip tests.
- Comments: self-contained; no issue/task IDs, PR/review links, or report names — describe the behavior, not the ticket. Applies to comments you copy or move during merges/rebases too. See `Code comments` below.
- PR comments/replies: written for a public reader — never reference private context (chat labels, local issue numbers, unpublished commits); when referring to another PR comment, review, issue, or piece of code, include a public, resolvable link at least once in the message.

## Go Conventions
- Lint/tests: Set `GOTOOLCHAIN` from `go.mod`'s `toolchain` directive, never a hard-coded version.
- Always `gofmt`/`goimports`; `make lint` must always pass clean after producing complete code. Avoid using `nolint` statements if possible, but if you need to use it, add a comment on the reason why.
- Prefer table-driven unit tests and explicit dependency injection for easy mocking.
- Use `sdk.Context.Logger()` for chain logs; avoid noisy logs in consensus paths.
- Only apply Allora Go Service patterns (brynbellomy errors, sqlc, viper, Gin, zerolog) if editing non-chain services.

## Changes That Require Extra Steps
- Proto/state layout changes: add module migration + tests; bump `ConsensusVersion` and wire upgrades if needed.
- New module/store keys: update app wiring for store upgrades.
- Generated files (`*.pb.go`, `*.pulsar.go`): never edit by hand; run codegen. Never invoke `buf generate`/`protoc-gen-*` directly — local plugin versions drift from what's pinned and produce spurious diffs across unrelated files. Regenerate with `make proto-gen` (or `proto-all` for format+lint+gen) from the module directory (`x/emissions`, `x/mint`, `x/scheduler` each have their own `Makefile` with identical targets). This runs inside Docker (`ghcr.io/cosmos/proto-builder`, pinned version) via `scripts/protocgen.sh`, which also preserves hand-written `codec.go` files under `api/<module>/v*/` and cleans up its own scratch directories — a manual `buf` invocation does none of that. If Docker isn't running, stop and tell the user rather than falling back to local binaries.
- See `CONTRIBUTING.md` for more details on migrations, protos, upgrades, and complex changes.

## Minimal Context Strategy
Start in the module you touch: `x/<module>/keeper`, `x/<module>/types`, `x/<module>/module`.
Read extra references only when needed:
- Protos/state/migrations/upgrades: `.agents/skills/allora-chain-style-guide/references/{protos,state,migrations,upgrades}.md`
- Determinism/events/errors/params/genesis: `.agents/skills/allora-chain-style-guide/references/{determinism,events_and_errors,params,genesis}.md`
- Tests/integration/fuzzer: `.agents/skills/allora-chain-style-guide/references/{tests,integration_tests,fuzzer}.md`
- Go services (only if relevant): `.agents/skills/allora-go-style-guide/references/*.md`

## Repo Layout (Short)
- `app/`: app wiring, keepers, upgrades
- `cmd/`: binaries
- `x/`: modules (keeper, types, module, migrations, testutil)
- `test/`, `testutil/`: integration + helpers

## Git Commit Policy
**All commits MUST be signed.** This repository requires verified (signed) commits. Before making any commit:
1. **Verify the signing key is available**: Run `ssh-add -l` and confirm the configured signing key is listed. If the agent has no identities or the key is missing, **stop immediately** and tell the user to load the key (e.g. `ssh-add ~/.ssh/id_ed25519` but this may vary) before proceeding. Do NOT bypass signing.
2. **Never disable signing**: Do not use `-c commit.gpgsign=false`, `--no-gpg-sign`, or any other mechanism to skip commit signing. Unsigned commits will show as "Unverified" on GitHub and are not acceptable.
3. **If signing fails or hangs**: Do not retry with signing disabled. Stop and inform the user that the SSH signing key is unavailable and needs to be loaded into the agent.
4. **Verify after committing**: After each commit, run `git log -1 --format='%G?'` to confirm the commit was signed. A result of `G` means good signature. If the signature is missing or bad, stop and inform the user before pushing.
5. **Never use `--no-verify`**: Do not skip pre-commit hooks unless the user explicitly asks for it.
6. Allow changes in agentic files (e.g. `AGENTS.md`) in PRs to improve operational performance and knowledge.

### Pre-flight Check
Before the first commit in any session, run these checks. If any fail, **stop and inform the user** before doing any work — but ask whether they still want you to proceed with non-committing tasks (e.g. code changes, exploration, reviews) while they resolve the issue.

### Git Remote Protocol
**Never change the git remote URL.** The remote must stay as it is unless otherwise requested. Do not switch HTTPS/SSH, do not run `git remote set-url`, and do not run `gh auth setup-git`, unless explicitly stated, requested and only execute if approved by the user.

### Commit Message Suggestions
When you finish a fix that is complete and self-contained (ready to commit as-is), propose a one-line commit message as a suggestion for the user. Match the repo style (e.g. `fix(emissions): ...`). This is a suggestion only: do not commit unless the user explicitly asks.

## AUTOCLI
Do not use FlagOptions on params unless really necessary. Follow existing style.

## REPORTS LOCATION
Produce requested reports under a `.reports/` folder by default, unless otherwise specified. Do not commit them.

## Code comments
Code comments must be self-contained: they explain the code to a future reader who has only the repository. Do not reference anything that lives outside the code and will go stale — issue/task IDs (e.g. `MIG-03`, `ENGN-8600`), PR or code-review links, report filenames, "see discussion", or agent-conversation context.

This applies to comments you **copy, move, or inherit** as well — e.g. while resolving merge/rebase conflicts or refactoring. If you touch a comment that names a ticket or link, rewrite it to describe the behavior; do not carry the stale reference forward just because it was already there.

- Bad:  `// guards against MIG-01: a second run silently zeroes the value`
- Good: `// guards against silent value loss on a second run: the old scalar field was reserved`

Refer to other code by its symbol (function/type name) — that lives in the repo and stays meaningful — rather than by ticket or PR.

Comments describe the code that **stays**, never the code that was removed. When a concept is dropped (a sentinel value, a fallback, a resolution step), delete every mention of it — do not write "X is not a sentinel" or "no value means default"; naming a dead concept keeps it alive for the reader. Do not contrast with other fields, files, or versions ("this matches Y", "unlike genesis") unless the contrast is required to understand the code. Keep comments short; when in doubt, delete — a missing comment is cheaper than a confusing one.

## Dependencies & Runbooks

Cross-service upstream and downstream dependencies for this repository are tracked in the separate [`allora-network/service-dependency-runbooks`](https://github.com/allora-network/service-dependency-runbooks) repository ([`allora-chain.md`](https://github.com/allora-network/service-dependency-runbooks/blob/master/allora-chain.md)).

- Before changing any public API, schema, event, proto, auth, secret, config, or deployment contract, read [`allora-chain.md`](https://github.com/allora-network/service-dependency-runbooks/blob/master/allora-chain.md) and this repository's upgrade/operational docs (`test/integration/*_upgrade_rehearsal.md` and `CONTRIBUTING.md`).
- If a change adds, removes, or alters an upstream/downstream dependency or cross-service contract, you **must** update `allora-network/service-dependency-runbooks` in the same piece of work.
- If a change alters how this service is deployed, operated, migrated, or recovered, you **must** update this repository's upgrade/operational docs (`test/integration/*_upgrade_rehearsal.md` and `CONTRIBUTING.md`) in the same PR.
