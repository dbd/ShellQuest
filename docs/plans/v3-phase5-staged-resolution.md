# v3 Phase 5 — Staged resolution, proven with Shield

Part of [v3 Foundations](v3-foundations.md), Phase 5.

## Context

`ResolveAttackIntent` resolves an attack in one pass: roll, `OnHit`, damage hooks, the
concentration check and their prompts. It returns the whole event list at once.
Reactions are collected afterwards, when `processEvents` applies `events.Attack`. By then
the hit and its consequences are already decided, so a reaction can only emit
`events.Negate`, the v2 mechanism the foundations retire (`v3-foundations.md:81`).

Phase 5 lets a resolver hand back work to be resolved later, against the state that
reactions leave behind. An attack commits its roll, the window resolves, and only then
does the attack-roll stage decide whether the roll hits and run its consequences. Shield
is the proof case: it raises AC and doesn't negate, so the original roll is re-checked against
current defenses. The operation model must also carry Counterspell (Phase 5b): nested
operations, and interruption by operation ID.

SRD 5.2.1 Shield: Reaction, taken when you are hit by an attack roll or targeted by
Magic Missile. Until the start of your next turn you have +5 AC, including against the
triggering attack, and you take no damage from Magic Missile.

### Findings from the code review

**Attack resolution**
- **`OnHit` runs before the window.** It runs inside `rollAttack()` (`resolve/utils.go:118`),
  but it has no implementers, so moving it costs nothing. `rollDamage` already holds
  damage plus the concentration check.
- **A natural 1 with a high modifier hits.** `RollD20` sets `Success = Total >= DC`
  (`roll/roll.go:134`), and `rollAttack` sets `Hit = Success || Natural20`. A natural 20
  is honored; a natural 1 isn't.
- **`AttackCtx` copies the roll.** `HitBonus` is copied into `rollCtx.FlatBonus`.
  `RollTotal`, `Hit`, `RawRoll` and `Natural20` are copied back after the roll.
  - `Advantage` and `Disadvantage` are never fed to the roll. Reckless Attack works
    through a roll hook. `NewDamageCtxFromAttack` copies them onto the damage context,
    where they mean nothing.
  - `ExtraAttacks` and `ActionID` are never set or read. `Data` is copied but never
    written.
  - This happens because `actx` and the BeforeAttack hooks run before the roll context
    exists. The roll context needs only the actors, so it can be built first.
- **The attacker's budget is spent after the window.** `ResolveAttackIntent` emits
  `Targeted, Attack, TurnBudgetSpent, TurnBudgetSpent` (`attack.go:45`). A window that
  opens on `Attack` runs while the attacker's budget is still unspent.

**Reactions**
- **Opportunity Attacks are charged like ordinary attacks.** `ResolveAttackIntent`
  always checks `HasAction && HasAttack` and always emits `TurnBudgetSpent{CostAttack}`,
  whatever `intent.Cost` is.
- **`rules.CanReact` is Opportunity Attack's check, placed in `rules`.** It returns
  false for every trigger except `TriggerAfterMove` (`rules/rules.go:121`), so
  AfterAttack reactions can never be offered. It also checks Disengaged on the reactor,
  but Disengage belongs to the mover.
- **The player's reaction choice is ignored.** `ResolveReactIntent` runs every
  `Reaction` hook on the reactor and never filters by `i.FeatureInstanceID`
  (`resolve/reaction.go:52`). The AI sends no feature ID.
- **Reactions resolve their attacks inline.** `ResolveReactIntent` calls
  `ResolveAttackIntent` itself (`reaction.go:73`), so a reaction's attack can't open its
  own window.
- **Minor issues:** the initiator and reactor error messages are swapped, and
  `defer end(nil)` sits inside a loop.

**Spells and Shield**
- **Spell attacks are rolled up front.** `handleSpellAttackRoll` runs inside the target
  loop (`spell.go:131`), so every target is rolled before any window opens.
- **No Shield.** There's no spell spec, `spec.Effect` in `ResolveCastIntent` is a stub
  (`resolve/spell.go:176`), and `hooks.ReactionResult` can only carry `AttackIntent` or
  `Negate`.
- **An AC bonus would be lost with Unarmored Defense.** `rules.AC` returns `actx.AC`
  early when an override is set, so `Bonus` is skipped. Unarmored Defense sets that
  override.
- **No duration fits Shield.** `types.Duration` has nothing for "until the start of
  your next turn". `TickEffects` runs only at end of turn (`resolve/turn.go:27`), and the
  `Ticks` defect (`v3-foundations.md:74`) is still open.

**Turn loop**
- **Turn-loop scans.** `runCombatTurn` scans the routed events for `TurnEnded`
  (`game/server.go:269`), and `runExplorationTurn` scans them for `Attack` to start
  combat (`:325`). Both need every operation's events.
- **Errors are handled two ways.** `runCombatTurn` logs a `Route` error and still applies
  the events the resolver returned, and `ResolveCastIntent` relies on this by returning
  partial events with the joined target errors. `collectReactions` drops a failed
  reaction's events, which matches the foundations' accepted limitation
  (`v3-foundations.md:56`).
- **Reactions are gathered against stale state.** `collectReactions` asks every actor
  and routes each choice before `processEvents` applies any of them, so a later actor
  chooses without seeing an earlier reaction's effects.
- **Reducer follow-ups finish before the window.** `game.Apply` drains
  `state.Reduce`'s follow-ups (`ActorDied`, and `OnEvent` output such as `ExpireEffect`)
  depth-first. `processEvents` opens a window only for the resolver's event, after its
  follow-ups finish, so follow-ups never open windows. `Apply` returns only the events it
  was given, not the follow-ups.

### Decisions

- **Resolvers return a `Result`.**

  ```go
  type Result struct {
      Events []events.Event
      Next   []intent.Intent
  }
  ```

  - `Events` are decided changes.
  - `Next` holds follow-up intents: work resolved later, against the state the events
    and their windows leave behind. Any resolver may return follow-ups.
  - Follow-ups carry no scheduling metadata. `game` runs each one as a nested operation,
    the same way it runs a reaction.
  - Reducers and `OnEvent` handlers still return events only.
  - README Invariant 1 changes from `Resolve(Intent) -> []Event` to
    `Resolve(Intent) -> Result`.
  - The resolver owns "what comes next" because it is domain knowledge. `game` stays a
    passthrough that applies and routes what it's given without understanding it.
- **There is no `resolve.Continue`.** Follow-ups are intents and go through `Route`.
  - A continuation that was a closure would be the domain handing behavior to `game`.
  - A data continuation with its own dispatch function would be a second `Route` switch.
  - This replaces `v3-phase3-test-factories.md:52` and the foundations' "typed
    continuation: a Go value" wording.
- **The continuation is not an event.** An `events.Hit` carrying a `DamageCtx` was
  rejected:
  - `DamageCtx` holds live actor interfaces and the RNG.
  - A filled-in damage context means damage is rolled before the window.
  - Observers would see a hit that Shield might undo.
  - Interrupting a queued event in 5b would mean dropping it, which the foundations
    rule out.
