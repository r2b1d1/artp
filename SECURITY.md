# Security policy

## Reporting a vulnerability

Please report security problems privately, using GitHub's
[private vulnerability reporting](https://github.com/r2b1d1/artp/security/advisories/new) for this
repository, and not in a public issue. Include what you found, how to reproduce
it, and the version. You can expect a first reply within a few days.

## Scope notes

- `artpd` can load images into the Docker engine of the host it runs on, which
  is a powerful capability. Hardening advice is in the README's security notes.
- Saved tokens are encrypted with a key derived from the user's password; a weak
  password weakens that protection.
