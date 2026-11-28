// Package redact removes private keys from a Plugin's output. A Plugin is
// arbitrary code and receives the key on its stdin, so one that echoes its
// request, or prints the file it was handed, puts the key in its output.
//
// The Agent masks before anything leaves the host, and the Server masks again
// before it stores what an Agent sent, so that an Agent that failed to does not
// put a usable key in the Server's database, on a page or in an email. Masking
// what is already masked changes nothing. Only PEM blocks are recognized.
package redact

import "regexp"

// privateKeyBlock matches a PEM private key however it is framed. The body is
// `[\s\S]` rather than `.` so it spans real newlines, and the same match covers
// a key echoed inside JSON, where the newlines are two-character `\n` escapes
// and the whole block is one line.
var privateKeyBlock = regexp.MustCompile(
	`(-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----)([\s\S]*?)(-----END (?:[A-Z0-9]+ )*PRIVATE KEY-----)`)

// keyBegin and keyEnd locate the markers on their own, for the case below where
// a key has no end marker left.
var (
	keyBegin = regexp.MustCompile(`-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----`)
	keyEnd   = regexp.MustCompile(`-----END (?:[A-Z0-9]+ )*PRIVATE KEY-----`)
)

// Placeholder stands in for what was removed, and says it was removed so a
// reader does not go looking for a truncated file. It names neither program: the
// Server masks what the Agent already masked, and would put its own name there.
//
// It carries no newline of its own, and that is load-bearing. Most of what
// passes through here is a JSON document with the key inside a string value,
// and a real newline there makes the document unparseable, so the debug log
// stops being something `jq` can read. The markers on either side already
// show where the key was.
const Placeholder = " ****** private key redacted by easySSL ****** "

// PrivateKeys masks the body of any PEM private key in text. A body is replaced
// whatever it says: trusting one that looks masked would let through a key
// written after the placeholder.
//
// The markers are kept so the redaction is visible rather than looking like a
// Plugin that said nothing.
func PrivateKeys(s string) string {
	s = privateKeyBlock.ReplaceAllString(s, "${1}"+Placeholder+"${3}")
	// Whatever survives the pass above is a key with no end marker, which is what
	// a bounded or interrupted echo leaves. Only the last begin marker can be
	// unclosed, so the tail from it is dropped. Done by index rather than by a
	// second pattern: a pattern anchored to the end would also match the begin
	// marker the pass above deliberately kept, and take the whole output after a
	// redacted key with it.
	last := keyBegin.FindAllStringIndex(s, -1)
	if len(last) == 0 {
		return s
	}
	start := last[len(last)-1]
	if keyEnd.FindStringIndex(s[start[1]:]) != nil {
		return s // closed, and already redacted above
	}
	return s[:start[1]] + Placeholder
}

// Stream is PrivateKeys over a stream that arrives in pieces. A
// Plugin's stdout is recorded as several chunks whenever its stderr
// interleaves, and the continuation of a key carries the rest of its body and
// its end marker but no begin marker, so redacting each chunk on its own would
// report it as it was. A Stream remembers that a key was left open and
// drops everything up to the end marker in the pieces that follow. One Stream
// per stream.
type Stream struct{ open bool }

// Redact returns piece with every private key body masked, including the part
// of one that began in an earlier piece.
func (r *Stream) Redact(piece string) string {
	prefix := ""
	if r.open {
		end := keyEnd.FindStringIndex(piece)
		if end == nil {
			return "" // the whole piece is key body
		}
		piece = piece[end[0]:]
		prefix = Placeholder
		r.open = false
	}
	out := PrivateKeys(piece)
	// Left open when the last begin marker has no end marker after it, which
	// PrivateKeys shows by ending on the placeholder it appended.
	if begins := keyBegin.FindAllStringIndex(piece, -1); len(begins) > 0 {
		last := begins[len(begins)-1]
		r.open = keyEnd.FindStringIndex(piece[last[1]:]) == nil
	}
	return prefix + out
}

// Streams is one Stream for each of a run's output streams, by name: a key
// printed on one is split into several pieces whenever the other interleaves.
type Streams map[string]*Stream

// Redact is Stream.Redact on the named stream.
func (s Streams) Redact(stream, piece string) string {
	if s[stream] == nil {
		s[stream] = &Stream{}
	}
	return s[stream].Redact(piece)
}