- **`game.Apply` drives operations depth-first. Every `Apply` call is one operation.**
  1. Assign a new operation ID and open the operation's span under the parent sink, with
     a generic start event (`intent.Name()` and the ID).
  2. Route the intent with `resolveCtx(span, opID)`.
  3. Reduce the result's events in order under the span. When an event opens a window,
     resolve it one reactor at a time before reducing the next event.
  4. Run the follow-ups in order through `Apply`. Each finishes, nested work included,
     before the next sibling.
  5. Return every event applied under this operation, nested work and reducer follow-ups
     included, and close the span with the outcome.
  6. When later work is interrupted (5b), committed changes stay.

  ```go
  func (g *Game) Apply(sink trace.Sink, i intent.Intent) ([]events.Event, error) {
      opID := NewOperationID()
      span, end := sink.BeginSpan(&trace.EventRaw{Name: i.Name(), Fields: {"op": opID}})
      res, err := resolve.Route(g.resolveCtx(span, opID), i)
      if err != nil {
          end(err)
          return nil, err
      }
      var applied []events.Event
      for _, ev := range res.Events {
          applied = append(applied, g.reduce(span, ev)...)
          for _, actorID := range g.order() {
              r, ok := g.react(span, actorID, ev)
              if !ok {
                  continue
              }
              nested, _ := g.Apply(span, r)
              applied = append(applied, nested...)
          }
      }
      for _, next := range res.Next {
          nested, _ := g.Apply(span, next)
          applied = append(applied, nested...)
      }
      end(nil)
      return applied, nil
  }
  ```

  - **Reactions and follow-ups are handled the same way.** Both are nested `Apply`
    calls with their own span and ID. Nesting comes from the recursion; nothing marks an
    intent as a continuation or a child.
  - **Reactions resolve as they are chosen.** `Apply` walks the turn order and offers
    the event to each actor's controller against current state. It runs that actor's
    choice through `Apply` before moving to the next actor. A later reactor sees what an
    earlier reaction did, and a reactor who spent their reaction in a nested window is
    no longer offered one.
  - **`g.react` is a passthrough to the controller.** `Server` injects it, because the
    player's choice arrives through `Server`'s channels (`s.events`, `s.playerInputs`).
    It builds the `ControllerCtx`, calls the actor's `Controller.React` with the raw
    event, pins the returned `IntentReact`'s reactor and event, and returns it. It
    builds no options and doesn't decide which events open a window. The controllers
    do that (see "Controllers build the option lists").
  - **The call stack is the operation frame.** Nothing stores a span, an `end` closure or
    a pending stage, and nothing goes on `IntentAttackRoll`.
- **Errors.**
  - A resolver error discards that call's whole `Result`, as the foundations' accepted
    limitation says. The turn loop stops applying a failed resolver's events, and
    `ResolveCastIntent` stops returning partial events with an error.
  - Work already applied stays committed.
  - A failed reaction or follow-up ends its own operation and subtree only. Its parent
    and its siblings continue, so the other targets of a multi-target spell still
    resolve. The error closes that operation's span.
  - `Apply` returns only its own resolver's error. Nested errors are recorded in their
    spans.
  - A continuation whose actor is missing or dead returns an empty `Result`, not an
    error. The game state moved on; nothing is wrong.
- **Reducer follow-ups keep today's ordering.**
  - `g.reduce(span, ev)` drains `state.Reduce`'s follow-ups depth-first, as `game.Apply`
    does now, and returns every event it applied.
  - Follow-ups finish before the triggering event's window opens.
  - Follow-ups never open windows. Only events in a resolver's `Result` do.
  - The `ActorDied` trace emit moves into `g.reduce`.
- **Spans follow the operation tree.**

  ```
  Turn span (attacker's turn)
    ├─ Attack operation span (roll)
    │   ├─ Reaction span (defender's Shield cast)
    │   └─ Attack roll span (AC re-check, damage)
    └─ Bonus Action or Move
  ```

  - `runCombatTurn` and `runExplorationTurn` open a turn span at entry and close it
    with `defer`.
  - `Apply` opens a span per operation, so each stage, reaction and follow-up gets
    one, nested under the operation that produced it.
  - Resolvers stop calling `BeginSpan`. `NewAttackEvent`, `NewCastEvent` and
    `NewReactedEvent` become ordinary `Emit`s inside the operation span. They still go
    to the UI (`SendToBridge`).
  - `resolveCtx` takes the sink and the operation ID instead of hardcoding `g.sink`
    (`game/game.go:70`). Reducing becomes a method, `(*State).Reduce(ctx ReduceCtx, e)`,
    and takes the sink on a `state.ReduceCtx` instead of reading `State.Sink`. The
    state is the receiver because it is what a reduce changes. The ctx holds only the
    environment the call runs in.
  - **Ctx structs are built per call and never stored.** `ReduceCtx` and `resolve.Ctx`
    are built for one call and passed down, never kept on `Game` or `State`. So when
    timeouts bring in `context.Context`, it can be a field on them, the way
    `http.Request` carries its request's context.
  - `game` builds no domain events for spans; it uses only `intent.Name()` and the
    operation ID.
- **The event opens the window.** Resolvers don't return windows. Every applied event
  is offered to every controller, and an actor has a window only if a reaction's trigger
  matches that event for them. The attack window is post-event dispatch on
  `events.Attack`, so it can't be duplicated. The roadmap's "`TriggerAfterAttack` moves
  from post-event dispatch into the attack window" no longer applies.
- **Reactions schedule work; they don't resolve it inline.** A reaction returns its
  attack or cast as `Next`. An Opportunity Attack is an `IntentAttack` follow-up with its
  own `events.Attack` and window, which is how Shield against an Opportunity Attack
  works.
- **Multi-target spell attacks are scheduled one target at a time.** The cast resolver
  spends the cast and returns one spell-attack intent per target in `Next`. Each target
  is rolled only after the previous target's window closes. Saving-throw spells have no
  interruption point in Phase 5 and keep resolving in one pass.
- **The attack-roll stage is scheduled on every attack, hit or miss.** It re-checks the
  original roll against current defenses, so it stays correct if a future reaction moves the
  outcome either way. The SRD 5.2.1 reactions found so far all act in this window:
  - Shield and Parry raise AC.
  - Cutting Words subtracts from the roll.
  - Uncanny Dodge and Deflect Attacks change the damage. They aren't in Phase 5, but
    the model must leave room for a damage change to reach the attack-roll stage, as
    it leaves room for 5b interruption. The reaction knows the attack's operation ID
    from `events.Attack`, and the attack-roll stage runs nested under that operation.
    So a damage change keyed to the attack's ID can reach it if the attack-roll stage
    can see its parent's ID. That's a later addition to `resolve.Ctx`, not needed now.

  None turns a miss into a hit; Bardic Inspiration can, but the roller decides at roll
  time, so it is an `AfterRoll` hook like Lucky.
