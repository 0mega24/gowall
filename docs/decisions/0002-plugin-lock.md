# 0002: pin plugin data in a TOML lock

Date: 2026-12-06
Status: accepted (brief 0008)

## Decision

Store `gowall.lock` next to the config. Each `[plugins.<name>]` table has `source`, `commit`
and `sha256`. The source is an HTTPS GitHub blob link. The commit is a full 40-digit hex SHA.
The digest is a 64-digit hex SHA-256 of the downloaded bytes.

Cache files under `<cache>/plugins/<commit>/<source path>`. Verify the digest before use.
Only plugin add, update and fetch use the network. Fetch uses the locked commit and digest.
Each template name uses its own lock entry. Config inheritance identifies a source by link,
so it rejects a link with conflicting pins.

Update shows a unified diff and moves the lock only with `--yes`. Use the approved go-udiff
module for this diff.

## Reason

A branch link can change. The lock makes a config portable and keeps generation and apply
usable offline. A digest mismatch stops use of the cached data. An atomic lock replacement
keeps a partial write from becoming the next lock.

Folder links are not supported in this milestone. They need a separate pack format decision.
