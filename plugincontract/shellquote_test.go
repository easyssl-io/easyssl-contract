package plugincontract_test

import (
	"os/exec"
	"testing"

	"github.com/easyssl-io/easyssl-contract/plugincontract"
)

func TestShellQuoteLeavesAPlainWordAsItIs(t *testing.T) {
	for _, s := range []string{"example.com", "/etc/letsencrypt", "nginx.service", "a-b_c@d:e+f,g=h"} {
		if got := plugincontract.ShellQuote(s); got != s {
			t.Errorf("ShellQuote(%q) = %q, want it unchanged", s, got)
		}
	}
}

// Each value must reach the command as exactly one argument, unchanged, and
// nothing in it may run: a real shell is the only judge of that.
func TestShellQuoteMakesOneWordThatRunsNothing(t *testing.T) {
	for _, s := range []string{"", "/srv/ACME Certificates", "it's", "a;touch pwned", "$(id)", "`id`", "a\nb", "*", "~root", "a'b'c", "\\"} {
		out, err := exec.Command("/bin/sh", "-c", "printf '%s|' "+plugincontract.ShellQuote(s)).Output()
		if err != nil {
			t.Fatalf("ShellQuote(%q): sh failed: %v", s, err)
		}
		if got, want := string(out), s+"|"; got != want {
			t.Errorf("ShellQuote(%q) reached sh as %q, want %q", s, got, want)
		}
	}
}