- **The roll context travels as data.**
  - `AttackCtx` holds `Roll *roll.Context`. BeforeAttack hooks write the roll context
    directly (the weapon writes `actx.Roll.FlatBonus`). Removed from `AttackCtx`:
    - **Copies of roll state:** `HitBonus` (now `Roll.FlatBonus`), `RollTotal` and
      `RawRoll` (written, never read), `Natural20`.
    - **Derived:** `Hit`.
    - **Never reach the roll, and never set in production:** `Advantage`,
      `Disadvantage`. They were only copied onto `DamageCtx`.
    - **Unused:** `ExtraAttacks`, `ActionID` (operation IDs replace it), and `Data`
      (copied onto `DamageCtx`, never written outside a test).
    - **Kept:** `Attacker`, `Defender`, `Tags`, `Rng`, `Cancel`, `CancelReason`.
  - `roll.Context` splits into the roll's data and its machinery. The data moves into an
    embedded `roll.Outcome`, and `Context` keeps the machinery:

    ```go
    type Outcome struct {
        RollerID types.ActorID
        Type     types.RollType
        Tags     types.Tags
        DC       int

        StatModifier int
        FlatBonus    int
        Advantage    bool
        Disadvantage bool

        RawRoll         int
        Rerolled        bool
        RerolledTrigger string
        BonusDice       []int
        BonusRolled     int
        Total           int
        Rolled          int

        Natural1  bool
        Natural20 bool
        Success   bool
    }

    type Context struct {
        Outcome
        Rng          Rng
        Cancel       bool
        CancelReason string
        BeforeHooks  []BeforeRoll
        ModifyHooks  []ModifyRoll
        AfterHooks   []AfterRoll
    }
    ```

    - Embedded fields are promoted, so `ctx.Total`, `ctx.FlatBonus` and hook code keep
      working. Only struct literals change: `NewContext` (`roll.go:77`) and one test
      file.
    - `rollCtx.Snapshot()` returns a copy of the embedded `Outcome`, deep-copying `Tags`
      (a map) and `BonusDice` (a slice) so it shares nothing with the live context. It
      can't be named `Outcome()`, because Go rejects a method with the same name as the
      embedded field.
    - The type enforces that the copy is read-only. The mutating and reroll methods have
      `*Context` receivers, so an `Outcome` has none of them and can't reach the RNG.
  - `events.Attack` and `IntentAttackRoll` both carry a `roll.Outcome`.
- **The roller decides what a natural roll means.** `roll` reports `Natural1`,
  `Natural20` and `Total`, and sets `Success = Total >= DC` for every roll. It has no
  automatic success or failure. An attack treats a natural 20 as a hit and a natural 1
  as a miss; other rolls apply their own meaning, or none.
- **Costs are explicit and committed before the window.**
  - `ResolveAttackIntent` validates and spends `intent.Cost`:
    - a normal attack spends the action and an attack (as today);
    - an Opportunity Attack spends only the reaction;
    - a cast's per-target attack is `CostFree`.
  - The `Cost <= 0 → CostAction` default goes away; callers set the cost.
  - Budget events come before `events.Attack`, so the cost is committed before any
    nested window opens.
- **Reaction eligibility belongs to the feature.**
  - `rules.CanReact` and `rules.ReactionCtx` are deleted.
  - `hooks.Reaction` gains `CanReact(ctx *ReactionCtx) error` for the feature's own
    conditions. It never checks the reaction budget, which belongs to the actor.
  - `hooks.ReactionCtx` carries the positions, the operation ID and the triggering
    attack's `roll.Outcome`.
  - `ResolveReactIntent` runs only the selected feature.
- **Controllers build the option lists; resolvers validate; the server passes
  through.**
  - The server builds no option lists and interprets no events. At the controller
    boundary it only pins: the acting actor (`endTurnFor`), the reactor and triggering
    event on an `IntentReact`, and controller costs. It also rejects internal intents,
    and an intent of the wrong kind for what it is waiting on: an `IntentReact` while
    waiting in `Act`, or anything but an `IntentReact` while waiting in `React`.
  - Each controller discovers what its actor can do and selects or presents a choice.
    Rules and features decide legality; the controller turns that into a decision. The
    resolvers stay the authority, so an option a client sends anyway is still rejected.
  - **One eligibility check per kind, shared.** The three-layer order is written once,
    in `rules`, so the options and the resolver can't drift apart. `rules` may import
    `hooks`; `hooks` doesn't import `rules`.
    - `rules.ReactionEligibility(reactor, h, rctx) (triggered bool, err error)`:
      `rules.Triggered`, then the reaction budget and any slot cost, then
      `h.CanReact`.
    - `rules.ActivationEligibility(actor, a) error`: `rules.CanPay`, then
      `a.CanActivate`.
    - The controller helpers wrap these with the name, description and `Unavailable`
      text, and leave out reactions whose trigger didn't match.
    - The resolvers find the selected feature on the actor, run the same check, and
      reject the intent if it is untriggered or unavailable. They never build option
      lists or call the controller helpers.
  - **Eligibility checks are side-effect-free.** `CanReact`, `CanActivate`, `Triggered`
    and the two eligibility checks don't spend resources, roll, prompt or change feature
    state. They run on every event for every controller, again during validation, and
    possibly again while an actor waits. Their contexts carry no RNG or prompter: the
    `ActivationCtx` constructor builds one without them, and `ResolveActivateIntent`
    adds them afterwards for `Activate`. `ReactionCtx` has neither.
  - **One option format for both lists.** It replaces `game.ReactionOption` and
    `game.FeatureSnapshot`:

    ```go
    type FeatureOption struct {
        ID          types.FeatureInstanceID
        Name        string
        Description string
        Unavailable string // empty when selectable; otherwise the reason shown
    }
    ```

    It lives in `types` because controllers, `game` and the client all use it.
    `Unavailable` is display text, so the refusals it comes from read as player-facing
    messages.
  - **Options describe, they don't hide.** A player sees an option they can't use and
    why ("can't rage while wearing heavy armor", "no spell slot of level 3 or higher"),
    and the UI doesn't let them pick it. The AI takes the first available option.
  - **Activation options:** `controller.ActivationOptions(turn)` lists every
    activatable the actor has. `Unavailable` is the refusal from
    `rules.ActivationEligibility`.
  - **Reaction options:** `controller.ReactionOptions(turn, ev)` builds the reactor's
    `hooks.ReactionCtx` from the event and state, then runs
    `rules.ReactionEligibility` on each reaction. Its three layers:
    1. **Trigger (from the spec): hide on a mismatch.** A reaction whose trigger doesn't
       match this event for this reactor isn't listed.
    2. **Costs (from the spec): show the reason.** `rules.HasReaction`, plus a usable
       slot when the spec names a spell.
    3. **Feature conditions (`CanReact`): show the reason.**
  - **Triggers are specific, as in the SRD.** `TriggerLeavesReach` (Opportunity Attack:
    a creature you can see leaves your reach), `TriggerHitByAttack` (Shield),
    `TriggerTookDamage` (Hellish Rebuke). A disengaged mover doesn't trigger
    `TriggerLeavesReach`, because Disengage means the move doesn't provoke. Counterspell's
    `TriggerSeesCast` comes with 5b.
    - `hooks.NewReactionCtx` in `hooks/constructors.go` builds a reactor's context from
      an event, the way `NewDamageCtxFromAttack` builds a damage context. `hooks`
      already imports `events`. It can't import `state` or `world`, so it takes a small
      lookup:

      ```go
      type ReactionLookup interface {
          Actor(id types.ActorID) (ReactionActor, bool)
          PosOf(id types.ActorID) (types.Pos, bool)
      }

      func NewReactionCtx(ev events.Event, reactorID types.ActorID, l ReactionLookup) (*ReactionCtx, bool)
      ```

      It returns `false` when the event opens no window for this reactor: an event
      that maps to no trigger, a reactor who is the initiator, or a missing actor or
      position. The controller helper adapts `turn.State`, and `ResolveReactIntent`
      adapts its `Ctx` (`ReactorLookup` and `World.PosOf`).
    - `rules.Triggered(trigger, rctx)` matches a spec's trigger against that context.
      The constructor only maps event fields; deciding whether a trigger matches
      (adjacency before and after, Disengaged, and the hit from Step 5) is the rule.
    - `Triggered` lives in its own file, `rules/triggers.go`. It is only the entry point:
      a switch that hands each trigger to its own unexported function (`leavesReach`,
      `hitByAttack`, `tookDamage`), so no single function grows as triggers are added.
      An unknown trigger doesn't match.
  - **`ReactionSpec` declares the trigger and the cost.** `Trigger` takes the specific
    triggers. An optional `Spell types.SpellKey` lets the generic cost layer check for a
    slot. Spending happens in the resolver the reaction schedules, not in the reaction.
  - **A player is asked only when something is available.** `Controller.React` gets the
    raw event. With no available option it returns at once: the AI emits nothing, and
    the player isn't prompted. Otherwise the player controller sends the full list,
    unavailable options included, to the client through a callback (as `PromptFunc`
    sends prompts), then reads the choice.
  - **The activation list reaches the client the same way.** Before each `NextIntent`,
    the player controller sends its activation options through the callback. The
    snapshot no longer carries `ActivateableFeatures`.
  - **Every option list names its actor.** There can be several player actors, and the
    reactor isn't necessarily the client's current actor.
    - Both events carry `ActorID`.
    - The client keeps activation options per actor, replaces them on each push, and
      shows the current actor's.
    - A new `EventReaction` replaces any pending one, and answering it clears it.
    - Prompts never overlap. The server asks one actor at a time and blocks, and a
      player's choice is read before their reaction runs and opens a nested window. So a
      pending reaction prompt always belongs to the window that sent it, and the server
      needs no window ID. If 5b ever allows prompts to be outstanding at the same time,
      a window ID echoed back by the client would be needed then.
  - **`IntentReact` carries the triggering event** instead of `Trigger`, `ReactorPos`,
    `InitiatorPos`, `InitiatorActorID` and `InitiatorFromPos`. The server pins it.
    `ResolveReactIntent` finds the selected reaction on the reactor, rebuilds the
    context with `hooks.NewReactionCtx`, and runs `rules.ReactionEligibility`.
