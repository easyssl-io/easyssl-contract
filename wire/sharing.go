package wire

import "github.com/easyssl-io/easyssl-contract/l10n"

// Sharing a private key between Agents. The Server never receives a key in a
// form it can read: an Agent encrypts it with an Encryption password that the
// Server never receives either, and the Server only stores the result and hands
// it to the other Agents that hold the same password.
//
// An Encryption password is 32 random octets written as EncryptionPasswordPrefix
// followed by their unpadded base64url, generated on an Agent and copied to the
// others by a person. The Server knows it only by its fingerprint, the
// lowercase hex SHA-256 of the password as written, which reveals nothing of
// it since nobody can guess 32 random octets.

// EncryptionPasswordPrefix starts every Encryption password, so one pasted
// where a fingerprint was expected, or the other way round, is told apart.
const EncryptionPasswordPrefix = "esep_"

// EncryptedKeyVersion is the first octet of every Encrypted key, naming how
// the rest is built. Version 1 is AES-256-GCM with the password's 32 octets
// directly as the key, then the random 12-octet nonce the cipher prepends, the
// ciphertext of the key's PKCS #8 DER and the tag. The additional
// authenticated data is the key's SPKISHA256 as written, so an Encrypted key
// cannot be passed off as another key's. The Server reads only this octet,
// and refuses a version it does not know; an Agent refuses to decrypt one.
const EncryptedKeyVersion = 1

// EncryptionPasswordInfo is one Encryption password installed on the host, by
// its fingerprint only. Inventory.EncryptionPasswords lists them.
type EncryptionPasswordInfo struct {
	Fingerprint string `json:"fingerprint"`
}

// EncryptionPassword is one Encryption password the Organization knows, as
// RouteAgentEncryptionPasswords answers it: its fingerprint and the name it
// was given, never which Agents have it.
type EncryptionPassword struct {
	Fingerprint string `json:"fingerprint"`
	Name        string `json:"name"`
	// Deactivated: nothing is encrypted with it nor handed out any longer,
	// usually for a suspected exposure, until someone reactivates it in the
	// web console. An Agent does not add a deactivated one.
	Deactivated bool `json:"deactivated,omitempty"`
}

// EncryptionPasswordsResponse is every Encryption password of the Agent's
// Organization, deactivated ones included.
type EncryptionPasswordsResponse struct {
	EncryptionPasswords []EncryptionPassword `json:"encryptionPasswords"`
}

// EncryptionPasswordRegistration records a password an Agent has just
// generated, before it stores it, so that it has a name from the start. The
// Server answers the EncryptionPassword it recorded (201).
type EncryptionPasswordRegistration struct {
	Fingerprint string `json:"fingerprint"`
	// Name is unique in the Organization, ignoring case, and made of 1 to 63
	// letters, digits and hyphens.
	Name string `json:"name"`
}

// Error codes of RouteAgentEncryptionPasswords.
const (
	// CodeEncryptionPasswordNameTaken (409): another Encryption password of the
	// Organization has that name.
	CodeEncryptionPasswordNameTaken = "encryption_password_name_taken"
	// CodeEncryptionPasswordNameInvalid (400): the name is empty, too long or
	// has a character other than a letter, digit or hyphen.
	CodeEncryptionPasswordNameInvalid = "encryption_password_name_invalid"
	// CodeEncryptionPasswordExists (409): the fingerprint is already recorded.
	// Generating 32 random octets never repeats one, so this is a registration
	// sent twice.
	CodeEncryptionPasswordExists = "encryption_password_exists"
)

// Command types of key sharing. RefID of both is the Encrypted key, the
// association of one key with one Encryption password.
const (
	// CommandEncryptKey asks an Agent that holds the key and the password to
	// encrypt the one with the other and submit the result. An Agent never
	// encrypts a key on its own, only in answer to this.
	CommandEncryptKey = "encrypt_key"
	// CommandRetrieveEncryptedKey asks an Agent that holds the password and not
	// the key to read the Encrypted key, decrypt it, check that it is the key it
	// names and add it to its keystore.
	CommandRetrieveEncryptedKey = "retrieve_encrypted_key"
)

// EncryptedKeyWork is what RouteAgentEncryptedKey answers the Agent a command
// names: which key, with which password, and for a retrieval the Encrypted
// key itself.
type EncryptedKeyWork struct {
	KeySPKISHA256                 string `json:"keySpkiSha256"`
	EncryptionPasswordFingerprint string `json:"encryptionPasswordFingerprint"`
	// EncryptedKey is standard base64, present only for a retrieval.
	EncryptedKey string `json:"encryptedKey,omitempty"`
}

// EncryptedKeyResult is the Agent's answer to either command, posted to
// RouteAgentEncryptedKeyResult: the Encrypted key it built, or why it could
// not encrypt or decrypt, in every language. A retrieval that succeeded posts
// nothing: the key's appearance in the next inventory is its result.
type EncryptedKeyResult struct {
	// EncryptedKey is standard base64, set only in answer to CommandEncryptKey.
	EncryptedKey string    `json:"encryptedKey,omitempty"`
	Error        l10n.Text `json:"error,omitempty"`
}

// Error codes of the Encrypted key routes. Both are terminal for the Agent,
// which acks the command and does nothing more with it.
const (
	// CodeEncryptedKeyNotFound (404): no Encrypted key with that id is waiting
	// on this Agent, whether it never existed, was deactivated, or is meant for
	// an Agent that holds something this one does not.
	CodeEncryptedKeyNotFound = "encrypted_key_not_found"
	// CodeEncryptedKeyNotRequested (409): the Server no longer wants what the
	// command asked, usually because another Agent already submitted it.
	CodeEncryptedKeyNotRequested = "encrypted_key_not_requested"
)
