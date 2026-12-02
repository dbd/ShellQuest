# v3 Phase 6: Disk-loaded SRD content catalogs

## Context

ShellQuest currently compiles its equipment templates and class, species, background,
and spell definitions into Go. `spsq` and `espsq` also construct registries separately
from the one read by the resolver, controller, snapshot, and client. Load definitions
from disk at startup, porting the existing implemented content and allowing data-only
corrections without rebuilding. Adding spells, backgrounds, classes, species, items,
or new mechanics is outside this phase.

- Keep separate item, species, background, spell, and class catalogs, with one active
  registry set per process. Reject unknown JSON fields and require the selected disk directory.
- Migrate class level grants and spellcasting progression, not engine rules. Resource
  capacities, pool state and recovery, XP thresholds, spell-slot tables, features,
  hooks, and resolver behavior stay in Go. The reaction-feature refactor in Step 0
  changes how existing reaction spells are selected, not their mechanics. This
  supersedes the original Phase 6 rebuild-free resource-table and broad balance-value
  criteria in `v3-foundations.md`.
- All shipped definitions must comply with D&D SRD 5.2.1. The loader checks typing
  and that keys and references exist; it does not judge values, gameplay behavior,
  or SRD fidelity. Review
  migrated definitions against the SRD. Data-only corrections are allowed: record
  each intentional difference from the Go definitions for parity review. Track existing
  mechanics discrepancies separately. Do not add class ownership, multiclass
  restrictions, stacking rules, or a general feature-dependency framework.
- Phase 5b is not a dependency. Counterspell can use the disk catalog once its Go
  mechanics land. The foundations proof-slice prerequisite is waived for this content
  migration; Counterspell remains outstanding work. Do not add runtime reload, overlays,
  or a general save-migration system.
- Saves require their referenced content to remain available; they do not pin catalog
  hashes or values. Additions, description/typo fixes, supported value corrections, and
  deletion of unused entries do not invalidate saves. Keep save version 1 and existing
  restore semantics. Existing items retain saved templates; spells use current specs;
  class/species/background grants add missing features without removing saved ones.

## Step 0: reaction features, options, and intents: one generic spell-reaction feature ✅ Done

Implemented and verified with `make test`, `make boundaries`, `make fmt`, `make lint`,
`make build`, and `make builde`. Reaction choices use `ReactionSpecs(ctx)`; selection
carries `SpellKey` through the client/UI, AI, intent, and resolver. Save version remains 1.

Replace the per-spell `SpellReaction` instances with one feature per actor, analogous
to Opportunity Attack. It stores only its instance ID, with no spell key. Actor
construction grants it idempotently without iterating the spell catalog.

Discover reaction-spell choices from the actor's prepared spell specs. A candidate
must have `CostReaction` and a trigger matching the current event. Use shared,
side-effect-free eligibility logic for option discovery and resolver validation:
check preparation by the chosen class, trigger, reaction budget, and available slots.
`ReactionSpecs(ctx)` discovers prepared reaction-spell candidates. The shared eligibility
layer checks preparation, trigger, action economy, and spell slots before invoking
`CanReact`; the hook has no additional conditions and must not repeat those checks.
The resolver also validates the selected class and exact slot before spending.
Merely finding a spell with `CostReaction` is insufficient. Keep unavailable matching options with their
existing explanatory reasons, and leave unrelated triggers out of the menu.

Adapt the reaction hook/spec contract to support multiple contextual choices from
one feature; Opportunity Attack still supplies a single choice. Spell choices share
the feature ID but carry distinct spell keys. Extend `IntentReact`, `ReactionCtx`,
client/UI selection, and AI selection to carry the selected spell key along with class
and slot. Never identify a spell choice by feature ID alone. Preserve deterministic
option order. Revalidate the selected spell, class, trigger, and exact slot before
spending the reaction; `React` schedules the existing cast intent with that selection.
Keep the existing operation ordering and spell-slot spending behavior.

Preserve version-1 saves through a narrow compatibility normalization in actor restore:
ignore the old spell parameter on saved `SpellReaction` features, retain the first
saved instance and its ID, and skip later instances of that same feature type before
construction. If none exists, grant one normally. Future saves write one instance with
no spell parameter. This does not alter known/prepared spell lists or discard their
required references. Do not retain dangling per-spell features or add Counterspell.

