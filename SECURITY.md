# Security Policy

## Reporting a Vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.

Instead, email **sean@lidy.me** with:

- A description of the vulnerability and its potential impact
- Steps to reproduce or a minimal proof-of-concept
- Any suggested mitigations if you have them

You can expect an acknowledgement within 48 hours and a resolution timeline within 7 days depending on severity.

## Scope

gowall reads image files from disk, renders templates into files in user directories (with backups and a journal), and fetches plugin templates and configs from GitHub when you run `gowall plugin add` or `gowall plugin update`. Security issues are most likely to involve path traversal or unsafe file writes through template targets, plugin content that escapes its declared target, a lock file that fails to stop changed plugin content, or decoding of untrusted images. These are treated as bugs with high priority.
