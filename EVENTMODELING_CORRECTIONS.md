# EVENTMODELING.md — Corrections & Adjustments Log

This is a derived summary of `EVENTMODELING.md`: every `CORRECTION` / `ADJUSTMENT`
annotation in that interview transcript, paired with what it overturned. It exists
so the final ruleset can be checked at a glance without re-reading the full
interview trail. If `EVENTMODELING.md` changes, re-derive this file rather than
hand-editing it out of sync.

| # | Topic | Final Verdict | What It Corrected |
|---|---|---|---|
| 1 | Build cancellation refund | Flat refund: toLevel==1 → 100% refund (removed); toLevel>1 → 75% refund (reverts one level). No time window — cancellable any time before completion. | Discarded an earlier **time-proportional refund model**, and a wrongly-assumed **90s cancellation window** (that 90s window is a Rally Point/troop-movement rule, not a build-queue rule). |
| 2 | Crop build restriction ("unfixable" case) | No truly unfixable state exists — crop field (cropland) upgrades are **always allowed unconditionally** (the dig-out mechanism). Difficulty is purely economic. | Earlier note claimed a "wheat-kill" village could be genuinely stuck, requiring "delete and restart" — that conflated player resignation with an actual game rule. Wrong. |
| 3 | "Smithy" building | There is **no single Smithy** — two independent buildings/queues: **Blacksmith** (weapons→attack) and **Armoury** (armour→defence), each its own stream/events. | Earlier catalog modelled one unified `SmithyQueue`/`SmithyUpgradeCompleted` — corrected to the two-building split. |
| 4 | Conquest vs. training queue | `VillageConquered` **cancels the TrainingQueue** (and ResearchQueue) — no exceptions. Per-building catapult/demolition (non-conquest) still does **not** cancel queues — that part still stands. | Prior research (from TravianZ source code) concluded conquest does *not* touch training/research queues, only tdata/abdata/enforcement. That was a **bug/omission in the TravianZ fan reimplementation** — official docs + community confirm the real game wipes the training queue on conquest. |
| 5 | Map topology | Map is **toroidal** (wraps on both axes, no borders). Canonical distance = kirilloid `delta()`/`hypot` formula. Final naming: the user-facing size input **is** the quadrant directly (no even-number rule, no halving anywhere). Border-tile forcing removed. | Original design stated the map was **bounded with hard edges** and forced border tiles to type-3 village — corrected once official sources (Fandom) confirmed toroidal wrapping. This single fix cascaded through **two further naming rewrites** (worldSize+quadrant split → then quadrant-as-the-only-input) before settling. |
| 6 | Spawn radius expansion driver | **Occupancy-driven**, blended with the existing time-based radius as a floor: `effectiveRadius = max(timeRadius, occupancyRadius, MinSpawnRadius)`. | Initial assessment judged the existing (pure time-based) `spawn_algo.go` "functionally acceptable as-is" and called the time-vs-occupancy gap a minor, defensible divergence — later overridden to blend in real occupancy for faithful T3.6 clustering. |
| 7 | Oasis constants | All previously hardcoded T3.6 constants (maxStore, productionPerHour, regenIntervalTicks, animal tier caps, animals-per-pass) move into `WorldCreated.oasisSettings` (per-world config); production fully unified into tick-time `rate × Δticks` accrual. | Earlier oasis research treated these as fixed, source-verified constants — adjusted to match the existing config pattern (tileWeights, quadrant) and to generalize the accrual model. |
| 8 | Trade Office capacity | Gaul/Teuton **+10%/level**; Roman **+20%/level** (T3.5/3.6 buff) — capacity only, not speed. | Earlier derivation only captured the flat +10%/level rule and **missed the Roman-specific doubled rate** — corrected against Automation.php + the 3.6 manual. |
| 9 | Tournament Square | T3.6 values: **30-square** threshold, **+10%/level**, max **+300% (×4)** at L20; whole-journey speed model (not split-segment); threshold/per-level now world-config. | Earlier note used **T4/Legends numbers** (20-field threshold, +20%/level, ×5 max) — flagged and replaced with verified T3.6-specific values. |
| 10 | Hero / Adventures | T3.6 hero is promoted from an existing troop at Hero's Mansion, gains XP via **combat only** — no roaming/adventure system. | Earlier quest design included a "10 Adventures" task and a roaming solo-hero adventure map — that's a **T4/Legends feature** and was fully removed from the T3.6 model. |

## Scope note

Everything else in `EVENTMODELING.md` (squash decisions, stream design, the
16-point validation checklist, Steps 6–8) was never flagged with a
correction/adjustment and stands as originally written. Search that file for
the literal strings `CORRECTION` / `ADJUSTMENT` to locate the full context
behind any row above.