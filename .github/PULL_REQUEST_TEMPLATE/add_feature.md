## Add Feature: [Feature Name]

**Feature Type:** [Class / Species / Item / Status]  
**Related Recipe:** `docs/recipes/add_feature.md`

---

## Checklist

- [ ] Add `Type<Feature>` to `feature.TypeKey` enum in `feature/identity.go`
- [ ] Update `String()` and `ParseTypeKey()` methods
- [ ] Create `feature/<category>/<feature>.go`
- [ ] Implement `Feature` interface (`Type()`, `ID()`, `Name()`, `Priority()`)
- [ ] Implement hook interfaces (opt-in)
- [ ] Add constructor(s): `New<Feature>(id)` and optionally `New<Feature>WithParams(...)`
- [ ] Register factory in `feature/<category>/register.go` via `RegisterFactory()`
- [ ] Write tests in `<feature>_test.go`
- [ ] Add full pipeline test (like `TestVersatile_Activate_GrantsFeature`)

---

## Completion Verification

- [ ] `make test` passes
- [ ] `make boundaries` passes

---

## Description

[Brief description of what this feature does and which hooks it implements]

---

## Hook Implementation

**Implemented hooks:**
- [ ] BeforeAttack
- [ ] OnHit
- [ ] BeforeDamage
- [ ] AfterDamage
- [ ] OnTurnStart
- [ ] OnTurnEnd
- [ ] ModifyTurnBudget
- [ ] OnRest
- [ ] OnKill
- [ ] OnDeath
- [ ] Other: _______

---

## Testing

**Test coverage:**
- [ ] Unit tests for feature behavior
- [ ] Hook execution tests
- [ ] Factory registration test
- [ ] Full pipeline test (activation → intent → effect/grant applied to actor)

---

## Notes

[Any additional implementation notes, design decisions, or future enhancements]
