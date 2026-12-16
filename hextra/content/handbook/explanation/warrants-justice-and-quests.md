---
title: "Warrants, Justice and Quests"
linkTitle: "Justice and Quests"
weight: 120
---

How the law catches up with criminals, and how characters earn rewards for quests.

This page explains what happens after a crime: how warrants are put out, what they do to a character, how arrests and prisons work, and how much of the planned court system ever ran.
It then explains quests: where they come from, how to ask about them, and how rewards are claimed.
For the practical steps of a crime, see [commit a crime]({{< relref "/guide/how-to/commit-a-crime.md" >}}).
For the orders themselves, see the [order reference]({{< relref "/handbook/reference/orders/_index.md" >}}).

<!-- source: Channing's VBA, newest copies: mstd_warrant_and_justice and msim_quest (Modules_2004_11_25_00), msim_query_quest (Modules_2001_07_31_00, the predecessor of msim_quest), msim_justice (Modules_2003_05_03_00), mstd_deed and msim_character_actions_criminal (Modules_2004_11_25_00), msim_character_actions (Modules_2004_11_25_00: Forage, Odd_Jobs), msim_enter_habitation (Modules_2008_01_12_00), morg_download_setups (Modules_2008_01_06_00: Warrant_on_Character), morg_player_order_code (Modules_2008_02_04_00: myr_QUery_QUest, myr_CLaim_ReWard, myr_ARRest). Tables in myr_nm_2008.sqlite: trel_warrant, trel_warrant_x_offense_description, tfix_punishment, trel_realm_x_punishment, tfix_local_judge_type, tkey_habitation, tkey_deed, trel_standard_deed, trel_building_rewarding_deed, trel_character_rewarding_deed, trel_deed_reward, trel_deed_bring_item, tkey_text. There are no design notes for this subsystem. -->

## The life of a crime

The engine's justice system was planned as a full cycle: a crime is noticed, a warrant is put out, guards arrest the criminal, a judge passes sentence, and a bounty hunter collects the reward.
Only the first half of that cycle was ever switched on.

```mermaid
flowchart TD
    A[Crime is noticed] --> B[Warrant in that region]
    B --> C[Checked at town gates]
    C -->|recognised| D[Refused entry or arrested]
    D --> E[Prison in the ruler's residence]
    E --> F[escape, rescue or free]
    E -.->|planned, never run| G[Trial and sentence]
    B -.->|planned, never finished| H[Bounty paid out]
```

The dotted steps were written but never called by the turn, so they did not happen in the 2008 game.
The sections below explain each step.

### Kidnap or capture

[`kidnap`]({{< relref "/handbook/reference/orders/kidnap.md" >}}) and [`capture`]({{< relref "/handbook/reference/orders/capture.md" >}}) both carry off a character as a prisoner, and both can be done by a single character or by a group.
They differ in how they go about it.

A kidnapping is covert.
The kidnappers first have to sneak up on the victim, and if they are noticed on the way, the attempt is over.
If they reach the victim but fail to overpower them, the victim may attack them, unless too afraid to.

A capture is open.
The captors go up to the victim whether or not they were noticed, and the victim tries to run away.
If the victim can't get away, the captors fight to take them, and take them prisoner if they win.

| | `kidnap` | `capture` |
|---|---|---|
| Noticed on the way in | the attempt fails | the captors go ahead openly |
| Time for the deed itself | 30 minutes | 15 minutes |
| Chance of a rumor about it | 0.9 | 0.6 |
| Warrant if noticed | 1 major offence | 3 minor offences, standard bounty 3 |

The rumor chance is divided by the skill level used, if it is above 1.
After either, the prisoner joins the captors' group, or a new group is formed for them.
In early years the website told players that only a single character could kidnap; the 2008 order accepts a group.

