# Changelog

Every release of `easyssl-contract`, newest first. What a version number
promises is in [README.md](README.md#versioning); `scripts/release.sh` tags
no version this file has no entry for.

## 0.2.10

- `wire`: an Agent can be installed under another command than
  `easyssl-agent`, which is now `DefaultAgentCommand`. `ValidAgentCommand` and
  `ValidProductName` say which names it may have, `AgentCommandAt` reads the
  one a host reports, and
  `CheckinResponse.AgentCommand` answers the installer's check-in with the one
  the Agent's Organization uses.
- `wire`: the install command's variables no longer name easySSL:
  `REGISTRATION_KEY`, `REACTIVATION_TOKEN`, `AGENT_NAME`, `AGENT_LANG` and
  `AGENT_PLUGINS`. `InstallerEnv` reads them and the names they had, which keep
  working.

## 0.2.9

- `wire`: `GET /agent/me/certificates` (`RouteAgentMeCertificates`) answers
  the Certificates that deactivating the Agent reaches, `AgentCertificates`,
  so an uninstall can name them before it asks.
- `wire`: `Inventory.AutoUpdate` says whether the host updates its Agent and
  Plugins by itself and how its last update ended (`UpdateRun`). An Agent that
  cannot sends none.
- `catalog`: `PluralCommandsSince`, the first contract version whose Agents
  have the commands `plugins` and `encryption-passwords`, renamed from
  `plugin` and `encryption-password`.

## 0.2.8

- `plugincontract`: `ReferencesTruncated` is deprecated. The Agent now trims
  a `discover` answer that is too large to whole installation points itself,
  so a Plugin no longer trims or flags its list.
- `plugincontract`: how the Agent stops a `deploy` or `relocate`: `SIGTERM`,
  then, 30 seconds later, the whole process group.

## 0.2.7

- `plugincontract`: `ShellQuote` makes one POSIX shell word of a value, the
  quoting the Agent and the Plugins use for every command built from a path
  or name read from the host.

## 0.2.6

- `plugincontract`: `MaxReferences` is 200, up from 100, and a discovered
  Target's `referencesTruncated` says a Plugin found more references than it
  sends, so the Agent refuses to move a certificate whose list is incomplete.
  A Plugin built against an earlier version cut its list at 100 silently
  (`LegacyMaxReferences`, `ReferencesTruncatedSince`).

## 0.2.5

- `wire`: sharing a private key between Agents through Encryption passwords
  the Server never receives. The inventory lists the host's Encryption
  passwords by fingerprint (`encryptionPasswords`);
  `/agent/encryption-passwords` lists the Organization's and records a new
  one; the commands `encrypt_key` and `retrieve_encrypted_key` and the routes
  `/agent/encrypted-keys/{id}` and `/agent/encrypted-keys/{id}/result` carry
  Encrypted keys, whose format `EncryptedKeyVersion` names.

## 0.2.4

- `redact`: the masking of private keys in a Plugin's output, moved from the
  Agent so that the Server applies the same one.
- `plugincontract`: `deploy`'s stderr is for what a person should look at, and
  the administrators are notified of what a successful run wrote there.

## 0.2.3

- `plugincontract`: `RelocateRequest.note`, a line of text the Plugin leaves
  as a comment on each configuration line it changes.

## 0.2.2

- `plugincontract`: a discovered certificate's `certificatePem` (the leaf) and
  `chainPem` (what the server sends after it), so the Server can describe a
  certificate it did not issue.

## 0.2.1

- `catalog`: the Agent build a Server hands out (`Response.Agent`: its version
  and one artifact per platform), which an Agent from this version on
  (`AgentUpdateSince`) reads to update itself. Its shape is frozen across
  breaking versions.
- `catalog`: each Plugin's `contractVersion`, the contract its build was made
  against, so an Agent updating itself can tell whether it would still run the
  Plugin builds it is about to install.
- `catalog`: `Release`, one finished release of a Plugin or of the Agent as its
  `releases.json` records it, listed as each Plugin's `releases` and the
  response's `agentReleases`.

## 0.2.0

Breaking, for moving certificates out of another ACME client's directory:
the Agent, no longer each Plugin, refuses to deploy into a directory another
ACME client manages. A 0.1 Agent would run a 0.2 Plugin with nothing refusing
those paths, so this release moves the breaking version and such an Agent
refuses such a Plugin; a 0.2 Agent still runs 0.1 Plugins, which keep their
own check, and a Server still answers 0.1 Agents (`PreviousBreakingVersion`).

- `plugincontract`: a discovered Target's `references` (where the
  configuration names its files) and `warnings` (why it is not suggested;
  any warning means not suggested), and the `relocate` operation, which
  rewrites those references and is called only on a Plugin reporting 0.2.0
  or later (`AtLeast`, `RelocateSince`).

## 0.1.0

The first release. It freezes four contracts at their first version; from
here on they change only as Versioning allows.

- `wire`: the protocol between the Agent and the Server. Registration and
  reactivation, check-in, commands and their event stream, the signing work
  and the CSR the Agent returns, the Deployment work and its result, the
  host's inventory, and error responses.
- `plugincontract`: the protocol between the Agent and a Plugin. The
  `describe`, `discover` and `deploy` operations and the setting types a
  Plugin declares.
- `catalog`: the Plugin catalog a Server publishes for its Marketplace.
- `l10n`: text carried in every language, English and Spanish so far.

Each message's example for this version is kept under `testdata/v0.1.0/` in
its package, and every later version must still decode it.