- **Controllers can't submit internal stages.** `game` rejects `IntentAttackRoll`, and any
  later internal stage, when it comes from `Act` or `React`. The `endTurnFor` guard is
  the model.
- **An intent is an instruction to the domain, from any source:** a controller, a
  resolver's `Next`, or `game`'s turn sequencing. Which intents a controller may send
  is decided at the controller boundary (open question 5), not by what an intent is.
- **`game` starts turns with `IntentStartTurn`.**
  - `game` is the sequencer, so it decides *when* a turn starts. `StartCombat`,
    `StartExploration` and `AdvanceTurn` apply `IntentStartTurn` through `Apply`.
  - The domain decides *what* starting a turn means. `ResolveStartTurnIntent`
    returns `TurnStarted`, which opens a window like any other decided event.
  - Turn starts happen when the order advances, not when the turn loop starts, so
    loading a save mid-turn doesn't start the turn again.
  - Start-of-turn work that has to roll (death saves, ongoing damage, area spells
    such as Spirit Guardians) belongs in `ResolveStartTurnIntent`. Hooks it asks will
    return that work as intents in `Next`, so each runs as its own operation in order.
    `OnEvent` observers keep returning events only.
- **Operation IDs are separate from trace spans.**
  - `Apply` assigns the ID and passes it on `resolve.Ctx.OperationID`.
  - `ResolveAttackIntent` stamps it on `events.Attack`, the reaction context reads it
    from there, and the operation span's start event carries it.
  - `IntentAttackRoll` carries no ID. It runs as its own operation, nested under the attack.
  - `AttackCtx.ActionID` was meant for this span correlation and is removed.
  - Operations never span a save, because saves happen only at action boundaries, so
    the counter isn't saved.
- **Interrupting an operation (5b) stops everything nested under it that hasn't
  started.** That includes its follow-ups, such as the remaining targets of a countered
  multi-target spell. Work that already ran stays committed. Counterspell against
  Counterspell targets only the identified cast, because each reaction is its own
  operation with its own ID.
  - Counterspell's reaction runs nested inside the cast's `Apply`, so it interrupts an
    ancestor. The call stack can't find an ancestor by ID, so 5b needs explicit
    operation ancestry: the chain of active operation IDs, and an interrupted set that
    `Apply` checks after each window and before each follow-up. This uses operation
    ancestry, not span parentage. Phase 5 doesn't build it.
- **Shield composes with existing defenses.**
  - AC bonuses are added after base or override AC is worked out, so Shield works with
    Unarmored Defense.
  - Shield is a real spell cast as a reaction, costing the reaction and a slot.
  - It changes defenses; it doesn't negate.
- **Cycles are out of scope.** Nothing in the structure stops a follow-up cycle; content
  is trusted not to build one. A guard belongs with a later change that brings in
  timeouts and `context.Context`.
- **Out of scope:**
  - nested reaction UI presentation (nested prompt *routing* is in scope);
  - Magic Missile immunity;
  - the heavy-armor DEX bug in `rules.AC`;
  - Counterspell interruption and slot reservations (5b).

### Open questions

1. **The reaction-to-cast path.** Proposed:
   - The spell spec declares its reaction trigger; Shield declares
     `TriggerHitByAttack`.
   - A `Spellcasting` feature exposes one `Reaction` per prepared spell that declares a
     trigger. Its `ReactionSpec` carries that trigger and the spell key, so the cost
     layer can report "no slot".
   - Its `React` returns `IntentCast{Cost: CostReaction, SlotLevel: n}` in `Next`.
     `ResolveCastIntent` already accepts a reaction-cost cast (`spell.go:57`), and it
     spends the reaction and the slot like any cast. A reaction cast can also be
     countered like any cast in 5b.
   - Counterspell in 5b uses the same path with `TriggerSeesCast`.
2. **Slot selection** when several slot levels are available. The proposed default is
   the lowest available slot.
3. **Shield's +5 and its expiry.** The proposal is a `Shielded` effect feature that
   implements `ModifyAC` and returns `ExpireEffect` from `OnEvent` on its owner's
   `TurnStarted`, like `Raging` and `Concentrating`. The alternative is a new `Duration`
   value plus a turn-start tick, which touches the `Ticks` defect.
4. **The spell-attack intent shape.** Either `IntentAttack` gains spell fields (roll
   type, spell key, class key, slot level), or there is a separate spell-attack intent.
   Either way the attack-roll stage looks up the spell spec for damage instead of
   carrying the dice inputs.
5. **The controller boundary.** How `game` recognizes an internal intent (an allowlist
   of controller intents, or a marker method on internal intents), and how it pins the
   cost of controller-submitted intents. With the `Cost <= 0 → CostAction` default gone
   and the resolver trusting `intent.Cost`, a client could otherwise send
   `IntentAttack{Cost: CostFree}` (`client.go:130`). Either `game` pins the cost the way
   `endTurnFor` pins the actor, or controller intents carry no cost and only follow-ups
   set one.
6. **What start-of-turn hooks return (later, with death saves).**
   - `ResolveStartTurnIntent` already calls the starting actor's `OnTurnStart` hooks,
     which return only an error. Nothing implements them yet.
   - The proposed change: `OnTurnStart` returns intents, which the resolver puts in
     `Next`. For example, a `Down` feature returns `IntentDeathSave`, and
     `ResolveDeathSaveIntent` rolls it through the roll pipeline, so Lucky and save
     bonuses apply.
   - The hook context needs the starting actor and their position. Some effects
     belong to another actor or an area (Spirit Guardians, Moonbeam), so every
     relevant hook is asked, not only the starting actor's.
