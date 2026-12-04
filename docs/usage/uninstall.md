# Uninstall

```sh
codecheck-sandbox uninstall          # keeps your reports
codecheck-sandbox uninstall --purge  # also deletes reports, the work folder and the build cache
```

`--purge` removes only the report folders reviews made (each holds a
`summary.json`), then the reports folder if that leaves it empty; anything else
you keep there stays.

Setup records everything it creates in a root-owned manifest. `uninstall` lists
what it will remove, asks you to confirm, and then reverses each step in the
opposite order:

- the proxy service and its log of refused requests, the tap device and the
  firewall table;
- `cc-launch` and its sudoers rule;
- the guest image, the kernel, Firecracker and the jailer files;
- the `fcjail` user;
- firewalld, ufw, NetworkManager and SELinux adjustments;
- the stored API key and the sandbox CA.

It leaves alone anything that existed before setup, such as packages or users
you already had; the manifest marks those "adopted". If the manifest has gone
missing, `uninstall` scans the known locations instead: it removes the sandbox's
own files, units, `fcjail` user, tap and firewall table that it finds, and no
package, since nothing then says which packages setup installed. Any firewalld
or ufw allowance then needs removing by hand.

`--yes` removes without asking, and `--dry-run` only lists. If a step fails, the
manifest stays, so running `uninstall` again picks up what remains.

Even `--purge` keeps your settings (`~/.config/codecheck-sandbox/`) and logs
(`~/.local/state/codecheck-sandbox/`); delete those folders by hand if you want
them gone.

Afterwards, `codecheck-sandbox doctor` should report nothing installed. Remove
the `codecheck-sandbox` binary itself with
`rm "$(command -v codecheck-sandbox)"`.

Your Anthropic API key still works after uninstalling; revoke it in the
Anthropic Console if you no longer need it.
