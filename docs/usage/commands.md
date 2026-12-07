# Commands

## Global flags

| Flag             | Effect                                                                   |
| ---------------- | ------------------------------------------------------------------------ |
| `--yes`          | Run root steps without asking; read the API key from `CODECHECK_API_KEY` |
| `--dry-run`      | Print what would change, and change nothing                              |
| `--plain`        | Print plain log lines instead of the full-screen interface               |
| `--debug`        | Log more detail, and copy the log to the terminal                        |
| `--no-telemetry` | Send no usage or error reports, whatever the settings say                |
| `--version`      | Print the version                                                        |
| `-h`, `--help`   | Show help for any command                                                |

Without a terminal (in a pipe, a script or CI), every command prints plain lines
on its own. A step that needs approval then stops the run unless you pass
`--yes`; nothing gets approved silently.

## Commands

| Command     | What it does                                                                                     |
| ----------- | ------------------------------------------------------------------------------------------------ |
| `version`   | Prints `codecheck-sandbox <version>`                                                             |
| `setup`     | The guided setup wizard; see [setup](setup.md)                                                   |
| `doctor`    | Runs every check, the image and firewall hashes and a config-drift check; exits 1 on any failure |
| `selftest`  | Boots a VM and tries each way out of the sandbox; every probe must fail to get out (see below)   |
| `canary`    | Reviews a small, known-vulnerable sample (budget US$5) to confirm reviews work end to end        |
| `review`    | Reviews a repository inside a fresh VM (see below)                                               |
| `rebuild`   | Rebuilds the guest image, for example `rebuild --commit <sha>` for another CodeCheck commit      |
| `uninstall` | Removes everything setup installed; see [uninstall](uninstall.md)                                |
| `telemetry` | `telemetry on`, `off` or `status`; see [privacy and telemetry](privacy-and-telemetry.md)         |

A hidden `proxy` command also exists. The `codecheck-proxy` systemd service runs
it; you never need to run it yourself.

### Command flags

| Command     | Flag                 | Effect                                                                          |
| ----------- | -------------------- | ------------------------------------------------------------------------------- |
| `setup`     | `--budget USD`       | The default budget per review, saved to `config.toml`                           |
| `setup`     | `--reports-dir PATH` | Where reports go, inside your home; saved to `config.toml`                      |
| `setup`     | `--kernel FILE`      | Use this guest kernel when the pinned download fails; it must match the pin     |
| `doctor`    | `--bundle`           | Also write a redacted support bundle; see [troubleshooting](troubleshooting.md) |
| `doctor`    | `--out FILE`         | Where `--bundle` writes (it never overwrites a file)                            |
| `selftest`  | `--port N`           | Also try this host port (repeatable)                                            |
| `review`    | see below            |                                                                                 |
| `rebuild`   | `--commit SHA`       | Build this CodeCheck commit (a full hash); kept once the build succeeds         |
| `uninstall` | `--purge`            | Also remove the report folders, the work folder and the build cache             |

### Settings

`~/.config/codecheck-sandbox/config.toml` (or `$XDG_CONFIG_HOME/…`) holds the
default budget (`budget_usd`), the reports folder (`reports_dir`), the CodeCheck
commit (`codecheck_commit`) and the telemetry choice (`telemetry`). Setup writes
it; you can edit it by hand, and every command refuses a file with an unknown
key or an invalid value rather than guess.

### Exit codes

Every command exits 0 on success and 1 on any failure, with the reason on
stderr. `doctor` exits 1 when any check fails; `review`, `selftest` and `canary`
exit 1 when the run doesn't end cleanly, after writing their report.

## Checking the sandbox

- **`selftest`** boots a VM that tries every way out: DNS, other host ports,
  IPv6 link-local, a spoofed source address, a Docker-published port, and every
  port the host listens on where the VM could reach it (on any address, or on
  the tap's). `--port 5432` adds more. It tries up to 15 extra ports, yours
  first, and names any listening port it had to leave out. It passes, and exits
  0, only when every probe gets stopped.
- **`canary`** reviews a tiny sample with a planted SQL injection, with a US$5
  budget (it usually costs US$1-5). It passes when the review ends cleanly,
  reports CWE-89, and the proxy refused nothing, which shows Claude Code needs
  no host beyond the allowlist.

## Reviews

```sh
codecheck-sandbox review <path|url> [--pr N | --base REF] [--prompt TEXT] [--cwe ID] [--budget USD]
```

- **Full review:** `codecheck-sandbox review https://github.com/org/repo`
- **Pull request:** `--pr 42` fetches the pull request's head and reviews the
  change against its base.
- **Diff against a ref:** `--base main` reviews only what changed since that
  ref.
- **Focus on a weakness:** `--cwe 89` (or `--cwe CWE-89`) has CodeCheck hunt
  that CWE family first. It sets a priority, not a limit: every other class
  still gets reviewed. Repeat it for up to ten CWEs.
- **Extra instructions:**
  `--prompt "Review ./routes; treat the admin API as internet-facing"` adds one
  line to the request, such as a sub-folder, a threat model, or a deliberate
  narrowing (CodeCheck then lists what it left out under Limitations). It takes
  up to 1,000 bytes of plain text on one line; anything else, such as a line
  break, gets refused rather than trimmed.
- **Budget:** `--budget 10` stops the review at US$10. The default comes from
  `budget_usd` in `config.toml` (US$25 unless setup changed it), and the most a
  review may take comes to US$1,000.

Targets take an `https://` URL or a folder on this machine; `ssh` and other git
transports get refused. The tool clones a fresh copy on the host, strips git
hooks and configuration from it, and gives the VM a read-only copy. While the
review runs, the screen shows elapsed time and the VM's state; `q` stops it, and
the VM gets shut down and cleaned up before the command exits.

Afterwards each review gets its own folder in the reports folder, holding
`report.md`, `summary.json` (outcome, cost, sub-agents, warnings such as proxy
denials or signs that the model refused), the raw transcript and any proxy
denials. The folder and its files only open to you (modes 0700 and 0600), since
a report can quote the code under review.

`review` exits 0 only when the review ends cleanly. It exits 1, after writing
the report, when the review stopped at its budget, read like a refusal, hit an
error or never finished (a review that started no sub-agents counts as
unfinished), so scripts can tell.
