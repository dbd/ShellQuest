---
name: Spell
about: Implement a new spell
title: "Spell: <Name>"
labels: ["spell"]
assignees: []
---

# Spell: <Name>

## Metadata

- **Spell Key:** spell.<key>
- **Level:** 0–9
- **School:** (Evocation, Illusion, etc.)
- **Cast Time:** Action / Bonus Action / Reaction / X Minutes
- **Range:** (numeric)
- **Target Type:** Actor / MultiActor / AOE / Tile
- **Requires LOS:** Yes / No
- **Duration:** Instantaneous / 1 Minute / etc.
- **Concentration:** Yes / No
- **Ritual:** Yes / No
- **Material Components:** (list or None)
- **Verbal / Somatic:** (optional documentation)
- **Damage Type:** (if applicable)
- **Tags:** (fire, cold, control, utility, etc.)

---

## Mechanical Description

Describe exactly what the spell does in engine terms.

- Does it roll an attack?
- Does it require a saving throw?
- Does it deal direct damage?
- Does it apply effects?
- Does it scale by level?
- Does it require a hook?

---

## Engine Implementation Plan

### CastResult Type
- [ ] AttackRequest
- [ ] DirectDamage
- [ ] ApplyEffects
- [ ] Custom

### Targeting Requirements
- Range validation
- LOS validation
- Faction restrictions?
- AOE shape?

### Scaling Rules
Describe how scaling works.

---

## Files

- [ ] `internal/domain/spell/<level>/<spell>.go`
- [ ] Register in `internal/registry/spells.go`
- [ ] Add tests

---

## Tests Required

- [ ] Resolve returns correct CastResult
- [ ] Target validation works
- [ ] Engine executes intent correctly
- [ ] Edge cases (no target, blocked LOS, etc.)

---

## Notes

Additional design constraints or edge cases.
