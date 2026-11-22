package platform

import (
	"testing"

	"github.com/ModrichLabs/codecheck-sandbox/internal/system"
	"github.com/ModrichLabs/codecheck-sandbox/internal/telemetry"
)

func TestProfileDescribesTheHost(t *testing.T) {
	fsys := system.NewMemFS()
	fsys.MkdirAll("/proc", 0o755)
	fsys.WriteFile("/proc/meminfo", []byte("MemTotal:       16303448 kB\nMemFree: 1 kB\n"), 0o444)
	fsys.MkdirAll("/run/firewalld", 0o755)
	fsys.MkdirAll("/sys/fs/selinux", 0o755)
	fsys.WriteFile("/sys/fs/selinux/enforce", []byte("1\n"), 0o444)
	env := Env{FS: fsys, Arch: "amd64", FreeBytes: func(string) (uint64, error) { return 120 << 30, nil }}

	p := Profile(env, ProfileInputs{Family: "fedora", VersionID: "41", Kernel: "6.11.4-301.fc41.x86_64", PrivilegeTool: "sudo"})
	props, err := telemetry.Properties(p)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"distro_family": "fedora", "distro_version": "41", "arch": "amd64", "kernel": "6.11",
		"ram": "8-16GB", "disk": ">=64GB", "firewall": "firewalld",
		"security_module": "selinux", "security_mode": "enforcing", "privilege_tool": "sudo",
	}
	for k, v := range want {
		if props[k] != v {
			t.Errorf("%s = %v, want %v", k, props[k], v)
		}
	}
	if props["firecracker_version"] == "invalid" || props["firecracker_version"] == "" {
		t.Errorf("firecracker_version = %v", props["firecracker_version"])
	}
}

// Unknown or unreadable facts collapse to the enums' own fallbacks, never
// free text.
func TestProfileOfAnUnreadableHost(t *testing.T) {
	env := Env{FS: system.NewMemFS(), Arch: "riscv64", FreeBytes: func(string) (uint64, error) { return 0, errNope }}
	props, err := telemetry.Properties(Profile(env, ProfileInputs{Family: "gentoo", VersionID: "2.17 beta", Kernel: "weird"}))
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]any{"distro_family": "other", "distro_version": "invalid", "arch": "other", "kernel": "invalid", "privilege_tool": "other"} {
		if props[k] != want {
			t.Errorf("%s = %v, want %v", k, props[k], want)
		}
	}
}
