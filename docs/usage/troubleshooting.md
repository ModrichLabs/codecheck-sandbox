# Troubleshooting

## First steps

1. Run `codecheck-sandbox doctor`. It checks every part of the setup, shows each
   result in a table, and says what fails.
2. Re-run `codecheck-sandbox setup`. It skips what already works and retries the
   rest. The failure screen names a fix for the common cases; press `r` there to
   retry.
3. Re-run the failing command with `--debug --plain` to see each step and its
   result.

## Getting help

- Logs live in `~/.local/state/codecheck-sandbox/log/`, with the API key
  redacted.
- `codecheck-sandbox doctor --bundle` packs recent logs, the `doctor` output and
  version details into one archive for a bug report. It lists the files before
  writing anything, removes anything shaped like an API key and your home
  folder's path, and never overwrites a file (`--out FILE` picks the name).
  Check the archive yourself before sharing it.
- Open a
  [bug report](https://github.com/ModrichLabs/codecheck-sandbox/issues/new/choose).
  Security problems go through the
  [private reporting form](https://github.com/ModrichLabs/codecheck-sandbox/security/advisories/new)
  instead.

## Platform checks

- **KVM access:** enable virtualisation (VT-x or AMD-V) in your firmware
  settings, load the `kvm_intel` or `kvm_amd` module, and give `/dev/kvm` group
  `kvm` with mode 0660. In a VM or cloud instance, enable nested virtualisation.
- **Memory or free disk:** the sandbox needs 7.5 GiB of memory as Linux reports
  it (8 GB fitted) and 10 GB free on `/var/lib`.
- **Privilege tool:** install sudo, sudo-rs, doas or run0. Run setup as your
  normal user; it refuses to run as root.

## Install packages

- **An unknown distribution:** setup stops and lists the packages it needs.
  Install them with your package manager, then run setup again.
- **A download fails on Arch:** run `pacman -Syu` first; setup never upgrades
  your whole system, so stale package lists can point at files the mirror has
  dropped.

## Host network

- **The password prompt:** the first root step hands the terminal to your
  privilege tool. A wrong password or Ctrl-C there fails the step; press `r` to
  try again.
- **"privilege login expired":** the login ran out mid-run. Retry; setup asks
  again and carries on.
- **Even a dry run asks for a password:** a few checks need root to read, such
  as ufw's rules. Without a terminal they fail with a note about the password.

## Guest build

- **The kernel download fails:** the pinned kernel lives in Firecracker's CI
  bucket, and the file may have moved. Download `vmlinux-6.1.155` from another
  source and run `codecheck-sandbox setup --kernel /path/to/vmlinux`. Setup
  still checks it against the pinned SHA-256 and refuses any other file.
- **Ubuntu's signature check fails:** the image's checksums didn't verify
  against Ubuntu's signing key, so setup stops before downloading the image.
  Retry later, and report it if it persists.
- **The CodeCheck commit fails to fetch:** `rebuild --commit` needs a full
  commit hash that exists upstream. A failed rebuild keeps the previous commit.

## Reviews and `cc-launch`

`cc-launch` exits with a code that `review`, `selftest` and `canary` explain:

| Code | Meaning                                                    | What to do                                       |
| ---- | ---------------------------------------------------------- | ------------------------------------------------ |
| 3    | Another sandbox run holds the lock                         | Wait for it to finish                            |
| 4    | A pre-boot check refused the run (the installed binaries)  | Run `doctor`, then `setup` to restore what fails |
| 5    | The VM failed to start                                     | Run `doctor`; check `/dev/kvm`                   |
| 6    | The VM ran past its time limit (60 minutes for a review)   | Review less at once, for example with `--prompt` |
| 7    | The results couldn't get copied off the output disk        | Run again; report it if it repeats               |
| 8    | The sandbox lacks its setup                                | Run `setup`                                      |
| 9    | The guest image no longer matches its recorded hash        | Run `rebuild`                                    |
| 10   | The sandbox's firewall rules changed or went missing       | Run `setup`, then `doctor`                       |
| 11   | The proxy's listener belongs to the wrong process, or none | Run `doctor`; restart `codecheck-proxy`          |
| 12   | The run's disks failed their checks                        | Run again; report it if it repeats               |
| 130  | The run got interrupted                                    | Run again                                        |

A common cause of code 10: something reloaded `nftables.service` and flushed the
sandbox's firewall table. Run `codecheck-sandbox setup` to restore it, then
`doctor` to confirm.

With doas or run0, each review asks for your password before it starts, since
only sudo and sudo-rs read the sandbox's sudoers rule.