Tests pass: Shield and Opportunity Attack retain their existing behavior; one actor
has exactly one spell-reaction feature regardless of catalog size. Synthetic supported
reaction-spell fixtures exercise multiple choices sharing one feature ID, distinct
triggers, class/slot selection, and rejection of stale or invalid choices before
spending. A legacy save with several per-spell instances loads and resaves as one
generic feature, preserving the retained ID.

## Step 1: `internal/adapters/content/`, `content/`: decode and validate five catalogs ✅ Done

Implemented and verified with `make boundaries`, `make test`, `make lint`, `make fmt`,
`make build`, and `make builde`. The commands still start from the compiled definitions.

Ship catalogs in the repo-root `content/` directory. Split items by key prefix into
array files such as `items/armor.json` and `items/weapon.json`. Similarly group species
in array files such as `species/elf.json` and `species/human.json`, keeping related
lineages together. Keep `backgrounds.json` as one array. Store each class as a single
object in its own file, such as `classes/wizard.json`. Require the `items/`, `species/`,
and `classes/` directories and read their direct `.json` children in name order.
Entry identity is its `Key`, not the filename. Reject duplicate keys across files and
name both sources. The item catalog includes weapons, armor, and plain item templates.

Decode straight into the specs and `types.ItemTemplate`: no DTOs, no entry structs,
and no JSON struct tags. JSON keys are the Go field names, so a field added to a spec
is its own content key. Write every field explicitly in shipped content, including
zero values and `null` pointers. Decode with `encoding/json.Decoder` and
`DisallowUnknownFields`.

Types that are not plain JSON values serialize themselves, beside their definitions:
int enums and `dice.Die` have `ToString`/`XFromString` switches with `MarshalText`
/`UnmarshalText` over them; `types.Tags` and `targeting.Filter` marshal as string
arrays. Dice are arrays of die names (`["d8", "d8"]`). Spell targeting, area, and move
distances are in tiles, as the specs hold them. `types.Scaling` uses maps keyed by
level so content can name the level. Entry keys and key references must be declared
in `types`; the `XKeyFromString` switches check this, called by the loader, not by
unmarshalling, so synthetic fixtures and saves are not forced through them. A declared
key alone does not prove a mechanic is implemented.

These marshal methods change the save format for item templates and effects, which
now write the same names as content. Version-1 saves written before this step that
hold items do not load.

Keep the existing cantrip/leveled split and store one spell object per JSON file:
`content/spells/cantrip/fire_bolt.json`, `content/spells/level-1/shield.json`, and
`content/spells/level-2/` through `level-9/` as content is implemented. Require the
`spells/` root; absent level directories are allowed. Discover `.json` files one
level below that root in deterministic path order. Use the spell's `key`, not its
filename, as its identity. Reject a spell outside a recognized level directory,
a declared level that does not match its directory, or a duplicate key anywhere
in the spell tree; name both files for duplicate keys. The repo-root `spells.json`
is reference data, not runtime input. Migrate only supported spells; do not split,
modify, or load the reference file wholesale.

Add `content.LoadDir(dir string, mechanics *feature.Registry) (*registry.Registry, error)`.
Add a non-instantiating `Has(key types.FeatureKey) bool` lookup to the feature registry
for validating grants. Read and decode every required file into a local registry set;
only return a set after all entries and cross-references pass. Never install anything
from the loader. Validate without calling constructors that allocate instance IDs.

- Reject invalid JSON, trailing JSON values, unknown fields, duplicate entry keys, and
  unknown enum, die, tag, key, and reference values. Name the file, entry key, and
  field in errors where applicable. Duplicate JSON object members are left to the
  Go 1.27 JSON decoder.
- The adapter checks typing and existence only: keys are declared, feature grants are
  registered, eligible spells are in the loaded spell catalog at the listed level,
  and a spell's level matches its directory. Do not check value ranges, gameplay
  combinations, or what is playable.
- Trim Wizard's eligible-spell lists once when authoring the shipped JSON, preserving
  order and levels. The loader must reject dangling spell references, never silently
  trim them. Omit unimplemented entries instead of making them castable placeholders.
  Leave supported class grants and spell progression intact except for documented
  data-only SRD corrections.
- The loader does not know what is playable. Requiring Unarmed Strike and the demo's
  entries (Wizard and its known/prepared spell keys, plus any other catalog entries
  the startup actors consume) belongs to startup wiring in Step 3. The demo Goblin's
  existing unregistered species label is not a content reference to resolve in this
  migration; don't invent a Goblin species entry or add traits to the demo.

