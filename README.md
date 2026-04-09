# ShellQuest

A D&D-inspired terminal RPG written in Go.

## Building

```
make build
```

## Running

```
./spsq
```

## Development

```
make test      # run tests
make lint      # lint
make fmt       # check formatting
make all       # boundaries + test + lint + fmt + build
```

---

## Architecture

See [docs/README.md](docs/README.md) for the full authoritative architecture document.

### Core Invariant: State Changes Only Through Events

All state mutations follow one path:

```
Resolve(Intent) -> []Event
Reduce(State, Event) -> State
```

No package may mutate state directly.

### One Pipeline for All Verbs

Every action — attack, cast, move, use item, interact, react — goes through the same resolution stages:

1. Validate (legality, resources, targeting)
2. Resolve (rolls, saves, outcomes)
3. Emit Events (facts)
4. Reduce (pure state transition)

There is no separate spell engine or attack engine.

### Effects vs Features

**Effects** are lifecycle: temporary state attached to actors with duration. They tick, expire, and spawn features. They never participate in hooks.

**Features** are behavior: they provide hooks, modifiers, and intent options. They react to events and may apply effects. They do not tick.

### Two Separate Event Systems

- `internal/domain/events.Event` — domain pipeline events returned by resolvers. Fed into `state.Reduce()` to drive state changes and open reaction windows. Never emitted through a Sink.
- `internal/trace.Event` / `trace.Sink` — observability only (UI log, debug output). Carried on `resolve.Ctx`. Nothing in domain depends on trace for correctness.

A resolver can do both (return domain events and log to Sink) but these are orthogonal.

### Package Dependency Rules

Key constraints enforced by `make boundaries`:

- `domain/*` never imports `adapters`
- `state` never imports `resolve` (no cycle)
- `resolve` never imports `internal/rand` directly (uses hooks.RNG interface)
- `controller` never imports `game` (dependency is one-way: game → controller)
- Only `game` injects a concrete `rand.RNG` into the domain

Key dependency chain:

```
game → domain/*, trace, rand
resolve → intent, state, events, feature, effect, hooks, rules, registry
state → types, feature, effect, events
feature → types, events, hooks, registry
effect → types, events, registry
hooks → types, targeting, intent
types → stdlib, dice
dice → stdlib only
```

### Package Layout

```
internal/
  rand/          RNG interface + Standard/Fixed impls
  trace/         Observability sink (UI log, debug, file)
  testutil/      Test stubs and helpers
  domain/
    types/       IDs, stats, tags, geometry, action economy — stdlib only
    dice/        Die type + local RNG interface — stdlib only
    state/       Authoritative world state; Reduce()
    events/      Domain event types
    intent/      Intent types (all verbs)
    hooks/       Hook interfaces only; never imports state
    feature/     Feature interface + builtins; implements hooks
    effect/      Effect interface + builtins; lifecycle only
    resolve/     Unified pipeline for all intents
    rules/       Derived-value queries (AC, IsHostile, CanReact)
    faction/     Group/faction definitions and hostility
    world/       Spatial state, LOS, distance
    roll/        d20 roll context and initiative
    registry/    Spec registries
    targeting/   TargetMode, TargetSpec, Filter
  controller/    Per-actor Controller interface; AI and Player impls
  game/          Game loop, server, turn order, Apply/Route
```
