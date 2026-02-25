---
name: Species
about: Implement a new species (creature template)
title: "Species: <Name>"
labels: ["species"]
assignees: []
---

# Species: <Name>

## Metadata

- **Species Key:** species.<key>
- **Base HP Modifier:** 
- **Base Speed:** 
- **Size:** Small / Medium / Large
- **Faction:** Player / Monsters / Neutral
- **Languages:** 

---

## Base Stats

- STR:
- DEX:
- CON:
- INT:
- WIS:
- CHA:

---

## Traits

List granted feature TypeKeys.

- [ ] feature.<key>
- [ ] feature.<key>

---

## Variants (if applicable)

- High Elf
- Wood Elf
- Goblin Boss
- etc.

---

## Implementation Rules

- Must return `[]feature.GrantSpec`
- Must not instantiate concrete features
- No imports from feature implementations
- Register in bootstrap

---

## Files

- [ ] `internal/domain/species/<species>.go`
- [ ] Add to registry

---

## Tests Required

- [ ] Stats applied correctly
- [ ] Grants applied correctly
- [ ] Faction correct
- [ ] Variant overrides work
