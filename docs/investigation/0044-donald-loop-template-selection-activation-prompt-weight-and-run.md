---
id: INV-0044
title: "Donald Loop template selection, activation, prompt weight, and run measurement"
status: Open
author: Donald Gifford
created: 2026-12-30
---

<!-- markdownlint-disable-file MD025 MD041 -->

# INV-0044: Donald Loop template selection, activation, prompt weight, and run measurement

<!--toc:start-->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
- [Question](#question)
- [Hypothesis](#hypothesis)
- [Context](#context)
- [Approach](#approach)
- [Environment](#environment)
- [Findings](#findings)
  - [1. The reported command rendered the generic prompt (Verified)](#1-the-reported-command-rendered-the-generic-prompt-verified)
  - [2. Every unknown flag is swallowed the same way (Verified)](#2-every-unknown-flag-is-swallowed-the-same-way-verified)
  - [3. A collapsed paste is not dispatched on 2.1.355 (Verified)](#3-a-collapsed-paste-is-not-dispatched-on-21355-verified)
  - [4. A paste that is not dispatched can still run the setup script (Verified once)](#4-a-paste-that-is-not-dispatched-can-still-run-the-setup-script-verified-once)
  - [5. Multi-line arguments are substituted raw (Verified once)](#5-multi-line-arguments-are-substituted-raw-verified-once)
  - [6. The 1.2.1 prompt is the saved Go prompt restructured, with one change in behaviour (Verified)](#6-the-121-prompt-is-the-saved-go-prompt-restructured-with-one-change-in-behaviour-verified)
  - [7. The slow Go and TypeScript run tested neither fragment (Verified)](#7-the-slow-go-and-typescript-run-tested-neither-fragment-verified)
  - [8. A loop cannot pause (Verified by reading)](#8-a-loop-cannot-pause-verified-by-reading)
  - [9. Nothing records where a loop starts and ends (Verified)](#9-nothing-records-where-a-loop-starts-and-ends-verified)
  - [10. Existing events may already mark a loop's start (Not tested)](#10-existing-events-may-already-mark-a-loops-start-not-tested)
  - [11. Three of the review's defects reproduce on macOS, one only at a larger size (Verified)](#11-three-of-the-reviews-defects-reproduce-on-macos-one-only-at-a-larger-size-verified)
- [Conclusion](#conclusion)
- [Recommendation](#recommendation)
- [Open Questions](#open-questions)
  - [1. Where does the follow-up work get planned?](#1-where-does-the-follow-up-work-get-planned)
  - [2. Should bare --impl change before anything is measured?](#2-should-bare---impl-change-before-anything-is-measured)
  - [3. What happens to a second start in a session with an active loop?](#3-what-happens-to-a-second-start-in-a-session-with-an-active-loop)
  - [4. Should lifecycle events also go to the collector?](#4-should-lifecycle-events-also-go-to-the-collector)
  - [5. Where is the saved Go prompt kept as a test fixture?](#5-where-is-the-saved-go-prompt-kept-as-a-test-fixture)
- [References](#references)
<!-- markdownlint-restore -->
<!--toc:end-->

<!--docz:question:start-->
## Question

Issues #283 to #286 report that Donald Loop runs on docz IMPL plans got
slower and harder to start after `donald-loop` 1.2.x replaced the saved
prompts with templates. The plugin lives in `claude-skills`; the issues
are tracked here because the workflow is docz's.

1. **#283:** what did `/donald-loop --templates go,ts --impl 0036`
   render, and what else does the same parser accept without complaint?
2. **#284:** on Claude Code 2.1.355, which ways of entering the command
   reach the plugin and which arrive as plain text?
3. **#285:** does the 1.2.1 prompt ask for more work per task than the
   saved prompts it replaced?
4. **#286:** can one loop invocation be told apart in the data that
   exists today, and what is the least the plugin has to record so it
   can be?

<!--docz:question:end-->

<!--docz:hypothesis:start-->
## Hypothesis

- #283 is a parser defect as reported, and the catch-all that swallowed
  `--templates` swallows every other unknown flag too.
- #284 is the upstream collapsed-paste defect, which the plugin cannot
  fix, plus stale command names in the plugin's own text.
- #285's premise, that the templates made the prompt heavier, is partly
  wrong: the reported slow run did not load a language template at all.
- #286 cannot be answered from existing data, because nothing records
  where a loop starts and ends.

<!--docz:hypothesis:end-->

<!--docz:context:start-->
## Context

`donald-loop` 1.2.0 (2026-12-29) added `--template`, `--impl`, and
`--file`, and moved loop state to a file per session, following the
plugin's own INV-0015 in `claude-skills`. Within a day, two loops were
reported to run far longer than before, one Rust run close to four
hours, and a saved command was reported not to start a loop at all. The
four issues split that into a parser defect, a dispatch problem, a
prompt redesign, and a measurement gap. They depend on each other: #285
says to fix #283 first, and #286 says no comparison is valid until a run
can be attributed.

**Triggered by:** issues #283, #284, #285, #286

<!--docz:context:end-->

<!--docz:approach:start-->
## Approach

1. Read the plugin at `claude-skills` `84156db`: the setup script, the
   Stop hook, the approval hook, `templates/`, the skill, and the
   README. The installed 1.2.1 copy differs from it only in `CARD.md`.
2. Run the setup script in throwaway directories with the reported
   command and 22 variants, using the harness from #283. Record the exit
   status, whether a state file was written, and the rendered prompt.
3. Compare the rendered prompts with the saved Go prompt, by size and by
   what each asks the agent to do per task. Re-run the reproductions in
   the review of 1.2.1 (see References) on macOS.
4. Start one disposable Claude Code session in an empty Git repository
   and enter `--help` four ways: short name typed, namespaced name
   typed, the whole command pasted as five lines, and the command typed
   with five lines of arguments pasted after it. `--help` prints usage
   and starts no loop.
5. Read the settings this host sends telemetry with, and try to query
   the log store.

Nothing in `claude-skills` was changed and no loop was armed. The probe
session left no state file.

<!--docz:approach:end-->

<!--docz:environment:start-->
## Environment

| Component | Version / Value |
| --------- | --------------- |
| `donald-loop` | 1.2.1, `claude-skills` `main` at `84156db` |
| Claude Code CLI | 2.1.355, macOS (Darwin 27.3.0), one host |
| Terminal | Rex; paste sent as a bracketed paste, vim mode on |
| Other plugins enabled | `ralph-loop`, `docz-review` |
| Saved prompts compared | the Go fixture in the review of 1.2.1; the Go and Rust entries in `dotfiles/prompts/loops.md` (2026-03-25) |
| Review of 1.2.1 | "Donald Loop v1.2.1 review and v1.3.0 proposal", 2026-12-29, at `6d53de2`, tested on Linux |
| Upstream report | `anthropics/claude-code#85654`, open, read 2026-12-30 |
| Date | 2026-12-30 |

<!--docz:environment:end-->

<!--docz:findings:start-->
## Findings

Each finding is marked **Verified** (run or read here), **Reported**
(from an issue or upstream, not reproduced here), or **Not tested**.

### 1. The reported command rendered the generic prompt (Verified)

`--templates go,ts --impl 0036` exits 0 and writes state with
`template: generic` and `impl: IMPL-0036`. The prompt carries the
`### General` fragment, neither language fragment, and this section:

```text
## Additional instructions

--templates go,ts
```

The cause is as #283 says. The parser has a case for `--template` only,
and its final `*)` case appends every other token to the inline text.
With `--impl` present, inline text becomes extra instructions.

Fixing the flag alone is not enough: `--template go,ts` fails with
`Unknown template type: 'ts'`, because the shipped file is
`typescript.md`. That failure is loud and writes no state, which is the
right behaviour. `--template go,typescript --impl 0036` renders both
fragments, once each, in order.

### 2. Every unknown flag is swallowed the same way (Verified)

| Command | Exit | State written | What happened |
| --- | --- | --- | --- |
| `--impl 36 --dry-run` | 0 | yes | A real loop is armed; `--dry-run` becomes an instruction |
| `--impl 36 --max-iteration 5` | 0 | yes | The typo is an instruction; the limit stays 75 |
| `--template go,go --impl 36` | 0 | yes | The Go fragment renders twice |
| `--template go, --impl 36` | 0 | yes | Accepted; state records `template: go,` |
| `--template go,,typescript --impl 36` | 1 | no | `Invalid template type: ''` |
| `--template ../impl --impl 36` | 1 | no | Rejected by the name pattern |
| `--impl --template go` | 1 | no | `--impl` takes `--template` as its value, then fails |
| `--template --impl 36` | 1 | no | `--template` takes `--impl` as its value, then fails |
| `--file p.md --template go --impl 36` | 1 | no | Two prompt sources |
| `--file p.md --impl 36`, no `{{IMPL}}` in the file | 1 | no | Rejected |

The first two rows matter most. #283 proposes `--dry-run` as a
read-only check; on 1.2.1 typing it starts the loop it was meant to
preview. A misspelt limit is silently dropped. Both exit 0, so neither
the banner nor the exit status shows anything wrong.

Three smaller points:

- A failed setup leaves an existing state file alone. A successful one
  in the same session replaces an active loop with no warning.
- A project `types/ts.md` is found, so `--template go,ts` already works
  where a repository supplies that file. An alias must not shadow it.
- The plugin's 44 script cases pass at `84156db`. None uses
  `--templates`, an unknown flag, or a duplicate type.

### 3. A collapsed paste is not dispatched on 2.1.355 (Verified)

| Input | Composer showed | Dispatched |
| --- | --- | --- |
| `/donald-loop --help`, typed | the text | yes |
| `/donald-loop:donald-loop --help`, typed | the text | yes |
| Five lines beginning `/donald-loop --help`, pasted | `[Pasted text #1 +4 lines]` | **no** |
| `/donald-loop ` typed, then five lines pasted | `/donald-loop [Pasted text #2 +4 lines]` | yes |

This is upstream #85654, which is still open. Its reporter puts the
collapse at more than three lines or about 800 characters, and traces
it from 2.1.224; commenters reproduced it through 2.1.330. INV-0015
could not reproduce it on 2.1.355. It does reproduce here. The saved
prompts are single lines of about 1,200 characters, so they collapse on
length alone.

Both spellings work when typed. The slash menu on this host lists the
skill as `/donald-loop:donald-loop`, and `/donald-loop` is accepted as
well. That closes INV-0015's open finding 11 for this host: the
plugin's help and README (20 uses of the long name) are not wrong, only
longer than they need to be.

### 4. A paste that is not dispatched can still run the setup script (Verified once)

In the third row above, the model received the pasted text as a
message, recognised it, and ran the setup script itself with `--help`.
It dropped the four extra lines. The session had already run the skill
twice, so the model knew the script's path; a fresh session may not do
this. It is one observation, not a rate.

It matters because the two outcomes look alike. The banner prints
either way, but a model-built command is not the user's command:
arguments can be dropped or reworded, and nothing says so.

### 5. Multi-line arguments are substituted raw (Verified once)

In the fourth row the skill expanded to the setup script followed by
`--help` and four more lines. Run as written, the shell treats each
later line as a command of its own. The model noticed, joined the lines
with spaces, and said so. A multi-line inline prompt therefore depends
on the model repairing the command, and the approval hook asks for
permission when it sees a line break outside quotes. `--file` and
`--template` avoid both.

### 6. The 1.2.1 prompt is the saved Go prompt restructured, with one change in behaviour (Verified)

The review supplied the saved Go prompt that the templates replaced. It
is compared here with what 1.2.1 renders.

| Prompt | Words | Bytes |
| --- | --- | --- |
| Go prompt in `loops.md` (March, `ralph-loop`) | 187 | 1,225 |
| Saved Go prompt (the review's fixture) | 413 | 2,491 |
| `--impl` alone (generic) | 545 | 3,155 |
| The reported run (generic plus the flag text) | 550 | 3,202 |
| `--template go` | 582 | 3,438 |
| `--template rust` | 596 | 3,548 |
| `--template go,typescript` | 663 | 3,997 |

The Stop hook feeds the whole prompt back on every iteration. At about
800 tokens for the generic prompt and a limit of 75 iterations, that is
at most 60,000 tokens over a run. One dashboard view in #286 showed 539
API requests. The length of the prompt is not what makes a run long.

What each asks for:

| | Saved Go prompt | 1.2.1 `impl.md` plus `go.md` |
| --- | --- | --- |
| Plan | authoritative; do not explore | the same |
| Verify | once; `just lint` and `just fmt` per task | once; lint and format per task (`just` or `make`) |
| Agents | `go-architect` before new modules, `go-test`, `go-performance` at gates | the same, and `go-architect` before new packages too |
| Documentation | Go docs and technical docs per phase | the same, as its own commit |
| Commit | one per numbered task | the same |
| Needs a human | mark `deferred - human required`, continue | the same |
| **Hard blocker** | **stop and report** | **mark `deferred - blocked`, defer its dependents, continue** |
| Promise | when all phases are "done or deferred" | the same, after listing what was deferred |
| Re-entry | "start at the first unchecked task" | the same, with a paragraph saying the prompt comes back |

#285's list of differences is accurate. The per-task work is the same
in both. The one real change is the blocker rule, and it can lengthen a
run: 1.2.1 keeps going past a blocker where the saved prompt asks to
stop. Whether "stop" ever stopped anything is a separate matter,
because of finding 8.

The Rust fragment's verify command (`cargo build`, `clippy`, and
`nextest` over the whole workspace after each task) is word for word the
Rust prompt in `loops.md`. A Cargo-heavy run is not new with the
templates. No newer saved Rust prompt was supplied.

The saved prompt already runs on 1.2.1. With its two flags moved to
frontmatter and the plan number replaced by `{{IMPL}}`,
`--file implementation.md --impl 0036` renders it unchanged with a limit
of 75 and the promise `MVP COMPLETE`.

A comparison of wording predicts nothing about duration. Only the
measurement in recommendation 5 can.

### 7. The slow Go and TypeScript run tested neither fragment (Verified)

By finding 1 that run used the lightest prompt the plugin can render:
the shared body and three generic lines. Whatever made it slow was in
`impl.md`, in the plan, or outside the prompt. It says nothing for or
against the language fragments, and it cannot support a case for making
them opt-in. The review reaches the same result in its F6. `--impl`
alone already renders no language guidance, which is what #285 asks the
default to be. The difference between 1.2.1's
default and #285's is the wording of the shared body.

### 8. A loop cannot pause (Verified by reading)

The Stop hook ends a loop in four ways: the promise is the last thing
in a reply, the iteration limit is reached, the state file is gone, or
the hook cannot read its input. Otherwise it blocks the stop and feeds
the prompt back. There is no paused state. `impl.md` says so itself:
"Ending your turn does not pause this loop."

#285 asks for "report and pause safely" on a real ambiguity. On 1.2.1
the only honest options are the ones the template already uses (mark
the task deferred and go on) or running out the limit. The Codex port
has `status`, `resume`, and `cancel`, kept as a `paused` flag in its
state. The Claude Code Stop hook has no equivalent.

### 9. Nothing records where a loop starts and ends (Verified)

The state file's frontmatter holds `iteration`, `session_id`,
`max_iterations`, `completion_promise`, `impl`, `template`, `project`,
and `started_at`. It does not hold the plugin version, a digest of the
prompt, the starting commit, or an end. It is deleted when the loop
completes or reaches its limit. No state file from a finished loop
exists on this host, so the reported runs cannot be reconstructed from
state.

The scripts send no telemetry and write no log. The hook time in the
dashboard is for a Stop group that three plugins share.

### 10. Existing events may already mark a loop's start (Not tested)

The setup script runs through the Bash tool. This host exports tool
details, so the `tool_result` event for that call should carry the
command line. That line holds the script's path, which includes the
plugin's version directory (`.../donald-loop/1.2.1/scripts/...`), and
the arguments, which name the templates and the plan. If so, a query
for `setup-donald-loop.sh` in tool events returns one row per loop
start, with session, host, plugin version, and arguments, for runs that
have already happened. It would not give an end, an outcome, or an
iteration count.

This could not be checked. The log store's query API is not reachable
from this host without a Grafana login, which this investigation did
not have. The collector itself accepts data, and all five settings from
#286 are present in this host's Claude Code settings.

### 11. Three of the review's defects reproduce on macOS, one only at a larger size (Verified)

The review of 1.2.1 lists six findings, tested on Linux. F6 is #283. The
others were re-run here against `84156db`, which differs from the
reviewed commit only in `CARD.md`.

| Review finding | Result here |
| --- | --- |
| F1: `--max-iterations 08` | Reproduced. Bash rejects `08` as octal in the setup banner and in the Stop hook, the limit check is skipped, and the loop reached iteration 10 |
| F1: `max_iterations: 10 # maximum attempts` in a file | Reproduced. State gets `max_iterations: 0` and the banner says "unlimited" |
| F3: stale promise through the transcript fallback | Reproduced. An older reply's promise ended the loop after a new user turn and a tool-only reply |
| F4: a 140,000-byte prompt | **Not reproduced.** macOS allows about 1 MB of arguments, and the hook continued. At 1.2 MB `jq` fails with `Argument list too long`, the hook exits 126, and state is already at iteration 2 |
| F2: a fully deferred plan can emit the promise | By reading, yes. The saved Go prompt has the same condition ("done or deferred"), so this predates the templates |
| F5: "Only phase 3." conflicts with the body | By reading, yes. Extra text is appended; the body still says to work every phase |

F1 is the serious one. Both forms turn a limit the user set into no
limit, with exit status 0.

<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Inconclusive as a whole. Two of the four are settled, one is
reframed, and one is still open.

1. **#283, confirmed, and wider than reported.** The catch-all swallows
   any unknown flag. A `--dry-run` added without closing it would arm
   real loops on every older version.
2. **#284, confirmed as upstream.** A command pasted whole collapses and
   is not dispatched on 2.1.355. Typing the command and pasting the rest
   works, and so do both spellings. The plugin cannot recover a command
   it never received; it can only keep commands short and make a missed
   start obvious. Not tested: other hosts and terminals, the
   three-plugin combinations, and two sessions in one checkout.
3. **#285, premise partly refuted.** The reported slow run used the
   generic prompt. 1.2.1 asks for the same per-task work as the saved Go
   prompt and differs in one rule: it continues past a hard blocker
   where the saved prompt says to stop. Restoring the saved prompt as
   the default is a product choice, and it already works through
   `--file`. Nothing measured yet says the templates cost time. Stopping
   on a blocker needs a new mechanism in the Stop hook, not new wording.
4. **Beyond the four issues,** a limit written as `08`, or with a
   trailing comment in a prompt file, silently becomes no limit
   (finding 11). That is a safety defect for unattended runs.
5. **#286, open.** Past runs cannot be attributed from state. Existing
   tool events may give loop starts (finding 10), which needs one query
   to confirm. Ends, outcomes, and prompt identity need the plugin to
   record them.

<!--docz:conclusion:end-->

<!--docz:recommendation:start-->
## Recommendation

All code changes are in `claude-skills`. Nothing changes in docz or in
the Codex port.

**1. Fix the parser first, as `donald-loop` 1.2.2.**

- Reject any token that starts with `--` and is not a known option,
  before state is written. Add `--` to end option parsing, so literal
  prompt text can still begin with dashes.
- Accept `--templates` as the same option as `--template`.
- Resolve `ts` to `typescript` only when no `types/ts.md` exists in the
  project, user, or plugin directories.
- Drop duplicate types and reject an empty element, including a
  trailing comma. Write the canonical names to state.
- Refuse to replace an active loop in the same session without a flag
  that says so.
- Read every limit as decimal, so `08` is eight. Reject a value in a
  prompt file that is present and not a number, instead of treating it
  as absent.
- In the Stop hook: with no `last_assistant_message`, accept a promise
  only from the current turn; pass the prompt to `jq` from a file, and
  write the new iteration only after the reply is built.
- Tests: the exact command from #283, each row of finding 2, the alias
  with and without an override, and the rows of finding 11.

This is the only change that later work depends on. It is small, and it
should not wait for the template redesign.

**2. Add `--dry-run` only after 1.** It prints the resolved sources,
the plan, the options, and the prompt, and writes nothing.

**3. For #284, change the documentation and one check.**

- Use `/donald-loop` in the help, the errors, and the README, and say
  that the long form also works.
- Keep the README's advice: type the command, then paste or type short
  arguments; put long prompts in a file.
- In the skill, tell the model to run the setup script only when the
  skill was invoked, and to say plainly when a message looks like an
  undelivered `/donald-loop` command instead of running it (finding 4).
- Link upstream #85654 as the limit the plugin cannot fix.

**4. Record the loop's lifecycle before changing the templates.**

- Add to the state file: a loop ID, the plugin version, a SHA-256 of
  the rendered prompt, and the starting commit.
- Append one JSON line per event (start, iteration, limit, completion,
  failure) to a log beside the state, and keep it after the state file
  is removed. No prompt text, only the digest.
- Make this local and always on. Sending the same events to the
  collector is a later, opt-in step.
- First, run finding 10's query. If it works, it gives a baseline for
  runs that predate any of this.

**5. Then decide #285 on measurements.** With 1 and 4 in place, run the
comparison #286 describes: one plan, one base commit, fresh checkouts,
the saved prompt through `--file` against the generic and the Go
renderings. Change the shared body only if that shows a difference.
The review proposes more than #285 does: bare `--impl` loads the user's
own `implementation.md`, `--prompt NAME` picks another, and schedules
come from `--profile`. Of those, `--prompt NAME` is a shorthand for
`--file` and breaks nothing; the rest change what an existing command
does and should follow the measurement (open question 2).

**6. Treat stopping on a blocker as its own change.** It needs a way
for a reply to end the loop without the success promise, a `paused`
field in state, and a way to resume. The review's outcome list
(`COMPLETED`, `PARTIAL`, `BLOCKED`, and so on) and the Codex port's
`status` and `resume` are the two models. Until it exists, a saved
prompt's "stop and report" is replayed up to the limit.

<!--docz:recommendation:end-->

<!--docz:open-questions:start-->
## Open Questions

All five were settled on 2026-12-30 by the tracker,
[claude-skills#196](https://github.com/donaldgifford/claude-skills/issues/196).

### 1. Where does the follow-up work get planned?

- a. In `claude-skills`, as an IMPL there, with this investigation
  linked from it. *(recommendation)* The code and its tests live there.
- b. In docz, as an IMPL here, since the issues are here.

> **Resolved 2026-12-30: (a).** The IMPL is planned in `claude-skills`.

### 2. Should bare `--impl` change before anything is measured?

- a. No. Fix the parser and the limits, add the lifecycle log, measure,
  then decide. Add `--prompt NAME` meanwhile. *(recommendation)*
  Finding 7 removes the evidence the change rested on, and `--file`
  already runs the saved prompt.
- b. Yes, as the review proposes: bare `--impl` loads the user's saved
  `implementation.md`, and the bundled body moves behind an explicit
  flag. A user with no saved file gets an error where 1.2.1 starts a
  loop.

> **Resolved 2026-12-30: (a).** The default is decided after the baseline is measured.
> `--prompt NAME` is considered as a convenience meanwhile.

### 3. What happens to a second start in a session with an active loop?

- a. Refuse, and name the state file to delete. *(recommendation)*
- b. Replace it, as today, but say so in the banner.

> **Resolved 2026-12-30: (a).** Refuse by default and show the existing state path.
> Whether to offer an explicit replace option is left to the IMPL.

### 4. Should lifecycle events also go to the collector?

- a. Local log only for now. *(recommendation)* It cannot fail a loop
  and needs no credentials.
- b. Local log plus an opt-in OTLP log record per event.

> **Resolved 2026-12-30: (a).** A local log by default; forwarding to the collector is
> optional and later.

### 5. Where is the saved Go prompt kept as a test fixture?

The review supplied its text, so the baseline exists. It names the
model that validated the plan, which #285 says the plugin must not
hard-code.

- a. In `claude-skills`, under the plugin's tests, as a fixture only.
  *(recommendation)* It is never shipped as a template.
- b. Only in the user's `~/.claude/donald-loop/prompts/`, outside any
  repository.

> **Resolved 2026-12-30: (a).** A test-only fixture, with the author's model note kept out
> of bundled prompts.

<!--docz:open-questions:end-->

<!--docz:references:start-->
## References

- Issues [#283](https://github.com/donaldgifford/docz/issues/283),
  [#284](https://github.com/donaldgifford/docz/issues/284),
  [#285](https://github.com/donaldgifford/docz/issues/285),
  [#286](https://github.com/donaldgifford/docz/issues/286)
- [claude-skills#196](https://github.com/donaldgifford/claude-skills/issues/196),
  the tracker for the work this investigation recommends
- [The Donald Loop plugin](https://github.com/donaldgifford/claude-skills/tree/main/plugins/donald-loop):
  `scripts/setup-donald-loop.sh`, `hooks/stop-hook.sh`,
  `hooks/approve-setup.sh`, `templates/impl.md`, `templates/types/`
- "Donald Loop v1.2.1 review and v1.3.0 proposal", 2026-12-29: a review
  of `claude-skills` at `6d53de2` with findings F1 to F6, the saved Go
  prompt, and a proposed 1.3.0 design. Supplied for this investigation
  and not committed to either repository
- [`claude-skills` INV-0015](https://github.com/donaldgifford/claude-skills/blob/main/docs/investigation/0015-donald-loop-activation-failures-state-file-location-and-prompt.md),
  the investigation behind 1.2.0
- [anthropics/claude-code#85654](https://github.com/anthropics/claude-code/issues/85654),
  a slash command inside a collapsed paste is not dispatched

<!--docz:references:end-->
