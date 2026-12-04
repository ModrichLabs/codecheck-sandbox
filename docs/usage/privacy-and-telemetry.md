# Privacy and telemetry

## What always leaves your machine

- **The code under review goes to Anthropic.** CodeCheck sends it to Anthropic's
  API for analysis, under your API key and Anthropic's terms. Only review code
  you have the right to share that way.
- **Downloads during setup.** Setup fetches pinned, checksummed files from
  GitHub, Ubuntu's image server, npm's registry (one Claude Code package
  tarball) and your distribution's package mirrors.

Nothing else leaves the machine unless you turn on telemetry.

## What stays local

- **Logs** in `~/.local/state/codecheck-sandbox/log/`, with your API key
  redacted, rotated at 10 MB with five files kept.
- **Reports** and a `summary.json` per review, in the reports folder you choose.
- **Diagnostic bundles** that `doctor --bundle` writes, which you share only if
  you choose.

## Optional telemetry

If you agree during setup, the CLI sends anonymous usage and error reports to
the project's PostHog instance (PostHog Cloud, US). It helps the project see
which distributions fail at which step, how reviews perform, and whether the
containment holds in practice.

- **Off unless you say yes.** `DO_NOT_TRACK=1`, `--no-telemetry`, or unattended
  runs without an explicit setting all keep it off.
- **Change your mind any time:** `codecheck-sandbox telemetry off` (which also
  deletes your install id and any unsent events), `telemetry on`, or
  `telemetry status`.
- **Anonymous.** A random install id identifies the installation. PostHog
  creates no person profile, works out no location, and the project discards IP
  addresses.
- **Sent only by the CLI.** The sandbox VM has no route to PostHog, and the root
  helper `cc-launch` makes no network calls.
- **Never slows you down.** Events go in one batch at the end of a command, with
  a 3-second limit, and get dropped quietly on failure.

### The events

The CLI sends at most these eight events. Every property holds a value from a
fixed list, a range or a version number; the lists below give each one.

| Event                   | Sent                                                 | Properties                                                                                                                                                                                                      |
| ----------------------- | ---------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `command_run`           | once per command                                     | `command` (the top-level command), `outcome` (ok, failed, declined, skipped), `duration` (a range such as "1-5m"), `cli_version`                                                                                |
| `setup_phase_reached`   | once per `setup`                                     | `phase`: the furthest phase reached (platform, components, details, host, guest, verify, summary)                                                                                                               |
| `step_finished`         | once per setup step that runs                        | `step` (the step's id, from setup's own list), `outcome`, `duration`                                                                                                                                            |
| `environment_profile`   | once per `setup` and `doctor`                        | `distro_family`, `distro_version`, `arch`, `kernel` (major and minor only), `ram` and `disk` (ranges such as "8-16GB"), `firewall`, `security_module`, `security_mode`, `privilege_tool`, `firecracker_version` |
| `review_finished`       | once per `review`                                    | `mode` (full, diff, pr), `outcome`, `duration`, `cost` (a range such as "$1-5"), `sub_agents` and `proxy_denials` (counts as ranges such as "2-5"), `cli_version`, `claude_version`                             |
| `selftest_probe_failed` | once per probe that got out of the sandbox           | `probe`: the probe's group (other-port, ipv6-link-local, docker-port, dns, spoofed-source, outside-host or other), never a port number                                                                          |
| `launch_refused`        | when `cc-launch` refuses to boot a VM                | `reason`: lock, image_hash, rule_hash, listener_owner, run_disks, or other                                                                                                                                      |
| `$exception`            | when a command fails, unless you declined a question | `kind` (the kind of error, from a fixed list), `step`, and a stack of up to 20 frames, each this project's own function name, file path and line number                                                         |

Any value outside its list goes as "other". The consent screen in setup shows a
sample of these events, filled in with realistic values, before you choose.

### What a report never contains

Code, file contents, file paths outside this project, repository names or URLs,
pull request numbers, prompts, findings, error messages, your API key,
hostnames, usernames, IP addresses, or exact costs and durations. A test in the
code base checks this on every build.

Every field in an event comes from a fixed list, a range or a version number,
and anything else gets sent as "other" or "invalid". PostHog's Go library adds
details of its own, such as the operating system's version; the CLI removes
every property outside its list just before a batch leaves the machine, and
refuses to send anything it cannot check.
