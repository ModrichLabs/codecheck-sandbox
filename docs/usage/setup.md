# Setup

```sh
codecheck-sandbox setup
```

The wizard runs full-screen in your terminal. A sidebar shows the eight phases,
and the main panel shows each step's status. Re-running `setup` skips every step
that already passes its check, so you can stop and resume at any time.

## Root steps: show, confirm, run

Before any step that needs root, the wizard shows the exact commands and file
contents, as in this captured screen of the host network phase:

```text
╭ CodeCheck Sandbox setup ─────────────────────────────────────────────────────────────────────────╮
│ ✓ Welcome          │ Host network                                                                │
│ ✓ Platform         │                                                                             │
│ ✓ Components       │ ✓ fcjail user                                                               │
│ ✓ Your details     │ ⣾ Review tap cc-tap0                                                        │
│ ▸ Host network     │ · Firewall rules (nftables)                                                 │
│ · Guest build      │ · Egress proxy service                                                      │
│ · Verify           │                                                                             │
│ · Summary          │ ╭ Needs root: review before running ──────────────────────────────────────╮ │
│                    │ │ ip tuntap add dev cc-tap0 mode tap user fcjail                          │ │
│                    │ │ ip addr add 172.16.0.1/30 dev cc-tap0                                   │ │
│                    │ │ write /etc/codecheck-sandbox/rules.nft (0644, 107 bytes)                │ │
│                    │ ╰─────────────────────────────────────────────────────────────────────────╯ │
│                    │                                                                             │
│                    │ [Enter] run   [d] show files   [s] skip   [q] quit                          │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
```

Press:

- **Enter** to run it,
- **d** to read the full files,
- **s** to skip it, which ends setup, since later steps build on it,
- **q** to quit.

The first time a step needs root, the wizard hands the terminal to `sudo` for
your password. After that it keeps the sudo login fresh in the background, and
never asks for or stores your password itself. Run setup as your normal user; it
refuses to run as root.

What setup installs gets recorded in `/var/lib/codecheck-sandbox/manifest.json`,
even when a later step fails, so `uninstall` can remove exactly that.

## The phases

The sidebar shows eight entries; this list follows the order setup works in.

1. **Your details.** Asked first, before anything changes:
   - your Anthropic API key, typed into a hidden field and tested against
     Anthropic from this machine; setup stores it in a root-only file that only
     the proxy service can read;
   - the default per-review budget (US$25);
   - where reports go (a folder inside your home);
   - whether to send anonymous usage and error reports, asked once, off unless
     you choose it, with a sample of exactly what gets sent (see
     [privacy and telemetry](privacy-and-telemetry.md)).

   Ctrl-C at any question stops setup before it changes anything.

2. **Platform checks.** CPU, KVM, systemd, cgroups, memory, disk, privilege
   tool, firewall managers, and SELinux or AppArmor. See
   [requirements](requirements.md).
3. **Components.** Detects your distribution and installs the missing packages,
   and only those.
4. **Host network.** The jail user, the tap device, the firewall table, the
   proxy service with its CA and the API key, `cc-launch` and its sudoers rule,
   plus any firewalld, ufw, NetworkManager or SELinux adjustments.
5. **Guest build.** Downloads and verifies the inputs, then builds the guest
   image inside a Firecracker VM with no network. Takes a few minutes. It builds
   the CodeCheck commit in `config.toml`; `rebuild --commit` changes it later.
6. **Verify.** Runs `selftest`, which boots a VM and tries each way out of the
   sandbox, then suggests the optional paid `canary` review (about US$1–5).

## Unattended setup

```sh
CODECHECK_API_KEY=... codecheck-sandbox setup --yes
```

`--yes` runs every root step without asking. It reads the API key from the
`CODECHECK_API_KEY` environment variable (never from a flag), and the other
answers from flags or `~/.config/codecheck-sandbox/config.toml`. It stops if an
answer goes missing. Telemetry stays off under `--yes` unless the config file
turns it on.

Without a terminal (a script or CI), root steps need a privilege tool that asks
for no password: passwordless sudo, or a login you cached with `sudo -v` in the
same terminal just before. Otherwise setup stops at the first root step and says
why.

`--dry-run` prints every planned command and file, and changes nothing. A few
checks need root to read (such as ufw's rules), so even a dry run asks for your
password once in a terminal.

Other flags:

- `--budget 10` and `--reports-dir ~/reports` set the defaults saved in
  `config.toml`.
- `--kernel FILE` supplies the guest kernel when the pinned download fails, for
  example because the upstream file has moved. Setup still checks it against the
  pinned SHA-256 and refuses any other file.
