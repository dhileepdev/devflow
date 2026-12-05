# ADR-004: Kubernetes manifest ingestion

## Status
Accepted

## Context
Developers maintain Kubernetes YAML manifests.
Custom JSON conversion creates unnecessary friction.

## Decision
Use Kubernetes apimachinery for YAML decoding
and resource.Quantity parsing.

Extract supported workload containers into
the ShipGuard domain model.

Preserve missing resource values separately
from explicit zero quantities.

Compare native quantities using Cmp().

## Consequences
Legacy JSON remains supported during migration.
Kubernetes dependencies increase binary size
and require ongoing security maintenance.

Full schema validation and live cluster
validation remain separate implementation phases.
