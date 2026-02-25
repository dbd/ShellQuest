## Add Species: [Species Name]

**Related Recipe:** `docs/recipes/add_species.md`

---

## Checklist

- [ ] Add `Key<Species>` constant to `species/key.go`
- [ ] Create `species/<species>.go` with `New<Species>() *Spec`
- [ ] Define all Spec fields: `Key`, `Name`, `Size`, `BaseMove`, `BaseMaxHP`, `BaseStats`
- [ ] Define `Grants` (feature grants)
- [ ] Add to `species/defaults.go` specs array
- [ ] Write test in `species/<species>_test.go`
- [ ] If new features needed, register factory in `feature/species/register.go`

---

## Completion Verification

- [ ] `make test` passes
- [ ] `make boundaries` passes

---

## Description

[Brief description of the species and its role (PC/NPC)]

---

## Base Stats

**Absolute stat values (not modifiers):**
- Str: [absolute value, e.g., 10 for average, 16 for strong]
- Dex: [absolute value]
- Con: [absolute value]
- Int: [absolute value]
- Wis: [absolute value]
- Cha: [absolute value]

**Other attributes:**
- Size: [SizeSmall / SizeMedium / SizeLarge]
- BaseMove: [30 for most species, 25 for small]
- BaseMaxHP: [0 for PCs, fixed value for NPCs like 7 for minions]

---

## Granted Features

**Features:**
- [ ] Feature 1: [feature name and type]
- [ ] Feature 2: [feature name and type]
- [ ] No features (stats only)

---

## Testing

**Test coverage:**
- [ ] Species spec creation test
- [ ] Key String() test
- [ ] ParseKey() test
- [ ] Integration test with factory (stats applied)
- [ ] Integration test with factory (features granted)

---

## Notes

[Any additional implementation notes, design decisions, or lore considerations]
