# easyssl-contract

The contracts easySSL's separately installed programs share, as Go types with
their JSON tags:

- `wire`: the Server and the Agent, over HTTPS.
- `plugincontract`: the Agent and each Plugin, one execution per operation.
- `catalog`: the Marketplace, which a Server publishes and an Agent reads
  before installing a Plugin.
- `l10n`: text carried in every supported language, used by all three.
- `redact`: the masking of private keys in a Plugin's output, which the Agent
  and the Server both apply.

The JSON tag is the contract, not the Go identifier. This module depends on
nothing outside the standard library, so it can be audited quickly.

## Writing a Plugin

A Plugin is one executable that the Agent runs once per operation, as root,
with the operation's name as its only argument: `describe`, `discover` or
`deploy`. The package documentation of `plugincontract` is the specification;
what a Plugin author must get right is:

- **One run, one answer.** A request rides stdin and a `describe` or `discover`
  answer rides stdout as JSON; stderr is for the Plugin's own diagnostics and is
  never parsed. `deploy` has no answer document: exit 0 means the Certificate
  is installed, anything else that it is not, and stdout is what happened, for
  a person to read. Its stderr is for what a person should look at: the
  administrators are notified of whatever a successful run wrote there. A
  command that reports success on stderr has those lines written to stdout by
  the Plugin.
- **Its version and the contract's.** `describe` reports the Plugin's own
  version and the contract version it was built against. The Agent installs a
  Plugin only from the catalog, after checking the artifact's SHA-256 against
  the one the catalog publishes, and runs it only while that contract version
  is one it speaks (rule 6 below).
- **Settings are declared, never guessed.** Every value `deploy` uses is a
  declared setting; the Server resolves it and the Plugin trusts it.
- **Settings are root on the host, by design.** A `command` setting is a script
  the Server sends that runs as root, and a `path` setting is a file the
  Plugin writes as root. Whoever can edit a Target's settings, the Server and
  its Organization's administrators, therefore holds root on that Agent's
  host. The host does not second-guess them; a Plugin says so in its
  description, and whatever shows such a setting says so beside it.
  `discover` reports each installation point it finds by those same settings,
  and what it cannot turn into one as a warning, never as a failure.
- **Text a reader sees** is `l10n.Text`, with English always present, in the
  Markdown subset stated on `SettingDeclaration.Description`. Paths, commands,
  values and program output are never translated.
- **`EASYSSL_*` environment variables** are reserved for this contract; a
  Plugin sets only the ones it documents for the commands it runs.

The smallest complete example is `generic-cli` in `easyssl-plugins`.

## Versioning

An Agent installed on a host cannot be upgraded by force, and a Plugin is
released apart from the Agent that runs it, so these rules hold from the first
release on.

1. **One version for the whole module**, its release tag, a semantic version
   that starts at `v0.1.0`. Every package moves with it, since they
   carry each other's types.
2. **What a version change means.** While at `0.x`, a breaking change moves the
   minor number and anything else the patch number. From `1.0.0` on, a
   breaking change moves the major number, an addition the minor number and a
   fix the patch number.
3. **Changes are additive.** A new field is optional and omitted when empty; a
   new endpoint, command type, operation or enum value may be added. A reader
   ignores fields it does not know and refuses only JSON it cannot parse. Each
   enum says what a reader does with a value it does not know, and the older
   side never refuses one.
4. **Breaking is two steps.** The new way is added beside the old one and the
   old one is marked deprecated in a release; it is removed only in a later
   breaking release.
5. **The Server supports the current breaking version and the one before.** An
   Agent older than that is refused with a code that says so, rather than
   failing at random; an Agent on the previous one is shown as needing an
   update before the next breaking release.
6. **Each side says its version.** The Agent sends the contract version with
   every request to the Server, and a Plugin reports the one it was built
   against in its `describe` answer, which the Agent checks before running it.
   A new operation is called only on a Plugin built against a version that has
   it.
7. **A released message stays readable.** Every message has an example kept per
   released version, which every later build must still decode. `contracttest`
   checks it: each package's current examples are in `testdata/`, and
   `scripts/release.sh` copies them to `testdata/v<version>/`, which never
   change.
8. **Versions are tied to release tags.** A program, the Agent or a Plugin,
   reports the version its release tag sets at build time. A build of any
   other commit reports the last release plus `+dev.` and that commit
   (`0.1.0+dev.a128250e9719`), and a build made without the release tooling
   reports `0.0.0`: neither is ever a release, and a reader comparing versions
   ignores what follows `+`. This module is
   compiled into other people's programs, which pass it no build flags, so its
   version is the constant `ContractVersion` and the tag follows it:
   `scripts/release.sh` tags no other version, and refuses a breaking change
   that `PreviousBreakingVersion` does not record, and a version with no entry
   in `CHANGELOG.md`.
9. **One encoding.** A time is RFC 3339 in UTC and its name ends in `At`
   (`notBefore` and `notAfter` keep their X.509 names). A list is always
   present, `[]` when empty, so a reader never tells "none" from "not sent". A
   scalar that is unknown or does not apply is omitted, never sent as `""` or
   a zero time standing for something. `TestEncodingRules` checks the names
   and the lists.