Tests pass: add loader tests for the shipped set and malformed or incomplete fixture
sets while the current startup path remains unchanged.

Implementation includes the minimal Step 2 prerequisites needed to return the loaded
set: `registry.NewEmpty()`, an item subregistry, and a `RegisterTemplate` that builds
weapons, armor, and plain items. Immutable publication and the active accessor remain
in Step 2. See [Content catalogs](../content-catalogs.md) for the disk format and the
differences from the compiled definitions.

## Step 2: `internal/domain/registry/`, `internal/domain/items/registry.go`: build immutable registry sets

Build on the empty registry constructor and typed item-template registration introduced
as Step 1 prerequisites. Preserve the current precedence of a saved instance template
over its catalog default and fresh template copies for each constructed item.

Add `registry.Install(reg *Registry) error` and `registry.Active() *Registry`. Install
once, after successful validation, and replace direct production reads of the exported
`GlobalRegistry` variable with the accessor. Freeze all five registries when publishing
and prevent callers from replacing subregistries or mutating their data. Registration
must fail after freezing; lookup methods and item factories must not return aliases to
mutable maps, slices or pointers inside the active set. Where traversal order affects
creation or rendering, preserve the existing order and use a stable key tie-breaker.

Keep the built-in Go definitions available long enough for migration parity tests.
Give each test executable that reads the active registry one frozen fixture containing
its required built-in and synthetic entries, registered before publication. Use local
uninstalled sets for loader/registry tests, and subprocesses for integration cases
requiring different active catalogs. Do not replace a live set or mutate it in parallel
tests. Synthetic domain fixtures need not pass the disk loader's production key checks.
Do not move disk reads into domain packages or package initialization.

Tests pass: registry tests verify both immutability and fresh item instances; fixture
construction keeps existing behavior during the cutover.

## Step 3: `cmd/spsq/main.go`, `cmd/espsq/main.go`, `internal/domain/state/factory.go`: switch both binaries to disk

Give both commands `--content-dir`, default `./content` relative to the working
directory. Share startup wiring: build the Go feature registry, load and validate
all five catalogs, check demo requirements for a new game, install the set, and pass
its item registry and the same feature registry to `state.NewFactory`. Do this before
world generation, save reconstruction, or UI startup. Missing or invalid disk data
is fatal; there is no embedded or compiled fallback. Reuse the installed set for game,
snapshot, resolver and client reads instead of constructing duplicate defaults. Keep
existing explicit factory inputs for tests.

In `state.Factory.NewActor`, replace `weapon.TemplateUnarmedStrike()` with construction
by `types.ItemKeyWeaponUnarmedStrike` through the factory's item registry. Propagate
construction errors and preserve the rule that an empty weapon slot on restore stays
empty if the actor already has Unarmed Strike. Continue to derive equipped-item
features through the existing equip path. Preserve the single `NewActor` path, its
idempotent grants, spent pools, and saved custom item templates. After parity checks,
remove compiled definition tables and `RegisterAll` paths as production defaults;
retain Go constructors and mechanics registries.

Tests pass: the shipped JSON reproduces the previous supported content, apart from
the one-time Wizard list trim and documented data-only SRD corrections. Both commands
share startup validation; missing content fails even when `--load` is supplied.

## Step 4: `internal/adapters/save/save.go`: validate references before reconstruction

Keep `savedata.CurrentVersion` at 1. Do not add catalog fingerprints, key manifests,
or archived definitions to `SaveFile`. Existing saves remain loadable when their
required references resolve. Leave `SaveState`, its action-boundary timing, and the
actor/RNG payload shapes unchanged apart from Step 0's generic reaction feature params.

Add a non-instantiating preflight at the start of `save.Reconstruct`, using the same
catalog and mechanics registries as its factory. Decode and validate saved references
before restoring ID counters, generating the world, or constructing any actor. Check
actor classes, known/prepared spells, inventory item keys, species/background references,
saved feature keys, and effect references. Inventory keys still require catalog factories
even when a saved custom template exists; reject an incompatible item kind under the
same key. Validate saved custom templates without replacing them with current defaults.
Ignore empty/unknown species/background sentinels and the existing demo Goblin species
label; these are not catalog dependencies. Do not silently tolerate other missing
species or backgrounds. Legacy per-spell reaction params are handled by Step 0 and
are not spell dependencies; known/prepared spell references always are.

