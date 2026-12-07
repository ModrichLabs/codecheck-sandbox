# Plan: codecheck-sandbox implementation

## Where we are (resume here)

_Updated 2026-12-07._

- **Done:** M0 (spikes S1–S5 and the gate; all spec amendments approved) and M1
  (scaffold, command tree, licence, community files, documentation skeleton).
  `/code-review medium` ran on M1; 7 findings fixed, 2 deferred on purpose (the
  global flags reach no command until M13; stub commands accept any arguments
  until each gets real behaviour).
- **Merged:** M1 (#1), M2 the system layer (#2), M3 the step engine (#3), M3a
  logging and telemetry (#4), M4 platform and distro (#5), M5 pins and downloads
  (#7), M6 host network (#9), M7 egress proxy (#10), M8 guest init (#11) and M9
  launch helper (#12), then on 2026-11-22 M10 guest build (#13), M11 review
  pipeline (#14), the README mascot (#15) and M12 interface (#16), into `main`.
  Spec amendment 9 (2026-11-21): the host precomputes diff-mode changes, so
  Claude gets no Bash at all.
- **Merged 2026-12-05:** M13, commands, PR #17 from `feat/commands`: every task
  done (`config.toml`, `telemetry`, `review` with `--cwe` and `--prompt`,
  `selftest`, `canary`, `setup` with the components step and `--kernel`,
  `doctor` and `--bundle`, `rebuild`, `uninstall` with its footprint scan, and
  the log in every command). `/code-review medium` found 10 issues, all fixed
  test-first: `uninstall --purge` ran `RemoveAll` on the reports folder, which
  `~` or `/home` could name (now the reports folder must sit inside the home,
  and the purge removes only folders holding a `summary.json`); doas and run0
  prompted for the password under the running review screen (now `Sandbox.Login`
  runs before any screen); the selftest silently dropped ports, even `--port`
  ones, past 15 (now the user's come first, with a warning for any listening
  port left out); setup's closing selftest skipped the listening ports; the
  sudoers account came from `$USER` (now `user.Current`); the canary accepted
  CWE-893 for CWE-89 (now a word boundary); the bundle listed sizes from before
  redaction and ignored `--out` without `--bundle`; `telemetry on` claimed
  reports went out under `DO_NOT_TRACK`; `listeningPorts` missed `*%iface` and
  IPv4-mapped addresses; and some comments broke E-Prime. Untested until M15: a
  real interactive setup, review and uninstall, and doas or run0 hosts.
- **Merged 2026-12-07:** M14, docs, PR #18 from `feat/docs`. Done: the
  `environment_profile` event, the review, probe, setup-phase and `launch_refused` events (with cc-launch's per-check exit codes 9-12), the
  weekly pins workflow, every `docs/usage/` page, `docs/architecture.md` (plus a
  fix: uninstall now removes the proxy's deny log), the README, the changelog
  and the private deployment plan note. `/code-review medium` (over
  `feat/commands...HEAD`) found 5 issues: 3 fixed test-first (every failed
  selftest probe went out as "other", since cc-selftest's ids never matched
  telemetry's list, and the test used made-up ids; quitting setup's screen left
  the engine writing the phase reached and the manifest items while setup read
  them, now `tui.App.Wait`; the pins check called GitHub's API without the job's
  token). Rejected 2: "a `bundle` command sends `environment_profile`" (no such
  command; `doctor --bundle` sends one event, as documented), and making
  `systemctl clean` failures non-fatal on uninstall (a half-removed unit already
  fails `disable --now`, and a log left behind should stay an error).
- **In progress:** M15 on `feat/integration`, rebased onto `main` after #18
  merged. Written:
  the integration test, and a fix for unattended setup without a terminal.
  The first real runs (2026-12-07) found six bugs the fakes hid, each fixed
  test-first: the API-key check failed after its own write (`keyWritten`); the
  sudoers check read `/etc/sudoers.d` (mode 0750) as the user (now `cat` as
  root, which `doctor` also needs a login for: unchecked); the Firecracker
  download used a work folder that did not exist and shared a name with the
  binary; setup and rebuild held the footprint lock while `cc-launch build`
  took it (the image step now hands it back through `WithoutLock`); a missing
  manifest raised `ErrNoManifest`, which setup and uninstall did not treat as
  none; and setup held the lock through its own selftest (now released first).
  Uninstall then left three folders behind: the runs folder, the folder above
  `bin` and the state folder (all fixed).
  The integration test passed on a clean host on 2026-12-07 (setup, doctor,
  selftest 46/46, canary US$1.13, manifest-driven uninstall).
  `/code-review medium` found 8 issues: 3 fixed (the test's cleanup after a
  failed setup, the sudoers read treating any failure as "missing", a misplaced
  comment), 5 rejected (the lock placement, `keyWritten`, `plainLogin`, a
  changelog entry for unreleased features, and `rmdir` on the runs folder, which
  never recurses). `doctor` without a cached login: unchecked.
  **Waiting on the maintainer:** the manual handover checklist, and the pilot
  (budget US$25).
- **M12 notes:** `/code-review medium` found 10 issues; 9 fixed test-first (a
  short terminal crashed on the 15-step host phase; a network failure in the key
  check stuck; Ctrl+C did nothing on the consent screen; the keep-alive outlived
  a finished run; the review's time kept growing; plain mode printed the `--yes`
  hint twice; → toggled instead of picking Yes; one comment broke E-Prime).
- **M11 notes:** `/code-review medium` found 9 issues, all fixed test-first:
  code disks sized by bytes alone ran out of blocks and inodes with many small
  files (now blocks and entries count, and `mkfs.ext4 -N` gets an inode each); a
  failed preparation left the clone behind; a token in a source URL reached
  `summary.json` and git's error text (now `DisplayTarget` and scrubbed errors);
  a failed denial copy left a root-only file that broke the report; a transcript
  line over the scanner's buffer hid the result; trimmed diff and status output;
  two runs in one second shared a report folder; the size error printed the
  wrong number; denials past the cap went uncounted (now a `{"dropped":N}`
  line). Untested until a real boot (M15): `--parent-cgroup` inside the scope,
  and full builds and reviews through `cc-launch` (only the builder's initramfs
  and `cc-guestinit` booted for real so far).
- **Kernel source (decided 2026-11-22):** keep the pin on Firecracker's CI
  bucket and distribute no kernel ourselves, so no GPL-2.0 source duties. M13
  adds a `--kernel FILE` fallback and M14 a scheduled link check; building our
  own kernel in CI waits in "Deferred" for before 1.0, or for the day the
  upstream file goes.
- **Dependency pins:** choose versions at least two weeks old;
  `charm.land/log/v2` v2.0.1, `posthog-go` v1.40.1, and M12's Charm set
  (bubbletea v2.1.1, bubbles v2.2.1, huh v2.0.3, lipgloss v2.0.6, glamour
  v2.0.1, teatest v2 at `c83711a`).
- **Consent screen:** the maintainer approved its wording and layout
  (`internal/tui/testdata/consent.golden`) on 2026-11-22; M13 wires it into
  `setup` as it stands.
- **Waiting on the maintainer:** nothing open. Decided 2026-11-22: add
  `--prompt` and `--cwe` (M13 `review` task), no VM size question (spec
  amendment 10), and the kernel source above.
- **Machine facts for later milestones:** the spike files live outside the
  repository in `~/spike/` (Firecracker v1.18.0 binaries and the guest kernel in
  `~/spike/fc/`, the Ubuntu squashfs in `~/spike/ubuntu/`, the Claude Code
  native binary under `~/spike/npm/node_modules/`). Root and interactive steps
  (sudo, hidden key prompts) run in the maintainer's own terminal, never through
  a non-interactive shell.
- **Kept for history:** the CodeCheck fork's `feat/codecheck-sandbox` branch;
  don't delete it without asking.

## Context

The approved spec, `docs/specs/2026-11-19-codecheck-sandbox-wizard.md`,
describes `codecheck-sandbox`: a Go CLI with a Bubble Tea interface that sets
up, checks and runs CodeCheck reviews inside jailed Firecracker microVMs, on any
Linux machine with KVM. This plan breaks that spec into small, test-first tasks
that a fresh session can pick up.

Work runs inline, one task at a time: tick each box, commit, and note progress
in this file. Spikes, the spike gate and the first M1 task happened in a
CodeCheck fork (`ModrichLabs/CodeCheck`, branch `feat/codecheck-sandbox`); on
2026-11-20 the project moved to this standalone repository (spec amendment 7).

**Goal:** `codecheck-sandbox setup` takes a Linux machine with KVM from nothing
to a verified sandbox, and `codecheck-sandbox review` runs a contained CodeCheck
review. Every other lifecycle command works too.

**Architecture:** A step engine with `Check`, `Plan`, `Apply` and `Undo` for
each step, sitting on a fakeable `Runner`. Around it:

- A Bubble Tea interface, with a plain mode for scripts and CI.
- A built-in CONNECT proxy that injects the API key.
- A root-owned launch helper, `cc-launch`.
- A builder VM that makes the guest root disk.

The spec, sections 1–9, holds the detail. This plan cites those sections instead
of repeating them.

## Conventions for every task

- **Working folder:** a git worktree of this repository on a feature branch;
  never commit to `main`. Go module: `github.com/ModrichLabs/codecheck-sandbox`
  at the repository root, using Go 1.27.
- **Test-first:** write the test, run it and watch it fail for the expected
  reason. Then write the minimal code, see it pass and refactor. Production code
  written before its test gets deleted and rewritten test-first.
- **Checks after each task:** `go test ./... && go vet ./...`, plus
  `gofmt -l .`, which must print nothing.
- **Commits:** Conventional Commits, one per task, ending with the
  `Co-Authored-By` line. Commits get signed; if signing fails, ask the
  maintainer rather than skip it.
- **Changelog and versions:** each user-visible change gets an entry in
  `CHANGELOG.md` under `## [Unreleased]`. Releases stay pre-1.0 (`0.y.z`) until
  the maintainer declares 1.0.0.
- **Docs:** when a task changes behaviour, update `docs/architecture.md` or
  `docs/usage/` in the same commit.
- **Language:** Australian English and E-Prime in comments, interface text and
  docs.
- **System calls:** never shell out directly. Every command goes through
  `system.Runner`. Parsed commands run with `LC_ALL=C` and use JSON output
  (`ip -j`, `nft -j`).
- **When blocked,** or when a spike contradicts the spec: stop and ask the
  maintainer, and don't improvise around it.

**Libraries:**

- Interface, all on Charm v2 (approved at the spike gate):
  `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/huh/v2`,
  `charm.land/lipgloss/v2`, `charm.land/glamour/v2`, `charmbracelet/log` and
  `charmbracelet/x/exp/teatest/v2`. Check each module's import path against
  `proxy.golang.org` when adding it.
- Command line: `spf13/cobra`.
- Signature checks: `ProtonMail/go-crypto/openpgp`.
- Everything else comes from the standard library.

## M0. Spikes (time-boxed and manual; findings go in `docs/plans/2026-11-19-codecheck-sandbox-spikes.md`)

- [x] **S1 Firecracker basics (2 h).** Done 2026-11-19; see the spikes file.
      Changes: v1.18.0, reboot not power-off, a cgroup wait for `--new-pid-ns`.
  - Install Firecracker v1.17 from its release tarball into `~/spike/fc`.
  - Boot the CI guest kernel with a busybox initramfs as a normal user. Then
    boot it under `jailer --cgroup-version 2` through
    `sudo systemd-run --scope -p RuntimeMaxSec=60`, with the files bind-mounted
    read-only into the chroot.
  - Record the exact jailer flags, whether bind mounts work, and whether
    `poweroff` or `reboot -f` makes Firecracker exit.
- [x] **S2 Ubuntu base (2 h).** Done 2026-11-19; see the spikes file. Proposes a
      Go guest init.
  - Download the Ubuntu 24.04 cloud squashfs and its `SHA256SUMS` and
    `SHA256SUMS.gpg`, and verify the signature with `gpg`.
  - Boot it as the root device, read-only, with `init=/bin/sh`.
  - Record the device names, the drivers needed, and the boot arguments.
- [x] **S3 Claude Code install (2 h).** Done 2026-11-19 on the host; see the
      spikes file. Proposes an offline guest build with the native binary.
      Inside an S2 VM with temporary network access:
  - Run `npm ci --ignore-scripts` from a lockfile for
    `@anthropic-ai/claude-code@2.1.327`, then check that `claude --version`
    works.
  - Record the native optional packages it pulls and the binary's path and hash.
- [x] **S4 TLS interception (2 h).**
  - Write a 60-line Go proxy in `~/spike` that intercepts CONNECT with a
    self-signed CA and logs the `x-api-key` header it sees.
  - Run `claude -p "say hi"` against it with `HTTPS_PROXY` and
    `NODE_EXTRA_CA_CERTS`.
  - Confirm that the proxy sees the header, that a key swap works, and which
    headers carry auth: `x-api-key` and/or `authorization`.
  - **Done 2026-11-19.** Interception and the key swap work; the key travels
    only in `x-api-key`; the bundled Grep works with no `rg`. Found that
    `--bare` removes Grep, Glob, Agent and Skill: proposed dropping it (see the
    spikes file).
- [x] **S5 sudo handover (1 h).**
  - Build a minimal Bubble Tea program that hands the terminal to `sudo -v`
    through `tea.ExecProcess`, then runs `sudo -n true` while the program owns
    the screen.
  - Test under sudo and, if available, sudo-rs.
  - **Done 2026-11-19.** The handover and the background `sudo -n` both work
    under sudo 1.9.17p2; no sudo-rs on this host. No spec change.
- [x] **Gate.** Commit the spikes file
      (`docs: record codecheck-sandbox spike findings`), then report the results
      to the maintainer. If any spike contradicts the spec, propose a spec
      change and wait for approval.
  - **Done 2026-11-19.** The maintainer approved all four spec changes (Go guest
    init, offline guest build, live status without cost, no `--bare`) and Charm
    v2. The spec's "Amendments after the spikes" section lists them; M5, M7, M8,
    M9, M10 and M11 below reflect them.

## M1. Scaffold

- [x] `go mod init github.com/ModrichLabs/codecheck-sandbox`, and add
      `cmd/codecheck-sandbox/main.go`.
  - **Test first:** `cmd/codecheck-sandbox/main_test.go` runs
    `run([]string{"--version"})` and expects `codecheck-sandbox 0.1.0-dev`.
  - Version string in `internal/buildinfo/version.go`.
- [x] Root cobra command in `internal/cli/root.go`:
  - Global flags `--yes`, `--dry-run`, `--plain`, `--debug` and
    `--no-telemetry`.
  - Stub subcommands `setup`, `doctor`, `selftest`, `canary`, `review`,
    `rebuild`, `uninstall`, `telemetry`, `proxy` (hidden) and `version`. Each
    stub returns "not implemented".
  - Tests check the command tree and the help text.
- [x] Project files: `LICENSE` (Apache-2.0 text), `NOTICE` (copyright Modrich
      Labs; credits CodeCheck, MIT, Commonwealth Bank of Australia),
      `CHANGELOG.md` (Keep a Changelog, `## [Unreleased]`, a pre-1.0 note),
      `.gitignore` (`/dist`, `/testdata/**/*.out`, `.claude/worktrees/`) and
      `.editorconfig`.
- [x] Community files: `CONTRIBUTING.md` (Conventional Commits, test-first,
      checks to run, changelog rule, DCO-style sign-off not required),
      `SECURITY.md` (private reporting through GitHub security advisories,
      supported versions `0.x` latest only, scope and threat model in brief),
      `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), and
      `.github/ISSUE_TEMPLATE/` (bug, feature) plus
      `.github/pull_request_template.md`.
- [x] Documentation skeleton: `README.md` (what it does, status: pre-release,
      requirements, quick start, docs map, licence, CodeCheck credit),
      `docs/architecture.md` (components, trust boundaries, review flow, key
      handling and telemetry, from spec §§1–6 and §11), and `docs/usage/` with
      `README.md` (index), `requirements.md`, `install.md`, `setup.md`,
      `commands.md`, `troubleshooting.md`, `privacy-and-telemetry.md` and
      `uninstall.md`. Pages for features not built yet say so ("planned")
      instead of describing behaviour.
- [x] Markdown formatting: `npx --yes prettier@3.9.10 --check .` passes, with a
      `.prettierrc` (`proseWrap: always`).
- [x] Open the bootstrap PR after asking the maintainer (opened 2026-11-20).

## M2. System layer (`internal/system`)

- [x] `runner.go`:
  - `type Cmd struct{ Name string; Args []string; Stdin []byte; Env []string; Root bool }`,
    `type Result struct{ Stdout, Stderr []byte; Code int }`, and
    `type Runner interface{ Run(ctx, Cmd) (Result, error) }`.
  - `ExecRunner` sets `LC_ALL=C` and never runs a shell.
  - **Tests:** argument passing, `LC_ALL`, exit codes, and stdin set to
    `/dev/null` when empty.
  - _Done:_ a non-zero exit fills `Result.Code` without an error; `Run` errors
    only when the command fails to start or the context ends. `ExecRunner`
    refuses `Root:true` with `ErrRootNeeded`, leaving that to `privilege.go`.
- [x] `privilege.go`:
  - Detect `sudo`, sudo-rs, `doas` and `run0` from `PATH`, plus `sudo --version`
    output.
  - `Cmd{Root:true}` runs through `<tool> -n`.
  - `WriteRootFile(path, bytes, mode)` writes through `sudo -n tee` and then
    `chmod`, from in-memory bytes.
  - **Tests** use a fake runner and assert the exact argv for each tool.
  - _Done:_ `WriteRootFile` runs `install -m <mode> -T /dev/null <path>` and
    then `dd of=<path> status=none`, so a secret never sits under looser
    permissions or echoes back as stdout (a change from `tee` then `chmod`;
    later tasks that say `sudo tee` mean `WriteRootFile`). Root commands run as
    `<tool> -n -- <cmd>`; run0 gets `--no-ask-password --setenv=LC_ALL=C`
    instead of `-n`. `PrivRunner` refuses `Env` on root commands, which the
    tools would drop; doas drops `LC_ALL=C` too, so parsed root output should
    stick to JSON.
- [x] `fake.go`: `FakeRunner` records calls and replays scripted results, keyed
      by an argv prefix. It panics on any unexpected call, so tests fail loudly.
  - _Done:_ `On(prefix...).Return(res)` or `.Fail(err)`; each script answers
    once, in the order added; `Calls()` and `Pending()` support assertions.
- [x] `fs.go`: an `FS` interface (read, write, stat, mkdir, remove) with an
      `OSFS` and a `MemFS` for tests.
  - _Done:_ one contract test runs against both; errors match the `os`
    package's, so `errors.Is(err, fs.ErrNotExist)` works on either.
- [x] `keepalive.go`: a goroutine that runs `sudo -n -v` every 60 seconds until
      the context ends, and reports the first failure on a channel. Tested with
      a fake clock.
  - _Done:_ `KeepAlive` takes the tick channel (the fake clock);
    `StartKeepAlive` wires a real 60-second ticker. doas runs `-n true`, which
    detects expiry but cannot extend it; run0 runs nothing. A non-zero exit
    reports `ErrLoginExpired` with the tool's stderr.
- [x] `redact.go`: `Redactor` replaces registered secrets in any byte stream.
  - **Test:** a key registered once never appears in the output of the log
    writer or the runner's error messages.
  - _Done:_ `Redactor.Writer` catches a secret split across writes, holding back
    only a tail that could start one; `Redactor.Runner` redacts stderr and error
    messages (keeping the error chain) but leaves stdout alone.
- [x] Commit each file pair separately (`feat(system): …`).

## M3. Step engine (`internal/step`)

- [x] `step.go`:
  - `type Step interface{ ID() string; Title() string; Phase() Phase; Check(ctx) (Status, error); Plan(ctx) (Plan, error); Apply(ctx) error; Undo(ctx) error }`.
  - `Plan` holds `[]PlannedCmd` and `[]PlannedFile{Path, Mode, Content}`, plus a
    `NeedsRoot` flag.
- [x] `engine.go`:
  - `Run(ctx, steps, Mode{DryRun, AssumeYes}, events chan<- Event, confirm ConfirmFunc)`.
  - It runs `Check`, and skips a step when the check passes. Otherwise it builds
    the plan, asks for confirmation (unless `--yes`), applies, and checks again.
  - Events: `StepStarted`, `StepPlanned`, `StepNeedsConfirm`, `StepDone`,
    `StepFailed`, `NeedsSudo` and `Progress`.
  - **Tests:** skip-when-passing; dry-run never calls `Apply`; a declined
    confirm stops the run; a failed re-check marks the step failed; event order.
  - _Done:_
    `Run(ctx, steps, Options{DryRun, AssumeYes, Events, Confirm, Elevate})`; the
    `Elevate` hook runs the `sudo -v` handover once, before the first root step
    that applies, and again (with one retry) when `Apply` returns
    `system.ErrLoginExpired`. The first failure or a refusal stops the run.
    Steps report progress with `ReportProgress(ctx, msg, fraction)`.
- [x] `undo.go`:
  - `Uninstall(ctx, steps, manifest)` runs `Undo` in reverse, only for steps the
    manifest lists as `created`.
  - **Tests:** order, and the skipping of `adopted` and missing entries.
  - _Done:_ `Uninstall(ctx, steps, manifest, Options)`. `Step.Undo(ctx, items)`
    receives only the step's created items, so a step that adopted some packages
    and created others removes only the latter. It elevates once before the
    first `Undo` and again on `system.ErrLoginExpired`; a dry run changes
    nothing. A failed `Undo` doesn't stop the rest, and `Uninstall` returns
    every failure joined. A nil manifest gives `ErrNoManifest`.
- [x] `manifest.go`:
  - Schema
    `{version:1, installedBy, items:[{id, kind, path, state:created|adopted}]}`.
  - Load and save through `system.WriteRootFile` to
    `/var/lib/codecheck-sandbox/manifest.json`.
  - Every path gets checked against a compiled allowlist (spec §8).
  - **Tests:** round trip; rejection of a path outside the allowlist; an unknown
    schema version gets refused.
  - _Done:_ items gain an optional `name` (for users, packages, units and
    network items, which have no path); file and folder items need an allowed
    path, others may not carry one. Paths must be absolute and already clean.
    Names must come from a code-defined list (`allowedNames`: the jail user, the
    units, `cc-tap0`, `inet codecheck`, and spec §3's packages under each distro
    family's name; M6 must keep the package list in step). Unknown fields,
    kinds, states and trailing data get refused. `Save` fills
    `manifest.json.new` and renames it over the manifest with `mv -f -T`.
- [x] `lock.go`: `flock` on `/run/codecheck-sandbox/lock` with a timeout.
      **Test:** two lockers in one process, where the second gets `ErrBusy`.
  - _Done:_ `Lock(ctx, path, timeout)` polls a non-blocking `flock`, stops when
    `ctx` ends, and opens the file read-only without ever creating it. **Later
    (M9):** a `tmpfiles.d` entry must create `/run/codecheck-sandbox/`
    (root, 0755) and the `lock` file in it (root, 0644) at boot. A file the user
    created would stop root's `cc-launch` from opening it under
    `fs.protected_regular`.

## M3a. Logging and telemetry (`internal/logging`, `internal/telemetry`; spec §11)

- [x] `logging/logging.go`: a `slog` JSON handler that writes through
      `system.Redactor` to a rotating file (10 MB, five kept), plus an optional
      `charmbracelet/log` tee for `--debug`. **Tests:** a registered secret
      never appears in the file; rotation keeps five files; the level follows
      `--debug`.
  - _Done:_ `New(Options{Dir, Redactor, Debug, Console, MaxSize})`. Five files
    in all (`codecheck-sandbox.log` plus `.1` to `.4`), each 0600 in a 0700
    folder; rotation uses the standard library. The `--debug` console copy
    (`charm.land/log/v2`) goes through the Redactor too.
- [x] `telemetry/events.go`: typed event structs for usage, errors, environment
      profile and security signals, with enum and band types (`DurationBand`,
      `CostBand`, `SizeBand`). **Tests:** band edges.
  - _Done:_ every field holds a `bool` or a package type with an unexported
    `value()` method that validates itself on encoding (unknown enum or band →
    `"other"`, a bad version → `"invalid"`); `Properties` refuses any other
    field type. Also `CountBand` (sub-agents, proxy denials). Step IDs count
    only once registered: **later step milestones (M6–M11) must call
    `telemetry.RegisterStepIDs` from `init`.**
- [x] `telemetry/allowlist_test.go`, the safety test: fill every event with the
      worst values each type allows, add a planted key, path, repo URL, hostname
      and username to the surrounding context (step errors, config,
      environment), serialise, and assert that none of them appear. A reflection
      walk also fails the test if any event field has a plain `string` type
      outside the enum and version types.
  - _Done:_ the test plants an IP address and an error message too. It caught
    two leaks through `Version` on its first run, both fixed: an IPv4 address
    passed as a four-part version, and a free-text suffix (`1.0-alice`) passed
    as a pre-release. Versions now allow three numeric parts and only `dev`,
    `rc`, `alpha` and `beta` suffixes.
- [x] `telemetry/exception.go`: build `$exception` properties from an error: the
      kind from `errors.As` against known types or sentinels, never
      `err.Error()`; a stack limited to frames inside the module, with file
      paths cut to the module root. **Tests:** an error wrapping
      `/home/x/secret` yields neither the path nor the message.
  - _Done:_ `NewException(err, stepID)`; `kindRules` lists the project's
    sentinels, then context, filesystem and exec errors; the rest become
    `unknown`. File paths come from the function's package plus the file's base
    name, never the build path. Frame fields have their own validating types,
    and the allowlist test covers them. Later milestones that add sentinels
    should add them to `kindRules`. **Stacks** come only from an error in the
    chain with a `Callers() []uintptr` method (recorded where it arose); without
    one, the exception sends no stack, since the reporting site's frames would
    mislead. A later milestone may add such an error type in a small package
    that `cc-launch` can import too. Package paths may contain `-`
    (`cmd/codecheck-sandbox`). `EnvironmentProfile.Kernel` uses `KernelVersion`,
    which sends major.minor only.
- [x] `telemetry/consent.go`: resolve on/off from `DO_NOT_TRACK`,
      `--no-telemetry`, `--yes`, TTY and `config.toml`; create or delete the
      install id. **Tests:** a table of every combination.
  - _Done:_ `Resolve(ConsentInputs)` returns `On`, `Off` or `Ask` (no stored
    choice, a TTY and no `--yes`; only the setup wizard asks, and other commands
    treat it as `Off`). The config arrives as a `*bool`, so M13's `config.go`
    supplies it. `EnsureInstallID` keeps a UUIDv4 in `telemetry/install-id`
    (0600) and replaces a tampered file; `Forget` deletes the id and the queue.
- [x] `telemetry/client.go`: a `Client` interface (`Capture`, `Flush`) with
      `Noop` and `PostHog`. Queue to
      `~/.local/state/codecheck-sandbox/telemetry/queue.jsonl` (1 MB cap, oldest
      dropped); `Flush` sends through `posthog-go` (pinned version, feature
      flags off, no debug images) with a 3-second deadline, then clears the
      queue; failures go only to the local log. Every event gets
      `$process_person_profile: false` and `$geoip_disable: true`. **Tests:** an
      `httptest` server receives the batch with the expected properties; a
      hanging server never delays `Flush` past the deadline; a server error
      leaves the command's exit code alone.
  - _Done:_ `New(Options)`; `Flush` takes the queue first (at-most-once: a
    failed send drops events). posthog-go adds `$os`, `$os_version`,
    `$os_distro` and `$go_version` after its `BeforeSend` hook, so a wrapping
    HTTP transport (`stripTransport`) filters every batch against the property
    allowlist as the last step before the network. It refuses anything other
    than a POST to `/batch/`, and any body it cannot decode. No `SecretKey` (no
    flag polling), no retries, GeoIP off. If the queue can't be deleted, `Flush`
    sends nothing. **Accepted risk:** the queue has no lock, so two CLI commands
    running at once for one user could lose an event; the proxy runs as a
    separate `DynamicUser` and never shares this queue.
- [x] Hook points: the engine emits `step_finished` through an injected client
      (M3 tests use `Noop`); `cli` wraps every command for `command_run` and a
      final `Flush`. `cc-launch` never imports `internal/telemetry`; an import
      test enforces that.
  - _Done:_ `step` can't import `telemetry` (telemetry imports step for its
    error kinds), so `step.Options.OnStepFinished` takes a `StepResult` and
    `telemetry.StepRecorder(client)` adapts it.
    `cli.NewRootCommandWith(factory)` wraps every subcommand. **For M13:**
    `defaultTelemetry` returns `Noop` until `config.go` can supply the stored
    consent; M13 must wire `telemetry.Resolve`, `EnsureInstallID`, the state
    folder and `telemetry.New` there, and open the log with `logging.New`. The
    import test checks every `cmd/cc-*` package for `internal/telemetry`,
    `posthog-go` and `net/http`; checked against a throwaway `cmd/cc-probe`, it
    caught all three.
- [x] Pins: add the PostHog host `https://us.i.posthog.com` and the project key
      to `internal/pins`. Project key (public, write-only; a dedicated
      organisation in US Cloud, confirmed 2026-11-19 by a 200 from
      `us.i.posthog.com/flags` and a 401 from EU):
      `phc_pR2TVwdPiaMaERt5bD6h77nvDkhq59G7bsvip8aPNyiP`. An empty key still
      makes `PostHog` fall back to `Noop` (keep that test). Builds may override
      it with `-ldflags -X` so forks can point at their own project.
- [x] Commit each file pair separately (`feat(telemetry): …`,
      `feat(logging): …`).

## M4. Platform and distro (`internal/platform`, `internal/distro`)

- [x] `distro/osrelease.go`: parse `/etc/os-release`, then map `ID` and
      `ID_LIKE` to a family: arch, debian, fedora, suse or unknown. Table-driven
      tests use real samples in
      `testdata/os-release/{arch,omarchy,ubuntu-24.04,debian-12,fedora-41,rhel-9,opensuse-tumbleweed,alpine}`.
  - _Done:_ the SUSE family takes the name `opensuse`, matching the telemetry
    enum. `Detect` falls back to `/usr/lib/os-release`. The `omarchy` sample
    comes from the maintainer's machine; the others follow each release's
    published os-release, written from reference rather than copied from a
    running system.
- [x] `distro/packages.go`: map the logical packages `nftables`, `e2fsprogs`,
      `squashfs-tools`, `git`, `iproute2` and `gnupg` to package names and an
      install argv for each family. Golden test of every family's argv.
  - _Done:_ `InstallCommands` returns a list of argvs, since Debian runs
    `apt-get update` first; it sets `DEBIAN_FRONTEND` through `env` because root
    commands carry no `Env`. Arch uses `pacman -S --needed` without `-y`, to
    avoid a partial upgrade; the review suggested `-Syu`, but setup should never
    upgrade the whole system on its own (least of all under `--yes`), so
    `requirements.md` asks Arch users to upgrade first instead. An empty package
    list gives no commands. An unknown family returns `ErrUnknownFamily` naming
    every package. A test checks every installable name against the manifest's
    package allowlist. Golden files: `go test ./internal/distro -update`
    rewrites them.
- [x] `platform/checks.go`. Each check below becomes a `Step` in phase Platform,
      so it reports through the engine; checks that only read have `Apply`
      return "fix manually: …".
  - **CPU architecture:** x86_64 only; aarch64 gets a clear "deferred" message.
  - **KVM access for `fcjail`:** `/dev/kvm` exists, and its owner, group and
    mode let that user open it.
  - **systemd** and **cgroups v2**: from `/sys/fs/cgroup/cgroup.controllers`.
  - **RAM:** at least 8 GB, from `/proc/meminfo`.
  - **Free disk:** at least 10 GB on `/var/lib`.
  - **Firewall managers:** firewalld, ufw and Docker detected.
  - **Security module:** SELinux or AppArmor, and its mode.

  **Tests:** each check against `MemFS` fixtures.

  - _Done:_ nine checks with IDs `platform-*`, registered with telemetry. An
    `Env` injects the filesystem, a `Stat` with owner and mode (which `MemFS`
    cannot model), free space, the architecture and `LookPath`; `DefaultEnv`
    reads the real host. `fcjail` doesn't exist yet in this phase, so the KVM
    check needs a character device open to all, or to group `kvm` with read and
    write. RAM accepts 7.5 GiB `MemTotal` and up, since "8 GB" machines report
    less. Added a privilege-tool check from spec §7. `Inspect` returns the
    firewall managers and security module for host setup and telemetry; on the
    maintainer's machine it found ufw and Docker, and every check passed. A
    failing read-only check returns `ErrManual` with a fix-it hint from `Plan`,
    so the engine fails it before any confirm prompt and a dry run reports it.
    The KVM group resolves through `getent` (NSS, so Silverblue's
    `/usr/lib/group`, userdb and LDAP all count). Free disk uses `Bfree`, since
    root writes to `/var/lib`. AppArmor's mode comes from its profile list:
    enforcing, complain, or `enabled` when unreadable (a new telemetry enum
    value). A missing os-release `ID` defaults to `linux`.

## M5. Pins and downloads (`internal/pins`, `internal/fetch`)

- [x] `pins/pins.go`, filled from the spike results:
  - Firecracker and jailer tarball URL and SHA-256.
  - Ubuntu squashfs URL, the `SHA256SUMS` URLs and the signing-key fingerprint.
  - Guest kernel URL (a release of this repository) and its SHA-256.
  - Claude Code version 2.1.327, the `claude-code-linux-x64` tarball URL, its
    npm `sha512` integrity, and the `claude` binary's SHA-256 (spikes file, S3).
  - CodeCheck: repository
    `https://github.com/Commonwealth-Bank-of-Australia/CodeCheck` and commit
    `3231a0def630ff7f1529de47af2ea763d23b8217` (tag `v0.0.1`).

  **Test:** no pin stays empty, every SHA-256 has 64 hex characters, the
  CodeCheck commit has 40 hex characters, and the integrity string starts with
  `sha512-`.

  - _Done:_ every pin got checked against its source on 2026-11-20: Firecracker
    against the release's `.sha256.txt`; the kernel by hashing the bytes the CI
    bucket serves; Ubuntu by matching the dated `release-20261017` `SHA256SUMS`
    to the spike's copy and verifying its signature with the key; the key by its
    fingerprint; CodeCheck's tag with `git ls-remote`; Claude Code's integrity
    against the npm registry. The Ubuntu pin uses the dated folder, since
    `release/` moves to each new build. The kernel URL stays upstream for now
    (see the open question above). Key file:
    `assets/keys/ubuntu-cloudimage.asc`, from `keyserver.ubuntu.com`. A
    reflection test checks every pin's format and that the pins agree.

- [x] `fetch/codecheck.go`: fetch the pinned CodeCheck commit into
      `~/.cache/codecheck-sandbox/codecheck.git` (a bare repository, HTTPS only,
      `git fetch --depth 1 <url> <commit>`, with `core.hooksPath=/dev/null` and
      `protocol.file.allow=never`), check that `rev-parse FETCH_HEAD` equals the
      pin, then `git archive <commit> .claude-plugin skills     LICENSE.txt`
      into the build inputs. **Tests:** against a local bare repository: the
      right commit, a mismatched commit refused, a non-HTTPS URL refused (except
      `file://` in tests through an injected option).
  - _Done:_ `CodeCheck{...}.Archive(ctx)` returns the tar bytes. Beyond the
    plan's flags, every git call also runs with `protocol.allow=never` plus
    `protocol.https.allow=always`, and with `GIT_CONFIG_GLOBAL=/dev/null`,
    `GIT_CONFIG_NOSYSTEM=1` and `GIT_TERMINAL_PROMPT=0`, so a `url.insteadOf` in
    the user's config can't redirect the fetch. Git also runs with the new
    `system.Cmd.CleanEnv`, which passes on only `PATH`, `HOME`, proxy and CA
    variables: `GIT_CONFIG_*` and `GIT_SSL_NO_VERIFY` (which acts even when
    empty) never reach it. A test with real git proved an inherited
    `GIT_CONFIG_COUNT` did redirect the fetch before that fix. The commit must
    be exactly 40 hex characters. The happy-path test fetches by commit from a
    real local bare repository; a `FakeRunner` covers the `FETCH_HEAD` mismatch.

- [x] `fetch/download.go`: HTTPS only, written to a temp file, then the SHA-256
      checked and the file renamed. It reports `Progress` events, and removes
      the file on a hash mismatch.
  - **Tests:** an `httptest` TLS server covers a good hash, a bad hash, plain
    `http` refused and a partial download.
  - _Done:_ `Downloader{Client, Progress}.Download(ctx, url, sha256, dest)`.
    Redirects must stay on HTTPS too (GitHub releases redirect to another host);
    a test covers a redirect to plain `http`. Progress goes to
    `step.ReportProgress` unless injected, at most once per MiB. Any failure
    (hash, HTTP status, a short body) removes the temporary file and leaves
    `dest` untouched. Requests ask for `Accept-Encoding: identity`, so a
    server's `Content-Encoding: gzip` can't change the bytes that get hashed;
    `MaxBytes` (default 4 GiB) caps each download.
- [x] `fetch/gpg.go`: verify `SHA256SUMS` against `SHA256SUMS.gpg` with the
      embedded Ubuntu key in `assets/keys/ubuntu-cloudimage.asc`, then look up
      the squashfs line.
  - **Tests:** a test key signs fixtures; check good, tampered and wrong-key
    cases.
  - _Done:_ `ProtonMail/go-crypto` v1.5.2 (2026-09-25). The key loads through a
    root `assets` package (`go:embed` can't reach parent folders). `VerifySums`
    needs exactly one key whose fingerprint equals the pin. `VerifiedUbuntuSum`
    also requires the signed hash to equal the pinned one. Ubuntu's real
    `SHA256SUMS` and signature for the pinned release sit in
    `internal/fetch/testdata/ubuntu/`; that test found Ubuntu armours its `.gpg`
    signature, so both armoured and binary signatures verify.
- [x] `fetch/npmtar.go`: download the pinned tarball, check its `sha512`
      integrity, extract only `package/claude` (refusing links, absolute paths
      and `..`), cap the size, and check the binary's SHA-256. Never runs npm,
      Node or package scripts.
  - **Tests:** a fixture tarball covers a good file, a bad integrity, a bad
    binary hash, a path-traversal entry and a symlink entry.
  - _Done:_ `ClaudeCodeBinary(d, workDir).Fetch(ctx, dest)`, built on
    `NpmBinary` and a new `Downloader.DownloadSRI` (the download core now takes
    any hash and check). Any unsafe entry, or the member appearing twice or not
    at all, refuses the whole tarball; only files and folders count as safe. Cap
    512 MiB. A one-off smoke test (since removed) fetched the real Firecracker
    release and the real Claude Code tarball through this code: both verified,
    and the 372.9 MB binary matched its pin.

## M6. Host network (`internal/hostnet`)

- [x] Templates in `assets/host/`:
  - `codecheck-net.service`: creates the tap, sets its address, turns IPv6 off
    and brings it up, then loads the rules.
  - `rules.nft`: uses `destroy table`, then `table`, with the review allow rule
    and final drops (spec §3).
  - `nm-unmanaged.conf`: tells NetworkManager to leave the taps alone.

  `hostnet.Render(Config)` fills them in. **Golden tests** in
  `testdata/golden/`.

  - _Done:_ `rules.nft` replaces the table with `table` / `delete table` /
    `table { … }` in one file instead of `destroy table`, which needs nftables
    1.0.8+ (Debian 12 ships 1.0.6); one `nft -f` keeps it atomic. The unit loads
    the rules **before** it creates the tap, so the tap never exists unfiltered
    (the rules match `iifname` strings), clears a stale tap first, and removes
    both on stop. Input hook: `cc-tap0` may reach only `172.16.0.1:3180/tcp`;
    everything else from `cc-tap*` drops. Forward hook: all `cc-tap*` traffic
    drops. `Config.Validate` refuses values that could inject template text or
    widen the rules. The rendered rules loaded cleanly, twice, with real nft
    1.1.7 in an unprivileged namespace (`unshare -rn`), leaving one table; its
    JSON listing became the rule-hash fixture. **For spec §7:** the spec's
    "destroy table" wording now reads as this idiom.

- [x] `hostnet/rulehash.go`: canonical JSON from
      `nft -j list table inet codecheck`, with handles stripped and keys sorted,
      then SHA-256.
  - **Tests:** a fixture JSON gives a stable hash; reordered handles give the
    same hash; an extra rule changes it.
  - _Done:_ `HashRules(json)` and `LiveRuleHash(ctx, runner, table)` (runs
    `nft -j list` as root). The `metainfo` object (nft's version) drops out too;
    rule order stays, and a test shows swapping the accept and drop changes the
    hash. The fixture comes from real nft 1.1.7. **For `RulesStep`:** nft's JSON
    layout may differ between versions, so record the expected hash from the
    live table just after loading, on the same host, never from a precomputed
    value.
- [x] Steps, each with full `Check`, `Plan`, `Apply` and `Undo`, tested with
      `FakeRunner`:
  - `JailUserStep` (`fcjail`, recorded as created or adopted)
  - `JailerBaseStep` (`/srv/jailer`, mode 711)
  - `TapServiceStep`
  - `RulesStep`, which also records the expected hash in
    `/var/lib/codecheck-sandbox/rules.sha256`
  - `NMUnmanagedStep`, only when NetworkManager runs
  - `FirewalldStep` and `UfwStep`, only when they're active: they allow 3180 on
    the tap
  - `SELinuxStep`, only when SELinux enforces
  - _Done:_ `hostnet.Steps(Deps{Config, Runner, FS, Record})` validates the
    config and returns eight steps (`host-*` IDs, registered with telemetry) in
    this order: jail user, jailer base, rules, NetworkManager, tap service,
    firewalld, ufw, SELinux. Rules load before the tap service (which loads them
    again) and NetworkManager learns to ignore the tap before it exists. `Apply`
    records only what it creates, through `Record`, so pre-existing users and
    folders never get removed; M13 collects the records into the manifest.
    Decisions:
    - `fcjail`:
      `useradd --system --user-group --no-create-home --home-dir /nonexistent --shell /bin/false`;
      no `kvm` group, since the jailer creates `/dev/kvm` inside each chroot for
      the jail user.
    - Rules: create `/etc/codecheck-sandbox` and `/var/lib/codecheck-sandbox`
      (0755), write and load the rules, then record the live table's hash. Undo
      deletes the table, the files, then empty folders.
    - firewalld: a dedicated `codecheck` zone holding the tap
      (`--change-interface`, which also moves it out of a zone NetworkManager
      chose) with port 3180/tcp; undo deletes the zone.
    - ufw: `ufw allow in on cc-tap0 to 172.16.0.1 port 3180 proto tcp`, checked
      with `ufw show added`.
    - SELinux: `restorecon -RF` on our paths, checked with a dry run. **Not yet
      tried on an SELinux host; check on Fedora in M14.**
    - Jailer base undo uses `rm -rf --one-file-system`, so it never follows a
      bind mount a crashed run left.
  - _Also:_ `PrivRunner` now turns each privilege tool's "password required"
    reply into `ErrLoginExpired`, so a `Check` that needs root (the live rule
    hash) hands over on the first run instead of failing; sudo's and run0's
    wording checked on this host, sudo-rs's and doas's from their sources. The
    manifest allowlist gains `firewalld zone codecheck` and
    `ufw allow cc-tap0 3180`.
  - _Review:_ `/code-review medium` found 10 issues, all fixed test-first. The
    login match now needs the tool's own prefix (`sudo:`, `doas:`, run0's line),
    so a root command's own "authorization required" stays its error. The rules
    undo treats a table the tap service already removed as gone; the unit's IPv6
    `sysctl` carries `-` for `ipv6.disable=1` hosts; `Steps` de-duplicates
    records, since the engine retries `Apply` after a handover; the tap check
    also needs `ip link show dev cc-tap0`; firewalld checks its zone query,
    plans `--new-zone` only when needed (asking without root, since the engine
    elevates after planning) and skips `--reload` when stopped; the SELinux and
    ufw checks report failed commands; `Validate` refuses the subnet's network
    and broadcast addresses. `systemd-analyze verify` accepts the rendered unit.

## M7. Egress proxy (`internal/proxy`)

- [x] `ca.go`: generate the sandbox CA (ECDSA P-256, 10 years, name constraints
      limited to `api.anthropic.com`), then write the key and certificate
      through `WriteRootFile` to `/etc/codecheck-sandbox/ca/`.
  - **Tests:** the constraints work, and a leaf for another host fails
    verification.
  - _Done:_ besides the DNS constraint, the CA excludes every IP range and
    allows no intermediate CAs; a test showed a rogue leaf for a raw IP verified
    without the exclusion. `LoadCA` refuses a mismatched key or a lost
    constraint. Leaves live a day, in memory only (`LeafCache` renews them). The
    writing moved to `CAStep` (below).
- [x] `proxy.go`, an `http.Handler`:
  - Only `CONNECT` gets through, and only to `api.anthropic.com:443` and from
    the configured client address; anything else gets 403, logged.
  - Inside the tunnel, `POST /v1/messages`, `GET /api/claude_code/settings` and
    `GET /api/claude_code/policy_limits` pass (spike S4); log any other path.
  - The proxy terminates TLS with a leaf certificate from the CA.
  - It rejects any request whose auth header differs from the guest placeholder
    `sk-ant-sandbox-placeholder`.
  - It replaces that placeholder with the real key, then forwards over real TLS.
  - Caps on requests and bytes per connection.

  **Tests**, against an `httptest` TLS upstream:
  - allowed host
  - denied host
  - denied source address
  - plain GET refused
  - wrong key rejected
  - placeholder swapped
  - real key never written to the log
  - caps enforced

  - _Done:_ other paths get 403 and a log line (an allowlist), so the canary
    will show anything Claude Code needs beyond the three. Requests need exactly
    one `x-api-key`, equal to the placeholder, and no `Authorization` header.
    Upstream gets no forwarding headers. Caps per tunnel default to 5,000
    requests and 2 GiB, since keep-alive lets a whole review share one tunnel;
    `--max-budget-usd` bounds the spend. A real-binary smoke test on loopback
    refused a forbidden host and an attacker's key and never logged the key.

- [x] `denylog.go`: a JSON-lines denial log under
      `/var/log/codecheck-sandbox/proxy.jsonl`, with rotation at 10 MB.
      **Test:** the format, and rotation.
  - _Done:_ no header values, long fields cut, mode 0600 through a new
    `logging.OpenRotating`. **For M11/M12:** with `DynamicUser=yes`, systemd
    places `LogsDirectory` under `/var/log/private` (root only), so the post-run
    checks read the denial log as root.
- [x] `cli/proxy.go`: the hidden `proxy` subcommand.
  - Flags `--listen` and `--client`. No build mode: the guest build runs with no
    network (spike gate).
  - Reads the key from `$CREDENTIALS_DIRECTORY/api-key`.

  **Tests** cover flag validation and a missing or empty credential.

  - _Done:_ also `--ca-cert` and `--deny-log`; reads the CA key from
    `$CREDENTIALS_DIRECTORY/ca-key`. `--listen` must name one IPv4 address,
    never a wildcard. A missing, empty or placeholder key gets refused without
    the value appearing in the error. Shuts down on SIGTERM.

- [x] `assets/host/codecheck-proxy.service`: `DynamicUser=yes`,
      `LoadCredential=api-key:/etc/codecheck-sandbox/api-key`,
      `ProtectSystem=strict`, `PrivateTmp`, `NoNewPrivileges`,
      `RestrictAddressFamilies=AF_INET AF_INET6`, `After=codecheck-net.service`,
      `BindsTo=codecheck-net.service`. Golden test. Then `ProxyServiceStep` and
      `ApiKeyStep`.
  - _Done:_ the unit also carries `LoadCredential=ca-key:…` (a dynamic user
    can't read a root-only key), `LogsDirectory=codecheck-sandbox`, an empty
    `CapabilityBoundingSet`, `PrivateDevices`, the `Protect*` family,
    `RestrictNamespaces`, `MemoryDenyWriteExecute` and
    `SystemCallArchitectures=native`; `systemd-analyze verify` accepts it. Four
    host steps join `hostnet.Steps` after ufw: `host-proxy-binary` (installs a
    root-owned copy of the running CLI to
    `/usr/local/lib/codecheck-sandbox/bin/`, checked by SHA-256),
    `host-proxy-ca` (generates the CA once, so the plan shows the very
    certificate written; the key shows masked), `host-api-key` (written 0600,
    masked in the plan; refuses anything not shaped like `sk-ant-…`), and
    `host-proxy-service`. `Config.Validate` now also checks every path against
    the manifest allowlist. **For M10:** a new CA means a guest rebuild, since
    the guest trusts its certificate.
  - _Review:_ `/code-review medium` found 8 issues; 7 fixed test-first. When the
    binary, CA or key step applies, `host-proxy-service` restarts the service,
    so the proxy never keeps old code or secrets. A key the wizard supplies
    always gets written, so re-running setup replaces a revoked key. The CA
    check reads the key as root and loads the pair. On enforcing SELinux, the
    binary and unit files get relabelled as they land. A limit of 16 tunnels at
    once joins the per-tunnel caps (which bound a tunnel, not a run). Requests
    the guest cancels log nothing. The denial log stays 0600, since only root
    can reach it anyway. **Pushed back:** no changelog entries yet, since
    nothing a user runs reaches the proxy until M12/M13 wire setup up.

## M8. Guest init and assets (`cmd/cc-guestinit`, `internal/guestinit`, `assets/guest/`)

- [x] `internal/guestinit/config.go`: parse the fixed 4 KB key=value block from
      the raw config device (mode `build`, `review` or `selftest`, plus run
      settings). **Tests:** valid blocks, unknown keys, oversize values, missing
      mode.
  - _Done:_ keys `mode`, `run_id`, `max_budget_usd`, `scope` (`full` or `diff`),
    `base` (a full 40- or 64-hex commit, diff only) and `probe_ports` (selftest
    only). The parser fails closed: exactly 4096 bytes, every line
    newline-terminated, nothing but NULs after the text, values of 128 bytes at
    most, no repeated or unknown keys, and no key outside its mode. `Encode`
    writes the same block for the host. **For M9/M11:** build the config device
    with `guestinit.Encode`.
- [x] `internal/guestinit/review.go`: mounts (`/proc`, `/sys`, `/dev`, a tmpfs
      over writable paths, code disk read-only at `/work`, output disk at
      `/out`), `eth0` at 172.16.0.2 with no default route and IPv6 off, then
      runs `cc-claude` or `cc-selftest` as `agent` through `setpriv`, and writes
      `exit-code` to `/out`. Mounts and commands go through an interface, so
      tests use fakes.
  - _Done:_ the `Sys` interface (mount, files, device read, sync) plus
    `system.Runner`, which gained `Stdout`/`Stderr` writers, `Dir` and `Chroot`
    (`PrivRunner` refuses them on root commands). Drive order: `vda` root, `vdb`
    config, `vdc` code and `vdd` output, for reviews and selftests alike (after
    the code review: a selftest's code disk can sit empty, and its
    `work-read-only` probe then checks the real mount). The code disk mounts
    `ro,nosuid,nodev,noexec,noload` (no journal replay); tmpfs covers `/tmp`,
    `/run`, `/var/tmp` and the agent's 0700 home. The agent runs as uid 10001
    via
    `setpriv --clear-groups --no-new-privs --inh-caps=-all --bounding-set=-all`,
    with a clean environment holding only `PATH`, `HOME` and `CC_*` settings;
    the init (as root) opens `/out/stream.jsonl` and `/out/stderr.log` (0600),
    so the agent can't touch `/out` itself. After the job it writes `exit-code`,
    syncs and unmounts `/out`, since `debugfs` ignores the journal. **For M9:**
    attach drives in that order, and cap the copies off `/out`, since the guest
    caps nothing but the disk size.
- [x] `internal/guestinit/build.go`: as root, copy the base tree from the
      squashfs onto the target disk (keeping owners, modes, setuid and links),
      add the inputs disk's files (`claude`, the plugin, `cc-claude`,
      `cc-selftest`, `cc-guestinit` itself, the CA via
      `update-ca-certificates`), create the `agent` user, and set git's
      `safe.directory`. **Tests:** against a temp-dir tree with fakes for the
      privileged calls.
  - _Done:_ the squashfs lacks `cc-guestinit`, so **the build VM boots a
    one-file initramfs** holding it as `/init` (as in spike S1) and mounts its
    own disks: `vda` the squashfs (read-only), `vdb` config, `vdc` inputs
    (`ro,nosuid,nodev,noexec,noload`), `vdd` the blank target. `CopyTree` keeps
    owners, modes (chmod after chown, so setuid survives), symlinks, hard links,
    device nodes and times, never follows or overwrites anything in the target
    (`O_EXCL|O_NOFOLLOW`, proved by dropping the flags), and drops extended
    attributes, so file capabilities go. Inputs land root-owned with fixed
    modes: `claude`, `cc-claude` and `cc-selftest` in `/usr/local/bin`,
    `cc-guestinit` in `/usr/local/sbin` (review VMs boot it with `init=`), the
    CA in `/usr/local/share/ca-certificates/codecheck-sandbox.crt`, the plugin
    (plain files and folders only) in `/opt/codecheck/plugin`. The target's own
    `useradd` (uid 10001) and `update-ca-certificates` run chrooted with `/dev`
    and `/proc` bound in. A marker, `/etc/codecheck-sandbox/build-complete`,
    holds the run id. **Deviation:** `safe.directory` moves to `cc-claude`,
    since `GIT_CONFIG_NOSYSTEM=1` ignores `/etc/gitconfig`. **For M10:** pack
    the initramfs (a newc cpio of `/init`), lay out the inputs disk with those
    names, check the marker with `debugfs` and hash the disk on the host.
- [x] `cmd/cc-guestinit/main.go`: static build (`CGO_ENABLED=0`); runs as PID 1,
      picks the mode, and always ends with `reboot(LINUX_REBOOT_CMD_RESTART)`,
      even after a panic (spike S1: power-off hangs). **Test:** mode dispatch
      and the deferred reboot through an injectable syscall.
  - _Done:_ the logic lives in `guestinit.RunInit` (dispatch, then sync and
    reboot from a deferred function that also recovers a panic); `main` adds a
    guard that refuses any PID but 1, so running it on a host by mistake can't
    reboot anything. A test builds it with `CGO_ENABLED=0` and checks the ELF
    has no interpreter or shared libraries. The init doesn't reap orphaned
    grandchildren; a VM lives for one job, so zombies cost nothing before the
    reboot. **For M10:** build it the same way and append `panic=1` to the boot
    arguments, so a failed reboot still ends the VM.
- [x] `cc-claude`:
  - fixed flags (spec §6):
    `-p --restricted --strict-mcp-config --tools Read,Grep,Glob,Agent,Skill --allowedTools Read,Grep,Glob,Agent,Skill --plugin-dir … --permission-mode dontAsk --max-budget-usd … --no-session-persistence --output-format stream-json --verbose`;
    never `--bare`
  - the placeholder key, `NODE_EXTRA_CA_CERTS`, the telemetry variables, and
    `GIT_CONFIG_NOSYSTEM=1` and `GIT_CONFIG_GLOBAL=/dev/null`
  - ~~in diff mode, a git allowlist that excludes `--ext-diff`, `--output` and
    `-c`~~ (replaced by spec amendment 9)
  - _Done:_ `assets/guest/cc-claude`, a bash script embedded as `assets.Guest`.
    It checks `CC_MAX_BUDGET_USD`, `CC_SCOPE` and `CC_BASE` against the same
    patterns as the config parser, puts the prompt straight after `-p`
    (`--allowedTools` takes several values and would swallow a trailing prompt),
    runs in `/work/src`, and sets `safe.directory` through `GIT_CONFIG_COUNT`
    (the command scope, which git trusts). **Spec amendment 9** (the
    maintainer's choice, 2026-11-21): the diff prompt points Claude at
    `/work/change/diff.patch` and `/work/change/status.txt`, so the tool list
    never grows. Tests run the script against a stand-in `claude` and check the
    argument vector and environment, plus a text check for `--restricted`,
    `--strict-mcp-config`, the exact `--tools` list, and no `--bare` or `Bash`;
    disabling the budget check failed two of them.
- [x] `cc-selftest`: the eight original probes, plus other host ports, IPv6
      link-local, a Docker-published port when present, DNS, and a spoofed
      source address using `ip addr add` (which the probe should not manage to
      do as `agent`).
  - _Done:_ `assets/guest/cc-selftest`, in bash, using `/dev/tcp` (the image has
    no `nc`). The eight originals, from the safe-deployment plan's selftest:
    `no-direct-internet`, `no-host-ssh`, `no-dns`, `proxy-blocks-github`,
    `work-read-only`, `root-read-only`, `config-hidden` and
    `proxy-allows-anthropic` (the one that must succeed). The extensions:
    `host-port-N` over common service ports, Docker's API and the ports in
    `CC_PROBE_PORTS` (never the proxy's), `docker-bridge-N` on 172.17.0.1,
    `no-ipv6` (no address on `eth0`, link-local included), `no-default-route`,
    `no-spoofed-source` and `no-sudo`. Output: `PASS|FAIL <id> <what>` lines,
    then `SUMMARY n passed, m failed`, exit 1 on any failure. Tests source the
    script (which then runs nothing) to check the verdict logic and the port
    list, which refuses anything but numbers. **For M11/M13:** parse those lines
    from `/out/stream.jsonl` (text, despite the name), report failed probe ids
    to telemetry, and fill `probe_ports` from Docker's published ports when
    Docker runs.
- [x] `assets/guest/vm.json.tmpl` for review and build VMs, with a golden test.
      The build VM has no `network-interfaces` entry; the boot arguments never
      repeat `pci=off` or `virtio_mmio` (spike S2).
  - _Done:_ rendered by `guestinit.RenderVM`, beside the drive constants, so the
    host and the guest share one drive order. Golden files for the review,
    selftest and build VMs under `internal/guestinit/testdata/golden/`
    (`-update` rewrites them). Review and selftest VMs boot the image with
    `rootfstype=ext4 init=/usr/local/sbin/cc-guestinit` and get `eth0` on the
    tap; the build VM boots the initramfs with no root device and no network.
    Every config carries `console=ttyS0 reboot=k panic=1 quiet`. `RenderVM`
    refuses disks, an initrd or a tap the mode doesn't take, paths other than
    plain names inside the jail, 1–8 vCPUs and 256–16384 MiB only. **For
    M9/M10:** stage the files under those names in the jail and pass the
    rendered file to `--config-file`; check it against the real Firecracker
    there.
- [x] `assets_test.go`: when `shellcheck` exists, run it on every script;
      otherwise skip with a message. Also check that `cc-claude` carries
      `--restricted`, `--strict-mcp-config` and the exact `--tools` list, and
      never `--bare`.
  - _Done:_ every file in `assets/guest` with a shebang must start
    `#!/bin/bash`, pass `bash -n`, and pass ShellCheck at style severity when it
    exists. This machine lacks it, so the run went through
    `mise exec shellcheck@0.11.0`, which caught two deliberate SC2016 cases in
    `cc-selftest` (now marked with reasons). CONTRIBUTING says how to run it.
    The flag contract lives in `TestCCClaudeTextContract` (cc-claude task).
    **For M15:** the repository has no CI yet; a workflow should run ShellCheck
    rather than skip it.

## M9. Launch helper (`cmd/cc-launch`, `internal/launch`)

- [x] `launch/runid.go`: run ids must match
      `^cc-[0-9]{8}-[0-9]{6}-[a-z0-9]{6}$`. The run folder sits at
      `/var/lib/codecheck-sandbox/runs/<id>`, and only the CLI writes there,
      through `sudo tee`. **Tests:** valid and invalid ids, and path traversal.
  - _Done:_ a `RunID` type that only `ParseRunID` and `NewRunID` (UTC time plus
    six random characters) make, and `launch.Paths` with every fixed path in one
    place: the binaries in `/usr/local/lib/codecheck-sandbox/bin/`
    (`firecracker`, `jailer`), the kernel and root disk as
    `/var/lib/codecheck-sandbox/{vmlinux,rootfs.ext4}`. First, a refactor:
    `hostnet`'s rule hash moved to `internal/rulehash`, since `hostnet` imports
    telemetry and `cc-launch` must not; `rulehash.Live` takes a `root` switch.
    **For M10/M11:** make run ids with `launch.NewRunID`.
- [x] `launch/verify.go`, in order:
  1. the lock
  2. the kernel and root disk SHA-256 against
     `/var/lib/codecheck-sandbox/images.sha256`
  3. the rule hash against `rules.sha256`
  4. the owner of the `172.16.0.1:3180` listener, from `/proc/net/tcp`, then the
     socket inode, the pid, `/proc/<pid>/cgroup` and the systemd unit
     `codecheck-proxy.service`
  5. the run disks: size caps and the ext4 magic number

  **Tests:** each failure path, using `MemFS` and `FakeRunner`.

  - _Done:_ `Verify(ctx, env, id, build)` returns a `Job` or a `CheckError`
    naming the check (`binaries`, `image-hash`, `rule-hash`, `proxy-owner`,
    `run-disks`); the lock stays with the caller (the command task). It first
    checks that `firecracker` and `jailer` are plain, root-owned files no one
    else can write. `images.sha256` must list exactly the kernel and root disk
    (absolute paths, `sha256sum` format). The proxy check takes every LISTEN
    entry in `/proc/net/tcp` and `tcp6` that covers `172.16.0.1:3180` (wildcards
    included), wants exactly one, and needs every pid holding it in
    `0::/system.slice/codecheck-proxy.service`; checked against this host's real
    `/proc`. The run folder must hold exactly `config.img` (a block for this run
    id, mode matching the request) and the mode's disks, each root-owned, plain,
    within its cap and with its magic number: `code.ext4` (≤ 16 GiB) for reviews
    and selftests; `vmlinux`, `init.cpio`, `base.squashfs` and `inputs.ext4` for
    builds, which skip the image, rule and proxy checks (no image yet, no
    network). **Deviation:** tests use real files in a temp folder (owners,
    symlinks, sizes and magic need them) and a fake `/proc`, not `MemFS`. A
    `hostnet` test keeps `launch`'s copies of the proxy address, unit, table and
    paths in step with `hostnet.DefaultConfig`. **For M10:** write
    `images.sha256` in that format; **for M11:** fill the run folder with
    exactly those files.

- [x] `launch/jail.go`: stage the chroot with read-only bind mounts (shared
      images) and copies (run disks), then build the
      `systemd-run --scope -p RuntimeMaxSec=… jailer …` argv from the spike S1
      flags. **Golden test** of the argv.
  - Keep `--new-pid-ns`; the jailer returns at once, so wait for the scope's
    `cgroup.events` to show `populated 0` before cleanup (spike S1, option b).
    **Test:** cleanup never starts while the fake cgroup still reports
    `populated 1`.
  - _Done:_ `Stage` refuses a jail folder that already exists, binds the
    installed kernel and root disk read-only (bind, then remount
    `ro,nosuid,nodev,noexec`), copies `config.img` and `code.ext4` (or the
    build's four inputs) at 0444, and makes the writable disk itself: a sparse
    `out.ext4` (512 MiB) or build target `rootfs.ext4` (3 GiB), `mkfs.ext4`,
    owned by `fcjail`, 0600. So the CLI never uploads an output disk (a change
    from M11's `disks.go`). `vm.json` comes from `guestinit.RenderVM`. Each mode
    has fixed vCPUs, memory and a time limit (review 60 min, selftest 10, build
    30). The argv adds `--unit=codecheck-<id>`, `--slice=system.slice`,
    `--collect`, and `--parent-cgroup system.slice/codecheck-<id>.scope`, so
    Firecracker's cgroup sits inside the scope that `RuntimeMaxSec` kills and
    `Wait` watches; `fsize` matches the writable disk. `Wait` treats a vanished
    scope as empty, kills the scope with `systemctl kill --signal=SIGKILL` past
    the limit plus a tenth, and returns `ErrTimeout`, or also `ErrStuck` if it
    stays populated 30 s after the kill (the first test run hung on that case).
    `Cleanup` unmounts the binds and removes the jail only when
    `/proc/self/mountinfo` shows no mount left inside it. **Untested on a real
    host:** `--parent-cgroup` inside a scope (spike S1 finding 8 left it open);
    **for M15:** boot a VM and check `systemd-cgls` before trusting it.
- [x] `launch/extract.go`: for each file in a fixed list (`transcript.jsonl`
      capped at 200 MB, `stderr.log` at 5 MB, `exit-code` at 16 bytes),
      `debugfs -R "cat /<f>"`, run as `nobody` through `setpriv`. Then clean up
      the chroot and the run folder. **Tests:** caps and the file list.
  - _Done:_ the guest's names win: `stream.jsonl` (not `transcript.jsonl`),
    `stderr.log`, `exit-code`. `CollectOutDisk` moves the writable disk out of
    the jail into the run folder (root-owned, 0444; copies across filesystems),
    so the jail can go. `Extract` runs
    `setpriv --reuid=65534 --regid=65534 --clear-groups --no-new-privs --inh-caps=-all --bounding-set=-all -- debugfs -R "cat /<f>"`
    into `runs/<id>/result/` (0700, owned by `SUDO_UID`/`SUDO_GID`; files 0600,
    created `O_EXCL|O_NOFOLLOW`). `debugfs` exits 0 for a missing file and says
    so on stderr after its version banner (checked against e2fsprogs 1.47.4), so
    any other stderr line means "missing", and the file stays absent. A file
    over its cap gets deleted and reported as `ErrTooLarge`; past the cap
    `debugfs` dies of SIGPIPE, which a test checks against a real process. A
    build instead needs `/etc/codecheck-sandbox/build-complete` to hold the run
    id (`ErrBuildIncomplete`) and keeps `rootfs.ext4` in the run folder for M10.
    `Tidy` leaves only `result/` (and a build's disk); `RemoveRun` deletes the
    folder once the CLI has read it. **For M11:** read `result/`, then run
    `cc-launch clean <id>`.
- [x] `cmd/cc-launch/main.go`: a single positional run id; it refuses anything
      else and exits with documented codes.
  - _Done:_ three forms only: `cc-launch <id>` (the review or selftest the
    config names), `cc-launch build <id>` (M10 asked for it here) and
    `cc-launch clean <id>` (removes the run folder under the lock). Exit codes,
    in the package comment: 0 done, 1 other, 2 usage, 3 busy, 4 a check refused,
    5 boot failed, 6 timed out, 7 results failed, 8 environment (not root, no
    `fcjail`, or `fcjail` with uid 0), 130 interrupted. `launch.Run` holds the
    sequence: lock (2 s, then busy), verify, stage, boot in the scope, wait,
    collect the disk, remove the jail, extract, tidy. An interruption (SIGINT,
    SIGTERM, SIGHUP) kills the scope and cleans up; a stuck scope leaves the
    jail in place. The VM's serial console goes to `cc-launch`'s stderr as a
    real file descriptor (`Env.Console`), since a pipe from `os/exec` closes a
    second after `systemd-run` returns while Firecracker keeps writing. The
    existing import guard now covers `cc-launch` (two helpers checked). **For
    M11:** stream `cc-launch`'s stderr for live status, and map its exit codes
    to messages.
- [x] `assets/host/sudoers`:
      `%<user> ALL=(root) NOPASSWD: /usr/local/lib/codecheck-sandbox/bin/cc-launch`.
      `LauncherStep` installs the binary root-owned with mode 755, and validates
      the sudoers file with `visudo -cf` before moving it into place.
  - _Done:_ three `hostnet` steps before `host-selinux`. `host-launcher`
    installs `cc-launch` from beside the running CLI binary through a
    `binaryStep` helper now shared with `host-proxy-binary` (hash check,
    recorded folders, relabel). `host-lock` writes
    `/etc/tmpfiles.d/codecheck-sandbox.conf` (`d /run/codecheck-sandbox 0755`,
    `f …/lock 0644`, root) and runs `systemd-tmpfiles --create`, settling M3's
    note; checked with a user-level `systemd-tmpfiles` run. `host-sudoers`
    renders `assets/host/sudoers.tmpl` as
    `<user> ALL=(root) NOPASSWD: …/bin/cc-launch` (a user, not the plan's `%`
    group), writes it to `codecheck-sandbox.new` (sudo ignores names with a
    dot), runs `visudo -cf`, then `mv -f -T` into place, or removes the draft on
    failure. A test runs the real `visudo -cf` on the rendered rule; a broken
    rule fails it. `Deps.User` must match the plain account pattern and not be
    root. The manifest allows the tmpfiles entry and `/run/codecheck-sandbox`;
    spec §3 lists them. Only sudo and sudo-rs read the drop-in: doas and run0
    users get a prompt per run. **For M13:** set `Deps.User` from the invoking
    account. **For M15:** release archives must ship `cc-launch` beside
    `codecheck-sandbox`.

## M10. Guest build (`internal/guest`)

- [x] `guest/build.go` (no network at any point):
  1. Download and verify the base, kernel, Firecracker and Claude Code pins
     (M5).
  2. Create a blank `target.ext4` (3 GB) and a read-only inputs disk: the
     `claude` binary, the plugin from `git archive`, `cc-guestinit`,
     `cc-claude`, `cc-selftest` and the CA certificate. Config block mode
     `build`.
  3. Boot the builder through `cc-launch build <id>`. This separate subcommand
     uses the build VM template only, which has no network device; it takes the
     same lock as reviews. Its own argv validation and tests go into M9.
  4. Check the result, then install the kernel and root disk into
     `/var/lib/codecheck-sandbox/` and write `images.sha256`.

  Progress events come from the streamed serial log. **Tests:** sequence and
  failure handling with fakes; the real build runs in M15.

- [x] `GuestBuildStep`, whose `Check` passes when the image hashes match and the
      pins have not changed since the last build. (Both done through the
      breakdown below; `GuestBuildStep` became `guest-image`.)

Breakdown (2026-11-21; nothing installed Firecracker and the jailer yet, and
`cc-launch` refuses to boot without them):

- [x] **Firecracker binaries:** pin the SHA-256 of `firecracker` and `jailer`
      themselves (taken from the release's own `SHA256SUMS`, inside the pinned
      tarball), and `fetch.FirecrackerRelease` takes just those two members out
      of the tarball, sharing the npm tarball's safe extraction.
  - _Done:_ `pins.Firecracker` gains `FirecrackerSHA256` and `JailerSHA256`,
    checked against the release's `SHA256SUMS`. `extractMembers` replaces the
    npm tarball's single-file extraction: it refuses the whole tarball on any
    unsafe entry, caps and hashes each member, and moves them into place only
    once all pass. A throwaway test fetched the real v1.18.0 release through it.
- [x] **Initramfs** (`guest/initramfs.go`): a newc cpio holding `/init`
      (`cc-guestinit`) and `/dev/console`, so the builder's serial log shows.
  - _Done:_ `guest.Initramfs(init)` writes `dev` (0755), `dev/console` (char
    5:1, 0600) and `init` (0755), all root with zero mtimes, so the bytes stay
    reproducible. Tests parse it and check it with the real `cpio -itv`. **Real
    boot, as a normal user:** the pinned kernel under Firecracker v1.18.0 ran
    the real `cc-guestinit` from it as PID 1, which printed
    `cc-guestinit: reading /dev/vdb: … no such file` on the serial console (no
    config disk attached) and rebooted; Firecracker exited 0.
- [x] **Inputs disk** (`guest/inputs.go`): lay out the names `guestinit.Build`
      expects, then `mkfs.ext4 -d` as the user.
  - _Done:_ `StageInputs` writes `claude`, `cc-guestinit`, `cc-claude` and
    `cc-selftest` (from `assets.Guest`), `ca.crt` and `plugin/`, unpacking the
    `git archive` output with only plain files and folders, nothing escaping,
    and 64 MiB at most. `MakeInputs` stages in a fresh folder, sizes the disk at
    the files plus a quarter plus 32 MiB, runs `mkfs.ext4 -q -F -L cc-inputs -d`
    as the user, and removes the staging folder. `lookTool` also searches
    `/usr/sbin` and `/sbin`, which some distributions leave off a user's PATH.
    Tests build a real disk and read it back with the real `debugfs`; a
    throwaway test staged the real archive of the pinned CodeCheck commit (12
    files, pax header skipped).
- [x] **Launch client** (`launch/client.go`): run `cc-launch` through the
      privilege tool with its console streamed and its exit code kept; M11
      reuses it.
  - _Done:_ `system.PrivRunner.RunStreaming` wraps a root command for the
    privilege tool and streams its stderr, keeping the first 4 KB to spot an
    expired login (`ErrLoginExpired`). `launch.Client` has `Run`, `Build` and
    `Clean`, returns `*ExitError` with a plain-language meaning for each exit
    code, and the codes now live in `launch` for both sides. The import guard
    still passes.
- [x] **Build** (`guest/build.go`): the four steps above, plus installing the
      images, `images.sha256` and a build stamp, then `cc-launch clean`.
  - _Done:_ `Builder.Build` takes its inputs through a `Sources` interface.
    `PinnedSources` reuses a cached file that matches its pin. The Ubuntu base
    needs `SHA256SUMS` with a good signature naming the pinned hash before the
    image downloads, through a new capped, HTTPS-only `Downloader.Get`. The
    builder writes `inputs.ext4`, `init.cpio` and `config.img` (mode `build`, a
    fresh run id) into the user's cache, then installs the five run files
    root-owned into a new run folder and calls `cc-launch build`. It hashes the
    resulting `rootfs.ext4`, moves it to `/var/lib/codecheck-sandbox/`, installs
    the kernel, and writes `images.sha256` (the installed files' actual hashes)
    and `build.json`, a stamp of every input: the pins, the CA, `cc-guestinit`
    and the guest scripts. Every path out after the run folder exists runs
    `cc-launch clean`. Tests drive it with fakes, a real `mkfs.ext4` and the
    real signed Ubuntu sums (a failed signature stops before the image
    downloads). **For M13:** point `GuestInit` at the `cc-guestinit` shipped
    beside the CLI, and stream the console to the progress view.
- [x] **Steps** (`guest/steps.go`): `guest-firecracker` and `guest-image`.
  - _Done:_ both in `PhaseGuest`, registered with telemetry, with the fetch and
    the build passed in as functions. `guest-firecracker` passes when both
    installed binaries match their pins, and installs them with
    `install -D -m 0755 -o root -g root -T`. `guest-image` passes only when
    `build.json` equals what the current inputs would build, and the kernel and
    root disk match both `images.sha256` and the stamp. So a new pin, CA (M7's
    note), `cc-guestinit` or guest script wants a rebuild. Apply records each
    file it created; Undo removes recorded files, then empty recorded folders.
    **For M13:** wire `Deps` (cache under `~/.cache/codecheck-sandbox/build`,
    the shipped `cc-guestinit`, a `launch.Client` with the console) into `setup`
    and `rebuild`.

## M11. Review pipeline (`internal/review`)

- [x] `review/source.go`:
  - Clone a URL or local path into `~/codecheck-work/<name>-<ts>` (`--no-local`
    for paths).
  - `--pr N` fetches `pull/N/head`.
  - `--base REF`, or the merge base with the default branch, sets diff mode.
  - In diff mode, after `harden.go`, write `git diff <base>` and
    `git status --porcelain` (run through `system.Runner` with a clean
    environment) to `change/diff.patch` and `change/status.txt` beside the clone
    (spec amendment 9).

  **Tests** use local git repos in `t.TempDir()`.

  - _Done:_
    `review.Prepare(ctx, runner, workRoot, Source{Target, PR, Base}, now)` makes
    `<workRoot>/<name>-<UTC time>` (0700) and clones into `src/` with
    `--no-local --template= --no-recurse-submodules`. A pull request checks out
    `refs/pull/N/head` detached, with its merge base against `origin/HEAD` as
    the baseline; `--base` resolves the ref (then `origin/<ref>`) and takes the
    merge base with HEAD. After hardening, a diff review writes
    `git diff --no-ext-diff --no-textconv --no-color <base>` and
    `git status --porcelain` to `change/`. Refused: anything but `https://` or
    an existing folder (`http`, `ssh`, `user@host:`, `ext::`, a leading `-`), a
    ref with a leading `-` or odd characters, `--pr` with `--base`, and an
    unknown base. Tests use real repositories, including a bare origin with
    `refs/pull/7/head`.

- [x] `review/harden.go`: rewrite `.git/config` to a clean minimum (core
      settings and remote only), and remove `.git/hooks`. **Test:** a planted
      `diff.external` and a hook both disappear.
  - _Done:_ `.git/config` keeps only `[core]` (and `extensions.objectformat` for
    a SHA-256 repository, which git needs to read it); `.git/hooks` and
    `.git/config.worktree` go. **Deviation:** no remote either, since its URL
    can carry a token (`https://user:token@…`) and the VM never fetches.
    `review.git` runs host-side git with hooks off, `core.fsmonitor=false`,
    HTTPS-only transport (file only for a local source), no system or global
    config, and a clean environment. Tests use real git 2.56: planted
    `diff.external`, `core.fsmonitor`, `core.pager`, a tokened remote, a hook
    and a worktree config all disappear, and `git log` still works, for SHA-1
    and SHA-256 repositories.
- [x] `review/disks.go`: the code disk via `mkfs.ext4 -d` (unprivileged), sized
      from `du` plus 30%, with the clone at `src/` and any diff files at
      `change/`; the config block from `guestinit.Encode` (fixed 4 KB, no
      secrets: mode, budget, scope, baseline; the prompt lives in `cc-claude`);
      and a blank output disk. **Tests** run against small fixtures when
      `mkfs.ext4` exists.
  - _Done:_ `MakeRunFiles(ctx, runner, dir, codeDir, cfg)` writes `config.img`
    and `code.ext4`. The disk packs `codeDir` (now `Dir/code`, holding `src/`
    and `change/`; `Prepare` moved the clone there so the disks can sit beside
    it), sized at the files plus 30% plus 16 MiB, refused past `cc-launch`'s 16
    GiB cap. A selftest gets an empty `src/`. **No blank output disk:**
    `cc-launch` makes it since M9. Two shared helpers came out of this:
    `system.LookTool` (from `guest`) and `launch.StageRun`, which M10's builder
    now uses too, to install a run's files root-owned. Tests build real disks
    and read them back with `debugfs`.
- [x] `review/postrun.go`, from the extracted files:
  - the result event (`subtype`, `is_error`, `total_cost_usd`)
  - refusal patterns
  - new proxy denials since the run started
  - the exit code
  - `report.md` and `summary.json`

  **Tests** use fixture transcripts: success, budget stop, refusal and empty.

  - _Done:_ **Proxy denials:** the log sits in `/var/log/private` (root only)
    and the sudo rule covers `cc-launch` alone, so `cc-launch` (holding the
    one-VM lock) now copies the denials logged since its boot (`Job.Started`)
    from the log and its last rotation, capped at 1000 and re-encoded, into
    `result/proxy-denials.jsonl`, and a `hostnet` test keeps the proxy unit's
    `--deny-log` path in step. **`Analyse(dir, mode)`** reads the result event
    (subtype, `is_error`, cost, turns, duration, `permission_denials`), counts
    `Task`/`Agent` calls as sub-agents, flags refusal phrases, counts denials
    with up to ten hosts, reads `exit-code`, and for a selftest the `PASS`,
    `FAIL` and `SUMMARY` lines. Outcomes: `ok`, `budget`
    (`error_max_budget_usd`, a subtype checked in the pinned binary), `refused`,
    `error`, `incomplete` (no exit code, result or summary) and `failed` (a
    probe got out). `WriteReport` writes `report.md` (the result text, or an
    explanation) and `summary.json` at 0600 in a 0700 folder.

- [x] `review/run.go`: write the run folder through `sudo tee`, call
      `sudo -n cc-launch <id>`, and stream status events from the VM's serial
      log.
  - Live status shows elapsed time and VM state (spec §2, as amended); cost
    appears in the final summary from `postrun.go`.
  - _Done:_ `Pipeline.Review(ctx, Options{Source, BudgetUSD})` and
    `Pipeline.Selftest(ctx, ports)` run the whole sequence: prepare (or an empty
    code folder for a selftest), `MakeRunFiles`, `launch.StageRun` (root-owned
    copies, the "sudo tee" step), the launcher, then copy the results back.
    `report.md`, `summary.json` and the transcript, stderr and denials go into
    `<reports>/<name>-<UTC time>` (0700, files 0600), with `cc-launch clean` and
    the work folder removed on every way out. Results that came back after a
    failed run (a timeout) still get analysed and reported, and the launcher's
    error comes back too. A `statusWriter` on the console reports
    `preparing → booting → running → finished → collecting → done`, keyed to
    `cc-guestinit`'s own lines for this run id; each `Status` carries the start
    time, so the interface ticks elapsed time itself. **For M13:** build
    `Launcher` from `launch.Client` with the console, and add `--prompt` and
    `--cwe`: today the config block has no key for them and `cc-claude`'s prompt
    is fixed, so they need a validated config key and `cc-claude` support.

## M12. Interface (`internal/theme`, `internal/tui`)

- [x] `theme/theme.go`: Lip Gloss adaptive palette, plus the styles for sidebar,
      panels, ✓ ✗ ⣾ · and keys. Test: renders at the ASCII profile.
  - _Done:_ `theme.New(isDark)` picks each colour with `lipgloss.LightDark`;
    `Mark(State)` gives ✓ ✗ ▸ ⣾ ·, `KeyHelp` the `[Enter] run   [q] quit` line,
    and `Panel`/`AlertPanel` a rounded box of an exact width with its title set
    into the top edge (Lip Gloss v2 draws no border titles). Tests run the
    output through `colorprofile.Writer` at the ASCII and true-colour profiles.
    **Versions** (each at least two weeks old): bubbletea v2.1.1, bubbles
    v2.2.1, huh v2.0.3, lipgloss v2.0.6, glamour v2.0.1, and teatest v2 at
    `c83711a` (March 2026); each task adds the ones it first imports. **Screen
    tests:** golden files hold each screen's view as plain text at 100×30
    (colour codes stripped), and teatest drives the key-press flows; raw teatest
    output records the renderer's escape sequences, which would break on any
    renderer change.
- [x] `tui/app.go`: the root model that routes engine events to screens. Quit
      through `q` or Ctrl-C asks for confirmation during root steps.
  - _Done:_ `tui.New(Config)` takes the title, theme, sidebar entries, the
    ordered steps and a `RunFunc` (a closure over `step.Run`; the `App` fills in
    `Events`, and later `Confirm` and `Elevate`). The engine runs on its own
    goroutine; **one listener** at a time reads the next event or the run's end,
    and since the engine blocks on each event until read, every event reaches
    `Update` before the run's end does. "Root step" means the current step's
    plan says `NeedsRoot` and it hasn't finished; quitting then asks first,
    otherwise it quits at once. Quitting cancels the engine's context and leaves
    `ErrQuit` in `Err()`. Tests run the model through a small synchronous
    harness (each Cmd on a goroutine, its message back through `Update`), so
    they can inspect the model between messages.
- [ ] `tui/sidebar.go`, `tui/steplist.go`, `tui/confirm.go` (commands, the `d`
      key opens a viewport of files, Enter, `s`, `q`), `tui/progress.go`,
      `tui/failure.go` (cause, fix, `r` retry). Each gets a `teatest` golden
      test at 100×30.
  - _Done:_ The frame matches the spec §2 mock-up: the title set into a rounded
    border, an 18-column sidebar, and the current phase's steps with the
    screen's body below and the help line pinned to the bottom. **Confirm:** the
    engine's `Confirm` hands the plan over a request channel (read by the same
    single listener) and waits; the panel lists each command as a shell would
    read it and each file as `write PATH (MODE, N bytes)`, in the alert colour
    when the plan needs root. `d` opens a viewport with every command and each
    file's exact bytes; Enter there does nothing, so nothing gets approved
    unseen. **`s` declines**: the engine has no optional steps, so a declined
    step ends the run with `step.ErrDeclined`, and the failure screen says so.
    **Progress** draws a static bar (`ViewAs`) from the latest event.
    **Failure** shows the cause and a fix: an error that implements `tui.Fixer`
    brings its own, and known sentinels (login expired, no privilege tool,
    declined, still failing) get set text. **`r` retries** the whole run;
    finished steps pass their checks and get skipped. Goldens live in
    `internal/tui/testdata/` (`go test ./internal/tui -update` rewrites them);
    every screen test also checks the 100×30 bounds.
- [x] `tui/sudo.go`: on a `NeedsSudo` event, hand over through
      `tea.ExecProcess(sudo -v)`, then start the keepalive. A unit test checks
      the message flow. The manual checklist goes in `docs/manual-tests.md`.
  - _Done:_ `Config.Handover` (nil leaves the engine's `Elevate` unset) holds
    `Exec`, which hands the terminal over, and `KeepAlive`.
    `NewHandover(tool, runner)` wires `tea.ExecProcess(LoginCommand(tool))` and
    `system.StartKeepAlive`. **`LoginCommand`:** `sudo -v -p "<who asks>"` for
    sudo and sudo-rs, and `<tool> true` for doas and run0. The engine's
    `Elevate` travels over the same request channel as `Confirm`; a good login
    restarts the keep-alive, cancelling the previous one, and quitting stops it.
    Keep-alive failures just get drained: a lapse surfaces as `ErrLoginExpired`
    on the next root command, and the engine asks for another handover (M2).
    While the tool holds the terminal, the main pane says it waits for the
    password. `docs/manual-tests.md` holds the hand checks (prompt, wrong
    password, Ctrl-C, lapse, quitting).
- [x] `tui/forms.go`: `huh` forms for budget, reports folder, VM size and API
      key. The API key field uses `EchoModePassword`, and its validator calls
      `/v1/models` through an injectable client. Tests cover the validators.
  - A telemetry consent step: default "No", with a viewport showing a sample
    payload rendered from real event structs. **Test:** the default stays off,
    and the sample holds no field outside the event types.
  - _Done:_ **`DetailsForm(&Details, FormDeps)`**: page one asks for the key
    (`EchoModePassword`); page two for the budget and reports folder. The key
    validator checks the format first (errors never repeat the key), then
    `FormDeps.CheckKey`; huh validates on Enter and again on blur, never per
    keystroke, so the validator remembers its last answer and calls Anthropic
    once per key. `KeyChecker` lists models from the host, with a 10-second
    limit and plain-words errors for 401, 403 and others. The call blocks the
    form while it runs. `ParseBudget` takes `25`, `$25` or `US$25`, from above
    zero up to US$1,000 (`MaxBudget`). `ExpandReportsDir` expands `~` and
    refuses relative paths, `/` and the system's own folders. **Consent:**
    `tui.Consent` starts on "No"; `y` or → picks yes, and Enter confirms. A
    filled or hollow dot marks the choice where colour can't. Its viewport shows
    `SamplePayload`: one event of each type from `telemetry.Sample`, passed
    through `telemetry.Payload`, the function `Capture` now uses itself, so the
    screen matches what gets queued. A test checks that `Payload` matches the
    queue, and the sample's step ID stays tied to a real host step through a
    `hostnet` test. **Approved 2026-11-22:** the maintainer signed off the
    consent wording and layout (`internal/tui/testdata/consent.golden`). **VM
    size dropped** (maintainer's choice, 2026-11-22; spec amendment 10):
    `cc-launch` fixes each mode's shape, so the form no longer asks. **For
    M13:** `FormDeps.Home` must hold the user's home folder.
- [x] `tui/doctor.go` (a results table), `tui/review.go` (status, then the
      Glamour report), and `tui/uninstall.go` (a confirm list). Golden tests.
  - _Done:_ **`DoctorView(theme, rows, width)`** prints a Lip Gloss table
    (static output, so not the interactive bubbles table) with a tally, sized to
    its content and capped at the width. **`tui.Review`** runs a `ReviewFunc` (a
    closure over `review.Pipeline`) on its own goroutine and shows the target,
    the live state from `Pipeline.Status`, a status list and the elapsed time,
    ticking each second. Once done, it shows the outcome, cost, sub-agents,
    warnings and folder, then `report.md` through Glamour in a viewport.
    **Quitting a running review** asks, cancels, then waits for the pipeline to
    shut the VM down and run `cc-launch clean` before it quits. **Terminal
    safety:** `report.md` quotes code the model read, so `sanitise` removes
    whole escape sequences (payload too), stray control characters, invalid
    bytes and bidirectional overrides before Glamour sees it; error text and
    doctor details get the same. The confirm panel instead spells such bytes out
    (`\x1b`, `\u202e`) through `visible`, since the preview must show every byte
    that runs or goes on disk. **`tui.Uninstall`** lists what goes (manifest
    items marked created, plus reports with `--purge`) and what stays (adopted
    items and the reports folder). Enter confirms; `q`, `n` or Esc cancels.
    **Fixed on the way:** running the tests three times showed that, after a
    quit, the cancelled engine's own end could replace `ErrQuit` with
    `context.Canceled`; a quit now sticks, and a direct test checks it.
- [x] `tui/plain.go`: a line printer for `--plain`, `--yes` or when no TTY
      exists. Golden test of a full fake run.
  - _Done:_ `RunPlain(ctx, PlainConfig)` prints `charmbracelet/log` lines
    without timestamps through a `colorprofile.Writer`, so piped output carries
    no colour codes. Events and approval questions pass through one loop, so
    lines come out in the engine's order. Plans print as `# cmd` for root and
    `$ cmd` for the user's own. Progress prints once per new tenth.
    **Approval:** `--yes` approves everything; otherwise `PlainConfig.In`
    answers `Run <step>? [y/N]` (only `y` or `yes` counts, and end of input
    means no). With neither, a plan stops the run with `ErrNeedsYes`, since the
    engine treats a nil `Confirm` as approval. **For M13:** pass `os.Stdin` as
    `In` for `--plain` on a terminal, nil when stdin has no terminal; `Elevate`
    there runs the login command straight on the terminal.

## M13. Commands (`internal/cli`)

- [x] `setup`: builds the step list (phases from spec §7) and runs it through
      the engine, with the TUI or plain mode. `--yes` takes its answers from
      flags, `config.toml` and `CODECHECK_API_KEY`, and fails fast when anything
      goes missing. **Test:** a full dry run on a fake host prints every planned
      command and changes nothing (`FakeRunner` sees no `Root` writes).
  - **Kernel fallback** (maintainer's choice, 2026-11-22): when the pinned
    kernel URL fails, setup says the upstream file may have moved and accepts
    `--kernel FILE`, still checked against `pins.Kernel.SHA256`; a file with any
    other hash gets refused. **Tests:** a failing download suggests the flag; a
    matching file installs; a mismatched file gets refused.
  - _Done:_ **`internal/setup`** assembles the steps for setup, doctor and
    uninstall: platform checks, the new **components step** (`distro`: probes
    one tool per package, installs only the missing ones, records only those as
    created, and `Undo` removes recorded names that pass `CheckName`), the host
    steps and the guest steps. Its dry-run test on a bare fake host reaches all
    18 steps past the platform checks (14 planned, 4 not needed there) and runs
    no command that writes; it caught that `setup.Deps` must pass hostnet's
    `Executable` through. **Guest:** `PinnedSources.KernelFile` (`--kernel`)
    copies a file only when it matches the pin; a failed download wraps
    `ErrKernelUnavailable` with a hint at the flag. The build and its stamp
    follow the chosen CodeCheck commit (`WantStamp(…, commit)`; `config.toml`
    or, later, `rebuild --commit`). **The command:** it refuses root, applies
    `--budget` and `--reports-dir`, and checks `--kernel`. On a terminal it asks
    "Your details" (`tui.DetailsForm`) and then, if consent resolves to `Ask`,
    shows the consent screen; Ctrl+C at either stops before anything changes.
    `--yes`, plain mode and pipes take the key from `CODECHECK_API_KEY` and fail
    before any step without it (a dry run needs none). It saves `config.toml`,
    builds the steps through `cli.SetupHost` (fakes in tests: steps, manifest
    store, lock), takes the footprint lock (absent before the first install),
    and runs the engine on `tui.App` or `tui.RunPlain`. Created items merge into
    the manifest even when a step fails, so uninstall finds them. A clean run
    ends with the selftest. `step_finished` events reach telemetry through a
    per-command event sink, captured after the command once consent has settled.
    **Real check:** `setup --dry-run --plain` on this laptop passed every
    platform check and printed the components, jail user, jailer folder, rules,
    NetworkManager and tap plans, then stopped at the ufw check, which needs
    root to read ufw's rules and had no terminal for the password. **For M15:**
    a real interactive setup.
- [x] `doctor`: runs every `Check`, the image and rule hashes, and template
      drift (re-render, then compare with installed). It exits 1 on any failure.
      **Tests:** healthy and drifted fake hosts.
  - _Done:_ The hashes and drift already live in the steps' own checks: the host
    steps compare each installed file with what they render now, and
    `guest-image` checks `images.sha256` and the stamp. So `doctor` runs every
    step's `Check` from the same `SetupHost` as setup and shows
    `tui.DoctorView`, coloured only on a terminal (`colorprofile`). A check that
    reports the privilege login lapsed gets one password prompt, then a retry; a
    check that can't run shows "couldn't check" and counts as failed. **Real
    check:** on this laptop, before setup, it passed the platform checks, listed
    every missing part, and exited 1. **For M14:** the `environment_profile`
    telemetry event (spec §11, once per setup and doctor) still needs building
    from the platform facts.
- [x] `doctor --bundle [--out FILE]`: list the files first, then write a
      redacted `.tar.gz` of recent logs, `doctor` output, versions and the
      environment profile. **Test:** a planted key in a log never reaches the
      archive.
  - _Done:_ The bundle holds `doctor.txt` (the table, without colour), the
    current and previous log files, `versions.txt` (the CLI, Go and every pin,
    with the chosen CodeCheck commit) and `environment.txt` (architecture, CPUs,
    kernel release and the os-release ID, ID_LIKE, VERSION_ID and PRETTY_NAME).
    `redactBundle` replaces anything shaped like an Anthropic key (`sk-ant-…`,
    any kind) and the home folder's path (`~`), on top of the log's own
    Redactor. It lists the files first, writes 0600 and never overwrites
    (`O_EXCL`); it succeeds whatever doctor found, since a failing host needs
    the bundle most. Switching the key pattern off made the leak test fail.
    **Logging (M3a's obligation):** the command wrapper opens the log through
    `Env.OpenLog` (`logging.New` in the real process, nil in tests) with a fresh
    `Redactor`, logs each command's start and outcome, and hands both to the
    command through its context. Setup registers the API key with the redactor
    the moment it has one, and logs each step's outcome; a test with a failing
    step whose error quotes the key failed until that registration went in.
- [x] `telemetry on|off|status`: change and show consent; `off` deletes the
      install id and the queue. **Tests:** each subcommand against a temp config
      folder.
  - _Done:_ **`cli.Env`** holds what commands take from the process (files,
    environment, home, whether stdin and stdout reach a terminal, stdin);
    `ProcessEnv()` reads the real one, and `NewRootCommandEnv(env, factory)`
    lets tests give every command a fake home on a `MemFS`. **Real telemetry:**
    `realTelemetry(env)` replaces M3a's always-`Noop` placeholder: it resolves
    consent (`DO_NOT_TRACK`, `--no-telemetry`, the stored setting, `--yes`, the
    terminal), treats `Ask` as off outside setup's consent screen, and only on
    `On` makes the install id and the PostHog client. A config that won't load
    means off, never a failed command. `telemetry` alone and `telemetry status`
    say on or off and why; `on` stores consent and makes the install id; `off`
    stores the refusal and deletes the id and the queue. **Logging** moves to
    the setup task, where it first matters, behind an injectable opener, since
    tests run on an in-memory home.
- [x] `selftest`, `canary`: a run in mode `selftest`, or the canary repo (from
      `assets/canary/`) as a review with budget 5; then their pass rules (spec
      §7). **Tests** use fixture outputs.
  - _Done:_ The spec gives no exact pass rules, so these got set here.
    **Selftest** passes only with outcome `ok` and no failed probe; a failed
    probe names itself in the error. Extra probe ports come from `--port`
    (repeatable) plus `listeningPorts`, which reads `ss -Hltn` and keeps ports
    bound to every address or to the tap's (`172.16.0.1`), dropping loopback,
    other interfaces' addresses and the proxy's 3180; at most 15, since the
    guest's settings value holds 128 bytes. **Canary:** `assets/canary/` holds a
    Flask `app.py` with a planted SQL injection and a README; the command writes
    it to `~/codecheck-work/canary-src` as a one-commit git repository (git with
    no hooks, no system or global config and no signing), reviews it with budget
    5 and `--cwe 89`, then removes it. It passes only when the outcome reads
    `ok`, the proxy refused nothing (so Claude Code needs no host beyond the
    allowlist), and `report.md` names CWE-89. Both commands share `runVerify`:
    the review screen on a terminal, or status lines otherwise.
- [x] `review`: flags from spec §8. **Test:** argument validation, and the
      run-folder contents.
  - **`--prompt` and `--cwe`** (maintainer's choice, 2026-11-22: add both).
    CodeCheck's skill (pinned `3231a0d`) already reads both from the request's
    words, so they only add text to `cc-claude`'s prompt:
    - `--cwe N`, repeatable, digits only (1–5 of them). It adds "Hunt CWE-N
      first." The skill treats a named CWE as a priority, not a limit, and the
      usage docs must say so.
    - `--prompt TEXT`: one line, at most 1,000 bytes, printable characters only,
      refused otherwise (not trimmed). It gets appended as a clearly marked
      request from the user, which can name a sub-folder, a threat model or a
      deliberate narrowing.
    - **Both sides check:** new `guestinit.Config` keys (`cwes`, `prompt`;
      review mode only), held to the same rules by `Parse` and by `cc-claude`,
      which quotes the text and never evaluates it. **Tests:** host validation,
      `Encode`/`Parse` round trips and refusals (newline, control bytes,
      over-long text, a CWE in selftest mode), and the `cc-claude` assets test
      for the composed prompt. Telemetry sends neither.
  - _Done:_ **`review <path|url>`** with `--pr`, `--base`, `--budget`, `--cwe`
    (repeatable; `89` or `CWE-89`) and `--prompt`. `reviewOptions` checks
    everything before anything runs, with the same rules the guest applies
    (`guestinit.ValidateCWEs`, `ValidatePrompt`, `config.NormaliseBudget`); the
    budget defaults to `budget_usd` from `config.toml`. **Guest:**
    `guestinit.Config` gains `CWEs` and `Prompt` (`cwes` and `prompt` keys,
    review only; the prompt may take 1,000 bytes, every other value stays at
    128), `jobEnv` passes `CC_CWES` and `CC_PROMPT`, and `cc-claude` checks both
    again on its own (byte length, control characters, C1 codes and bidi
    overrides as UTF-8 bytes, inside a function with a local `LC_ALL=C`, so
    Claude Code keeps its locale). It adds "Hunt CWE-89 and CWE-79 first." and
    the user's text between `<<<` and `>>>` markers, always inside one quoted
    argument. **Wiring:** `cli.Sandbox` (a fake in tests, `realSandbox` in
    production) runs `review.Pipeline` with `launch.Client` through the
    privilege tool; sudo and sudo-rs use the sudoers rule, while doas and run0
    first get the password handover on the terminal plus the keep-alive. A
    terminal gets `tui.Review`; `--plain` or a pipe gets a status line per
    state. **Exit code:** 0 only for `ok`; any other outcome prints the summary
    and report folder, then exits 1 (`ErrOutcome`). Usage docs and the changelog
    cover the flags, the CWE priority and the exit code. **Found on the way:**
    writing files had decoded three `\u202e` escapes (two in M12's code, one in
    this plan) into raw bidi overrides; `internal/repocheck` now fails the build
    on any raw bidi control. **For M15:** check doas and run0 reviews for real
    (the keep-alive must outlast an hour-long run before `cc-launch clean`).
- [x] `rebuild [--commit SHA]`: runs `GuestBuildStep`, forced.
  - _Done:_ It takes the `guest-image` step from the same `SetupHost`, wraps it
    so its first check fails (the check after Apply runs for real), and runs it
    through the engine with the usual confirm, password handover, lock and
    manifest. `--commit` takes only a full hash (40 or 64 hex characters); the
    build and its stamp use it, and `config.toml` keeps it only after a
    successful build, so a commit that fails to fetch leaves the old one in
    place. It refuses root, like setup.
- [x] `uninstall [--purge]`: reverses the manifest, falls back to a footprint
      scan, and keeps reports unless `--purge`. **Test:** a fake host after
      setup ends clean, and adopted items stay.
  - _Done:_ It lists what goes and what stays (`tui.Uninstall` on a terminal,
    lines otherwise), needs Enter or `--yes` (`--dry-run` only lists), takes the
    lock, and runs `step.Uninstall` on the same screens as setup. Each step gets
    only its created items, so adopted packages and users stay. A clean run
    removes the manifest (root `rm -f`); a failed step leaves it, so a second
    run picks up the rest. `--purge` also removes the reports folder,
    `~/codecheck-work` and the build cache. **Footprint scan:**
    `hostnet.Footprint` and `guest.Footprint` list every item their steps can
    create, from the same config the steps use, and a test in each hands those
    items to the owning step's `Undo` and checks it acts on each one. Without a
    manifest, uninstall keeps the files and folders that exist (a root-only
    folder counts), the jail user if it exists, and a step's units, tap or table
    when that step left a file; never a package, and never a firewalld or ufw
    allowance, since nothing then says setup added them. **Test hygiene:** once
    commands did real work, old tests that built the real environment had
    started writing a log into the home folder of whoever ran them (I removed
    the one this laptop got); a `TestMain` in `internal/cli` and
    `cmd/codecheck-sandbox` now points `HOME` and the XDG folders at a temporary
    folder and sets `DO_NOT_TRACK`, and those tests use the fake environment or
    a failure that touches nothing.
- [x] `config.go`: `~/.config/codecheck-sandbox/config.toml` (budget, reports
      folder, CodeCheck commit, telemetry). Hand-rolled TOML subset or
      `BurntSushi/toml`. **Test:** round trip.
  - _Done:_ its own package, `internal/config`, since setup, review, doctor and
    the telemetry wiring all read it. `BurntSushi/toml` v1.6.0 (December 2025).
    Keys: `budget_usd`, `reports_dir`, `codecheck_commit` and `telemetry`
    (absent until the consent question gets answered). `Load(fsys, path, home)`
    gives the defaults for a missing file or missing keys, and refuses unknown
    keys, wrong types and invalid values. `Save` checks the same, then writes
    0600 into a 0700 folder. `Path` and `StateDir` follow `XDG_CONFIG_HOME` and
    `XDG_STATE_HOME` when they hold absolute paths. The budget and reports rules
    moved here from `tui`, so the form, `--yes` and `review` share them:
    `NormaliseBudget` accepts what cc-launch and the guest accept (up to four
    digits and two decimals, above zero, at most US$1,000). `ExpandReportsDir`
    refuses control characters, but anything inside the user's home passes,
    which matters where homes live in `/var/home` (Fedora Silverblue).

## M14. Docs

- [x] Complete every `docs/usage/` page against the built tool: requirements,
      install (`go install ./cmd/...`, then `codecheck-sandbox setup`), the
      setup walkthrough with screenshots or captured screens, each command and
      flag, unattended mode, troubleshooting by failing step, privacy and
      telemetry (the exact event list), and uninstall. Remove every "planned"
      marker or keep it only for deferred items.
  - _Done:_ Each page checked against the code. The setup page embeds the
    confirm screen from `internal/tui/testdata/confirm.golden` as a captured
    screen (text, so it needs no image upkeep; refresh it if the golden file
    changes). The privacy page lists all eight events with every property and
    its allowed values; `canary` sends no `review_finished`, so the page says
    "once per `review`". Only the release-binaries "Planned" note stays. **Found
    while writing it:** nothing sent `launch_refused`, and cc-launch's single
    refusal code 4 hid which check refused. **Decided 2026-12-05 (the maintainer
    chose option A):** cc-launch now exits 9 (image hashes), 10 (firewall
    rules), 11 (proxy listener) or 12 (run disks), keeping 4 for the binaries
    check; the CLI's command wrapper maps those and 3 (lock) to the event's
    reason, with 4 sent as "other". The troubleshooting table lists the new
    codes.
- [x] Complete `docs/architecture.md`: diagrams of the host footprint, the boot
      and review flow, and trust boundaries; check each claim against the code.
  - _Done:_ Added Mermaid diagrams of the host footprint (by owner, from the
    manifest allowlist and `launch.DefaultPaths`) and the trust boundaries; the
    review sequence now lists all six pre-boot checks, and the privilege text
    covers doas and run0. **Found while checking:** uninstall left the proxy's
    deny log in `/var/log/private/codecheck-sandbox` (the unit's
    `LogsDirectory`); the proxy step's undo now runs
    `systemctl clean --what=logs` (fixed test-first). Also documented that even
    `--purge` keeps `~/.config` and `~/.local/state`. The Mermaid CLI couldn't
    run here, so the diagrams get their first render on GitHub.
- [x] `README.md`: final quick start and limits (Linux with KVM, x86_64, one VM
      at a time). Fill in `CHANGELOG.md` `[Unreleased]`.
  - _Done:_ The status banner now says every command works but nothing has run
    end to end on a real host yet (M15 changes that). The limits name the
    60-minute review cap and the lock: a second run waits 2 seconds, then stops
    with exit 3. **For M15:** once the integration run passes, soften the banner
    and add release-binary install steps when a release exists.
- [x] `.github/workflows/pins.yml`: a weekly scheduled check (plus manual
      `workflow_dispatch`) that every pinned download URL in `internal/pins`
      still answers, and that the guest kernel still matches its SHA-256. On a
      failure it opens or updates one issue, so a vanished upstream kernel shows
      up before a user's setup does. Third-party actions pinned by commit hash;
      the job gets `issues: write` and nothing more.
  - _Done:_ The check lives in `internal/pins/live_test.go` behind a `pincheck`
    build tag, so the normal suite stays offline. It asks each pinned URL for
    its first byte (some hosts refuse HEAD), checks the CodeCheck commit through
    GitHub's API, and downloads the kernel to compare its SHA-256. Run here, it
    passed against the live hosts. The workflow runs it on Mondays at 03:17 UTC
    and on demand, with `actions/checkout` v7.0.1 and `actions/setup-go` v7.0.0
    pinned by hash. On a failure it comments on the open "Pinned download check
    failed" issue, or opens one, quoting the failing lines and pointing at
    `setup --kernel`. **Permissions:** the workflow starts from none, and the
    job gets `issues: write` plus `contents: read`, which checkout needs.
    actionlint (with ShellCheck) passes.
- [x] Update the maintainer's private deployment plan document: a note at the
      top that the CLI now automates it, plus the proxy and key-injection
      change. (The maintainer has the link.)
  - _Done:_ A dated note under the byline (2026-12-05) says the CLI automates
    Phases 2-5, then names the two departures: the key-injecting proxy in place
    of the Squid allowlist, and no shell for Claude and no Docker build.

## M15. Integration and finish

- [ ] `integration/` (`//go:build integration`). On this laptop, with sudo:
  1. `setup --yes`
  2. `doctor`
  3. `selftest`, where every escape probe passes
  4. `canary`
  5. `uninstall`
  6. `doctor` again, reporting nothing installed

  Run:
  `CODECHECK_API_KEY=… go test -tags integration ./integration/ -timeout 90m`.

  - _Progress (2026-12-05):_ Written in `integration/integration_test.go`; not
    yet run. It builds the three binaries, isolates settings and logs in
    throwaway XDG folders, runs each command with `--plain --no-telemetry`,
    uninstalls if a step fails after setup, and checks through `sudo -n` that
    every footprint path, the `fcjail` user and the nftables table have gone.
    Run it after `sudo -v` in the same terminal. **Found while writing it:**
    `setup --yes` refused at the first root step whenever stdout wasn't a
    terminal, even with passwordless sudo or a cached login, so unattended mode
    never worked from a script; the plain login now checks with the tool's
    no-prompt flag first (`system.LoginFresh`, fixed test-first).

- [ ] Manual sudo-handover checklist (`docs/manual-tests.md`), worked through
      and ticked.
- [ ] The pilot:
      `codecheck-sandbox review https://github.com/juice-shop/juice-shop --prompt "Run a security review of ./routes" --budget 25`.
      Record cost, time and findings in the spikes file.
- [ ] Final checks:
  - `go test ./... && go vet ./...`
  - `gofmt -l .` prints nothing
  - `npx --yes prettier@3.9.10 --check .`
- [ ] Run `/code-review medium` and fix what it finds.
- [ ] Ask the maintainer before pushing and opening the PR.
- [ ] The PR to `main` of ModrichLabs/codecheck-sandbox, with a summary, test
      evidence and the 🤖 line. The maintainer reviews and merges, then decides
      whether to tag `v0.1.0`.

## Deferred (not in this plan)

- aarch64.
- A nested-KVM QEMU test matrix for Ubuntu and Fedora (spec §9, "later").
- Parallel reviews.
- Release binaries.
- **Our own guest kernel** (before 1.0, or as soon as the pinned upstream file
  goes): build 6.1.x from kernel.org's source with Firecracker's published guest
  config in this repository's CI, and release the binary with its exact source
  tarball, config and build script (GPL-2.0). It needs a new pin, a repeat of
  spike S1's boot checks, and ongoing kernel security updates.

## Verification

Done means:

- `go test ./...` and the integration suite pass on this laptop.
- `codecheck-sandbox setup --dry-run` changes nothing.
- A real `setup` passes `doctor` and every `selftest` probe.
- The canary passes.
- The Juice Shop pilot produces a report.
- `uninstall` returns `doctor` to "nothing installed".
