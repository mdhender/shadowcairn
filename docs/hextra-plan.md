The handbook describes the rules of Channing's engine.
The new server's Phase 5 simulation (`game/sim`) is a short rewrite, about 9,000 lines of Go for about 124,000 lines of VBA, that leaves many rules out.
So rules come from Channing's VBA and tables, not from `game/sim`, and every difference found goes in a [GitHub issue](https://github.com/mdhender/shadowcairn/issues).

## Settled

The docs record the original rules as faithfully as the sources allow.
They are the standard for checking the port, which aims to replay legacy turns with the same results.
Differences in the new engine go in [GitHub issues](https://github.com/mdhender/shadowcairn/issues) as port gaps ([#7](https://github.com/mdhender/shadowcairn/issues/7) asks about Phase 5 as a whole).

## Done

- Wave 1: the six empty reference pages (Calendar, Attributes and Levels, Setup Points, Move File Format, Glossary, reference index).
- Wave 2, part 1: Submit a Move and tutorial lessons 3 and 4 follow the Moves page; CLAUDE.md describes it.
- Running Issues settled from Channing's VBA: order of play, seasons, call_to_arms, taxes, training, class levels, loyalty, starvation, health, soldier training, capture, the leader penalty, feints, the group tactic, aura, memorization, learning spells, miracles, alliances and module objectives.
  Reports turned out to show rounded numbers, not words, so Attributes and Levels, Characters and The Game World were corrected.
  Issues [#2](https://github.com/mdhender/shadowcairn/issues/2)–[#6](https://github.com/mdhender/shadowcairn/issues/6) record the `game/sim` and `game/reports` differences.

## Wave 2, remaining: catch up with the port

- **Report reference pages.** One page per report type: position summary, events, character, building, group, habitation and pending orders.
  Base them on the example reports in `examrpts/` and Channing's report code (`morg_player_report_generate_all`), not on `game/reports`, which leaves out attributes, prestige, divine grace and other fields ([#6](https://github.com/mdhender/shadowcairn/issues/6)).
- **Tutorial lesson 2.** Rewrite it around the real reports, which give numbers such as 3.4 for an attribute and 100% for health.
- **Lesson 1 and the setup system.** Phase 6 built registration (6.1) and setup downloads (6.5); describe how a player reaches setup on the new server and remove lesson 1's TODO.

## Wave 3: more generated tables

genref already turns the tfix_* tables into pages, and the explanation pages already mention these tables in their text:

- ailments (56)
- building types (104)
- special abilities (17)
- character traits (21)
- advancement (73)
- tkey_soldier_type, tkey_race, tkey_item, tkey_language, tkey_title

Each one is mostly generator work plus entries in corrections.yaml.

## Wave 4: rules from Channing's code

Convert the design notes held back so far, taking the rules from the VBA in `channing/mysproj/Program & Game Mechanics/Code/` (newest snapshot per module):

| Topic                                  | VBA |
| -------------------------------------- | --- |
| Dungeon adventures and lairs           | `msim_dungeon_adventure` |
| Rumors and stories                     | `mstd_rumor_and_story` |
| Hiring, including generated characters | `msim_character_actions_diplomatic` |
| Movement and travel times              | `msim_movement`, `mstd_terrain_and_area` |
| Character combat                       | `msim_character_combat` |
| Warrants, justice and quests           | `mstd_warrant_and_justice`, `msim_quest`, `msim_query_quest` |

Also check the explanation pages' remaining claims that rest on the 2001 rules or the design drafts, such as healing times, amateur levels and casting from written symbols, against the same code.

## Wave 5: player sources not used yet

FAQ.txt (197 lines) and the FAQ app's questions, probably in myr_website.sql.zip, would make a good FAQ page or extra how-to material.
skilltab.html, skill_info_table.html, ordconst.html and player_orders.rtf would mostly be checks on the generated pages rather than new pages.

multimod.html and Land of Legends are about other games or lore, so they're out of scope.

The list of ignored, waived or pushed documents is in handbook/explanation/delayed-deliverables.md.
