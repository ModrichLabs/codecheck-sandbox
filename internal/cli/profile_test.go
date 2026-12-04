package cli

import (
	"bytes"
	"testing"

	"github.com/ModrichLabs/codecheck-sandbox/internal/step"
	"github.com/ModrichLabs/codecheck-sandbox/internal/telemetry"
)

// runCapturing runs args against env and returns what telemetry captured.
func runCapturing(t *testing.T, env Env, args ...string) []telemetry.Event {
	t.Helper()
	fake := &fakeClient{}
	cmd := NewRootCommandEnv(env, func(Options) telemetry.Client { return fake })
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	cmd.Execute()
	return fake.events
}

func profiles(events []telemetry.Event) int {
	n := 0
	for _, e := range events {
		if _, ok := e.(telemetry.EnvironmentProfile); ok {
			n++
		}
	}
	return n
}

func withProfile(env Env) Env {
	inner := env.Setup
	env.Setup = func(e Env, o Options) (*SetupHost, error) {
		h, err := inner(e, o)
		if err == nil {
			h.Profile = func() telemetry.EnvironmentProfile { return telemetry.EnvironmentProfile{Distro: "arch"} }
		}
		return h, err
	}
	return env
}

func TestSetupAndDoctorRecordTheEnvironmentOnce(t *testing.T) {
	f := &fakeSetup{steps: []scriptStep{{id: "components", phase: step.PhaseComponents, ok: true}}}
	if n := profiles(runCapturing(t, withProfile(setupEnv(f, passingSelftest())), "setup", "--yes")); n != 1 {
		t.Errorf("setup recorded %d profiles", n)
	}
	doc := withProfile(doctorEnv(checkStep{id: "platform-kvm", title: "KVM", status: step.Status{OK: true}}))
	if n := profiles(runCapturing(t, doc, "doctor")); n != 1 {
		t.Errorf("doctor recorded %d profiles", n)
	}
	if n := profiles(runCapturing(t, withProfile(setupEnv(f, passingSelftest())), "setup", "--dry-run")); n != 1 {
		t.Errorf("a dry run recorded %d profiles", n)
	}
}