Report all unresolved references with catalog/mechanics category, key, and actor context
in deterministic order. Explain that the selected directory must supply those entries
and that another directory can be selected with `--content-dir`. Do not reject a save
merely because an entry changed or an unused entry was removed. Current catalogs must
still validate internally: deleting a spell requires fixing class eligibility lists
that reference it, independently of whether a save uses that spell.

Preserve existing restore semantics: current spell specs take effect immediately;
saved item templates take precedence; grants at or below the actor's current level
add missing features, which persist on the next save. Removing a grant does not remove
a saved feature. Do not reconcile saved actors retroactively with every catalog edit.

Tests pass: version-1 saves load; additions, description/value corrections, reformatting,
and deletion of unused entries remain compatible. Missing required references and
incompatible item kinds fail before any reconstruction side effects. Multiple missing
references are reported together. Existing item templates remain intact, and a newly
added implemented feature grant appears on load and persists after resaving.

## Step 5: `docs/README.md`, `docs/plans/v3-foundations.md`: document content and rollout

Document the five catalogs, spell directory layout, field shapes, example entries,
supported mechanics keys, `--content-dir` for both binaries, and how to ship or point to the disk directory when
running outside the repo. Explain what strict validation can verify, what still needs
SRD review, and reference-based save compatibility, including which corrections affect
existing actors and which saved values remain authoritative. Link this plan from the
foundations roadmap; replace the resource-table/broad balance-value exit criterion with
loading and correcting existing supported definitions without rebuilding. Update the
proof-slice prerequisite to allow this migration before Phase 5b, keeping Counterspell
explicitly outstanding. Remove the stale Phase 1 statement promising resource-capacity
tables will become data in Phase 6. Document the generic spell-reaction feature and
version-1 compatibility normalization.

Tests pass: documentation only; examples are exercised using the loader and smoke test.

## Critical Files

| Step | File | Change |
|---|---|---|
| 0 | `internal/domain/{feature,hooks,controller,resolve,intent,state}/`, `internal/client/`, reaction UI call sites | One generic spell-reaction feature, contextual choices, selected spell in intents, legacy restore normalization |
| 1 | `content/`, `internal/adapters/content/`, `internal/domain/feature/registry.go`, `internal/domain/registry/registry.go`, `internal/domain/items/registry.go` | Ship and validate split catalogs; supply empty-set and typed-item prerequisites |
| 2 | `internal/domain/registry/`, `internal/domain/items/registry.go` | Publish one frozen set and build typed item instances |
| 3 | `cmd/{spsq,espsq}/main.go`, `internal/domain/state/{factory,actor_factory}.go` | Load from disk and use the installed definitions for startup and actor construction |
| 4 | `internal/adapters/save/save.go` | Preflight required saved references without changing version 1 or save timing |
| 5 | `docs/README.md`, `docs/plans/v3-foundations.md` | Document authoring, deployment, and save compatibility |

## Verification

- Run `make test`, `make boundaries`, and `make build`; build both commands explicitly
  if not covered by the build target. Run both from the repo root and from another
  working directory with an absolute `--content-dir`.
- Test invalid syntax, unknown fields, duplicate entry keys, missing files, and
  unknown enum, tag, key, and reference values. Verify a failed load returns no
  registry set. Test spells filed under the wrong level.
- Verify reformatting, entry reordering, renaming a spell file within its level directory,
  and supported description/value corrections preserve save compatibility. With valid
  catalog fixtures, verify adding back an existing supported entry and deleting an
  unused entry are compatible, while deleting a required entry fails before side effects.
- Compare migrated specs with the prior Go definitions, permitting the one-time
  Wizard list trim and documented data-only corrections. Exercise an equipped weapon
  and armor, Shield, a class level-up, and rest. Save and load; check feature IDs, an
  intentionally empty weapon slot, custom equipment templates, resource use, and the
  next RNG rolls.
- With the same binary and a disposable catalog directory, edit an existing definition's
  description or supported data field and verify a new game uses the change. Load an
  earlier save successfully; verify current spell specs and saved item-template precedence.
  Removing an owned item's definition must fail with its key and actor context, and
  selecting a directory containing it must restore loadability.
- Verify one generic reaction feature per actor, multiple spell choices sharing its ID,
  exact selected spell/class/slot validation, and legacy reaction-instance normalization.
  Check adding an implemented class feature grant, loading, resaving, and loading again
  preserves the new feature without duplicating it or resetting spent resources.
