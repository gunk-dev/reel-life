# Development handoff

Last updated: 2026-09-26.

## Direction and approval boundary

The agreed priority is autonomous problem remediation with measurable recovery, trustworthy
diagnostics, and a short evidence-to-fix cycle. The agent may propose changes to the valley. A
person approves each change, and the change passes the checks that `valley checks` names for it; see
[mission and autonomy](mission-and-autonomy.md).

## Landed work

- Remediation foundation, redacted event ledger, outcome report, and deterministic Sonarr simulator.
- Redaction of Telegram tokens from HTTP errors.
- Frozen remediation evaluations, run by the `eval` check, and unique incident counts.
- Durable attempt reservations, restart recovery, and pre-action evidence gates.
- Complete, bounded Sonarr queue verification (18 evaluation scenarios).

Reel-life was active on laddie during a read-only check on 2026-09-13. A production evidence
snapshot was not obtained because sudo required authentication.

## Current increment

Monitor activity recording, safe failure categories, and reconciliation of interrupted remediation
are merged, and their reporting features are deployed. On September 26, laddie reported 1,527
completed polls, no health-request failures, one delivered health alert, and no remediation
incidents. Tool failures were one invalid-input and two not-found results. Production recovery rates
remain unproven.

Branch: `feat/investigate-missing-episode` adds read-only episode investigation and an explicitly
requested, freshly checked single-episode search. See
[episode investigation](episode-investigation.md). The next capability increment is awaiting review
and deployment; no production retry was performed in testing.

## Next increments

1. After episode investigation deploys, exercise it through chat on a real missing episode. Use
   sanitized diagnosis cases to improve explanations and verification; do not infer recovery from an
   accepted search command.
2. Track remediation notification delivery separately from the media action's outcome;
   reconciliation notifications currently remain best effort.
3. Design bounded ledger retention/compaction that preserves attempt state and incident identity
   across queue-ID reuse. Multi-process coordination remains outside the current single-owner
   deployment model.
4. Turn observed failures into reviewed evaluation cases and focused changes proposed to the valley.
   Expand remediation policies only after these reliability gaps are covered.

The first evaluation suite does not establish production recovery rates or complete the
self-improvement loop. Each next increment needs its own validation and review.
