package wire

import (
	"cmp"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// What the installer the Server serves and the Agent it installs must agree on
// about the host, kept here so neither spells them on its own.
const (
	// AgentBinaryDir is where the installer places the Agent binary, under the
	// Agent's command, and its service runs it from.
	AgentBinaryDir = "/usr/local/bin"
	// DefaultAgentCommand is the command of an Agent that no brand renamed. Its
	// service has the same name.
	DefaultAgentCommand = "easyssl-agent"
	// AgentBinaryPath is where the Agent is with DefaultAgentCommand.
	AgentBinaryPath = AgentBinaryDir + "/" + DefaultAgentCommand
	// DefaultProductName is what an Agent that no brand renamed calls the
	// product it belongs to.
	DefaultProductName = "easySSL"
)

// The environment variables of the install command, which the web console sets
// and the installer passes on to `register`. None names easySSL, since the
// command is shown to the customers of whoever brands it. Read them with
// InstallerEnv, which also takes the names they had before 0.2.10.
const (
	EnvRegistrationKey   = "REGISTRATION_KEY"
	EnvReactivationToken = "REACTIVATION_TOKEN"
	// EnvAgentName is what the web console will call the Agent, not its
	// command.
	EnvAgentName = "AGENT_NAME"
	// EnvAgentLang is the language of the installer and of the Agent's
	// commands. Not LANG, which is the operating system's locale.
	EnvAgentLang = "AGENT_LANG"
	// EnvAgentPlugins names the Plugins to install once the Agent is
	// registered, separated by commas or spaces.
	EnvAgentPlugins = "AGENT_PLUGINS"
)

// earlierEnv is the name each variable had before 0.2.10, which keeps working.
var earlierEnv = map[string]string{
	EnvRegistrationKey:   "EASYSSL_REGISTRATION_KEY",
	EnvReactivationToken: "EASYSSL_REACTIVATION_TOKEN",
	EnvAgentName:         "EASYSSL_AGENT_NAME",
	EnvAgentLang:         "EASYSSL_LANG",
	EnvAgentPlugins:      "EASYSSL_PLUGINS",
}

// EarlierEnv is the name variable name had before 0.2.10.
func EarlierEnv(name string) string { return earlierEnv[name] }

// InstallerEnv reads one of the variables above. The earlier name wins when
// both are set: only this program reads it, while a neutral one may be there
// for something else, as a CI runner's own AGENT_NAME is.
func InstallerEnv(name string, getenv func(string) string) string {
	return cmp.Or(getenv(earlierEnv[name]), getenv(name))
}

// AgentCommandAt is the command of an Agent whose Diagnostics.BinaryPath is
// binaryPath, for a command its reader copies: DefaultAgentCommand for a path
// that names no valid one, since the host reports it.
func AgentCommandAt(binaryPath string) string {
	if name := path.Base(binaryPath); ValidAgentCommand(name) {
		return name
	}
	return DefaultAgentCommand
}

// maxAgentCommand bounds a command: it also names a service and files.
const maxAgentCommand = 40

var agentCommandPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*-agent$`)

// ValidAgentCommand reports whether an Agent may be installed under the
// command name: lowercase letters, digits and inner hyphens, ending in
// `-agent`, up to 40 characters. The ending says what the program is on a host
// its administrator did not brand, and the characters are safe in a path, a
// service name and a shell command, all of which it becomes part of. Whoever
// receives a command checks it: people run it with sudo.
func ValidAgentCommand(name string) bool {
	return len(name) <= maxAgentCommand && agentCommandPattern.MatchString(name)
}

// ValidProductName reports whether an Agent may call its product name: 1 to 40
// characters, none of them a control character, since it is written into the
// service's files, where a line break would start a setting of its own.
func ValidProductName(name string) bool {
	n := len([]rune(name))
	return n >= 1 && n <= 40 && strings.TrimSpace(name) != "" && !strings.ContainsFunc(name, unicode.IsControl)
}