<!-- source: Kidnap, Capture and Villain_Gets_Another_Person (msim_character_actions_criminal, Modules_2004_11_25_00): Villain_Sneak first, then "If (l_deed = gcl_STANDARD_DEED_CAPTURE) Or (b_success)"; on a failed check the kidnap victim attacks if Fear_Felt < cd_MAXIMUM_FEAR_FELT_TO_ATTACK, while the capture victim tries Villain_Runs_Away and otherwise Combat_Main; gcd_TIME_USED_TO_KIDNAP_SOMEONE = 30 min, gcd_TIME_USED_TO_CAPTURE_SOMEONE = 15 min; cd_KIDNAPPING_RUMOR_PROBABILITY = 0.9, cd_CAPTURE_RUMOR_PROBABILITY = 0.6, both divided by Maximum(skill level, 1); Captured_Character. myr_KIDNap and myr_CAPTure (morg_player_order_code, Modules_2008_02_04_00) accept a group or a character. -->
<!-- source: Kidnap (Modules_2004_11_25_00) has a debugging "Stop" dated 06.10.2001 ("inserted for debugging by Alexis at 06.10.2001"), which halts an interactive run, but myr_nm1_2004.sqlite shows kidnap ran in game 10 on days 38 and 42 (reports #2669 on 2001-10-01 and #2717 on 2001-10-06, statuses 5 and 6). -->
<!-- conflict: FAQ.txt (website, from 2001) says kidnap "can only be done by a single character"; the engine accepts groups. Followed the engine. -->

## Warrants

A **warrant** (a wanted poster in the game's reports) is held against one character in one region.
It records how many **minor offences** and **major offences** the character is wanted for, the **bounty** on their head, and a short description of each offence, such as "illegal foraging".
<!-- source: trel_warrant, trel_warrant_x_offense_description; Create_Warrant -->

Law is regional.
A character wanted in one region is not wanted in the next one, although warrants anywhere in the same realm make the character look more suspicious (see [what a warrant does](#what-a-warrant-does)).
Whenever the engine weighs a character's warrants, a minor offence counts as one third of a major one.
<!-- source: Warrant_Exists (per region), Warrant_Sum (gcd_MINOR_OFFENCE_FACTOR = 1/3, optionally per realm) -->

Only characters get warrants.
When a group commits a crime, every character in the group gets a warrant, and so does the group's leader if they are not a member of it.
Soldiers do not get warrants of their own.
<!-- source: Create_Warrant, "only characters get warrants" and the group-leader block -->

### Where warrants come from

Warrants are put out automatically.
A player cannot put one out: see [who may put out a warrant](#who-may-put-out-a-warrant).

| Cause | Minor | Major | Standard bounty |
|---|---|---|---|
| `assassinate`, when the assassin did not succeed and get away cleanly | 0 | 1 | 0 |
| `kidnap`, when the attempt was noticed | 0 | 1 | 0 |
| `capture`, when the attempt was noticed | 3 | 0 | 3 |
| `rescue`, when the attempt was noticed | 2 | 0 | 2 |
| `spy`, when the spy was seen and the spying did not fully succeed | 2 | 0 | 2 |
| `steal`, when the theft failed outright | 2 | 0 | 2 |
| `escape`, once the prisoner really tries to break out | 2 | 0 | 10 |
| Foraging from someone's fields, when the foragers are noticed | 2 | 0 | 10 |
| Fighting a town's guards at the gate | 3 | 0 | 3 |
| A serf brought into a new position whose main character is not privileged | about 2 | 0 | about 10 |

<!-- source: gcl_OFFENSES_MINOR_*, gcl_OFFENSES_MAJOR_*, gcn_BOUNTY_* in mstd_warrant_and_justice; b_create_warrant in Assassinate, Kidnap, Spy, Steal, Escape, Capture, Rescue and Villain_Gets_Another_Person (msim_character_actions_criminal); Forage_Create_Warrant (cd_FORAGE_CHANCE_FOR_WARRANT = 0.05); Enter_Habitation and the exit routines in msim_enter_habitation (warrant always when the fight at the gate is lost or drawn, with probability 0.25 when it is won); Warrant_on_Character in morg_download_setups (offences and bounty varied by +/-50%) -->

A thief who gets away unseen with the goods leaves no warrant, and nor does an assassin who kills and slips away.
A spy who is never seen leaves no warrant either.
Taking food from fields is a crime only if the foragers are noticed, and the chance of that falls with their stealth.
A serf who joins a new player's position has run away from serfdom in the eyes of the law, unless the position's main character is privileged, and starts the game wanted in their home region.
<!-- source: Steal ("since character escaped with items unseen, no warrant will be created"); Forage; Warrant_on_Character ("put warrant on character if a serf and main character is not a noble") -->

The warrant is put out in the region where the crime happened.
If that region's ruler is a player character, the ruler's report tells them about it.
The bounty is varied at random, by up to a quarter either way for a crime.
<!-- source: the "create warrant" blocks in msim_character_actions_criminal (Is_Player_Character(l_region_ruler), gcd_CREATE_WARRANT_STANDARD_BOUNTY_RV = 0.25) -->
<!-- note: Create_Warrant also rounds the bounty with Round(n, -Log10(n + 1)). VBA's Round rejects a negative number of digits, so for bounties above about 2 this would raise an error; the 2008 warrants are not rounded. Left out of the text until checked. -->

The two gravest crimes, assassination and kidnapping, carry the largest offence but a standard bounty of nothing.

The 2008 database holds 13 warrants, with bounties from 110 to about 9,831 shillings.
Only one of them (character 6, 110 shillings) has recorded offense descriptions—11 counts of illegal foraging at 10 shillings each.
The other 12 have no offense descriptions and carry bounties far above what any VBA `Create_Warrant` caller sets (escaped serfs at setup in `morg_download_setups` pass about 10 shillings, and every crime caller in `msim_character_actions_criminal`, `msim_character_actions` and `msim_enter_habitation` passes 0 to 10 shillings), so those 12 warrants came from outside the surviving `Create_Warrant` rules.
<!-- source: trel_warrant and trel_warrant_x_offense_description in myr_nm_2008.sqlite; Create_Warrant callers in morg_download_setups (Warrant_on_Character: gcn_BOUNTY_ESCAPE * l_minor_offenses / gcl_OFFENSES_MINOR_ESCAPE, variation 0.5), msim_character_actions_criminal (0–3 shillings), msim_character_actions (Forage_Create_Warrant: 10 shillings), and msim_enter_habitation (3 shillings). -->

### Who may put out a warrant

The [`create_warrant`]({{< relref "/handbook/reference/orders/create-warrant.md" >}}) order was meant to let the ruler of a region put out a warrant of their own.
In the code, only the character who rules the region may do it, never on themselves, and it takes about half an hour.
<!-- source: Create_Warrant, player-order branch (Owning_Character(region) = ruler, Is_Same_GObject(villain, ruler), cd_CREATE_WARRANT_STANDARD_TIME = 30 minutes) -->

When a ruler accuses someone, the engine also judges whether the accusation is false: the more innocent the accused looks next to the charge, and the more moral the region's people are, the likelier it is.
False accusations are kept in a separate tally, which is not carried into the accused's record of past convictions.
<!-- source: Is_Falsely_Accused (Opposed_Skill_Test_Prob of people's morality against criminal appearance divided by the weight of the charge), Decrease_Warrant -->

{{< callout type="warning" >}}
`create_warrant` has no routine in the 2008 engine, so a player could not use it.
Every warrant in the game came from the automatic causes above.
{{< /callout >}}
<!-- source: tfix_order (CWAR has an empty ds_basic_routine); morg_player_order_code (no myr_ function for CWAR) -->

### What a warrant does

A warrant matters mostly at the town gate.
Almost every habitation watches for known criminals: 1,235 of the 1,271 habitations in 2008 did.
<!-- source: tkey_habitation.db_watch_for_known_criminals -->

When a wanted character enters or leaves such a habitation, they try to hide who they are, by a stealth test against the town's watch.
If they fail, the guards turn them away or arrest them.
A habitation's ruler can exempt characters, groups or alliances from its laws, and an exempt character is not checked.
<!-- source: msim_enter_habitation, Guards_Watch_For (watch_for_known_criminals, Warrant_Exists, stealth against watch value, b_will_arrest) and Character_Exit_Habitation; trel_habitation_law_exemption (empty in 2008) -->

Warrants also make a character look like a criminal.
Towns that watch for potential criminals (1,202 of them in 2008) judge each visitor's **criminal appearance**, and every offence point of warrant in the same realm raises it by a tenth.
Appearance also rises with a criminal or lowly profession, a low social class, skill in stealing or assassination, a missing hand or other punishment marks, and low morality.
<!-- source: Criminal_Appearance in mstd_warrant_and_justice and its private copy in msim_enter_habitation (cd_CRIMINAL_APPEARANCE_WARRANTS_BONUS = 0.1, profession and class factors 0.7 to 1.45); tkey_habitation.db_watch_for_potential_criminals -->

A warrant does not by itself let anyone arrest the character, and does not affect anything outside its region's habitations.

### Infamy is separate

Warrants are the law's view of a crime.
Fame is the world's view, and the engine records it separately as a **deed**.
After an assassination, kidnapping, spying or theft, successful or not, the criminal's character is marked with the matching standard deed, and a rumour about it may spread.
<!-- source: Committed_Criminal_Deed in mstd_deed; the deed is recorded whatever the outcome, because b_crime_successfully_executed is not used in the routine -->

| Standard deed | Prestige | Alignment change |
|---|---|---|
| assassination | -3 | -0.2 |
| kidnapping | -2 | -0.1 |
| spying | -1 | -0.01 |
| theft | -2 | -0.025 |

<!-- source: tkey_deed rows 11-14 (db_prototype = 1); gcl_STANDARD_DEED_* in mstd_character_constants -->

The engine also has standard deeds for escape (no change), rescue (+1 prestige) and capture (-1 prestige), but the code that records criminal deeds does not handle them, so they are never recorded.
When the criminal and the victim together are famous enough for the deed to matter beyond the local area, the code was meant to create a unique deed with a bigger penalty, but that part was never written and nothing is recorded at all.
<!-- source: Committed_Criminal_Deed (Case Else for ESCAPE/RESCUE/CAPTURE; "# TO DO: create unique deed" for significance >= regional); tkey_deed rows 15-17 -->
In the 2001 snapshots, `Give_Prestige` and `Give_Prestige_To_Group` (`mstd_character_actions`) added prestige directly to `cf_prestige`, but both routines were removed after November 2001.
In the surviving 2004–2008 engine, nothing writes `cf_prestige`, so recording a deed never changes a character's prestige; `dn_prestige_gained` on `tkey_deed` is read only when `Query_Quest` describes a quest's reward, and `dl_prestige_gained` on `tkey_title` is read only when sorting a leader's titles in combat.
<!-- source: git log -G 'cf_prestige *= *[^=]' in mysticora (Give_Prestige and Give_Prestige_To_Group present in Modules_2001_07_31_00 and Modules_2001_11_09_00, removed later); mstd_deed (Committed_Deed does not update cf_prestige); msim_quest (Query_Quest reads tkey_deed.dn_prestige_gained); msim_combat (sorts tkey_title by dl_power_gained + dl_prestige_gained). -->

## Arrest and prison

A character can be arrested in two ways.

- **By another character**, with the [`arrest`]({{< relref "/handbook/reference/orders/arrest.md" >}}) order.
  The arresting character or group must belong to the position that controls the estate or habitation where the target is.
  No warrant is needed.
  The target may give up, run away or try to bribe the arresters, depending on how reckless they are.
- **By guards or victims who catch a criminal in the act.**
  Depending on how they feel about the criminal, they let a friend go, accept a bribe, take a criminal who gives up, arrest them, or fight.

<!-- source: Arrest and Villain_Is_Caught in msim_character_actions_criminal (Belongs_to_Same_Game_Position, maniacal trait test, Bribery_Attempt, dislike levels, Fear_Felt) -->

A prisoner is taken to the **ruler's residence** of the estate or habitation, which serves as its prison.
If the place has no ruler's residence, the prisoner is kept in the arresting group instead.
<!-- source: Arrest (fi_ruler_residence of tkey_estate or tkey_habitation, else Captured_Character into gob_main) -->

There are three ways out of prison: the prisoner can [`escape`]({{< relref "/handbook/reference/orders/escape.md" >}}), friends can [`rescue`]({{< relref "/handbook/reference/orders/rescue.md" >}}) them, or the captor can [`free`]({{< relref "/handbook/reference/orders/free.md" >}}) them.
A captor can also [`strip_prisoner`]({{< relref "/handbook/reference/orders/strip-prisoner.md" >}}) to take what the prisoner carries.
Trying to escape is itself a crime and earns a warrant.

## Trials and sentences

{{< callout type="warning" >}}
Everything in this section was written but never switched on.
The routine that runs it, `Execute_Justice`, is not called from anywhere else in the code, and none of its orders are in the order list.
In the 2008 game, nobody was tried, sentenced or punished by a court.
{{< /callout >}}
<!-- source: Execute_Justice is referenced only inside mstd_warrant_and_justice in the newest copies of all 111 modules; tfix_order has no order for Watch_Patrol, Appoint_Judge, Lay_Down_Judgement, Personal_Judge, Query_Warrant or Claim_Bounty. msim_justice ("routines for the automatic justice system", 2001) holds only its header in every copy. -->

The design is still worth knowing, because the data for it is in the game and some of it shows up in reports.

### Town laws and watch patrols

Each habitation has a set of laws: what its guards watch for, and whether carrying weapons is banned.
The guards can watch for the diseased, monsters, potential criminals, the heavily armed, heathens, foreigners, one unwanted race, and known criminals.
<!-- source: tkey_habitation db_watch_for_* and db_ban_wearing_weapons, fi_unwanted_race -->

The gate checks for these laws ran as part of entering and leaving a habitation.
The planned **watch patrol** was to sweep the town every day as well, check every character and soldier unit in the streets and public buildings against the laws, put out a warrant for each breach, and arrest the offenders.
Each breach of these laws counts as one minor offence with a bounty of 10 shillings.
<!-- source: Watch_Patrol, Check_Character, Check_Soldiers, Watch_Patrol_Arrest; gcl_OFFENSES_MINOR_CARRY_DISEASE etc. = 1, gcn_BOUNTY_* = 10 -->

### Judges and courts

Each habitation has a **judge type**: merciful, balanced or harsh.
In 2008, 1,202 habitations had a balanced judge, 51 a harsh one and 18 a merciful one.
The judge type does appear in the game: it is reported when a character examines or spies on a habitation, and a harsh judge cuts the morale bonus of a habitation's buildings.
<!-- source: tfix_local_judge_type, tkey_habitation.fi_local_judge_type; msim_character_actions_criminal (cl_TEXT_HABITATIONS_JUDGE_TYPE1), msim_character_actions_examine (harshness of law = judge type x number of laws), msim_character_actions_information (cd_MODIFIER_BONUS_IF_HARSH_JUDGE = 0.6) -->

The ruler, or the holder of the town's legal charter, was to choose the judge type and decide whether the town's court or the ruler personally judged minor and major cases.
A minor case is a prisoner wanted for at most two minor offences and no major one; anything more is a major case.
Each day, each prisoner in the town's prison had a one-in-three chance of coming to trial.
<!-- source: Appoint_Judge, Lay_Down_Judgement, Is_Legal_Charter, Auto_Judge (cd_AUTO_JUDGE_MAXIMUM_MINOR_OFFENSES_JUDGED_AS_MINOR = 2, cd_AUTO_JUDGE_CHANCE_TO_BE_JUDGED = 0.33) -->

### Finding a sentence

The court works out how severe a sentence the case deserves, then picks the punishment allowed in the realm whose severity is closest.

The severity starts from the offences, with each major offence counting fully and the minor ones counting much less.
It is then raised or lowered by:

- how much the town dislikes the prisoner;
- the prisoner's social class, from half for the privileged to nearly double for the bonded;
- past convictions;
- how criminal the prisoner looks;
- the judge: a harsh judge doubles the severity and a merciful one halves it;
- the prisoner's prestige, which can only make things worse.

<!-- source: Find_Punishment (n_severity = major + sqrt(minor)/3; 1.3^dislike; class factors 0.5 to 1.75; previous offences; Criminal_Appearance; judge factors 0.5/1/2; prestige factor at least 1) -->

A punishment that cannot apply is skipped: a fine or confiscation for a prisoner with nothing, a second exile, or an ailment the prisoner already has.
If nothing fits, the prisoner is acquitted.

The realms have their own lists of punishments.
The Holy Akhian Empire, the Kingdom of Anblia and the Northlands each allow 25 of them, and only the Northlands allow castration.
Other realms have no list.
<!-- source: trel_realm_x_punishment (realms 1-3; punishment 26 only for realm 3; dn_severity_factor 1.0 throughout) -->

| Punishment | Severity | Effect |
|---|---|---|
| warning | 0.2 | none |
| public humiliation | 0.6 | none |
| light fine | 0.7 | about 5 shillings |
| brand mark | 0.9 | the brand mark ailment |
| light flogging | 1.0 | small loss of health and freshness |
| medium fine | 1.1 | about 50 shillings |
| flogging | 1.3 | loss of health and freshness |
| severe fine | 1.5 | about 500 shillings |
| severing of the left hand | 1.8 | missing left hand |
| severing of the right hand | 2.0 | missing right hand |
| severe flogging | 2.1 | heavy losses, 5% chance of death |
| castration | 2.3 | the matching ailment |
| exile | 2.5 | thrown out of the town and banished from the region |
| confiscation of all property | 3.0 | everything goes to the ruler |
| slave labor | 3.5 | enslavement |
| confiscation and exile | 4.0 | both, in name |
| severing of both hands | 4.5 | missing both hands |
| severing of both feet | 4.6 | missing both feet |
| ordeal of fate | 4.9 | 50% chance of death |
| ordeal of combat | 5.0 | 75% chance of death, less with personal combat skill |
| ordeal of divine intervention | 5.2 | 90% chance of death, less with praying skill |
| fatal flogging | 5.5 | 90% chance of death |
| hanging, beheading | 6.0 | death |
| stoning, quartering | 6.1 | death |

<!-- source: tfix_punishment (dn_severity, fi_ailment, dn_*_loss, dn_death_probability, fi_ordeal_skill, db_banish, db_confiscate_all_property, dn_fine with dn_fine_random_variation 3.0, db_enslavement); Execute_Verdict (minimum fine 5 shillings; a fine the prisoner cannot pay is taken in goods); ailment names from tfix_ailment, skill names from tfix_skill -->
<!-- conflict: tfix_punishment row 16 "confiscation and exile" sets neither db_banish nor db_confiscate_all_property, so in the data it has no effect. Execute_Verdict never reads db_enslavement. -->

### Bounties

The bounty on a warrant was meant to be paid to whoever brought the wanted character to the ruler's residence as a prisoner.
Characters could also have asked at a public building to read the wanted posters for the region.
Neither was finished: the code that pays a bounty stops after looking the warrant up, and neither has an order.
So a bounty in Mysticora was only ever a number on a poster.
<!-- source: Claim_Bounty (ends after opening rs_warrant; the payout is commented out), Query_Warrant; tfix_order has no such orders -->

## Quests

A **quest** is a deed that waits in the game for a character to fulfil it, with a reward from the person or building that wants it done.
The website described deeds as "a major source of fame", and said some "may be prerecorded in the game waiting for a character to come along and fulfill them, thus representing a sort of quest".
<!-- source: mysticora.com gamecomp.html, "Deed" -->

### Where quests come from

Quests are set up by the game master as part of the game world, not generated by the engine.
Each quest is a deed with a text that describes the task, held by one or more **quest givers**: a character or a building.
<!-- source: tkey_deed (fi_quest_text), trel_character_rewarding_deed, trel_building_rewarding_deed; no VBA routine creates deeds (Create_Deed is an empty stub in mstd_deed) -->

A quest can ask for any mix of three things:

- a particular character, brought alive or dead;
- any member of a particular race, alive or dead;
- certain items in certain amounts.

Its reward can be any mix of items (usually money), a title, and prestige.
<!-- source: tkey_deed (fi_bring_character, fi_bring_race_member, db_character_alive, fi_title_gained, dn_prestige_gained), trel_deed_bring_item, trel_deed_reward -->

The 2008 game held 157 deeds.
Of these, 124 quest offers were held by characters and 22 by buildings, and 172 reward entries paid out items.
Most quests ask for items: a merchant who wants a load of skulls from a haunted place, for example, and pays a fixed sum for each.
<!-- source: row counts of tkey_deed, trel_character_rewarding_deed, trel_building_rewarding_deed, trel_deed_reward and trel_deed_bring_item; quest text 18632 in tkey_text -->

Some quests can be done once only, by whoever does them first.
Others are standing offers that can be done again and again.
<!-- source: tkey_deed.db_prototype (standard deeds counted per character in trel_standard_deed) versus unique deeds (fi_character set once done); Committed_Deed -->

### Asking about quests

A character or group asks a quest giver what they want with [`query_quest`]({{< relref "/handbook/reference/orders/query-quest.md" >}}).

- The asker must be in the same place as the quest giver: in the same area, or inside the building that is being asked.
- A character who is a member of a group cannot ask alone; the group must ask.
- Nobody can ask from inside a dungeon.
- When asking a character, both must be on the same side of the spirit world.

<!-- source: Query_Quest (GOB_ENQUIRING_IS_IN_GROUP, INSIDE_BUILDING, INSIDE_DUNGEON, WRONG_LOCATION, DIFFERENT_SPACES) -->

The report then gives each quest's text, who or what must be brought, the reward, any title, and whether the deed will raise or lower the doer's prestige.
If the quest giver has nothing to offer, the report says so, sometimes with a joke about a cat stuck up a tree.
<!-- source: Query_Quest (cl_TEXT_QUERY_QUEST_* texts 8800-8859) -->

The optional quest number does not pick out one quest in the code.
Without it, the report lists all of the giver's quests, including ones already done.
With it, the report lists all of the giver's quests that nobody has done yet.
<!-- source: Query_Quest (the l_deed branch selects tkey_deed.fi_character = 0 for the target, not id_deed = l_deed); FAQ.txt says the parameter "will probably almost never be used" -->
<!-- source: Query_Quest (2004) has a debugging "Stop" statement dated 14.07.2002 ("needs to be watched closely for a while"), which halts an interactive run, but myr_nm1_2004.sqlite shows query_quest ran to completion in game 10 on days 64, 66 and 73 (reports #3460 on 2002-06-23, #3755, and #4130 on 2003-05-11, all status 7), including ten months after the Stop was added. -->

### Claiming a reward

When the task is done, the character or group goes to the quest giver with [`claim_reward`]({{< relref "/handbook/reference/orders/claim-reward.md" >}}).
If the giver offers only one quest, the deed can be left out; otherwise it must be named.

The quest giver will not deal with everyone.

- A group must contain at least one character: a band of soldiers alone is sent away.
- A group of more than five is sent away as an army.
- A quest giver who is a character must be fit enough to talk.
- A unique quest that someone has already done cannot be claimed again.

<!-- source: Claim_Reward (cl_TEXT_CLAIM_REWARD_SOLDIER_GROUP, GROUP_TO_BIG with cl_CLAIM_REWARD_MAX_GROUP_SIZE * cd_CLAIM_REWARD_MAX_GROUP_SIZE_VARIATION = 25 * 0.2 = 5, REWARDING_MINIMUM_ABLENESS 0.05, DEED_WAS_DONE) -->
<!-- conflict: the limit of five looks like a mistake for "25, give or take a fifth", but the code compares the group's size with 25 x 0.2. The page follows the code. -->

Then the giver checks what was brought.

- A character to be delivered must be travelling in the claiming group, so a lone character cannot deliver anyone.
  If the quest wants them alive and they are dead, the claim fails.
- A member of a race is named with the `<character to deliver>` parameter.
- The claimer must carry the items the quest asks for.

<!-- source: Claim_Reward (fi_bring_character must be in gob_claiming's group; db_character_alive; fi_bring_race_member with l_race_character; trel_deed_bring_item against the claimer's possessions) -->

If anything is missing, there is no reward.
If everything is there, the giver hands over the reward items from their own possessions.
If the giver does not own the whole reward, they refuse to pay unless the claim said to take an incomplete reward (`$YES` as the last parameter), in which case the claimer takes what there is.
A title in the reward goes to the claiming character, or to the group's leader.
<!-- source: Claim_Reward (REWARD_INCOMPLETE_NOT_TAKEN, REWARD_INCOMPLETE_TAKEN, NO_REWARD_TAKEN, TITLE_GIVEN_TO_GROUP_LEADER) -->

A delivered character is handed over to a quest-giving building, or set free, if the quest says so.
<!-- source: Claim_Reward (db_take_character_brought relocates into the building; handing over to a character is "# TO DO"; db_free_character calls Free) -->

Several parts of `claim_reward` do not work as its description promises.

- The items the quest asks for are checked but never handed over: the claimer keeps them.
- The deed is never recorded against the claimer, so a unique quest stays open and can be claimed again for as long as the giver can pay.
- Prestige is promised by `query_quest` but not given.
  An earlier version of the code from 2001 did give it.

<!-- source: Claim_Reward 2004 (no Take_Away/Give for trel_deed_bring_item; "Select Case gob_claiming.type = gci_CHARACTER" compares a Boolean with gci_CHARACTER = 6 and gci_GROUP = 12, so neither Committed_Deed nor Committed_Deed_Group runs); msim_query_quest 2001 Claim_Reward (Give_Prestige_To_Group / Give_Prestige on dn_prestige_gained) -->

### What a deed gives

When a deed is recorded, as for the criminal deeds above, it can give the character divine grace from a faith, a title, and a note to the game master to act on.
A unique deed belongs to the first character who does it, and a standing one counts how many times each character has done it.
Deeds can also be the condition for a title, membership of an alliance, or the next stage of a mutation; see [characters]({{< relref "characters.md" >}}).
<!-- source: Committed_Deed in mstd_deed (Give_Divine_Grace, Entitle_Character, New_Gamemaster_Task; alignment change is "## TO DO"); gamecomp.html "Deed" -->

## The tables behind it

| Table | What it holds |
|---|---|
| `trel_warrant` | One warrant per character and region: offences, bounty, false accusations and past convictions |
| `trel_warrant_x_offense_description` | The description of each offence on a warrant |
| `tkey_habitation` | Each town's laws, judge type, courts and ruler's residence |
| `trel_habitation_law_exemption` | Characters, groups and alliances exempt from a town's laws |
| `tfix_local_judge_type` | The judge types: none, merciful, balanced, harsh |
| `tfix_punishment` | The 27 punishments and their effects |
| `trel_realm_x_punishment` | Which punishments each realm allows |
| `trel_character_banishment` | Who is banished from which region |
| `tkey_deed` | Every deed and quest: what it asks for and what it gives |
| `trel_standard_deed` | How often each character has done each standing deed |
| `trel_character_rewarding_deed`, `trel_building_rewarding_deed` | Who offers which quest, and what they do with a delivered character |
| `trel_deed_bring_item` | The items a quest asks for |
| `trel_deed_reward` | The items a quest pays |
