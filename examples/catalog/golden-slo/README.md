# Golden SLO by usage class

This inert catalog base renders a production stack request. A selected `goldenSLOProfiles` entry
creates one ratio SLO after the named destination datasource has been observed. Grafana generates
the recording rules and the fast-burn, slow-burn, and remaining budget alerts from that SLO.

The [reference profile](platform-input/golden-slo-profile.yaml) is a `GrafanaVendingConfig`, a
Composition function input with no cluster CRD. It is not included when you apply the catalog base.
Copy its `goldenSLOProfiles` entry into your platform Composition's function input, not into the
stack request. Replace the placeholder datasource UID and metric names with an existing
Prometheus-compatible datasource and metrics that measure a real workload.

The SLO is created through `initProvider`, so the platform supplies an initial template and later
tenant edits are retained. The template deliberately supplies no alert enrichment because its
assistant-investigation surface is preview and may change incompatibly.
