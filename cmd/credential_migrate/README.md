# Subsystem credential cipher migration

Subsystem account passwords are now written as versioned AES-256-GCM ciphertext:

`enc:v1:<base64 nonce+ciphertext>`

The version marker makes authenticated current ciphertext distinguishable from historical rows. Historical rows may be either unprefixed AES-GCM ciphertext or plaintext from older deployments.

## Safe sequence

1. Deploy code that understands `enc:v1:` while retaining read compatibility for unprefixed rows.
2. On the production host, run a report only (the default):

   `go run ./cmd/credential_migrate`

   The command prints counts only. It does not print user IDs, system codes, usernames, passwords, ciphertext, or keys.
3. Back up the database using the normal operator procedure.
4. Explicitly migrate legacy rows:

   `go run ./cmd/credential_migrate --apply`

   Updates run in one transaction and use an optimistic password compare-and-swap so a concurrent binding change aborts rather than being overwritten.
5. Verify closure:

   `go run ./cmd/credential_migrate --require-zero-legacy`

   A non-zero exit means legacy rows still exist.
6. Only after production reports zero legacy rows should the temporary unprefixed-read compatibility path be removed in a follow-up change.

The configured `database.sys_password_encrypt_key` is mandatory. Missing keys fail encryption/decryption rather than writing plaintext.
