---
title: "The Game World"
weight: 10
---

<!-- source: thegame.html, thegame2.html, thegame_realms.html, gamecomp.html (website, 2006); Intro.doc (1996); character.html (2001); tkey_plane and tkey_map in myr_nm_2008.sqlite -->

Mysticora is a fantasy game of epic scale that mixes role-playing and strategy.
You don't play one hero or one nation.
You play a whole circle of people gathered around one leader, your main character, and what that circle becomes is up to you.
This page explains how the world is built, how large it is, and what kind of game that makes.

## There is no set goal

Players in Mysticora have no common goal, such as conquering the map.
Each player decides what to strive for.
A position can be a single wandering hero, a merchant family, a band of mercenaries, a circle of mages or a kingdom, and a player who only wants to travel and explore is playing the game properly.

The game's real subject is the world itself.
It simulates the world in detail in three subgames, which any position can take part in:

- the **heroic** subgame of characters, as detailed as a pen-and-paper role-playing game (see [Characters]({{< relref "/handbook/explanation/characters.md" >}}));
- the **military** subgame of armies and battles (see [Armies and War]({{< relref "/handbook/explanation/armies-and-war.md" >}}));
- the **economic** subgame of population, goods and trade, which covers the whole populated world (see [Economy]({{< relref "/handbook/explanation/economy.md" >}})).

Magic runs through all three (see [Magic]({{< relref "/handbook/explanation/magic.md" >}})).

## Scenarios and modules

A **scenario** is a complete game: its world, its history, its rules and any victory conditions.
Nothing enters or leaves a scenario.
The scenario of Mysticora is **Nolya Maeg, the Timeless Planes**.

A scenario is made of **modules**.
A module is a part of the scenario that can run almost on its own, with its own map and story.
Movement between modules is possible but rare.

The rules let a module have objectives.
It starts out "undecided", and once its objectives are reached it becomes "decided".
That result counts toward the outcome of the scenario as a whole, and play can go on in the module afterward, but the result no longer changes.
The engine never checked objectives, though, so only the game master could have declared a module decided.

<!-- source: gamecomp.html (2006), "Module". No VBA module and no code in the application checks objectives or sets a module decided; games.postclimax is only stored. -->

The modules that were planned or played include:

| Module | Where | Notes |
|---|---|---|
| Paths to Power | the Midlands, a continent of Arthia | The first full module: a map of 350 × 250 squares, 7000 × 5000 km, with 1000 to 2000 towns and cities and about 30,000 non-player characters. |
| Perditia | a small archipelago of Arthia, cut off from the rest of the world | The trial module. Its players cannot affect the other modules. Game 10, the last game in the recovered data, ran on this map. |
| Eternal War | the Land of Legends | A short free trial game for 4 to 8 players, with a winner. |

<!--
Conflict: thegame_realms.html (2006) gives Perditia as 30 × 30 squares (600 × 600 km).
tkey_map in myr_nm_2008.sqlite gives map 10 (Perditia, game 10) the same 350 × 250 bounds as every other map, so the table records the bounds of the coordinate grid, not the land.
The table follows the website.
-->

<!-- source: thegame_realms.html (2006). Eternal War: a player wins by defeating two other players or reaching 20 prestige points first, and loses by losing the main character or the starting habitation. -->

## How the world is laid out

The world of Nolya Maeg has several **planes**: worlds of their own, joined only by magic or special places such as portals.
Arthia is the material plane where play takes place.
Others include Celestia, the celestial plane, and Noctia, the underworld.

Each plane is mapped as a grid of **areas**, squares 20 km across.
An area has one type of terrain and belongs to one **region**.
A region is a piece of land with its own economy and society, usually a county or similar fief under a local ruler.
Regions belong to **realms**, the largest political units, which change little during a game.

Within an area there are towns and cities, called **habitations**, and **estates** in the countryside.
Buildings, special places and dungeons lie inside these or out in the open.
See [Ownership and Location]({{< relref "/handbook/explanation/ownership-and-location.md" >}}) for how these places fit together and who controls them, and [Terrain]({{< relref "/handbook/reference/terrain.md" >}}) for the terrain types.

## Peoples, faiths and civilizations

Everyone in the world belongs to a **people**: a nation with its own language, race and customs, such as the Akhians.
Every character and soldier, except monsters, belongs to a people, and so does every population.
The peoples of the Midlands are modeled on medieval European cultures, and some speak languages invented for the game.
[Languages]({{< relref "/handbook/reference/languages.md" >}}) lists them all, and [Races]({{< relref "/handbook/reference/races.md" >}}) the races.

Every person also has a **faith**, even if it is atheism.
The gods are real and present in the game, and their power depends on how many people worship them and how fervently.

A people's **civilization** describes how advanced it is: barbarian, antique, medieval or renaissance.
A people moves up by gaining **advancements**, such as iron working or the stirrup.
[Advancements]({{< relref "/handbook/reference/advancements.md" >}}) lists them all.
An advancement spreads region by region before it belongs to the whole people.

## Plan by feel, not by formula

Mysticora was designed so that players could plan "more by feeling than numeric calculation".
Reports do give numbers, such as a character's strength or skill level, but rounded, and the formulas behind them were never published.
Many things in the game, from travel times to the strength of a spell, also vary from one day to the next.

<!-- source: thegame2.html (2006); morg_player_report_generate_all (VBA, 2008), Report_Round; examrpts/character.pdf. The 2001 rules planned word scales and false loyalty values in reports; the 2003–2008 reports show rounded numbers instead. -->

So plan with a margin, and read reports as you would read a messenger's account: they tell you what your people saw and believe, which is not always the whole truth.

## The game is deep and slow

The world is large, the rules are many, and a game runs for years of game time, up to about a decade of simulated time.
The designers said the game suits a veteran player willing to get deeply involved, more than a casual one.

The rewards of that depth are details you won't find in most games: dungeons with several levels whose adventures are played out by the game within a single move, armies with sub-armies under their own tactics, and a magic system with millions of spell combinations, most of which nobody has discovered yet.
