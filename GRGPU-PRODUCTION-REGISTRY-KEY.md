# GRGPU ∞ · Future production registry authority key

Status: procedure only. No production key was created in this build. The repository does not contain a registry private seed.

The current clients trust this test authority public key:

`214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e`

That test key is enough for the private Genesis trial if the owner keeps the matching seed offline. A production key is a later decision, required before wider distribution of official clients that must not trust the test authority.

## Who may create it

Only the owner. Not a server, not a cloud workspace, not a chat, and not a CI job.

The private seed is created on a computer the owner controls, preferably offline. The seed never goes to the Genesis servers, the repository, an artifact log, or a message.

## What the owner does, when the owner decides

1. Use a clean offline directory owned only by the owner.
2. Run `grgpu registry init` in that directory, with the data directory set to that same offline directory.
3. Confirm that `registry-authority.seed` and `registry-authority.pub` were created, and that the public key is 64 hex characters.
4. Copy the public key to a separate note. Leave the seed in the offline directory.
5. Rebuild the official clients so the embedded public key is the new public key. Until that rebuild, existing clients will reject registries signed by the new key.
6. Sign the real Genesis registry with the new seed, on the owner computer, after the real node ids and public addresses exist.
7. Keep at least one offline backup of the seed, encrypted or on offline media the owner controls. Losing the seed means the owner cannot sign a newer registry for clients that trust that public key.
8. Destroy working copies of the seed from any computer that is not the offline store.

Do not run `registry init` on a Genesis server. Do not place `registry-authority.seed` in `/var/lib/grgpu-infra`. Servers receive only the public key and the signed registry.

## What this build does not do

- It does not create a production key.
- It does not replace the embedded test public key.
- It does not print, upload, or store the current test seed in the repository.
- It does not ask anyone to paste a seed into chat.

For the private trial, keep using the existing offline seed that matches the public key above. Do not run `registry init` for that trial, because a new seed would not match the clients already built.
