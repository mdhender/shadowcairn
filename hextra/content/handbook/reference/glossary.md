---
title: "Glossary"
weight: 230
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
| bounty | The reward on a warrant for bringing the wanted character in; never actually paid in the 2008 engine. See [Warrants, Justice and Quests]({{< relref "/handbook/explanation/warrants-justice-and-quests.md" >}}). |
| building | A structure in a habitation, on an estate or out in an area, such as a tavern or a castle. |
| cache group | The group the game sets up at a dungeon entrance to hold what a party leaves behind. See [Dungeons and Lairs]({{< relref "/handbook/explanation/dungeons-and-lairs.md" >}}). |
| character | A person or monster with attributes, skills and a will of their own. Nearly every order is carried out by a character or a group. See [Characters]({{< relref "/handbook/explanation/characters.md" >}}). |
| character class | A character's profession, which decides which skills come easily. See [character classes]({{< relref "/handbook/reference/character-classes.md" >}}). |
| class level | How far a character has advanced in their class, from novice to genius. |
| clinch weapon | The weapon a character uses at grappling range, under 1 m, usually a dagger or knife. See [Character Combat]({{< relref "/handbook/explanation/character-combat.md#equipment" >}}). |
| combat equipment | The weapons, armor and mount a character puts on when there is time to prepare for a fight. See [Character Combat]({{< relref "/handbook/explanation/character-combat.md#equipment" >}}). |
| combat round | The 3 seconds in which every fighter in a character fight may act once. See [Character Combat]({{< relref "/handbook/explanation/character-combat.md#rounds" >}}). |
| compilation report | The report on a move as it arrives, listing each line as OK or with the error found. |
| compiler control | An order that steers how a move is read, such as `set_date` or `;`, rather than acting in the world. |
| condition | The `if ... then` part of an order line; the order runs only if it is true on the order's day. |
| constant | A fixed value an order understands, written with `$`, such as `$YES` or `$ALL`. See [order constants]({{< relref "/handbook/reference/order-constants.md" >}}). |
| Darkday | The extra day at the end of each year, after Storm moon. See [Calendar]({{< relref "/handbook/reference/calendar.md" >}}). |
| deed | A notable act recorded against a character, with its date and the prestige gained. |
| desperation tactic | The tactic a character switches to when badly hurt; by default, flee. See [Character Combat]({{< relref "/handbook/explanation/character-combat.md#tactics" >}}). |
| divine grace | A character's standing with their god, spent when praying for help. |
| dungeon | A place of several levels, in an area, a habitation or a building, explored room by room with `explore_dungeon`. See [Dungeons and Lairs]({{< relref "/handbook/explanation/dungeons-and-lairs.md" >}}) and [Explore a Dungeon]({{< relref "/guide/how-to/explore-a-dungeon.md" >}}). |
| `end_mys` | The line that ends a move. |
| estate | A piece of countryside with its own population, ruled through its title. See [Economy]({{< relref "/handbook/explanation/economy.md#estates-and-habitations" >}}). |
| event report | The report that tells what happened since your last report, as letters and diary entries from your characters and groups. See [Events]({{< relref "/handbook/reference/reports/events.md" >}}). |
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
| half-axis | One of the eight lines from the center of an area to the middle of a side or to a corner, along which travelers move. See [Movement and Travel]({{< relref "/handbook/explanation/movement.md" >}}). |
| hiddeness | How hard something, such as a trap or a dungeon entrance, is to find; skill checks are made against it. |
| item | Any object that can be held, from a sword to a sack of grain; money is an item too. |
| lair | A one-level dungeon holding a monster pack. See [Dungeons and Lairs]({{< relref "/handbook/explanation/dungeons-and-lairs.md" >}}). |
| leading parameters | The optional date, retries and repeats that most actions take before the executor. See [orders]({{< relref "/handbook/reference/orders/_index.md#leading-parameters" >}}). |
| main character | The one character in your position who always obeys you, and through whom you control everything else. |
| map | Part of a plane, laid out as a grid of areas. |
| module | A part of a scenario that runs almost on its own, with its own map and story, such as Perditia. See [The Game World]({{< relref "/handbook/explanation/the-game-world.md#scenarios-and-modules" >}}). |
| morality | Where a character stands between good and evil; also an order's rating, from virtuous through somewhat exemplary (slightly good) and morally neutral to malicious. See [Characters]({{< relref "/handbook/explanation/characters.md#personality-traits-morality-and-faith" >}}). |
| move | The orders you send in at one time, from `begin_mys` to `end_mys`. |
| order | One instruction in a move. See [orders]({{< relref "/handbook/reference/orders/_index.md" >}}). |
| passenger | A member of a traveling party that cannot travel by itself and is carried by the others. See [Movement and Travel]({{< relref "/handbook/explanation/movement.md#the-party-moves-at-the-speed-of-its-slowest-member" >}}). |
| people | A nation with its own language, race and customs, such as the Akhians. |
| plane | A world of its own, such as Arthia, the material plane, reached from others only by unusual means. |
| population group | The people of one kind living in a habitation or on an estate, who produce, pay taxes and trade. See [Economy]({{< relref "/handbook/explanation/economy.md#population-is-the-motor" >}}). |
| position | Everything one player controls in one game, centered on the main character. |
| position summary | The first report of each turn, listing everything in your position with its ID and location. See [Position Summary]({{< relref "/handbook/reference/reports/position-summary.md" >}}). |
| power | A character's political influence. |
| prestige | A character's fame, from a high class level and heroic or unusual deeds. |
| production cycle | How often, in game days, the economy runs. |
| profession category | One of ten groups, such as fighter, cleric or criminal, that population groups and character classes belong to; hiring by class needs people of the class's category in town. See [Hiring and New Characters]({{< relref "/handbook/explanation/hiring.md" >}}). |
| quest | A deed offered by a character or building, with a reward for whoever fulfils it. See [Warrants, Justice and Quests]({{< relref "/handbook/explanation/warrants-justice-and-quests.md" >}}). |
| realm | The largest political unit, made of regions. |
| region | A piece of land with its own economy and society, usually a county or similar fief. |
| repeats | How many more times to carry out an order once it has succeeded. |
| report cycle | How many game days pass between two sets of reports for a position. See [Reports]({{< relref "/handbook/reference/reports/_index.md#when-reports-come" >}}). |
| retries | How many times to try an order again on later days if it can't be carried out. |
| rumor | A short piece of news with a significance from local to cosmic, heard mainly in taverns. See [Rumors and Stories]({{< relref "/handbook/explanation/rumors-and-stories.md" >}}). |
| scenario | A complete game world with its history and rules. Mysticora's is Nolya Maeg, the Timeless Planes. |
| secrecy level | How freely a character tells a rumor or story they know, from anyone without asking (0) to only their controller, with a keyword and high loyalty (4). |
| setup locality knowledge | The event in your first report that lists the towns, dangerous places, rumors and quests near your starting place. |
| setup points | The budget of 100 points with which you build your position before play. See [Setup Points]({{< relref "/handbook/reference/setup-points.md" >}}). |
| shilling | The common coin. |
| skill | Something a character has learned, measured as a level. See [skills]({{< relref "/handbook/reference/skills.md" >}}). |
| soldier unit | A number of soldiers of the same type, origin and experience, always inside a group. |
| special produce | The one product, besides food, that an estate makes, such as wool. |
| speed category | A step on the scale travel speeds are measured in: category 0 is 20 km a travel day, and each step up multiplies the speed by the square root of 2. See [Movement and Travel]({{< relref "/handbook/explanation/movement.md#speed-categories" >}}). |
| spell symbol | One part of a spell, like a syllable of a word. |
| status report | A report giving the current state of your buildings, characters, estates, groups, habitations, orders or position. See [Reports]({{< relref "/handbook/reference/reports/_index.md" >}}). |
| story | A legend, history or secret held by characters, buildings or dungeons, with a full text and a rough outline. See [Rumors and Stories]({{< relref "/handbook/explanation/rumors-and-stories.md" >}}). |
| supply level | How well a place is supplied with one category of goods: 1 means supply meets demand. |
| tactic | How a character behaves in a fight, such as carefully engage or flee, set with `set_tactic`. See [Character Combat]({{< relref "/handbook/explanation/character-combat.md#tactics" >}}). |
| tag | A name ending in a colon at the start of an order line, which `order_successful` can test later in the same move. |
| tillage type | How an estate farms its land, such as herding or extensive crops. |
| title | The recognized right to rule a habitation, estate, region or realm, held by a character. |
| travel equipment | The weapons, armor and mount a character wears the rest of the time, and fights in when taken by surprise. See [Character Combat]({{< relref "/handbook/explanation/character-combat.md#equipment" >}}). |
| travel mode | The way a traveler moves over the terrain ahead: walk, fly, sail, swim or teleport. See [Movement and Travel]({{< relref "/handbook/explanation/movement.md#each-travelers-own-speed" >}}). |
| turn | One exchange of a move and the reports on it. See [Turns and the Calendar]({{< relref "/handbook/explanation/turns-and-the-calendar.md" >}}). |
| urgent | Said of an order given with its urgent parameter set to `$YES`: harder for a follower to refuse, but a follower who hates it may quit. See [Characters]({{< relref "/handbook/explanation/characters.md#loyalty-and-control" >}}). |
| warrant | A record that a character is wanted in one region, with their minor and major offences and a bounty. See [Warrants, Justice and Quests]({{< relref "/handbook/explanation/warrants-justice-and-quests.md" >}}). |
