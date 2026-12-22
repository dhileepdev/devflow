# ADR-015: ShipGuard release engineering

## Status

Proposed

## Context

ShipGuard requires consistent distribution,
build identity and release verification.

## Decision

Use versioned Go binaries and release archives.

Include Git revision and build metadata.

Generate SHA-256 checksums and per-target SBOMs.

Require tests, vulnerability analysis and
integration verification before production release.

Separate release candidate creation from
release publication.

Use alpha versioning while mandatory
integration requirements remain incomplete.

## Consequences

Release artifacts are independently identifiable.

Developers can verify downloaded archive integrity.

No additional application infrastructure
or persistent database is required.

Artifact signing and reproducible archive
normalization remain future improvements.
