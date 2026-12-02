# Content catalogs

`content/` holds the item, species, background, class and spell definitions as JSON.
`registry.LoadDir` reads them into a registry set. The commands still use the compiled
definitions until the Phase 6 Step 3 startup cutover.

## Layout

Paths are relative to `content/`.

| Path | Shape | Shipped entries |
| --- | --- | --- |
| `items/*.json` | Array of `types.ItemTemplate` | 12 armors, 36 weapons including Unarmed Strike |
| `species/*.json` | Array of `species.SpeciesSpec` | Human, High Elf |
| `backgrounds.json` | Array of `background.BackgroundSpec` | Acolyte, Criminal, Sage, Soldier |
| `classes/*.json` | One `class.ClassSpec` per file | Barbarian, Fighter, Wizard |
| `spells/cantrip/*.json` | One `spell.SpellSpec` per file | Fire Bolt |
| `spells/level-1/*.json` to `level-9` | One `spell.SpellSpec` per file | Burning Hands, Magic Missile, Shield, Thunderwave |

Filenames only organize content; an entry's `Key` identifies it. A key defined twice
in a catalog is an error that names both files. `items/`, `species/`, `classes/`,
`backgrounds.json` and `spells/` must exist. Spell level directories can be absent,
but `spells/` may contain nothing else, and a spell's `Level` must match its directory.

## Format

The JSON keys are the Go field names of the spec being decoded, so the spec is the
reference for what a file may contain. A field the spec does not have is an error.
Shipped files write every field, including zero values and `null` pointers.

Values that are not plain JSON are written as strings. The names come from the
`ToString`/`XFromString` functions beside each type.

| Type | Written as | Example |
| --- | --- | --- |
| Keys, schools, effects, triggers, languages | Their string constant | `"spell.fire_bolt"` |
| `types.Stat` | Name | `"intelligence"` |
| `types.ActionCost` | Name | `"bonus_action"` |
| `types.Duration` | Name; `"none"` is the unset value | `"one_minute"` |
| `types.Rarity`, `types.Size`, `types.Alignment` | Name | `"very_rare"`, `"medium"`, `"chaotic_good"` |
| `types.SpellcastingProficiency` | `"none"`, `"half"`, `"full"` | `"full"` |
| `types.AreaShape`, `types.MoveDirection` | Name | `"cone"`, `"away"` |
| `targeting.TargetMode` | Name | `"multi_actor"` |
| `targeting.Filter` | Array of flag names | `["hostile", "self"]` |
| `dice.Die` | Die name | `"d6"` |
| `dice.Dice` | Array of die names, one per die | `["d8", "d8"]` |
| `types.Tags` | Array of tag keys | `["tag.damage.fire"]` |

Spell ranges, area sizes and move distances are in tiles (5 feet each), as the specs
hold them. Weapon ranges and species speed are in feet. Scaling tables are objects
keyed by level: `"DicePerSpellLevel": {"2": ["d6"]}`.

## What the loader checks

Decoding rejects malformed JSON, unknown fields, data after the value, and unknown
enum, die and tag names. The loader then checks that things exist:

- Entry keys, and the keys they reference, are declared in `types`.
- Feature grants name a feature registered in the feature registry.
- A class's eligible spells are in the loaded spell catalog, at the listed level.
- An item's `Category` agrees with its spec: `Weapon` is set only for the weapon
  category and `Armor` only for the armor category.

It does not check value ranges, other combinations of fields, or what a game needs
in order to start.

The loader does not stop at the first problem. It reads every file and returns all
errors together, one per line, each naming its file, entry key and field. A file
that cannot be decoded contributes one error, because nothing after the failure in
that file can be read. An entry that fails a check is not registered, so a class
listing a broken spell also reports that spell as missing. On any error it returns
no registry set.

## Differences from the compiled definitions

`TestLoadDir_MatchesCompiled` and `TestLoadDir_ItemsMatchCompiled` compare the shipped
files with the Go definitions they were ported from. The intended differences are:

| Entry | Change |
| --- | --- |
| Wizard | Eligible spells trimmed to the five spells in the spell catalog |
| Dagger | Weight 0 to 1 lb; Nick mastery tag added |
| Battleaxe | Weight 0 to 4 lb; Thrown attack tag removed; Versatile tag added |
| All items | `Category` is set; the compiled templates leave it empty |

The weapon corrections follow the SRD 5.2.1 weapon table.

## Attribution

This work includes material from the System Reference Document 5.2.1 ("SRD 5.2.1")
by Wizards of the Coast LLC, available at https://www.dndbeyond.com/srd. The SRD
5.2.1 is licensed under the Creative Commons Attribution 4.0 International License,
available at https://creativecommons.org/licenses/by/4.0/legalcode.
