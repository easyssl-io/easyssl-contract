package redact_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/easyssl-io/easyssl-contract/redact"
)

// The shapes a key arrives in: a Plugin that echoes its request, prints the
// file it was given, or dumps its environment on failure.

const secretBody = "MIIBSECRETKEYBYTESmustNeverBeReported"

func TestPrivateKeys(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{{
		name: "a PEM block with real newlines, as a plugin printing the key file produces",
		in:   "wrote it\n-----BEGIN PRIVATE KEY-----\n" + secretBody + "\n-----END PRIVATE KEY-----\ndone\n",
	}, {
		// The request echoed back, where the whole key is one line and its newlines
		// are two-character escapes.
		name: "a key echoed inside JSON, newlines escaped",
		in:   `{"privateKeyPem":"-----BEGIN PRIVATE KEY-----\n` + secretBody + `\n-----END PRIVATE KEY-----\n"}`,
	}, {
		name: "the RSA/EC spelling of the markers",
		in:   "-----BEGIN EC PRIVATE KEY-----\n" + secretBody + "\n-----END EC PRIVATE KEY-----",
	}, {
		// Output is bounded while it is collected, so a key at the very end can
		// lose its closing marker. Half a key is still key material.
		name: "a key whose end marker was cut off",
		in:   "lots of output\n-----BEGIN PRIVATE KEY-----\n" + secretBody,
	}, {
		name: "more than one key in the same text",
		in: "-----BEGIN PRIVATE KEY-----\n" + secretBody + "\n-----END PRIVATE KEY-----\n" +
			"and again\n-----BEGIN PRIVATE KEY-----\n" + secretBody + "2\n-----END PRIVATE KEY-----\n",
	}}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := redact.PrivateKeys(c.in)
			if strings.Contains(got, secretBody) {
				t.Fatalf("the key survived redaction:\n%s", got)
			}
			if !strings.Contains(got, "redacted by easySSL") {
				t.Fatalf("nothing says the text was redacted:\n%s", got)
			}
			// The markers stay, so a reader can see a key was there rather than
			// mistaking the gap for a plugin that said nothing.
			if !strings.Contains(got, "BEGIN") {
				t.Fatalf("the redaction removed the marker too:\n%s", got)
			}
		})
	}
}

// Everything around a key is kept: the output is the record of what happened,
// and redaction must not cost the reader the rest of it.
func TestRedactionKeepsSurroundingOutput(t *testing.T) {
	in := "installing to /etc/nginx\n-----BEGIN PRIVATE KEY-----\n" + secretBody +
		"\n-----END PRIVATE KEY-----\nreloaded nginx: ok\n"
	got := redact.PrivateKeys(in)
	for _, want := range []string{"installing to /etc/nginx", "reloaded nginx: ok"} {
		if !strings.Contains(got, want) {
			t.Fatalf("redaction dropped %q:\n%s", want, got)
		}
	}
}

// Certificates are public and must survive: redacting them would remove the
// evidence that the right certificate was installed.
func TestRedactionLeavesCertificatesAlone(t *testing.T) {
	in := "-----BEGIN CERTIFICATE-----\nPUBLICCERTBYTES\n-----END CERTIFICATE-----\n"
	if got := redact.PrivateKeys(in); got != in {
		t.Fatalf("a certificate was altered:\n%s", got)
	}
}

// The reason Placeholder carries no newline: nearly everything redacted here
// is a JSON document with the key inside a string value, and a real newline
// there makes the whole document unparseable.
func TestRedactedJSONIsStillJSON(t *testing.T) {
	req := map[string]string{
		"certificatePem": "-----BEGIN CERTIFICATE-----\nPUBLIC\n-----END CERTIFICATE-----\n",
		"privateKeyPem":  "-----BEGIN PRIVATE KEY-----\n" + secretBody + "\n-----END PRIVATE KEY-----\n",
		"workDir":        "/tmp/easyssl-deploy-1",
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	redacted := redact.PrivateKeys(string(raw))
	if strings.Contains(redacted, secretBody) {
		t.Fatalf("the key survived:\n%s", redacted)
	}
	var back map[string]string
	if err := json.Unmarshal([]byte(redacted), &back); err != nil {
		t.Fatalf("redaction broke the JSON, so nothing can parse the log line: %v\n%s", err, redacted)
	}
	if !strings.Contains(back["certificatePem"], "PUBLIC") {
		t.Fatal("the certificate did not survive the round trip")
	}
	if !strings.Contains(back["privateKeyPem"], "redacted by easySSL") {
		t.Fatalf("the placeholder is not where the key was: %q", back["privateKeyPem"])
	}
}

// A key split across pieces, as a Plugin's stdout is when stderr interleaves,
// is masked in every piece: the continuation has no begin marker of its own.
func TestStreamAcrossPieces(t *testing.T) {
	body1, body2 := "MIIEvQIBADANBgkqhkiG9w0BAQEFAASC", "BKcwggSjAgEAAoIBAQC7secretrest"
	pieces := []string{
		"before\n-----BEGIN PRIVATE KEY-----\n" + body1 + "\n",
		body2 + "\n",
		"-----END PRIVATE KEY-----\nafter\n",
	}
	var r redact.Stream
	var got string
	for _, p := range pieces {
		got += r.Redact(p)
	}
	for _, leaked := range []string{body1, body2} {
		if strings.Contains(got, leaked) {
			t.Fatalf("key body %q survived redaction: %q", leaked, got)
		}
	}
	for _, kept := range []string{"before", "after", "-----BEGIN PRIVATE KEY-----", "-----END PRIVATE KEY-----"} {
		if !strings.Contains(got, kept) {
			t.Fatalf("%q lost from %q", kept, got)
		}
	}
	// And a later, separate piece is not treated as part of a key.
	if out := r.Redact("plain text\n"); out != "plain text\n" {
		t.Fatalf("redactor stayed open: %q", out)
	}
}

// The Server masks what the Agent already masked, and that must change nothing,
// whether a key was closed, cut off, or split by the other stream.
func TestMaskingTwiceChangesNothing(t *testing.T) {
	pieces := []struct{ stream, text string }{
		{"stdout", "a\n-----BEGIN PRIVATE KEY-----\n" + secretBody + "\n-----END PRIVATE KEY-----\nb\n"},
		{"stdout", "-----BEGIN EC PRIVATE KEY-----\n" + secretBody + "\n"},
		{"stderr", "a warning\n"},
		{"stdout", secretBody + "\n"},
		{"stderr", "-----BEGIN PRIVATE KEY-----\n" + secretBody + "\n"},
		{"stdout", "-----END EC PRIVATE KEY-----\nafter\n"},
	}
	agent, server := redact.Streams{}, redact.Streams{}
	for _, p := range pieces {
		once := agent.Redact(p.stream, p.text)
		if strings.Contains(once, secretBody) {
			t.Fatalf("the key survived: %q", once)
		}
		if twice := server.Redact(p.stream, once); twice != once {
			t.Errorf("masking again turned %q into %q", once, twice)
		}
		if got := redact.PrivateKeys(once); strings.Contains(p.text, "a\n") && got != once {
			t.Errorf("masking again turned %q into %q", once, got)
		}
	}
}

// A block is masked whatever it says: one that carries the placeholder and then
// a key is not trusted.
func TestAKeyAfterThePlaceholderIsMasked(t *testing.T) {
	got := redact.PrivateKeys("-----BEGIN PRIVATE KEY-----" + redact.Placeholder + secretBody + "-----END PRIVATE KEY-----")
	if strings.Contains(got, secretBody) {
		t.Fatalf("the key survived: %q", got)
	}
}
