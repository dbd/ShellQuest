---
name: Feature
about: Implement a class or species feature
title: "Feature: <Name>"
labels: ["feature"]
assignees: []
---

# Feature: <Name>

## Metadata

- **Feature TypeKey:** feature.<key>
- **Source:** Class / Species / Feat
- **Level Acquired:** 
- **Requires Concentration:** Yes / No
- **Uses per Rest:** (if applicable)
- **Scaling:** (by level or stat?)

---

## Mechanical Behavior

Describe precisely:

- Hook interfaces implemented:
  - [ ] ModifyAttack
  - [ ] ModifyDamage
  - [ ] OnTurnStart
  - [ ] OnTurnEnd
  - [ ] Activatable
  - [ ] Passive
- Does it maintain state?
- Does it apply effects?
- Does it consume resources?

---

## State

Document instance-level fields.

Example:
- usesLeft
- markedTarget
- usedThisTurn

---

## Lifecycle

- When instantiated?
- When expires?
- When resets?
- On rest?

---

## Files

- [ ] `internal/domain/feature/impl/<feature>.go`
- [ ] Register in `registry/features.go`
- [ ] Add GrantSpec to class/species

---

## Tests Required

- [ ] Hook fires correctly
- [ ] State updates correctly
- [ ] Resets on rest
- [ ] Edge cases
