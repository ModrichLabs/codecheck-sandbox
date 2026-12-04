package cli

import (
	"fmt"
	"slices"
	"testing"

	"github.com/ModrichLabs/codecheck-sandbox/internal/launch"
	"github.com/ModrichLabs/codecheck-sandbox/internal/review"
	"github.com/ModrichLabs/codecheck-sandbox/internal/step"
	"github.com/ModrichLabs/codecheck-sandbox/internal/telemetry"
)

func eventOf[T telemetry.Event](events []telemetry.Event) (T, bool) {
	for _, e := range events {
		if v, ok := e.(T); ok {
			return v, true
		}
	}
	var zero T
	return zero, false
}

func TestReviewSendsReviewFinished(t *testing.T) {
	f := &fakeSandbox{result: review.RunResult{ReportDir: "/r", Summary: review.Summary{
		Outcome: review.OutcomeOK, Result: review.Result{CostUSD: 3.2}, SubAgents: 4, ProxyDenials: 1}}}
	rf, ok := eventOf[telemetry.ReviewFinished](runCapturing(t, sandboxEnv(f), "review", "x", "--pr", "7"))
	if !ok {
		t.Fatal("no review_finished")
	}
	props, _ := telemetry.Properties(rf)
	for k, want := range map[string]any{"mode": "pr", "outcome": "ok", "cost": "$1-5", "sub_agents": "2-5", "proxy_denials": "1"} {
		if props[k] != want {
			t.Errorf("%s = %v, want %v", k, props[k], want)
		}
	}
	base, _ := eventOf[telemetry.ReviewFinished](runCapturing(t, sandboxEnv(f), "review", "x", "--base", "main"))
	full, _ := eventOf[telemetry.ReviewFinished](runCapturing(t, sandboxEnv(f), "review", "x"))
	if base.Mode != "diff" || full.Mode != "full" {
		t.Errorf("modes: --base %s, plain %s", base.Mode, full.Mode)
	}
}

// The IDs come from assets/guest/cc-selftest; telemetry's list groups them.
func TestSelftestSendsEachFailedProbe(t *testing.T) {
	ids := []string{"docker-bridge-2375", "no-dns", "host-port-5432", "no-host-ssh", "no-ipv6",
		"no-spoofed-source", "no-direct-internet", "no-default-route", "no-sudo"}
	want := []string{"docker-port", "dns", "other-port", "other-port", "ipv6-link-local",
		"spoofed-source", "outside-host", "outside-host", "other"}
	f := &fakeSandbox{result: review.RunResult{ReportDir: "/r", Summary: review.Summary{Outcome: review.OutcomeFailed,
		Probes: &review.Probes{Failed: len(ids), FailedIDs: ids}}}}
	var got []string
	for _, e := range runCapturing(t, sandboxEnv(f), "selftest") {
		if p, ok := e.(telemetry.SelftestProbeFailed); ok {
			props, _ := telemetry.Properties(p)
			got = append(got, fmt.Sprint(props["probe"]))
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("probes = %v, want %v", got, want)
	}
}

func TestALaunchRefusalSendsItsReason(t *testing.T) {
	for code, want := range map[int]telemetry.RefusalReason{
		launch.ExitBusy: "lock", launch.ExitRefused: "other", launch.ExitRefusedImages: "image_hash",
		launch.ExitRefusedRules: "rule_hash", launch.ExitRefusedProxy: "listener_owner",
		launch.ExitRefusedRunDisks: "run_disks",
	} {
		f := &fakeSandbox{err: fmt.Errorf("run: %w", &launch.ExitError{Code: code})}
		lr, ok := eventOf[telemetry.LaunchRefused](runCapturing(t, sandboxEnv(f), "review", "x"))
		if !ok || lr.Reason != want {
			t.Errorf("exit %d: launch_refused %q (sent %v), want %q", code, lr.Reason, ok, want)
		}
	}
	f := &fakeSandbox{err: &launch.ExitError{Code: launch.ExitBoot}}
	if _, ok := eventOf[telemetry.LaunchRefused](runCapturing(t, sandboxEnv(f), "selftest")); ok {
		t.Error("a VM that failed to start counted as a refusal")
	}
}

func TestSetupSendsThePhaseReached(t *testing.T) {
	ok := &fakeSetup{steps: []scriptStep{{id: "components", phase: step.PhaseComponents, ok: true}}}
	if p, found := eventOf[telemetry.SetupPhaseReached](runCapturing(t, setupEnv(ok, passingSelftest()), "setup", "--yes")); !found || p.Phase != "summary" {
		t.Errorf("a finished setup reached %v (%v)", p.Phase, found)
	}
	failing := &fakeSetup{steps: []scriptStep{
		{id: "components", phase: step.PhaseComponents, ok: true},
		{id: "host-rules", phase: step.PhaseHost, fail: errorWith("x")},
	}}
	if p, _ := eventOf[telemetry.SetupPhaseReached](runCapturing(t, setupEnv(failing, passingSelftest()), "setup", "--yes")); p.Phase != "host" {
		t.Errorf("a setup that failed in the host phase reached %v", p.Phase)
	}
}
