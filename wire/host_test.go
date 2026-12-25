package wire_test

import (
	"strings"
	"testing"

	"github.com/easyssl-io/easyssl-contract/wire"
)

func TestValidAgentCommand(t *testing.T) {
	for _, name := range []string{wire.DefaultAgentCommand, "gossl-agent", "big-prime-agent", "1ssl-agent", strings.Repeat("a", 34) + "-agent"} {
		if !wire.ValidAgentCommand(name) {
			t.Errorf("%q is refused", name)
		}
	}
	for _, name := range []string{
		"", "agent", "-agent", "gossl", "gossl-agents", "GoSSL-agent", "go--ssl-agent", "gossl_x-agent", "../x-agent", "a b-agent",
		"x;id-agent", "$(id)-agent", "gossl-agent\n", "ñ-agent", strings.Repeat("a", 35) + "-agent",
	} {
		if wire.ValidAgentCommand(name) {
			t.Errorf("%q is accepted", name)
		}
	}
}

func TestAgentCommandAt(t *testing.T) {
	for path, want := range map[string]string{
		"/usr/local/bin/gossl-agent":   "gossl-agent",
		wire.AgentBinaryPath:           "easyssl-agent",
		"":                             "easyssl-agent",
		"/tmp/x;reboot-agent":          "easyssl-agent",
		"/usr/local/bin/$(id)-agent\n": "easyssl-agent",
	} {
		if got := wire.AgentCommandAt(path); got != want {
			t.Errorf("%q = %q, want %q", path, got, want)
		}
	}
}

func TestValidProductName(t *testing.T) {
	for _, name := range []string{wire.DefaultProductName, "GoSSL CLM", "Certificación", strings.Repeat("ñ", 40)} {
		if !wire.ValidProductName(name) {
			t.Errorf("%q is refused", name)
		}
	}
	for _, name := range []string{"", "  ", "GoSSL\nExecStart=/bin/sh", "a\tb", strings.Repeat("a", 41)} {
		if wire.ValidProductName(name) {
			t.Errorf("%q is accepted", name)
		}
	}
}

// The earlier names keep working, and win over a neutral one that something
// else on the host may have set.
func TestInstallerEnv(t *testing.T) {
	for _, name := range []string{wire.EnvRegistrationKey, wire.EnvReactivationToken, wire.EnvAgentName, wire.EnvAgentLang, wire.EnvAgentPlugins} {
		earlier := wire.EarlierEnv(name)
		if !strings.HasPrefix(earlier, "EASYSSL_") {
			t.Fatalf("the earlier name of %s is %q", name, earlier)
		}
		env := map[string]string{}
		read := func() string { return wire.InstallerEnv(name, func(n string) string { return env[n] }) }
		if got := read(); got != "" {
			t.Errorf("%s unset = %q", name, got)
		}
		env[name] = "neutral"
		if got := read(); got != "neutral" {
			t.Errorf("%s = %q", name, got)
		}
		env[earlier] = "earlier"
		if got := read(); got != "earlier" {
			t.Errorf("%s with %s set = %q", name, earlier, got)
		}
	}
}
