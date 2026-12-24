# docz-review

A Claude Code plugin that holds the end of a turn until you have reviewed
the docz documents queued in it: the ones you asked to review, and, if
you turn it on, every one the agent created. When the turn ends, a page
opens in your browser with each document rendered, its open questions as
choices, its validation findings, and room to comment on any passage.
Approve, ask for changes, or dismiss each one. Changes go back to the
agent as its next instruction, and the next round shows what it changed.

The plugin is two hooks and a skill. The work is done by the
`docz-review` binary, which ships with docz's releases and is installed
separately.

## Platforms

Linux and macOS. **Native Windows is not supported**: `docz-review` has
no Windows build, and the plugin's hooks run it on every Bash call and
at the end of every turn, so on native Windows each of those fails. Do
not install the plugin there.

On Windows, use WSL: run Claude Code, docz, and docz-review inside WSL,
installed as the Linux builds in the way described below. The review
page opens in a browser, and WSL has none of its own, so set `BROWSER`
or `DOCZ_REVIEW_BROWSER` to a command WSL can run (`wslview`, or the
path of a Windows browser under `/mnt/c/`). This path is documented and
has not been tested. The `docz` CLI itself, and the `docz` and
`docz-html` plugins, run on native Windows.

**Codex is not supported yet.** The marketplace offers the plugin there
and it installs, but Codex does not run a plugin's hooks until you trust
them, and the review has not been tested there. Until the hooks run,
`docz-review arm` names a document and queues nothing. `docz` and
`docz-html` do work in Codex. See
[issue 259](https://github.com/donaldgifford/docz/issues/259).

## Install

Install the binary and docz with mise. Both come from the same
repository, so `docz-review` needs a tool alias:

```toml
[tool_alias]
docz-review = "github:donaldgifford/docz"

[tools]
"github:donaldgifford/docz" = "latest"
docz-review = { version = "latest", asset_pattern = "docz-review_{{ os(macos=\"darwin\") }}_{{ arch(x64=\"amd64\") }}", bin = "docz-review" }
```

docz is not in mise's registry, so it is named by its backend. Keep the
two at the same version: docz-review checks that docz speaks its
contract. A mise with a minimum release age hides a release for a while
after it is published (`mise ls-remote github:donaldgifford/docz` says
so); pin the version, say `"2.2.0"` for both, to install it sooner.

Then add this repository as a marketplace and install the plugin from
it, inside Claude Code:

```text
/plugin marketplace add donaldgifford/docz
/plugin install docz-review@docz
```

Choose the user scope when the install asks, so reviews run in every
repository. A local-scope install covers only the directory you
installed from: in any other, the hooks never run and a turn ends
without a review, with nothing to say why.

docz-review needs docz 2.2.0 or later. Check what it found with:

```bash
docz-review --version
```

Without the binary the plugin never blocks a session. With auto-arming
on, a `docz create` shows one message naming this page; at the end of a
turn it writes one line to stderr, which Claude Code shows only with
`claude --debug`.

When a review asks for changes, Claude Code shows the feedback as
"Stop hook error:" followed by the annotations. It is not an error:
that is how Claude Code labels a `Stop` hook that sends the agent back
to work.

The plugin needs Claude Code 2.1.280 or later, the oldest version
observed to honour the hooks' `if` filter and the `Stop` hook's 24-hour
timeout. See [the hook drill](docs/hook-drill.md) for what was observed.

## What arms a review

A document is queued for review, or armed, in two ways:

- **`/docz-review:review <id|path>...`**, or asking the agent to review
  a document, which runs the same skill. It queues the documents for
  the end of the turn. With no arguments the skill lists what is
  queued.
- **`docz create`** run by the agent, **only with auto-arming on**. The
  hook reads the path from the command's output. Pass `--format json`
  to `docz create` so the hook reads a JSON envelope rather than a
  `Created` line.

Each candidate is checked through `docz inspect` before it is recorded.
One that does not resolve is named in a message to you and skipped. A
session that does neither sees nothing.

### Auto-arming

Auto-arming is off by default, because a review holds the end of the
turn until you answer it. Without it, ask the agent to create a
document, and review it when you are ready with
`/docz-review:review <id>`. To review every document the agent creates,
set `DOCZ_REVIEW_AUTO_ARM` to `1` (or `true`, `yes`, `on`) in the
environment Claude Code starts with:

```bash
DOCZ_REVIEW_AUTO_ARM=1 claude
```

or in the `env` block of your Claude Code settings, `~/.claude/settings.json`
for every repository or `.claude/settings.json` for one:

```json
{
  "env": { "DOCZ_REVIEW_AUTO_ARM": "1" }
}
```

The hooks read it each time they run, so a change applies from the next
session that has it.

## Without the plugin

The binary reviews a document on its own. From a Claude Code prompt,

```text
! docz-review DESIGN-0031
```

opens the page, waits for you, and prints your feedback into the
conversation, where the agent acts on it. Each run is one round: run it
again once the agent has made the changes. Run it with `!` rather than
asking the agent to, since a Bash tool call times out long before a
review needs to. From a terminal it prints the same feedback, and
`--json` prints the review records instead.

## States

Each armed document is in one of five states:

| State | Meaning |
| --- | --- |
| `pending` | Armed; the page opens it when the turn ends |
| `open` | On the page now |
| `changes` | You asked for changes; it opens again at the next turn end |
| `approved` | Done |
| `dismissed` | Closed without feedback |

`docz-review pending` lists the current repository's documents and their
states. `docz-review pending --purge` removes state older than 30 days.

## Walking away

The page holds the agent while it is open, and you can leave it:

- **Close the tab.** After two minutes with no page connected, every
  document still open is dismissed and the turn ends.
- **Click Done.** The same, at once.
- **Do nothing.** The review ends a minute before the hook's 24-hour
  timeout.
- **Interrupt the session.** The review ends and dismisses what is open.

A dismissed document is never reopened unless it is armed again.

## Round limit

A document that has been through ten rounds since it was last armed is
dismissed instead of opened, with a message saying so, so an agent and a
reviewer who disagree cannot loop forever. Arming it again starts the
count over. The hook always uses the default. `--max-rounds N` sets the
limit for a review you start by hand:

```bash
docz-review DESIGN-0024 --max-rounds 3
```

Claude Code has a limit of its own: it ends a turn whose `Stop` hooks
have blocked nine times in a row with no tool call between. A review
reaches it only if the agent answers nine rounds without changing
anything; the document stays armed and opens again on the next turn.

## From a checkout

Before a release, or to try a change, build docz and docz-review from a
clone of this repository and install the plugin from the same clone.
This needs Go, Bun, and `just`, which `mise install` in the clone
provides.

1. Build both binaries and put them in a directory of their own, so an
   older docz elsewhere on `PATH` is not picked up:

   ```bash
   cd ~/code/docz
   just build
   just ui build-review
   mkdir -p ~/docz-review-test/bin
   cp build/bin/docz ~/docz-review-test/bin/docz
   cp ui/dist-review-bin/docz-review_darwin_arm64 ~/docz-review-test/bin/docz-review
   ```

   `just ui build-review` writes all four platforms to
   `ui/dist-review-bin/`; copy the one for your machine
   (`docz-review_<darwin|linux>_<arm64|amd64>`).

2. Start Claude Code in the repository you want to work in, with that
   directory first on `PATH`. The hooks inherit Claude Code's
   environment, and `DOCZ_REVIEW_DOCZ` makes docz-review call the docz
   you just built:

   ```bash
   cd ~/docz-review-test/repo
   PATH="$HOME/docz-review-test/bin:$PATH" \
     DOCZ_REVIEW_DOCZ="$HOME/docz-review-test/bin/docz" \
     DOCZ_REVIEW_AUTO_ARM=1 claude
   ```

   `DOCZ_REVIEW_AUTO_ARM=1` makes step 4's `docz create` queue the
   document; leave it out to try `/docz-review:review` instead.

   For a scratch repository, `git init` and `docz init` in an empty
   directory are enough; nothing has to be pushed.

3. Inside Claude Code, add the clone as a marketplace and install:

   ```text
   /plugin marketplace add /absolute/path/to/docz
   /plugin install docz-review@docz
   ```

   A local-path marketplace is read from the working tree, so after you
   edit the plugin, `/reload-plugins` picks the change up. After you
   rebuild the binary, copy it again; the next turn uses it.

4. Ask the agent to create a document, for example
   `docz create adr "Use Go for the CLI"`, and to fill it in. When its
   turn ends, the page opens.

To see what the hooks did, start Claude Code with `claude --debug`; the
log under `~/.claude/debug/` names each hook that ran and each one an
`if` filter skipped. State lives under `~/.local/state/docz/review/`,
and removing it starts every review over.

To check the missing-binary path, give Claude Code a `PATH` with docz
but not docz-review, and auto-arming on. A `docz create` then shows
`docz-review is not installed, so this document will not be reviewed`,
and the turn ends without a review.

## From your own marketplace

A team with its own private marketplace can offer docz-review there in
either of two ways.

**Reference this repository.** Add it beside your own, so your users
install from both:

```text
/plugin marketplace add donaldgifford/docz
/plugin install docz-review@docz
```

To make the reference part of a project, list it in the project's
`.claude/settings.json`. This enables the plugin for the project but
does not install it: each person still runs
`/plugin install docz-review@docz` once, at user scope.

```json
{
  "extraKnownMarketplaces": {
    "docz": {
      "source": { "source": "github", "repo": "donaldgifford/docz" }
    }
  },
  "enabledPlugins": { "docz-review@docz": true }
}
```

**Copy the directory.** Copy `plugins/docz-review/` from this repository
into your marketplace's repository, leaving out `tests/`: its tests
import this repository's `ui/review/` and run only in a docz checkout.
Add an entry to your `.claude-plugin/marketplace.json`, with `version`
equal to the one in the plugin's `.claude-plugin/plugin.json` and any
other fields your entries carry (`author`, `keywords`, `category`, and
so on; the license is Apache-2.0):

```json
{
  "name": "docz-review",
  "source": "./plugins/docz-review",
  "version": "0.1.0",
  "description": "Blocking browser review of the docz documents an agent creates.",
  "license": "Apache-2.0"
}
```

If your tooling reads `repository` from `plugin.json`, to build install
lines for example, point it at your marketplace's repository;
`homepage` can keep pointing here.

Your users then run `/plugin install docz-review@<name>`, where `<name>`
is the `name` in your `marketplace.json`, not the repository's. To
resync, compare the `version` in this directory's `plugin.json` with
your copy's; when it moves, copy the directory again, reapply your own
changes (`tests/`, `repository`, anything your tooling generated), and
follow your marketplace's usual version bump. The plugin's version
changes whenever its hooks or skill do, independent of docz's releases.

Either way, the binary is installed separately, as above.

## What to expect

From a trial on Claude Code 2.1.280, with auto-arming on, the session
looks like this:

1. The agent runs `docz create`. The hook queues the document and says
   nothing. Without auto-arming, `/docz-review:review <id>` queues it
   instead.
2. The agent ends its turn. Claude Code shows its stop hooks running,
   and the page opens in your browser with every queued document.
3. You select a passage and comment on it, or comment on the whole
   document, and click **Add**: a comment counts once it is added, and
   Submit and Approve wait while a comment box holds text. Submit is off
   until the draft holds something, so approving is always the
   **Approve** button.
4. You ask for changes. The session shows your feedback as
   `Stop hook error:` followed by
   `docz review: <ID> <title>, round <N>: changes requested`, then each
   annotation as `[<region> › <heading>, line <N>] "<quote>"` with your
   comment, any answered questions or status change
   (`Status: set to Accepted`), and
   `Apply the annotations, then finish your turn so the next round can open.`
   A quote the page could not place in the source is marked
   `quote not found` and keeps its line as a hint.
5. The agent makes the changes and ends its turn. The page opens again
   on round two, with what changed.
6. You approve. The turn ends and the session shows nothing more from
   the review. Approving does not change the document's `status:`; ask
   the agent, or run `docz status set <type> <id> <status>`.

`docz-review pending` shows where each document stands at any point.
