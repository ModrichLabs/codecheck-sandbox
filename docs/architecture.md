# Architecture

This page explains how codecheck-sandbox works and why its containment holds. It
summarises the [design spec](specs/2026-11-19-codecheck-sandbox-wizard.md),
which holds the full detail and the reasoning behind each decision.

## The problem

[CodeCheck](https://github.com/Commonwealth-Bank-of-Australia/CodeCheck) runs
Claude Code as a security reviewer over a codebase. The code under review counts
as untrusted input: comments, docs or test fixtures may carry prompt injection
that tries to make the agent run commands, read secrets or send data elsewhere.
CodeCheck's own limits live in its prompts, which an injection can talk around.
codecheck-sandbox moves the limits outside the model, into the operating system
and the network.

## Components

| Component                 | Runs as                        | Job                                                                                   |
| ------------------------- | ------------------------------ | ------------------------------------------------------------------------------------- |
| `codecheck-sandbox`       | You                            | The CLI and setup wizard: checks, setup steps, reviews, reports                       |
| `cc-launch`               | root, through one sudoers rule | Verifies the images and firewall, then boots one VM under the jailer                  |
| `codecheck-proxy.service` | A systemd `DynamicUser`        | The egress proxy: HTTPS to `api.anthropic.com` only, swapping in the real API key     |
| Firecracker and jailer    | `fcjail`, in a chroot          | The microVM monitor, with seccomp filters, cgroups and a PID namespace                |
| `cc-guestinit`            | PID 1 inside the VM            | Mounts disks, configures the network, runs the job, then reboots so Firecracker exits |
| `cc-claude`               | `agent` inside the VM          | Runs Claude Code with CodeCheck and a fixed, read-only tool set                       |

## What setup installs

Everything setup puts on the host, grouped by who owns it. The manifest records
each item, and `uninstall` removes only what it records and only inside these
paths.

```mermaid
flowchart LR
    subgraph User["Your account"]
        CLI["codecheck-sandbox, cc-launch, cc-guestinit<br/>(where go install put them)"]
        CFG["~/.config/codecheck-sandbox/config.toml"]
        LOG["~/.local/state/codecheck-sandbox/<br/>log/, telemetry/"]
        REP["~/codecheck-reports (by default)"]
        WORK["~/codecheck-work, ~/.cache/codecheck-sandbox<br/>(clones and the build cache)"]
    end
    subgraph Root["Root-owned"]
        BIN["/usr/local/lib/codecheck-sandbox/bin/<br/>cc-launch, firecracker, jailer,<br/>codecheck-sandbox (for the proxy)"]
        ETC["/etc/codecheck-sandbox/<br/>rules.nft, api-key, ca/"]
        STATE["/var/lib/codecheck-sandbox/<br/>vmlinux, rootfs.ext4, images.sha256,<br/>rules.sha256, manifest.json, runs/"]
        SUDO["/etc/sudoers.d/codecheck-sandbox<br/>(one NOPASSWD rule: cc-launch)"]
        UNITS["codecheck-net.service<br/>codecheck-proxy.service"]
        MISC["/etc/tmpfiles.d/codecheck-sandbox.conf<br/>/run/codecheck-sandbox/lock<br/>/srv/jailer/"]
        DENY["/var/log/codecheck-sandbox/proxy.jsonl<br/>(the proxy's refusals)"]
    end
    subgraph Kernel["Kernel objects"]
        TAP["tap cc-tap0, 172.16.0.1/30"]
        NFT["nftables table inet codecheck"]
        JAIL["user fcjail"]
    end
    UNITS --> TAP
    UNITS --> NFT
```

Setup may also adjust firewalld, ufw, NetworkManager
(`/etc/NetworkManager/conf.d/codecheck-sandbox.conf`) or SELinux labels, and
install missing distribution packages; the manifest records each of those too.

## A review, end to end

```mermaid
sequenceDiagram
    participant U as You
    participant CLI as codecheck-sandbox
    participant L as cc-launch (root)
    participant VM as Firecracker VM
    participant P as Proxy (host)
    participant A as api.anthropic.com

    U->>CLI: review <repo>
    CLI->>CLI: Fresh clone, harden .git, build code and config disks
    CLI->>L: sudo -n cc-launch <run-id>
    L->>L: Check lock, binaries, image hashes, firewall-rule hash, proxy owner, run disks
    L->>VM: Boot under jailer (read-only root, code, config; blank output disk)
    VM->>P: CONNECT api.anthropic.com:443 (placeholder key)
    P->>A: Same request, real key
    A-->>VM: Model responses (through the proxy)
    VM->>VM: Write transcript to the output disk, reboot
    L->>CLI: Copy capped files off the output disk
    CLI->>U: report.md, summary, post-run checks
```

## Trust boundaries

```mermaid
flowchart LR
    subgraph Host["Host"]
        subgraph UserSide["Your account"]
            CLI["codecheck-sandbox"]
        end
        subgraph RootSide["Root"]
            L["cc-launch<br/>(checks before every boot)"]
            NFT{{"nftables table<br/>codecheck"}}
            KEY[("API key<br/>root-only")]
        end
        P["codecheck-proxy<br/>(DynamicUser)"]
        subgraph Jail["jailer: chroot, fcjail, seccomp, cgroups, PID ns"]
            subgraph VM["Firecracker VM"]
                C["Claude Code as agent<br/>Read, Grep, Glob, Agent, Skill<br/>placeholder key"]
            end
        end
    end
    A["api.anthropic.com"]
    X["anything else"]

    CLI -- "run id only (sudo -n)" --> L
    L -- boots --> Jail
    C -- "CONNECT api.anthropic.com:443<br/>via cc-tap0" --> NFT
    NFT -- "172.16.0.1:3180 only" --> P
    NFT -. "dropped" .-> X
    KEY -- "systemd credential" --> P
    P -- "real key, TLS" --> A
```

Each numbered boundary below matches a box or arrow above.

1. **Guest to host network.** The VM's only interface, the tap `cc-tap0`,
   reaches `172.16.0.1:3180` (the proxy) and nothing else. An nftables table
   drops every other packet from the tap and all forwarding. The VM has no
   default route, no DNS and no IPv6.
2. **Proxy to the internet.** The proxy accepts `CONNECT api.anthropic.com:443`
   from the guest address only. It terminates TLS with a sandbox CA limited by
   name constraints to `api.anthropic.com`, so the CA can't vouch for any other
   site even if stolen. It forwards only requests that carry the placeholder
   key.
3. **The API key.** The real key lives in a root-only file that systemd hands to
   the proxy service alone. The guest holds `sk-ant-sandbox-placeholder`. Code
   in the VM can't read the key, and can't swap in its own key to send data to
   another account, because the proxy refuses any other key.
4. **The VM itself.** Firecracker runs under the jailer: a chroot, an
   unprivileged user, seccomp filters, cgroups v2 and a new PID namespace,
   inside a `systemd-run` scope with a hard time limit.
5. **Root on the host.** Only `cc-launch` runs as root without a password. It
   takes a run id and nothing else, and before each boot it checks its own
   binaries, the kernel and root disk hashes, the firewall rules' hash, that the
   real proxy service owns the proxy port, and the run's disks. Any mismatch
   stops the run, with an exit code that names the check. Afterwards it reads
   the output disk, which the guest wrote, only through `debugfs` running as
   `nobody` with no capabilities, and copies a fixed list of files, each with a
   size cap.
6. **Claude Code inside the VM.** It runs with `--restricted`, an exact
   `--tools Read,Grep,Glob,Agent,Skill` list, `--strict-mcp-config` and a spend
   cap. That layer helps, but the design never depends on it: the boundaries
   above hold even if the agent misbehaves.

## Setup and the step engine

Every piece of setup becomes a `Step` with four methods: `Check` (does it
already hold?), `Plan` (the exact commands and files), `Apply` and `Undo`. The
wizard walks the steps, `doctor` runs only the checks, `--dry-run` prints the
plans, and `uninstall` runs the undos in reverse. Every external command goes
through one `Runner` interface, so tests can fake the whole machine.

A root-owned manifest at `/var/lib/codecheck-sandbox/manifest.json` records each
installed item as "created" or "adopted" (found already there). Uninstall undoes
only created items, and only at paths inside the footprint's allowlist, so a
tampered manifest cannot point it at other files. Setup, rebuild, uninstall and
reviews share one `flock` on `/run/codecheck-sandbox/lock`, so two of them never
change the footprint at once.

Root steps show their commands and file contents before running, unless you pass
`--yes`. The terminal hands over to the privilege tool once for your password;
after that, root commands run with its no-prompt flag (`sudo -n`, for example),
so nothing can prompt behind the interface. Reviews need no password with sudo
or sudo-rs, which read the sandbox's sudoers rule; doas and run0 can't, so each
review asks once before its screen opens.

The interface (`internal/tui`, styled by `internal/theme`) runs the engine on
its own goroutine and turns its events, approval questions and password
handovers into Bubble Tea screens: a sidebar of phases, the current phase's
steps, the confirm panel (`d` shows every byte of every file), progress, and a
failure screen with a suggested fix and `r` to retry. Without a terminal, or
with `--plain` or `--yes`, the same engine prints log lines instead; it never
approves a plan silently. Text from outside the program, such as a review's
`report.md` or a command's error output, has its terminal escape sequences
removed before it reaches the screen.

The system layer (`internal/system`) holds these pieces. The `Runner` never
starts a shell and runs every command with `LC_ALL=C`. The privilege runner
detects sudo, sudo-rs, doas or run0 and runs each root command with the tool's
no-prompt flag. A keep-alive refreshes the login every 60 seconds and reports
when it expires. Root files get created with their final mode before `dd` fills
them, so a secret never sits under looser permissions or comes back as command
output. A `Redactor` strips registered secrets, such as the API key, from logs,
stderr and error messages.

## The guest image

The host downloads and verifies every input: the Ubuntu 24.04 cloud image
(GPG-signed checksums), Firecracker's guest kernel, the Claude Code native
binary (npm integrity hash plus a binary hash), and CodeCheck at a pinned git
commit. A builder VM with **no network device** assembles the root disk as root
inside the VM, so file ownership comes out right without root on the host.

One static binary, `cc-guestinit`, runs as PID 1 in every VM and reads its job
from a fixed 4 KB settings block on the raw config device, which only root can
read:

- **Build:** the builder boots a one-file initramfs holding `cc-guestinit`. It
  copies the Ubuntu tree onto a blank disk, keeping owners, modes and links. It
  adds the Claude Code binary, the CodeCheck plugin, the guest scripts and the
  sandbox CA, root-owned with fixed modes, and creates the `agent` account (uid
  10001).
- **Review:** the VM boots the built image read-only and puts a tmpfs over every
  writable path. It mounts the code disk read-only (no journal replay) and gives
  `eth0` the guest address with IPv6 off and no default route. Then it runs
  `cc-claude` as `agent` through `setpriv` with no capabilities and
  `no_new_privs`. Claude gets `Read`, `Grep`, `Glob`, `Agent` and `Skill` only,
  never a shell. For a diff review, the host writes `git diff` and `git status`
  output to the code disk beforehand.
- **Selftest:** the same VM runs `cc-selftest` instead. It tries every way out
  (other hosts and ports, DNS, IPv6, a spoofed address, root) and needs every
  attempt to fail, except the proxy's tunnel to the Anthropic API.

Each VM ends with a reboot, even after a failure, since Firecracker exits on a
guest reboot but hangs on a power-off.

## Logging and telemetry

Local logs, with secrets redacted, always stay on the machine. Remote telemetry
stays off unless you opt in; when on, the CLI (never the VM, never `cc-launch`)
sends typed, allow-listed events to PostHog, with bands instead of exact values.
See [privacy and telemetry](usage/privacy-and-telemetry.md).

## Limits

- Linux on x86_64 with KVM only; aarch64 may come later.
- One VM at a time.
- Reviews send the code under review to Anthropic.
