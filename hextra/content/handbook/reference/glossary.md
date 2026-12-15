---
title: "Glossary"
weight: 100
---

<!-- Definitions follow the explanation and reference pages they link to; change them there first. -->

The game's terms, in alphabetical order.

| Term | Meaning |
|---|---|
| action order | An order that makes an executor do something in the game world, such as `buy` or `travel`. Character actions and organizational actions are both action orders. See [orders]({{< relref "/handbook/reference/orders/_index.md" >}}). |
| advancement | Something a people learns, such as iron working, that moves its civilization forward. See [The Game World]({{< relref "/handbook/explanation/the-game-world.md#peoples-faiths-and-civilizations" >}}). |
| alliance | A political faction, led by a character, that characters from several positions can join. See [Ownership and Location]({{< relref "/handbook/explanation/ownership-and-location.md#alliances" >}}). |
| area | One square of the map, 20 km across, with one type of terrain. See [Ownership and Location]({{< relref "/handbook/explanation/ownership-and-location.md#where-things-are" >}}). |
| attribute | A character's natural talent, such as strength or charisma, on a scale where 3 is the human average. See [Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md" >}}). |
| aura | A caster's spiritual strength, used up by casting spells. See [Magic]({{< relref "/handbook/explanation/magic.md#the-law-of-balance" >}}). |
| authority | A character's prestige and power added together. |
| `begin_mys` | The header line that starts a move and names the game, position and player. See [Move File Format]({{< relref "/handbook/reference/move-file-format.md#the-header" >}}). |
| building | A structure in a habitation, on an estate or out in an area, such as a tavern or a castle. |
| character | A person or monster with attributes, skills and a will of their own. Nearly every order is carried out by a character or a group. See [Characters]({{< relref "/handbook/explanation/characters.md" >}}). |
| character class | A character's profession, which decides which skills come easily. See [character classes]({{< relref "/handbook/reference/character-classes.md" >}}). |
| class level | How far a character has advanced in their class, from novice to genius. |
| compilation report | The report on a move as it arrives, listing each line as OK or with the error found. |
| compiler control | An order that steers how a move is read, such as `set_date` or `;`, rather than acting in the world. |
| condition | The `if ... then` part of an order line; the order runs only if it is true on the order's day. |
| constant | A fixed value an order understands, written with `$`, such as `$YES` or `$ALL`. See [order constants]({{< relref "/handbook/reference/order-constants.md" >}}). |
| Darkday | The extra day at the end of each year, after Storm moon. See [Calendar]({{< relref "/handbook/reference/calendar.md" >}}). |
| deed | A notable act recorded against a character, with its date and the prestige gained. |
| divine grace | A character's standing with their god, spent when praying for help. |
| dungeon | A place of several levels, in an area, a habitation or a building, explored with `explore_dungeon`. See [Explore a Dungeon]({{< relref "/guide/how-to/explore-a-dungeon.md" >}}). |
| `end_mys` | The line that ends a move. |
| estate | A piece of countryside with its own population, ruled through its title. See [Economy]({{< relref "/handbook/explanation/economy.md#estates-and-habitations" >}}). |
| executor | The character or group that carries out an order. |
| expression | An order that gives a value for a condition, such as `has_item`, rather than doing anything. |
| faith | A person's religion, which may be atheism. |
| follower | Any character in your position other than the main character. |
| formula | A sequence of spell symbols that makes a spell. See [Magic]({{< relref "/handbook/explanation/magic.md#spell-symbols-and-formulas" >}}). |
| freshness | How rested a character is; never higher than their health. |
| game | One running copy of a scenario, with its own number and its own players. |
| gildling | A gold coin worth 50 shillings. |
| group | Characters and soldiers traveling and acting together under a leader, from a small fellowship to an army. See [Armies and War]({{< relref "/handbook/explanation/armies-and-war.md#groups-fellowship-band-and-army" >}}). |
| habitation | A town or city. |
| item | Any object that can be held, from a sword to a sack of grain; money is an item too. |
| leading parameters | The optional date, retries and repeats that most actions take before the executor. See [orders]({{< relref "/handbook/reference/orders/_index.md#leading-parameters" >}}). |
| main character | The one character in your position who always obeys you, and through whom you control everything else. |
| map | Part of a plane, laid out as a grid of areas. |
| module | A part of a scenario that runs almost on its own, with its own map and story, such as Perditia. See [The Game World]({{< relref "/handbook/explanation/the-game-world.md#scenarios-and-modules" >}}). |
| move | The orders you send in at one time, from `begin_mys` to `end_mys`. |
| order | One instruction in a move. See [orders]({{< relref "/handbook/reference/orders/_index.md" >}}). |
| people | A nation with its own language, race and customs, such as the Akhians. |
| plane | A world of its own, such as Arthia, the material plane, reached from others only by unusual means. |
| population group | The people of one kind living in a habitation or on an estate, who produce, pay taxes and trade. See [Economy]({{< relref "/handbook/explanation/economy.md#population-is-the-motor" >}}). |
| position | Everything one player controls in one game, centered on the main character. |
| power | A character's political influence. |
| prestige | A character's fame, from a high class level and heroic or unusual deeds. |
| production cycle | How often, in game days, the economy runs. |
| realm | The largest political unit, made of regions. |
| region | A piece of land with its own economy and society, usually a county or similar fief. |
| repeats | How many more times to carry out an order once it has succeeded. |
| retries | How many times to try an order again on later days if it can't be carried out. |
| scenario | A complete game world with its history and rules. Mysticora's is Nolya Maeg, the Timeless Planes. |
| setup points | The budget of 100 points with which you build your position before play. See [Setup Points]({{< relref "/handbook/reference/setup-points.md" >}}). |
| shilling | The common coin. |
| skill | Something a character has learned, measured as a level. See [skills]({{< relref "/handbook/reference/skills.md" >}}). |
| soldier unit | A number of soldiers of the same type, origin and experience, always inside a group. |
| special produce | The one product, besides food, that an estate makes, such as wool. |
| spell symbol | One part of a spell, like a syllable of a word. |
| supply level | How well a place is supplied with one category of goods: 1 means supply meets demand. |
| tag | A name ending in a colon at the start of an order line, which `order_successful` can test later in the same move. |
| tillage type | How an estate farms its land, such as herding or extensive crops. |
| title | The recognized right to rule a habitation, estate, region or realm, held by a character. |
| turn | One exchange of a move and the reports on it. See [Turns and the Calendar]({{< relref "/handbook/explanation/turns-and-the-calendar.md" >}}). |
