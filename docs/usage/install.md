# Install

No release exists yet, so build from source.

## From source

You need Go 1.27 or newer and git.

```sh
git clone https://github.com/ModrichLabs/codecheck-sandbox.git
cd codecheck-sandbox
CGO_ENABLED=0 go install ./cmd/...
codecheck-sandbox version
```

That builds three binaries into `$(go env GOPATH)/bin`; add that folder to your
`PATH` if your shell can't find the command:

- `codecheck-sandbox`, the command you run;
- `cc-launch`, the small root helper that boots each VM; setup copies it to
  `/usr/local/lib/codecheck-sandbox/bin/`, owned by root;
- `cc-guestinit`, the VM's first process; setup builds it into the guest image.

Keep the three in the same folder: setup looks for the other two beside
`codecheck-sandbox`. `CGO_ENABLED=0` builds `cc-guestinit` as a static binary,
which it needs, since the VM starts it before any library exists.

## Release binaries

Planned for a later release, with checksums and signatures.

## Next

Run the [setup wizard](setup.md).