7. **A window before a roll (later, with a `PreRollHook`).**
   - Roll substitution, such as Portent (not in the SRD), is chosen before the d20 is
     rolled. The Phase 5 attack window is on `events.Attack`, after the roll, so it
     can't host this.
   - A roll that can be substituted would split into an "about to roll" event and a
     roll stage, the way attack and attack roll split.
8. **Window answers that cost no reaction.** Portent uses no reaction, but
   `rules.ReactionEligibility` always checks the reaction budget. This needs either a
   cost on `ReactionSpec` or a separate kind of hook.

---

## Step 1 — `roll/roll.go`, `hooks/ctx.go`, `hooks/constructors.go`, `resolve/utils.go`, `feature/weapon.go`: roll context on `AttackCtx` ✅ Done

- `AttackCtx` gains `Roll *roll.Context`. Remove `HitBonus`, `Advantage`,
  `Disadvantage`, `RollTotal`, `Hit`, `RawRoll`, `Natural20`, `ExtraAttacks`, `ActionID`
  and `Data`.
- `rollAttack` builds the roll context before the BeforeAttack hooks. The weapon writes
  `actx.Roll.FlatBonus`.
- `NewDamageCtxFromAttack` reads `Natural20` from `actx.Roll` and drops the
  `Advantage` / `Disadvantage` / `Data` copies.
- Split `roll.Context` into an embedded `roll.Outcome` plus the machinery. Update the
  `NewContext` literal and the test file that builds a `Context` literal.
- Add `roll.Context.Snapshot()`, deep-copying `Tags` and `BonusDice`.
- `rollAttack` treats a natural 20 as a hit and a natural 1 as a miss.

As built:
- `NewAttackCtx` takes the roll context: `NewAttackCtx(attacker, defender, rollCtx, rng)`.
- The weapon calls `actx.Roll.AddFlatBonus(...)`.
- `rollAttack` returns `(actx, hit, err)`, and `ResolveAttackIntent` and
  `handleSpellAttackRoll` branch on `hit`. Step 5 removes that branch when the
  attack-roll stage takes over.
- The trace's `AttackRollEvent` reports `hit` rather than `rollCtx.Success`.
- `roll` and `rules` are unchanged apart from the `Outcome` split and `Snapshot()`.
- `DamageCtx` keeps its `Advantage`, `Disadvantage` and `Data` fields; nothing sets them
  now.
- `testutil`: `StubBeforeAttack` gains `HitBonus`, and `StubModifyAC` overrides AC.

Tests:
- A natural 1 with a high modifier misses, and a natural 20 against a high AC hits
  (`resolve/attack_test.go`).
- The weapon's to-hit bonus still applies (`feature/equipment_test.go`), and a
  BeforeAttack bonus reaches the roll (`resolve/attack_test.go`).
- Changing the live context's `Tags` or `BonusDice` after `Snapshot()` leaves the copy
  unchanged (`roll/roll_test.go`).

## Step 2 — `hooks/interfaces.go`, `hooks/ctx.go`, `rules/rules.go`, `feature/opportunity_attack.go`, `resolve/reaction.go`, `game/server.go`, `controller/ai.go`: reaction eligibility on the feature ✅ Done

- `hooks.Reaction` gains `CanReact`. `hooks.ReactionCtx` gains the positions.
- Move the `TriggerAfterMove` body of `rules.CanReact` into `OpportunityAttack.CanReact`,
  with Disengaged checked on the mover. Delete `rules.CanReact` and `rules.ReactionCtx`.
- `collectReactions` skips an actor that fails `rules.HasReaction`, then offers each
  hook for the trigger that passes `h.CanReact(rctx)`.
- `ResolveReactIntent` finds the hook matching `i.FeatureInstanceID`, checks
  `rules.HasReaction` and then `h.CanReact(rctx)`, and runs only that hook. The AI fills
  `FeatureInstanceID` from the first available option.
- Fix the swapped error messages and the `defer` inside the loop.

As built:
- `hooks.ReactionCtx` gains `Initiator` (a small `hooks.ReactionActor`: identity plus
  `HasEffect`), `ReactorPos` and `InitiatorPos`, so Opportunity Attack can check
  Disengaged on the mover. `rules.Reactor` went with `rules.CanReact`.
- `ResolveReactIntent` returns an error, instead of skipping silently, for an unknown
  feature, a feature whose trigger doesn't match the intent, a spent reaction, and a
  refusing `CanReact`. A reaction's attack runs in its own span through a helper, which
  removes the `defer` from the loop.
- `controller.Controller.React` takes the offered option IDs. The AI picks the first and
  emits nothing when there are none. The player controller ignores them.
- `collectReactions` builds a per-reactor `ReactionCtx` and pins `ReactorActorID`,
  `Trigger` and `InitiatorFromPos` on the player's intent. The client sends none of the
  from-position, so a player's Opportunity Attack used to be checked against (0,0).
- `rules` test `TestCanReact`, which tested `HasReaction`, is renamed
  `TestHasReaction`.

Tests:
- `OpportunityAttack.CanReact` table (`feature/opportunity_attack_test.go`): moving out
  of reach, never adjacent, still adjacent, a disengaged mover, the wrong trigger, and
  no mover.
- `resolve/reaction_test.go`:
  - A disengaged mover provokes no Opportunity Attack; a disengaged reactor still makes
    one.
  - Only the selected reaction runs.
  - A spent reaction, a refusing `CanReact`, a trigger mismatch and an unknown feature
    are rejected.
- `game/reaction_options_test.go`:
  - An actor with two reactions on one trigger is offered both.
  - A refusing reaction is left out of the options.
  - An actor who has used their reaction is not asked.
  - A player's Opportunity Attack, sent as the client sends it, attacks the mover.
- `controller/ai_test.go`: the AI picks the first option, and emits nothing without
  options.

Step 3 replaces this step's server and controller parts: the server's option building,
the `options` parameter on `Controller.React`, and the server filling in the player's
intent. The feature-side `CanReact` and the selected-feature resolver stay.

## Step 3 — `types`, `hooks/ctx.go`, `hooks/constructors.go`, `rules`, `intent/intents.go`, `controller/`, `feature/opportunity_attack.go`, `feature/class/rage.go`, `resolve/reaction.go`, `resolve/activate.go`, `game/server.go`, `game/snapshot.go`, `game/command.go`, `client/`, `ui/tui/`: controllers build the options ✅ Done

The design is the "Controllers build the option lists" decision. It also covers what
was going to be a separate step removing `resolve.CanActivate`: an availability check
isn't intent → events, so it leaves `resolve`.

- **Option format:** add `types.FeatureOption`. Remove `game.ReactionOption` and
  `game.FeatureSnapshot`, and the snapshot's `ActivateableFeatures`.
- **Triggers:**
  - Replace `TriggerAfterMove`, `TriggerAfterAttack` and `TriggerAfterDamage` with
    `TriggerLeavesReach`, `TriggerHitByAttack` and `TriggerTookDamage`.
  - Add `hooks.NewReactionCtx` and `hooks.ReactionLookup` in `hooks/constructors.go`,
    taking over `reactionCtxFor`'s mapping from `game/server.go`.
  - Add `rules/triggers.go`: `Triggered` as the entry point, with one unexported
    function per trigger (`leavesReach`, `hitByAttack`, `tookDamage`).
  - `TriggerHitByAttack` matches any attack on the reactor until Step 5 puts the roll on
    `events.Attack`. Then it also needs the roll to hit the reactor's current AC.
