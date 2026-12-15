---
title: "Rumors and Stories"
weight: 110
---

What rumors and stories are, where they come from, and how your characters hear them.

Rumors are the game's way of pointing you at adventure.
Most of them tell of a dungeon somewhere nearby, a monster living there and the treasure it guards.
Stories are older and longer: the legends, histories and secrets of the world, kept by people, buildings and the walls of dungeons.
This page explains how both work, how much of the original design was built, and what a player could actually do with them.
For the orders themselves, see [visit_taverns]({{< relref "/handbook/reference/orders/visit-taverns.md" >}}), [chat]({{< relref "/handbook/reference/orders/chat.md" >}}), [reveal_knowledge]({{< relref "/handbook/reference/orders/reveal-knowledge.md" >}}) and [visit_building]({{< relref "/handbook/reference/orders/visit-building.md" >}}).

<!-- source: mstd_rumor_and_story (Channing's VBA, newest copy Modules_2004_11_25_00); callers in msim_character_actions_information, msim_character_actions_diplomatic, msim_character_actions_criminal, mstd_deed, msim_dungeon_adventure (all 2004_11_25_00), morg_generate_game_data, morg_player_report_generate_all (2008_01_06_00) and morg_player_order_code (2008_02_04_00); tdta_rumor, trel_region_x_rumor, trel_character_x_rumor, tkey_story and related tables, tfix_rumor_significance_level and tfix_secrecy_level in myr_nm_2008.sqlite; design note mysproj/Program & Game Mechanics/Rumors.doc (German, 28 June 2003); extract of mysticora.com gamecomp.html, "Story/Rumor". -->

## Rumors and stories are different things

The game's website draws the line like this.
Stories are the legends, myths, folk tales and histories of the world.
They may recall true events, be pure invention, or mix the two, and they are told at length to entertain.
Rumors are shorter, more to the point and short-lived.
Stories belong to the culture of the world and are rarely created during play, whereas rumors were meant to be produced by a running game.
<!-- source: mysticora.com gamecomp.html, "Story/Rumor" -->

The engine keeps them apart too.
A rumor is a single short text with a place of origin, a significance and two flags: whether it is true, and whether it is public.
A story has a name, a full text and a rough outline, and can need a skill to understand.

## Rumors

### Significance

Every rumor has one of five significance levels, which say how far it matters.

| Level | Constant | Meaning |
|---|---|---|
| 1 | `$LOCAL` | of interest in one town or region |
| 2 | `$REGIONAL` | of interest in a region and its neighbours |
| 3 | `$NATIONAL` | of interest across a realm |
| 4 | `$GLOBAL` | of interest across the world |
| 5 | `$COSMIC` | of interest beyond this world |

<!-- source: tfix_rumor_significance_level; tfix_order_constant LOCAL=1 ... COSMIC=5 ("used for Visit-Taverns"); gci_RUMOR_SIGNIFICANCE_LEVEL_* in mstd_rumor_and_story. The meanings follow the spread rules in Rumors.doc. -->

When the engine makes a rumor about a deed, it sets the significance from the prestige of the people involved.
Below 10 the rumor is local, below 40 regional, below 160 national, below 500 global, and from 500 on cosmic.
<!-- source: Significance_Level_from_Prestige (cd_PRESTIGE_FOR_*_SIGNIFICANCE = 10, 40, 160, 500), called from mstd_deed Committed_Criminal_Deed with the sum of criminal's and target's prestige -->

### Public and private, true and false

A **public** rumor is widely known where it is told.
A **private** one is known only to certain people, and is about five times harder to pick up.
<!-- source: Filter_Rumors, cd_PROBABILITY_OF_LISTENING_NOT_PUBLIC_RUMOR = 0.2 -->

A rumor is also marked true or false.
Some ways of hearing a rumor let the teller say whether they believe it, and that opinion is the rumor's own true or false mark.
Do not rely on it for dungeon rumors.
The game master's tool that writes them marks every one true, yet each piece of information in it has a 15% chance of being a lie, with at least three true pieces in each rumor.
<!-- source: msim_character_actions_information Taverns_Tell_Rumor_Of_List and Chat_Tell_From_List fill the third template slot from tdta_rumor.db_true (texts 2642, 2646, 2647, 2652, 2788); morg_generate_game_data Generate_Dungeon_Rumor calls Create_Rumor_with_new_Text with b_is_true = True, while Generate_Dungeon_Rumor_Text uses cn_GENERATE_DUNGEON_RUMOR_FALSE_INFO_PROB = 0.15 and cn_GENERATE_DUNGEON_RUMOR_MINIMUM_TRUTHS = 3 -->

### Where rumors come from

Almost every rumor a player ever heard was placed by the game master before or during setup.
The 2008 game database holds 194 rumors, and all but one of them were created for the scenario.
83 of them describe a dungeon.
<!-- source: tdta_rumor in myr_nm_2008.sqlite: fi_creation_origin 1 (scenario) for 193 rows, 4 (course of game) for 1; 83 rows with fi_refer_to_dungeon > 0 -->

Dungeon rumors come from a game master's tool.
It writes a rumor from the dungeon's real contents, choosing at random whether to mention the monsters, the treasure, how well hidden the entrance is, whether a key is needed, the kind of building, the region, the terrain and the way there.
It then places the rumor, as a regional one, in every settled region within a chosen distance of the dungeon.
<!-- source: morg_generate_game_data Generate_Dungeon_Rumor and Generate_Dungeon_Rumor_Text, cn_GENERATE_DUNGEON_RUMOR_*_INFO_PROB; the region query excludes tkey_region.db_wilderness regions; called only from the form fmnu_generate_dungeon_rumor -->

The engine also creates rumors during play, in two situations:

- **Crimes.**
  After an [assassination]({{< relref "/handbook/reference/orders/assassinate.md" >}}), [kidnapping]({{< relref "/handbook/reference/orders/kidnap.md" >}}), [spying]({{< relref "/handbook/reference/orders/spy.md" >}}) or [theft]({{< relref "/handbook/reference/orders/steal.md" >}}), successful or not, a true public rumor may start where the criminal is.
  Its significance comes from the prestige of criminal and victim, and the chance grows with the significance and the size of the crime: the difficulty of the assassination, or the wealth stolen.
- **Failed diplomacy.**
  When a character badly fails to [bribe]({{< relref "/handbook/reference/orders/bribe.md" >}}), [befriend]({{< relref "/handbook/reference/orders/befriend.md" >}}), [convince]({{< relref "/handbook/reference/orders/convince.md" >}}), [dismiss]({{< relref "/handbook/reference/orders/dismiss.md" >}}), [hire]({{< relref "/handbook/reference/orders/hire.md" >}}), [seduce]({{< relref "/handbook/reference/orders/seduce.md" >}}) or [threaten]({{< relref "/handbook/reference/orders/threaten.md" >}}) someone, the offended character may decide to spread word of it.
  That makes a true, public, local rumor about the incident.

<!-- source: mstd_deed Committed_Criminal_Deed (rumor chance = 0.4 x d_rumor_probability_factor x significance level), called from msim_character_actions_criminal Assassinate (factor 0.4 x test level), Kidnap, Spy, Steal (factor cd_STEAL_RUMOR_PROBABILITY x wealth / 100); msim_character_actions_diplomatic Failure_In_Social_Interaction, called from Bribe, Befriend, Convince, Dismiss, Hire, Seduce, Threaten -->
<!-- conflict: Committed_Criminal_Deed picks its text from the two assassination texts (1917, 1918: "<#1> was allegedly killed ...") for all four crimes; the kidnapping, spying and stealing texts 1919-1924 are never used. Escape, capture and rescue also call it but fall into "Case Else", which logs a warning and creates neither rumor nor deed. -->

As far as the code shows, these rumors were stored but never heard.
A new rumor is not placed in any region and is not known by any character, and only the spreading step described next would have carried it anywhere.
The one rumor created during play in the 2008 database is indeed in no region and known by nobody.
<!-- source: Create_Rumor writes only tdta_rumor; it adds no row to trel_region_x_rumor or trel_character_x_rumor. In myr_nm_2008.sqlite, rumor 82 (fi_creation_origin 4, day 30, an assassination text) has no rows in either table. -->

### How rumors spread and age

The design gave each significance level a lifetime and a set of chances to spread from region to region each day.
The code has these rules, but they never ran: nothing in the engine calls the daily spreading routine, and the routine that would delete expired rumors is empty.
<!-- source: mstd_rumor_and_story Rumor_End_Of_Day is not called from msim_day_end (2008) or any other module in any snapshot; Delete_Expired_Rumors and Spread_Cosmic_Rumor have empty bodies; Handle_Rumor is unfinished. The spreading routines also read columns that do not exist (fi_origin_habitation, id_region, fi_rumor on tdta_rumor) and loop over an empty list in Spread_National_Rumor and Spread_Global_Rumor, so they could not have worked as written. -->

So in the games as played:

- a rumor stays in exactly the regions the game master put it in;
- it never spreads and never expires;
- a rumor's place is a region, so every town in that region shares the same rumors.

All 371 placements of rumors in regions in the 2008 database carry arrival day 0, which fits this: they were all made at the start and none came later.
<!-- source: trel_region_x_rumor in myr_nm_2008.sqlite, all dl_arrival_date = 0: 35 local rumors in 37 placements, 117 regional in 312, 2 national in 22; 40 rumors are in no region -->

For the record, the lifetimes in the code are 30 days for a local rumor, 90 for regional, 180 for national, 360 for global and 900 for cosmic.
The spreading chances are covered in [the design and the engine](#the-design-and-the-engine) below.
<!-- source: cl_RUMOR_*_SIGNIFICANCE_DURATION in mstd_rumor_and_story -->

### How your characters hear rumors

There are three ways to hear a rumor.

**In the setup report.**
The report you get at the start of the game describes the area your position starts in.
It ends with up to about eight rumors taken from the regions within your area of knowledge, each public rumor there having a one in five chance of being picked.
These rumors are not added to your characters' knowledge.
<!-- source: morg_player_report_generate_all Generate_Setup_Location_Knowledge_Report_Rumors: ci_GENERATE_SETUP_LOCATION_KNOWLEDGE_RUMORS_MAX = 8 with 25% variation, cs_GENERATE_SETUP_LOCATION_KNOWLEDGE_RUMOR_PROB = 0.2, public rumors that arrived in the last 90 days or on day 0; intro text 394, "One has heard of the following rumors lately:" -->

**In the taverns.**
[visit_taverns]({{< relref "/handbook/reference/orders/visit-taverns.md" >}}) is the order for rumor hunting.
Its last parameter, the rumor significance, is the widest significance you want reported: `$REGIONAL` means local and regional rumors, `$COSMIC` means all of them.
If you give it, your characters spend 40% of their tavern time listening.
The chance of hearing each rumor of the region is the best [spying]({{< relref "/handbook/reference/skills.md#spying" >}}) or [adventuring]({{< relref "/handbook/reference/skills.md#adventuring" >}}) skill among the visitors, times the days spent listening, times how well they understand the locals' language, divided by 6.
For example, a visitor with skill 3 who stays 5 days listens for 2, and hears every public rumor the region holds.
Private rumors are five times harder.
Every rumor heard is reported, even if the visit's time runs out first, and everyone in the visiting group learns it.
<!-- source: msim_character_actions_information Visit_Taverns (cd_PERCENT_OF_TIME_USED_FOR_LISTENING_FOR_RUMORS = 0.4), Get_Regional_Rumors, Filter_Rumors (cd_SKILL_LEVEL_NEEDED_TO_GET_ALL_RUMORS_ON_ONE_DAY = 6, rumors with significance <= the parameter); Taverns_Main_Event_Handling keeps telling rumors after time runs out; Taverns_Tell_Rumor_Of_List calls Character_Knows_Rumor for every visitor -->

**In conversation.**
[chat]({{< relref "/handbook/reference/orders/chat.md" >}}) with character #0, a generic local, draws on the same regional rumors as the taverns, up to regional significance.
The chance uses the whole time spent chatting, and falls the more the locals dislike your character.
Chatting with a particular character instead draws on the rumors that character knows and is willing to share.
A stranger shares only rumors he keeps at the lowest secrecy level; a character of your own position shares more.
After each rumor, your character keeps it only if he passes an intelligence test.
Characters met in the taverns are chatted with in the same way.
<!-- source: msim_character_actions_information Chat_Get_Rumors_From_Character (ci_SMALL_TALK_RUMOR_SIGNIFICANCE = regional, cosmic for the controller; secrecy <= ci_RUMOR_DEFAULT_TELLING_SECRECY_LEVEL = 0 for strangers, <= 2 for the controller; Filter_Rumors divides by cd_SKILL_LEVEL_NEEDED_TO_GET_ALL_RUMORS = 3 when asking a character, with no time factor), Chat_Tell_From_List (Unopposed_Skill_Test_Prob(intelligence, cd_DIFFICULTY_TO_LEARN_STORY_OR_RUMOR = 1)), Taverns_Meet_Other_Character calls Chat -->
<!-- conflict: Chat_Get_Rumors_From_Character subtracts the speaker's tight-lipped trait from the dislike level, which makes a tight-lipped speaker more willing to talk; the constant's comment says it should raise the dislike. -->

{{< callout type="warning" >}}
The order reference says the rumor significance of `visit_taverns` defaults to `$LOCAL`.
In the engine an empty parameter means 0, and then your characters listen for no rumors at all.
Always give the parameter when you want rumors.
{{< /callout >}}
<!-- source: morg_player_order_code myr_Visit_TAVerns (2008): Get_Optional_Parameters(..., i_index + 5, 0, vbLong); Visit_Taverns skips rumors when l_rumor_significance = 0; the $LOCAL default comes from the order parameter table and player_orders.rtf. visit_building also calls Visit_Taverns for taverns, without the parameter, so no rumors there either. -->

### What the report shows

A rumor heard in the taverns or in conversation appears in the report of that order, wrapped in a little scene: a bartender gossiping, a drunk babbling, a scrap of paper found on the floor.
Some of these scenes also name the rumor's significance and whether the teller thinks it true.
<!-- source: texts 2642-2654 (tavern) and 2787-2790 (chat), filled by Taverns_Tell_Rumor_Of_List and Chat_Tell_From_List -->

The rumors a character knows are also listed with the character, each with the secrecy level at which he keeps it.
Rumors kept at the two most secret levels are left out.
<!-- source: morg_player_report_generate_all, trel_character_x_rumor filtered on fi_secrecy_level < gci_SECRECY_LEVEL_TELLS_CONTROLLER_WITH_KEYWORD (3) and not forgotten; rumor text cut to the report field length -->

### Secrecy

Each character holds each rumor or story at one of five secrecy levels, which decide who he will tell it to.

| Level | Tells |
|---|---|
| 0 | anyone, without being asked |
| 1 | anyone who asks with the right keyword |
| 2 | his controller, without being asked |
| 3 | his controller, when asked with the right keyword |
| 4 | his controller, when asked with the right keyword and only if loyal enough |

A character who learns a public rumor or a story normally holds it at level 1, and a private rumor at level 3.
A tight-lipped character holds things a level or more tighter, and a loose-tongued one looser.
<!-- source: tfix_secrecy_level; Character_Knows_Rumor and Character_Knows_Story (standard level + tight-lipped trait - medium attribute, clamped to 0..4) -->

## Stories

A story has a name, a full text and a rough outline.
Some stories also need a skill to be understood.
Stories are kept in four places: by characters, by buildings, on the levels of dungeons, and on items.
<!-- source: tkey_story, trel_character_x_story, trel_building_x_story, trel_dungeon_level_x_story, trel_item_x_story, trel_story_skill_needed. The 2008 database has 314 stories. No code in the newest modules reads trel_item_x_story, so stories on items were never told. -->

### Understanding a story

Whether a character understands a story depends on the language it is told in.
A character with the karmic sign of wisdom gets a bonus.
If his understanding is good enough he gets the full text, if it is fair he gets only the rough outline, and otherwise nothing.
If the story needs a skill, a character below the required level gets at most the outline, and one below half of it gets nothing.
<!-- source: Understand_Story: Understand_Language_Level + 0.2 for the karmic sign of wisdom; full at >= 0.7, outline at >= 0.2; trel_story_skill_needed with cd_STORY_UNDERSTANDING_FACTOR_TO_MIN_SKILL_FOR_PARTIAL = 0.5 -->

### How your characters hear stories

- **In dungeons.**
  An adventuring group may find a story written or told on a dungeon level.
  The member who understands it best reads it to the report, and every member of the group learns it, holding it at the lowest secrecy level.
  See [explore a dungeon]({{< relref "/guide/how-to/explore-a-dungeon.md" >}}).
- **From a character.**
  [chat]({{< relref "/handbook/reference/orders/chat.md" >}}) with a particular character may draw out the stories he knows.
  A stranger tells only stories he keeps at level 0, or at level 1 if you name one of the story's keywords; how likely he is to talk at all depends on how much he dislikes your character.
  Your character keeps each story only if he passes the same intelligence test as for rumors.
- **From your own characters.**
  [reveal_knowledge]({{< relref "/handbook/reference/orders/reveal-knowledge.md" >}}) makes a character or building of your own position tell what it knows.
  Your own characters tell everything up to level 2 without keywords, and with keywords up to level 3, or up to level 4 if they pass a loyalty check.
  Ordering this urgently makes them more willing, at a cost in loyalty.
- **From buildings.**
  [visit_building]({{< relref "/handbook/reference/orders/visit-building.md" >}}) at a library, philosopher's school, university or oracle lets its inhabitants tell their stories.
  The building must be inhabited and in fair condition.
  Written stories can only be read if one of the visitors can read the language.

<!-- source: msim_dungeon_adventure Sub_Simulation_Party_Meets_Story (ci_DEFAULT_STORY_SECRECY_LEVEL = 0); mstd_rumor_and_story Get_Stories_From_Character (strangers: secrecy 0, or 1 with keyword; controller: 2, or 3/4 with keyword depending on Loyalty_Check; Sharp_Jump_Probability_Curve on dislike; urgency lowers dislike by 3), Get_Stories_From_Building (cd_MINIMUM_CONDITION_FOR_TARGET_BUILDINGS = 30%, db_inhabitated, written stories weighted by condition, capped at secrecy 4); msim_character_actions_information Chat, Reveal_Knowledge (target must belong to the same position), Building_Knowledge_Gain (ci_BUILDING_FLAG_KNOWLEDGE_GAIN; db_literate check for written stories). tfix_building_type.db_knowledge_gain is set for library, philosopher's school, university and oracle. -->

Stories heard through reveal_knowledge or a building visit are reported but not added to the listener's knowledge.
<!-- source: neither Reveal_Knowledge nor Building_Knowledge_Gain calls Character_Knows_Story -->

### Lies

A teller may lie: a character or building can hold a story falsely.
When your character hears a story from reveal_knowledge, he may notice the lie, using his adventuring or spying against the teller's oratory or persuasion.
He may also wrongly take a true story for a lie, about one time in fifty, less often if he is rational.
A false written story in a building is always recognised as false.
<!-- source: Reveal_Knowledge (Opposed_Skill_Test_Prob of adventuring/spying against leadership-oratory/persuasion; cd_POSSIBILITY_TO_THINK_THAT_TRUE_STORY_IS_WRONG = 0.02, modified by the rational trait); Building_Knowledge_Gain ("check for lying... trivial if written") -->

The stories a character knows are listed with him in the report, like his rumors, leaving out those kept at levels 3 and 4.
The same goes for the stories a building of yours holds.
<!-- source: morg_player_report_generate_all, trel_character_x_story and trel_building_x_story filtered on fi_secrecy_level < 3 -->

## The design and the engine

The design note on rumors, written in German in June 2003, describes a much livelier system than the one that ran.

```mermaid
flowchart LR
  GM[Game master places rumors] --> R[Rumors in regions]
  R --> T[visit_taverns]
  R --> C0["chat with #35;0"]
  R --> S[Setup report]
  P[Crimes and failed diplomacy] -.-> X[Stored, never heard]
  T --> K[Character knows rumor]
  C0 --> K
  K --> CH[chat with that character]
```

**Lifetimes.**
The note gives local rumors 15 days, regional 30, national 45, global 60 and cosmic 75.
The code has 30, 90, 180, 360 and 900 days, but never applies them.

**Spreading.**
The note and the code agree in outline but differ in the numbers:

| Significance | Design note | Code |
|---|---|---|
| Local | 10% from the town into its region, then no further | the same |
| Regional | 75% from the origin into the region, 10% from there to neighbouring regions | 75% from the origin to neighbouring regions, 10% onward from those |
| National | 100% into the region, 75% to neighbours in the same realm, 10% into another realm, no further | 90% within the realm, 20% into a neighbouring realm, 50% back into the home realm, 5% elsewhere |
| Global | 100% within a realm, 75% into another realm, 10% to another plane | 90% everywhere |
| Cosmic | 100% within and between realms, 75% to another plane | nothing written |

The note asks itself how spreading to another plane should work, and leaves the question open.
<!-- source: Rumors.doc "Eigenschaften von Gerüchten"; cd_SPREAD_* and cn_*_RUMOR_SPREAD_CHANCE_* in mstd_rumor_and_story -->

**Events that make rumors.**
The note wants rumors from marriages, fights and battles, warrants, finished or abandoned quests, births, finding an important item, inheriting a title, giving a great feast, alliances, natural disasters, and declarations of war and peace.
A battle's rumor would grow with its size, from local for about 12 fighters to global for 120,000 or more, weighted by the strength of those involved.
None of these was built.
The code makes rumors only from crimes and failed diplomacy, and those never reached a player.
<!-- source: Rumors.doc "Automatischer Funktionensaufruf"; no Create_Rumor call in Marry, Arrange_Festival, the combat, warrant, quest or alliance modules -->

**A weekly rumor.**
The note wants each player character to receive about one random rumor a week.
This was not built.
<!-- source: Rumors.doc "End_Of_Week" -->

**Player orders.**
The note proposes six orders:

- *Start_Rumor*, to put a rumor into the world;
- *Spread_Rumor*, to spread a known rumor to another region;
- *Interrogate_Character*, to ask, bribe or threaten a character into telling what he knows;
- *Inquire_Story*, to check whether a rumor or story is true;
- *Official_Announcement*, for a ruler or great hero to make a rumor without a skill test;
- *Listen_To_Gossip*, to spend time and money on the latest gossip.

Only Start_Rumor reached the code, and no order calls it: it is not in the 2008 order list, and its report texts are empty in the 2008 database.
It would have measured a "rumor spread power" from the actors' charisma or heraldry, prestige, race and home town, plus the money spent, against thresholds for each significance.
The other proposals live on, roughly, in chat, reveal_knowledge and visit_taverns.
<!-- source: Rumors.doc "Spielerbefehle"; mstd_rumor_and_story Start_Rumor and Rumor_Spread_Power_Character (2003-11-23), not called from any module; tfix_order has no rumor order; tkey_text 5686-5699 are empty in myr_nm_2008.sqlite -->
<!-- conflict: Rumor_Spread_Power_Character uses Minimum(prestige / 4, 0.25), which caps prestige's contribution instead of setting a floor; the constant is named cn_RUMOR_SPREAD_POWER_MINIMUM_PRESTIGE. Moot, since nothing calls it. -->

For a player, then, rumors were a fixed set of leads laid down at the start, mostly about dungeons, and the way to find them was to sit in the taverns with a good spy or adventurer and to say how far-reaching a rumor you wanted to hear.
