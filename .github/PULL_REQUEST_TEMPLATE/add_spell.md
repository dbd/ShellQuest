## Add Spell: [Spell Name]

**Spell Level:** [0 (Cantrip) / 1-9]  
**Related Recipe:** `docs/recipes/add_spell.md`

---

## Checklist

- [ ] Create spell file in `spell/<level>/myspell.go`
- [ ] Implement `NewMySpell() *SpellSpec`
- [ ] Implement `resolve()` function returning `CastResult`
- [ ] Add to `spell/<level>/register.go`
- [ ] Update `internal/registry/bootstrap.go` (if new level folder)
- [ ] Write test in `myspell_test.go`

---

## Completion Verification

- [ ] `make test` passes
- [ ] `make boundaries` passes

---

## Description

[Brief description of what this spell does]

---

## Spell Properties

**Spec details:**
- **Key:** `spell.[spellname]`
- **Level:** [0-9]
- **Target:** [Single / AOE / Self / None]
- **Damage Type:** [Fire / Cold / Force / etc. / N/A]
- **Range:** [distance in feet]
- **Requires LOS:** [Yes / No]
- **Tags:** [TagSpell, TagFire, etc.]

---

## Spell Type

- [ ] Attack Spell (returns `AttackRequest`)
- [ ] Auto-Hit Spell (returns `DirectDamage`)
- [ ] Effect Spell (returns `ApplyEffects`)
- [ ] Other: _______

---

## Scaling

- [ ] No scaling
- [ ] Upcasting (scales with slot level)
- [ ] Cantrip scaling (scales with caster level)

**Scaling details:**
[Describe how the spell scales if applicable]

---

## Testing

**Test coverage:**
- [ ] Spell spec creation test
- [ ] Resolve function test
- [ ] Target validation test
- [ ] Scaling test (if applicable)

---

## Notes

[Any additional implementation notes, design decisions, or mechanical considerations]