- **Spec:** `ReactionSpec` gains an optional `Spell types.SpellKey`.
- **Opportunity Attack** declares `TriggerLeavesReach`. Its `CanReact` loses the
  adjacency and Disengaged checks, which move into the trigger.
- **Readable refusals:** a reason-returning form of `rules.CanPay` and
  `rules.HasReaction` for the cost layer. Rage's and Opportunity Attack's refusals become
  player-facing text.
- **Shared eligibility:** add `rules.ReactionEligibility` and
  `rules.ActivationEligibility`. Doc comments on them, on `rules.Triggered`, and on
  `hooks.Reaction.CanReact` and `hooks.Activatable.CanActivate` state the side-effect-free
  rule.
- **Activation:**
  - Delete `resolve.CanActivate`.
  - The unexported `activationCtx` becomes a `hooks` constructor that sets no RNG or
    prompter. `ResolveActivateIntent` adds them before `Activate`.
  - `ResolveActivateIntent` finds the selected feature and runs
    `rules.ActivationEligibility`.
- **Controller helpers:** add `controller.ActivationOptions` and
  `controller.ReactionOptions`, shared by the AI and the player. They wrap the `rules`
  checks with names, descriptions and `Unavailable` text. The resolvers call the
  `rules` checks directly, never these helpers.
- **`Controller.React(ctx, turn, ev)`** takes the raw event and drops the `options`
  parameter.
  - The AI picks the first available reaction.
  - The player controller sends the list through a callback and returns at once when
    nothing is available.
  - The player controller's `Act` sends its activation options before each
    `NextIntent`.
- **`IntentReact`** carries the triggering event. `ResolveReactIntent` finds the
  selected reaction, rebuilds the context with `hooks.NewReactionCtx`, and runs
  `rules.ReactionEligibility`.
- **Server:**
  - `collectReactions` becomes a loop that offers each applied event to every
    controller in turn order. It pins the returned `IntentReact`'s reactor and event,
    then routes it.
  - The server rejects an `IntentReact` arriving while it waits in `Act`, and any other
    intent arriving while it waits in `React`.
  - The server wires the options callback the way it wires `PromptFunc`.
    `EventReaction` carries `ActorID` and `[]types.FeatureOption`.
  - A new event carries `ActorID` and the activation options.
- **Client and TUI:**
  - They keep activation options per actor from that event instead of the snapshot,
    replace them on each push, and show the current actor's.
  - A new `EventReaction` replaces any pending one, and answering it clears it.
  - Unavailable options are shown with their reason and can't be selected.

Tests:
- `hooks.NewReactionCtx`:
  - `Move`, `Attack` and `DealDamage` each map to their trigger, initiator and
    positions;
  - an unmapped event, the initiator as reactor, and a missing actor or position return
    `false`.
- Triggers: a move out of reach matches `TriggerLeavesReach`. A move that stays in
  reach, starts out of reach, or is made by a disengaged mover doesn't.
- `controller.ReactionOptions`:
  - a mismatched trigger is hidden;
  - a spent reaction, a missing slot and a refusing `CanReact` are listed with their
    reason.
- `controller.ActivationOptions` lists Rage in heavy armor, and Rage with the Bonus
  Action spent, with their reasons.
- The player is prompted only when an option is available, and the prompt includes the
  unavailable options. The AI emits nothing without an available option.
- `ResolveReactIntent` and `ResolveActivateIntent` reject an unavailable, untriggered or
  unknown feature.
- For the same state, a feature the options list as available is accepted by the
  resolver, and one listed as unavailable is rejected with the same reason.
- A player's Opportunity Attack sent as the client sends it (feature only) attacks the
  mover, because the server pins the event.
- An `IntentReact` sent while the server waits in `Act` is rejected, and so is an
  action sent while it waits in `React`.
- With two player actors, each actor's activation options and reaction prompt carry
  that actor's ID. The client shows the current actor's latest options, and an
  unavailable option can't be selected.

As built:
- `hooks.ReactionCtx` drops `Trigger` and carries the `Event` instead.
  `NewReactionCtx` doesn't label a trigger. Each trigger function in
  `rules/triggers.go` checks the event type itself (`leavesReach` needs a `Move`,
  `hitByAttack` an `Attack` on the reactor, `tookDamage` a `DealDamage` on the
  reactor).
- `ReactionEligibility` takes a `rules.Caster` (budget and spell slots), and
  `resolve.Reactor` gains `SpellSlotsRemaining`. A cantrip (level 0) needs no slot.
- `hooks.Activator` (an `ActivationActor` with its turn budget) is the
  `NewActivationCtx` argument. `rules.Activator` adds `HasAnyEffect` for the cost
  check.
- `rules.PayError` is the reason-returning form, and `CanPay` wraps it. The reasons
  are "can't act right now", "no action left this turn", "bonus action already used
  this turn", "reaction already used" and "no attacks left this turn".
- `types.FeatureOption.Available()` and `controller.FirstAvailable` are small helpers
  for the AI and the player controller.
- `PlayerController` gains `ActionsFunc` and `ReactionFunc`, which the server wires next
  to `PromptFunc`. Without them set, the controller still reads its input.
- The server's `collectReactions` became `offerReactions(ev)`. `isReaction` drops an
  `IntentReact` sent while the server waits in `Act`; the turn loop then asks again.
- Opportunity Attack's `React` no longer checks the trigger, because eligibility
  guarantees it. Its description typo ("a mover than leaves") is fixed.
- Rage's refusals read as reasons ("already raging", "can't rage while wearing heavy
  armor", "no uses remaining"). The other activatables keep their messages.
- Client: `FeatureItem` wraps `types.FeatureOption` and shows "Unavailable: <reason>".
  `Frame.ReactionActorID` replaces `ReactionTrigger`, and the client sends a reaction
  answer for that actor rather than the current one. Activation options are stored
  per actor and applied to each frame.
- Removed tests:
  - the `reactionCtxFor` tests;
  - the `collectReactions` lookup tests, now covered by the `NewReactionCtx` tests;
  - the snapshot activation test, which became an `ActivationOptions` test.

Test files: `hooks/reaction_ctx_test.go`, `rules/triggers_test.go`,
`controller/options_test.go`, `resolve/reaction_test.go`,
`resolve/options_agree_test.go`, `game/reaction_options_test.go`,
`game/snapshot_test.go`, `client/client_test.go`.

## Step 4 — `resolve/route.go`, `resolve/resolve.go`, all resolvers, `resolve/reaction.go`, `state/reduce.go`, `game/apply.go`, `game/game.go`, `game/server.go`, `resolve/helpers_test.go`: `Result`, operations and spans ✅ Done

- `Route` returns `(Result, error)`. Every resolver returns a `Result`; most return no
  `Next`. A resolver that fails returns no events; `ResolveCastIntent` stops returning
  partial events with its error.
- `resolve.Ctx` gains `OperationID`. `resolveCtx` takes the sink and the operation ID.
  `state.Reduce` becomes `(*State).Reduce(ctx ReduceCtx, e)`, with the sink on the ctx.
- Resolvers stop calling `BeginSpan` and emit their start events (`NewAttackEvent`,
  `NewCastEvent`, `NewReactedEvent`) as ordinary events.
- `ResolveReactIntent` returns the reaction's intents in `Next` instead of calling
  `ResolveAttackIntent`. `ReactionResult.AttackIntent` feeds `Next`.
