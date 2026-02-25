---
name: Class
about: Implement a new character class
title: "Class: <Name>"
labels: ["class"]
assignees: []
---

# Class: <Name>

## Core Stats

- **Class Key:** class.<key>
- **Hit Die:** dX
- **Primary Ability:** 
- **Saving Throw Proficiencies:** 
- **Armor Proficiencies:** 
- **Weapon Proficiencies:** 
- **Skill Proficiencies:** 
- **Base Speed:** 
- **Spellcasting:** Yes / No

---

## Level Progression Table

| Level | Features Gained |
|-------|-----------------|
| 1     |                 |
| 2     |                 |
| 3     |                 |
| 5     | Extra Attack?   |
| ...   |                 |

---

## Features

List each feature to be implemented (separate issue for each feature).

- [ ] Feature: <Name>
- [ ] Feature: <Name>

---

## Implementation Notes

- Grants should return `GrantSpec`
- No concrete feature instantiation in class package
- Level-based scaling rules documented
- Registry wiring required

---

## Files

- [ ] `internal/domain/class/<class>.go`
- [ ] Add grants by level
- [ ] Register in registry bootstrap

---

## Tests Required

- [ ] Level 1 stats correct
- [ ] Level progression grants correct features
- [ ] Hit die applied correctly
- [ ] Multi-class behavior (if applicable)
