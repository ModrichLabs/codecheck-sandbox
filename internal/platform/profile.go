package platform

import (
	"github.com/ModrichLabs/codecheck-sandbox/internal/pins"
	"github.com/ModrichLabs/codecheck-sandbox/internal/telemetry"
)

// ProfileInputs carries the facts Profile can't read from Env.
type ProfileInputs struct {
	Family        string // distro.Family
	VersionID     string // os-release VERSION_ID
	Kernel        string // uname -r
	PrivilegeTool string // system.ToolKind
}

// Profile builds the environment_profile telemetry event (spec §11) for
// setup and doctor. Every field goes through telemetry's own types, so an
// unexpected value encodes as "other" or "invalid", never as free text.
func Profile(env Env, in ProfileInputs) telemetry.EnvironmentProfile {
	r := Inspect(env)
	p := telemetry.EnvironmentProfile{
		Distro: telemetry.DistroFamily(in.Family), DistroVersion: telemetry.Version(in.VersionID),
		Arch: telemetry.Arch(env.Arch), Kernel: telemetry.KernelVersion(in.Kernel),
		Firewall: r.Firewall, SecurityModule: r.SecurityModule, SecurityMode: r.SecurityMode,
		PrivilegeTool:      telemetry.PrivilegeTool(in.PrivilegeTool),
		FirecrackerVersion: telemetry.Version(pins.Firecracker.Version),
	}
	if kb, err := memTotalKB(env.FS); err == nil {
		p.RAM = telemetry.SizeBandOf(kb << 10)
	}
	if env.FreeBytes != nil {
		if free, err := env.FreeBytes("/var/lib"); err == nil {
			p.Disk = telemetry.SizeBandOf(free)
		}
	}
	return p
}