- `game.Apply` becomes the operation driver described in Decisions and returns
  `([]events.Event, error)`.
  - `g.reduce` drains reducer follow-ups, emits the `ActorDied` trace, and returns
    everything it applied.
  - `processEvents` is removed. Step 3's `collectReactions` loop becomes `g.react`,
    which `Server` injects into `Game`. It takes the operation span, an actor and the
    event, and returns the pinned intent instead of routing it.
  - Nested prompts and reaction choices route to the right actor.
- `runCombatTurn` and `runExplorationTurn` open the turn span, call `Apply` with it, and
  scan the events `Apply` returns. On an error they log it and apply nothing more. Combat
  starts only after the operation finishes.
- Reject internal intents from `Act` and `React`, and pin controller costs (open
  question 5).
- The `resolve/helpers_test.go` driver gets the same loop, with windows scripted per test.

Tests:
- Behavior without follow-ups is unchanged.
- Follow-ups run after their parent's windows, in order.
- A nested operation finishes before the next sibling.
- Every `Apply` call, whether a follow-up or a reaction, gets its own operation ID and a
  span nested under the operation that produced it.
- The span tree for an attack with a reaction is: turn → attack operation → (reaction,
  attack roll).
- A later reactor's options reflect the state an earlier reaction left, and a reactor
  who used their reaction in a nested window isn't offered another.
- A failed resolve applies none of its events.
- A failed reaction leaves its parent running, and a failed follow-up leaves its
  siblings running.
- Reducer follow-ups appear in the events `Apply` returns, finish before the window, and
  open no window of their own.
- An internal intent from a controller is rejected, and a controller-set cost is
  ignored.

As built:
- **Moved to Step 5:** rejecting internal intents and pinning controller costs (open
  question 5), with its test. No internal intent exists until `IntentAttackRoll`, and
  the `Cost <= 0 → CostAction` default that makes a controller cost matter goes in Step 5.
- **Tested in Step 5:** "follow-ups run after their parent's windows". No resolver
  returns both events and follow-ups until `ResolveAttackIntent` returns
  `IntentAttackRoll`. `Apply` already reduces and windows every event before the first
  follow-up. The span-tree test runs move → reaction → attack until the attack-roll
  stage exists.
- `types.OperationID` is a `uint64`. `Game` counts operations in a field; nothing saves
  it.
- `Game.react` is a `game.ReactFunc` field that `NewServer` sets to `Server.react`.
  Without a server (most game tests) no window opens. `Server.react` builds the
  `ControllerCtx` with the operation span, calls `Controller.React`, drops anything but
  an `IntentReact` and a declined (`InvalidFeatureInstanceID`) answer, and pins the
  reactor and the event.
- `Game.Apply(sink, intent)` replaces `Game.Apply(events)`. `export_test.go` gives
  tests `ApplyEvents(evs...)` for setting up state.
- Turns start with `IntentStartTurn` (see Decisions).
  - `StartCombat`, `StartExploration` and `AdvanceTurn` call `g.startTurn`, which
    applies it under `g.sink` as a root operation.
  - `ResolveStartTurnIntent` calls the actor's `OnTurnStart` hooks and returns
    `TurnStarted`.
  - A failing `OnTurnStart` or `OnTurnEnd` hook is logged in the operation span and
    never stops the turn from starting or ending. Before this, a failing `OnTurnEnd`
    discarded the end of turn.
  - `resolve.TurnEnder` and `TurnEnderLookup` became `TurnActor` and
    `TurnActorLookup`, used by both turn resolvers.
  - The turn loop's `rejectedFromAct` drops an `IntentStartTurn` sent from `Act`, as
    it drops an `IntentReact`; Step 5's controller boundary replaces it.
  - The `Intent` doc says an intent may come from any source.
- On a resolver error `Apply` emits an error event in the operation span and closes it
  with the error in its fields. The turn loop also emits a `RouteError` for its own
  operation, as before, so the player sees it.
- `Server.act` is the shared action step of both turn loops: read the action, reject a
  reaction, pin the end turn, `Apply` under the turn span. `Server.beginTurn` opens the
  turn span.
- `Game.Route` stays as the resolve-without-applying entry point, returns a `Result`,
  and is used only by tests.
- `ResolveCastIntent` wraps an unexported `resolveCast` and returns an empty `Result`
  on any error. `ResolveEndTurnIntent` does the same when an `OnTurnEnd` hook errors.
- `ResolveReactIntent` emits `NewReactedEvent` once the reaction has run (not when it
  cancels).
- `state.ReduceCtx` holds only `Sink` for now. `reduceEvent` and the six reducers that
  log take it; the others are unchanged. `state.State.Sink` stays for the AI
  controller's traces. State tests reduce with `reduceCtx(s)`, which traces to
  `s.Sink`.
- The resolve test driver is `drive(s, ctx, i, w window)`. `route` drives with no
  windows, and `eventsOf` unwraps a `Result` for tests that check a resolver's events
  without applying them.
- The server's `processEvents` tests were removed. The reaction window tests
  (`TestWindow_*`) and the save-during-reaction test now open their window by applying
  the mover's `IntentMove`.
- An Opportunity Attack still fails "out of actions/attacks" for a reactor who has used
  their action. That is the Step 5 cost fix.

Test files: `game/operation_test.go`, `game/reaction_options_test.go`,
`game/server_test.go`, `resolve/reaction_test.go`, `resolve/helpers_test.go`,
`resolve/turn_test.go`.

## Step 5 — `resolve/attack.go`, `resolve/utils.go`, `resolve/spell.go`, `events/combat.go`, `intent/intents.go`, `rules/triggers.go`: attack → attack roll, explicit costs

- `ResolveAttackIntent` validates and spends `intent.Cost`.
  - It emits the budget events, then `Targeted`, then
    `events.Attack{OperationID: ctx.OperationID, Roll: rollCtx.Snapshot()}`.
  - It returns `IntentAttackRoll{AttackerID, DefenderID, Roll, ...}` in `Next`.
  - Remove the cost default, and set the cost in the AI, the client and Opportunity
    Attack.
- `ResolveAttackRollIntent`:
  - The name says what it resolves. `ResolveAttackIntent` can't know whether the attack
    hits, because a reaction can still change the roll or the AC, and "hit" would be
    ambiguous between weapon and spell attacks. This stage resolves the attack roll for
    both.
  1. Look both actors up again; stop if either is gone or dead.
  2. Recompute AC.
  3. Decide against the current AC without rerolling: a natural 20 hits, a natural 1
     misses, otherwise `Total >= ac`.
  4. Only on a hit, run `OnHit`, roll damage, run the damage hooks and the concentration
     check.
- `ResolveCastIntent` with an attack-roll spell spends the cast and returns one
  `CostFree` spell attack per target in `Next`. Remove `handleSpellAttackRoll`'s up-front
  roll (open question 4 decides the intent shape).
- `hitByAttack` in `rules/triggers.go` also requires the roll on `events.Attack` to hit
  the reactor's current AC, so Shield isn't offered against a miss.
- From Step 4: reject internal intents from `Act` and `React`, and pin controller costs
  (open question 5). `IntentStartTurn` is one of them; the mechanism replaces
  `rejectedFromAct`.

Tests:
- A hit deals damage; a miss returns no damage events.
- No damage dice are rolled before the window.
- A defender killed in the window takes no damage.
- An Opportunity Attack works for a reactor who has already used their action and
  attacks this turn, and it spends only the reaction.
- A multi-target spell rolls each target after the previous target's window.
- `TriggerHitByAttack` matches a hit and not a miss.
- From Step 4: follow-ups run after their parent's windows (the attack-roll stage runs
  after the `events.Attack` window), and the span tree for an attack with a reaction is
  turn → attack operation → (reaction, attack roll).
- From Step 4: an internal intent from a controller is rejected, and a controller-set
  cost is ignored.

## Step 6 — `rules/rules.go`, `specs/spell/levelOne/shield.go`, `feature/effects/`, reaction-to-cast path: Shield

- `rules.AC` adds bonuses after base or override AC.
- Add the spell spec, the reaction-to-cast path (open questions 1–2) and the `Shielded`
  effect (open question 3).
- The AI casts Shield when it would turn the hit into a miss and it has a slot.
- Shield's option shows "no spell slot" when the caster has none.

Tests:
- Shield turns a hit into a miss without rerolling the attack.
- The hit stands when the total ≥ AC+5, on a natural 20, or when Shield is declined.
- When Shield prevents the hit, no prompt fires from the prevented damage or
  concentration work. A Lucky prompt on the attack roll itself is still allowed.
- The +5 applies to later attacks until the defender's next turn, then expires.
- Shield works against an Opportunity Attack (a nested window).
- Shield works with Unarmored Defense.
- The window opens once per attack.

## Step 7 — remove `Negate`

Delete `events.Negate`, `ReactionResult.Negate` / `NegateReason`, the `Negate` branch in
`ResolveReactIntent`, and `TestResolveReactIntent_Negate`.

## Step 8 — docs

- `README.md`:
  - Invariant 1's resolve signature.
  - The event payload rule (line 306): data such as `roll.Outcome` is allowed;
    interfaces and mutable objects such as `roll.Context` are not.
  - Lines 309, 315 and 495-503 (the reaction-window description).
  - Line 372: controllers build option lists with reasons, `rules.CanReact` is gone,
    and the resolver is the authority.
  - The glossary ("Event — fact" becomes an instruction).
- `pkg-resolve.md:39` and `pkg-testutil.md:173`.
- `pkg-resolve.md`: remove the `CanActivate` section (`:106`) and its mentions at `:22`
  and `:101`, and describe `ResolveReactIntent` and `ResolveActivateIntent` finding the
  selected feature and running the `rules` eligibility check.
- `pkg-game.md`:
  - `Apply` as the driver, its error rules and returned events, and turn and operation
    spans.
  - `g.react` as a passthrough, and the server's pinning-only role, including rejecting
    the wrong kind of intent for each wait (`:48`, `:73`, `:75`).
  - `ActorID` on `EventReaction` and the activation options event.
  - Remove the `ActivateableFeatures` note (`:83`); the list comes from the player
    controller.
- `pkg-controller.md`: `ActivationOptions`, `ReactionOptions`, `React` taking the
  event, and the options callback.
- `pkg-client-ui.md` (`:32`, `:53`, `:87`): `types.FeatureOption`, the activation
  options event, options kept per actor and replaced on each push, the pending reaction
  cleared on answer, and unavailable options shown with their reason.
- `pkg-rules-targeting.md:71`: replace `CanReact` with `Triggered`, the two eligibility
  checks and the side-effect-free rule, and the readable cost refusals.
- `pkg-types.md:63`: the specific triggers and `FeatureOption`.
- `pkg-hooks.md`: the `AttackCtx` and `Reaction` changes, `ReactionSpec.Spell`,
  `NewReactionCtx` and `ReactionLookup`, `roll.Outcome`, the `ActivationCtx`
  constructor, and the `CanActivate` note (`:144`).
- `pkg-trace.md`: the span tree.
- `v3-foundations.md`:
  - The Decisions wording on continuations and windows.
  - The roadmap's `TriggerAfterAttack` phrase.
  - Narrow the Lucky exit criterion as in Step 6.
  - Mark Phase 5 done.
- `v3-phase3-test-factories.md:52` (`resolve.Continue`).

---

## Critical Files

| Step | File | Change |
|---|---|---|
| 1 | `hooks/ctx.go`, `hooks/constructors.go`, `roll/roll.go` | `AttackCtx.Roll`; `roll.Outcome` embedded in `Context`; `Snapshot()` |
| 1 | `resolve/utils.go`, `feature/weapon.go` | roll context built first; natural 1 misses |
| 2 | `hooks/interfaces.go`, `feature/opportunity_attack.go`, `rules/rules.go` | `Reaction.CanReact`; delete `rules.CanReact` |
| 2 | `resolve/reaction.go`, `game/server.go`, `controller/ai.go` | `HasReaction` then `h.CanReact`; selected feature only |
| 3 | `types`, `hooks/ctx.go`, `hooks/constructors.go` | `FeatureOption`; specific triggers; `ReactionSpec.Spell`; `NewReactionCtx`, `ReactionLookup`; `ActivationCtx` constructor without RNG or prompter |
| 3 | `rules`, `rules/triggers.go` | `Triggered` entry point with one unexported func per trigger; `ReactionEligibility`, `ActivationEligibility`; readable cost refusals; side-effect-free doc comments |
| 3 | `controller/` | `ActivationOptions`, `ReactionOptions`; `React(ctx, turn, ev)`; options callback |
| 3 | `intent/intents.go`, `resolve/reaction.go`, `resolve/activate.go` | `IntentReact` carries the event; accept only listed, available features; delete `resolve.CanActivate` |
| 3 | `game/server.go`, `game/snapshot.go`, `game/command.go`, `client/`, `ui/tui/` | server only offers events and pins; options event; snapshot drops `ActivateableFeatures` |
| 4 | `resolve/route.go`, `resolve/resolve.go`, all resolvers | `Result{Events, Next}`; `Ctx.OperationID`; no `BeginSpan` |
| 4 | `game/apply.go`, `game/game.go` | `Apply` drives operations and spans, returns applied events and error; `resolveCtx(sink, opID)` |
| 4 | `game/server.go` | turn spans; `g.react` (rejecting internal intents and pinning costs moved to 5) |
| 4 | `state/reduce.go` | `(*State).Reduce(ctx ReduceCtx, e)`; `ReduceCtx{Sink}` |
| 4 | `resolve/helpers_test.go` | driver loop |
| 5 | `resolve/attack.go`, `resolve/spell.go`, `events/combat.go`, `intent/intents.go`, `rules/triggers.go` | attack-roll stage; explicit costs; per-target spell attacks; `hitByAttack` checks the hit |
| 6 | `rules/rules.go`, `specs/spell/levelOne/shield.go`, `feature/effects/` | AC bonus order; Shield |
| 7 | `events/turn.go`, `hooks/ctx.go` | remove `Negate` |

## Verification

- `make test` passes after every step.
- `make build` compiles clean.
- Manual smoke test:
  1. A Wizard with Shield prepared is attacked by a goblin. Shield is offered only to
     the Wizard.
  2. Accepting it turns a hit with total < AC+5 into a miss with no damage, and the next
     attack before the Wizard's turn also faces AC+5.
  3. Moving the Wizard away from an adjacent goblin provokes an Opportunity Attack that
     Shield can answer.
  4. A Wizard with no slots left is still shown Shield when hit, greyed out with "no
     spell slot", and can't pick it.
  5. A Barbarian in heavy armor sees Rage greyed out with its reason.
