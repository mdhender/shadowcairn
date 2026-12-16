---
title: "Economy"
weight: 80
---

The economic subgame: habitations, estates, markets and population.

This page explains how the economy of Mysticora works, why it was built that way, and how much of it a player could actually touch.
For the orders themselves, see the [order reference]({{< relref "/handbook/reference/orders/_index.md" >}}).
For the practical steps, see [trade at market]({{< relref "/guide/how-to/trade-at-market.md" >}}) and [hire and train]({{< relref "/guide/how-to/hire-and-train.md" >}}).

<!-- source: msim_economy (Channing's VBA, newest copy Modules_2004_11_25_00; no later copy exists in the archive, so this is taken as the live version), msim_day_end (2004 and 2008 copies), tfix_* and tkey_* tables in myr_nm_2008.sqlite, extract/web2001/popul.txt, extract/de/popul.txt (2006), extract/web/gamecomp.txt. The economy has not yet been ported to Go (porting-burndown.md slice 5.6 is open), so the VBA is the best evidence of what the engine did. -->

## A world that runs without you

Most of the economy is not played by anyone.
Every town and every estate in the world produces, eats, pays taxes and trades on its own, whether or not a player is near.
The game's website says it plainly: production, consumption and the collection of taxes always happen automatically, and you never need to order a town or an estate to do them.
<!-- source: extract/de/popul.txt section 3, "Wichtiger Hinweis" -->

This is a deliberate choice.
The designers wanted the world to feel alive, with prices that rise in a famine and fall after a good harvest, but they also wanted the game to stay playable.
Their early notes limit the simulation to what is "necessary and interesting for an average player": a game was expected to last at most about ten simulated years, so slow changes such as population growth and migration were left out on purpose.
<!-- source: extract/rules/"Economic Player Rules.txt", opening restrictions a) to c) -->

So for most players the economy is the background against which their characters live.
It sets the price of the food they buy, the wages they can earn, and the people they can hire.

## Population is the motor

The website calls population "the basic economic motor of the game".
It produces goods, turns some goods into others, and consumes them.
It is also the pool from which troops and characters are recruited.
<!-- source: extract/web/gamecomp.txt, "Population" -->

There are two kinds of settled population:

- **Urban population** lives in a **habitation**, which is a town or city of at least about 500 inhabitants.
  Habitations are the centres of trade, craft and learning.
- **Peasant population** lives on an **estate**, which is a stretch of countryside with its villages and hamlets, ruled from a manor, castle or monastery.

Each habitation holds one or more **population groups**.
Each group has its own people, race and faith, so a town with two groups usually has two quarters.
An estate always has exactly one group, to keep things simple.
<!-- source: extract/web2001/popul.txt sections 1.2 and 2.2; tkey_urban_pop_group and tkey_rural_pop_group in myr_nm_2008.sqlite (1,270 urban groups in 1,271 habitations, 17,507 rural groups in 17,507 estates) -->

The numbers show where the people are.
The 2008 game world had about 1,300 habitations and about 17,500 estates.
Most of the world's people are peasants, and most of its food comes from them.

### Professions and classes

A town's population is split into professions, and each profession works and spends differently.
The engine knows ten profession categories: arcanist or scholar, cleric, craftsman, criminal, fighter, laborer, laborer in bondage, merchant or seafarer, noble, and official.
Each has its own productivity, its own share of the population, and its own appetite for arms, food, manufactured goods, raw materials and luxuries.
<!-- source: tfix_profession_category (dn_frequency, dn_productivity, dn_*_consumption) -->

For example, craftsmen are the most productive group, nobles eat about half as much again as a laborer and buy far more luxuries than anyone, and criminals produce nothing at all.
<!-- conflict: popul.txt says nobles have "no effect on production"; tfix_profession_category gives nobles a productivity of 1.0, the same as fighters and officials. The page avoids the claim. -->
<!-- conflict: popul.txt lists five supply categories but gives estates "4 percentages"/four categories in places; the code uses five for both. The page follows the code. -->
Laborers are the largest group, nearly half of a typical town.

Peasants are split by social class instead: bonded, common, middle, priestly and privileged.
In a typical estate seven in ten people are bonded peasants and about a quarter are free commoners.
<!-- source: tfix_social_class.dn_standard_rural_frequency -->

The same split decides who you can recruit.
When a character tries to [hire]({{< relref "/handbook/reference/orders/hire.md" >}}) someone of a given class in a habitation, the chance of finding one depends on how many people of the matching profession live there.
A town full of merchants is a good place to find a merchant, and a poor place to find a warrior.
<!-- source: msim_character_actions_diplomatic, Hire_NPC_Probability (uses trel_urban_pop_subgroup and the profession category of the class) -->
The website adds that heroes, meaning hireable characters, are found only in habitations, never among the peasants.
<!-- source: extract/web2001/popul.txt section 1 and the note after the rural population table; confirmed by msim_character_actions_diplomatic Hire_Generate_NPC (VBA, Modules_2004_11_25_00), which creates a new character only when the hirer is in a habitation large enough (cl_MINIMUM_NUMBER_INHABITANTS_FOR_HIRING_NPCS) and draws on its urban population groups. -->

## Goods

Everything material in the game is an item.
Goods are simply items handled in bulk, such as 112 food or 3 iron, as opposed to a single sword or a magic ring.
<!-- source: extract/web/gamecomp.txt, "Item/Good" -->

For the economy, each good belongs to one or more of five supply categories: **arms**, **food**, **manufactured goods**, **raw materials** and **luxury goods**.
A horse, for instance, counts as both food and a manufactured good, and wine counts as both food and a luxury.
The 2008 database lists 48 goods in these categories.
[Items]({{< relref "/handbook/reference/items.md" >}}) lists every item, with its price and weight.
<!-- source: tkey_item, db_arms_good / db_food_good / db_manufactured_good / db_raw_material / db_luxury_good -->

The towns and estates do not track every good separately for their own needs.
Instead each place keeps a **supply level** for each of the five categories.
A supply level near 0 means a total shortage, 1 means supply just meets demand, and above 1 means a surplus.
<!-- source: extract/web2001/popul.txt section 1.3; msim_economy Market_Supply_Data -->

## Food

Food is the good that matters most to a player.
Every character and every soldier eats about one food a day.
<!-- source: extract/web/gamecomp.txt, "Characters/Monsters" and "Soldier" -->
One unit of food is a day's ration, weighs about a kilogram, and has a standard price of half a shilling.
<!-- source: tkey_item id 2 (dn_price 0.5, dn_weight 1); extract/web2001/popul.txt trade good list "food (day's ration)" -->

Characters feed themselves without orders.
At the end of each day the engine tries, in this order:

1. If the character is in a building that serves food or lodging, they pay for it there.
2. They eat food or other edible items they carry, then food carried by their group.
3. In a habitation, they buy food at the market, at whatever price it takes, and as a last resort eat at a tavern.
4. In the countryside, they eat at an inn if there is one, then try to buy a little food from the local estates, then forage.

<!-- source: msim_day_end Effects_Of_Supply_Kernel (2004; unchanged in the 2008 copies); extract/notes/Economy_Supply.doc.txt -->

A character who finds none of these goes hungry and loses about a thirtieth of their health each day, or about a fifth in very dry country where water is also short.
<!-- source: msim_day_end constants cd_HEALTH_LOSS_STARVING = 1/30, cd_HEALTH_LOSS_STARVING_AND_NO_WATER = 1/5; Economy_Supply.doc.txt II.5 -->
A character who is short of money may also take odd jobs on their own on a day when they have nothing else to do.
<!-- source: msim_day_end Effects_Of_Supply_Do_Auto_Odd_Job; odd_jobs order help text -->

Soldiers are less resourceful.
They can only eat what their group carries, and if the group has none, they starve.
<!-- source: extract/notes/Economy_Supply.doc.txt III -->
That is why supply is the real limit on an army, as [armies and war]({{< relref "/handbook/explanation/armies-and-war.md" >}}) explains.

Estates sell only small amounts of food to travellers, and at a premium, because they keep most of their store for themselves.
<!-- source: buy order help text; msim_day_end Buy_Food_In_Estate constants (half the food store retained, price bonus of about 40%) -->
A large party crossing the countryside should carry its food with it, or buy it in a town first.

## Markets and prices

Every habitation with a population has a market, meaning all its market squares, fairs and shops taken together.
Anyone can buy and sell goods there.
<!-- source: extract/web2001/popul.txt section 1.3; msim_economy (VBA, Modules_2004_11_25_00): Habitation_Standard_Consumption_Creation puts the standard goods of a habitation's population groups on its market (trel_market_x_item, fi_market = the habitation) at each economy run; Buy reports "no market" when a habitation has none. In myr_nm_2008.sqlite only 16 habitations have market rows, so that database's markets look partly unseeded. -->

Prices follow supply.
When a market holds more of a good than its people use, the price falls, and when it runs short, the price rises.
Each good has a standard price, and its market price can fall to a tenth of that or climb to ten times it.
<!-- source: msim_economy Get_Sell_Price and FF_Sell_Price*; tkey_item dn_min_price_factor 0.1 and dn_max_price_factor 10 for trade goods -->
So food in a famine-struck town can cost many times what it costs in a town with full granaries.

Prices are also haggled over.
A character with the trading skill pays less when buying and gets more when selling, and learns more, and more accurately, when checking prices with [market_prices]({{< relref "/handbook/reference/orders/market-prices.md" >}}).
<!-- source: msim_economy Trading_Skill_Price_Factor (0.7 + 0.1 x skill, with random variation; the code comment says skill 3 gives a neutral factor); market_prices help text -->
This is why the guide to [trading at market]({{< relref "/guide/how-to/trade-at-market.md" >}}) tells you to send a trader, and to always give a price limit.

Your own buying and selling moves the market too.
Selling a large load of furs in a small town floods it and drives the price down as you sell, so a merchant does better spreading sales across several towns.
<!-- source: msim_economy Sell_Kernel and Buy_Kernel update the market's stored amount and price as each unit is traded -->

### Money

The common coin is the **shilling** (item 1).
There is also a gold coin, the **gildling** (item 50), worth 50 shillings.
<!-- source: tkey_item where db_money: shilling dn_money_value 1, gildling dn_money_value 50 -->
Money is an item like any other: it is carried, weighs something, and can be handed over with [transfer_item]({{< relref "/handbook/reference/orders/transfer-item.md" >}}), stolen or plundered.

## Estates and habitations

An estate is the countryside's unit of production.
What it produces depends on its land and its way of farming.
Each estate has a **tillage type**: herding, mixed crops and herding, extensive crops, fishing with some farming, fishing, or hunting.
Crops yield the most food per hectare, while herders and hunters need far more land to feed the same number of people.
<!-- source: tfix_tillage_type (dn_yield_per_hectar, dn_hectars_workable) -->

Besides food, each estate makes one **special produce**, such as wool, which the scenario fixes because it rests on local skills and resources.
Part of the peasants' labour goes to that good instead of food.
<!-- source: extract/de/popul.txt section 2.1 "Sonderprodukt"; tkey_estate fi_special_produce, dn_special_produce_percentage -->

Habitations work the other way round.
Their people make mainly arms, manufactured goods and luxuries, buy their food from the estates around them, and sell them tools, cloth and other goods in return.
Merchants produce nothing themselves, but how many there are decides how much trade a town can handle.
<!-- source: extract/notes/Economy_Economy_New_Ideas.doc.txt "Habitation Production"; msim_economy Habitation_Production, Estate_To_Habitation_Trade -->

### Owning land, taxes and titles

Habitations and estates are ruled by the holder of their title, as [ownership and location]({{< relref "/handbook/explanation/ownership-and-location.md" >}}) explains.
Holding the right title is what lets a ruler control population properly.
<!-- source: extract/web/gamecomp.txt "Title" -->

The main thing a ruler gets is taxes.
Each population group has a tax rate, and in every economic run that share of what it produces is taken automatically.
An estate pays either in produce or in coin, and if it pays in coin it first sells the goods at the nearest towns' markets.
A habitation pays in coin.
The taxes are delivered to the ruler's residence, the building the ruler governs from, and not to the ruler in person.
<!-- source: msim_economy Main_Production_and_Regional_Trade, Pay_Taxes (gives the items to tkey_estate/tkey_habitation.fi_ruler_residence), tkey_rural_pop_group dn_tax_rate and db_pay_with_produce -->
If a town's taxes cannot be delivered to the residence, they go into its merchants' trade account instead, and an estate that cannot deliver keeps its produce.
<!-- conflict: popul.txt (2001 and 2006) says estate taxes are "collected for the estate ruler" and town taxes go to the "town treasury". The 2004 code (msim_economy Pay_Taxes, gob_receiving = fi_ruler_residence) puts both into the ruler's residence building; the handbook follows the code. -->
So a ruler who wants to spend the taxes must send someone to the residence to collect them.

The engine can also raise troops from a ruler's population, drawing on the grown men of each population group, and the order list has [call_to_arms]({{< relref "/handbook/reference/orders/call-to-arms.md" >}}) for it.
But nothing carried the order out from a move, so players could not raise troops this way (see [armies and war]({{< relref "/handbook/explanation/armies-and-war.md" >}})).
<!-- source: call_to_arms help text; extract/web2001/popul.txt age classes ("grown males ... determines military recruitment pool"); msim_military Call_to_Arms has no caller, and morg_player_order_code (2004, 2008) has no myr_CALL_to_arms. -->

A ruler may also [plunder]({{< relref "/handbook/reference/orders/plunder.md" >}}) their own estate or habitation, which takes goods and money straight from its population groups at the cost of general mayhem.
<!-- source: msim_combat Plunder_GOL_Kernel (estates and habitations are plundered through their rural and urban population groups) -->

Players could start with land.
The setup system let a position buy estates and habitations, each with a ruler's residence and a starting population, at a price in setup points; see [setup points]({{< relref "/handbook/reference/setup-points.md" >}}).
<!-- source: Setup System class.myrEstate.php and class.myrHabitation.php updateSetupCost; tkey_stp_conf_game -->
In practice very few did: in the May 2008 game, player positions held one estate and two habitations between them.
<!-- source: myr_nm_2008.sqlite, tkey_estate and tkey_habitation where cf_ordering_game_position > 0 -->

## How the simulation runs over time

The economy does not run every day.
It runs once per **production cycle**, a fixed number of days set for each game, as part of the end-of-day processing.
In game 10, the last game in the recovered data, it ran every 3 days.
<!-- source: msim_day_end Execute_Economy (dl_production_cycle); myr_setup.sqlite tkey_stp_conf_game.dl_production_cycle = 3 for games 1, 2 and 10. -->

Each run goes through these steps:

1. Region by region, in random order, each habitation consumes a cycle's worth of goods and then produces.
2. Each estate harvests, pays its taxes, and trades with the habitations of its own region, selling food and its special produce and buying what it lacks.
3. Habitations in different regions trade along fixed **trade routes**, with shipments that take time to arrive.
4. Finally every habitation's prices are updated.

<!-- source: msim_economy Economy_Main, Main_Production_and_Regional_Trade, Main_Interregional_Trade; tkey_trade_route (42 routes in 2008) -->

### Harvests and seasons

An estate's food comes from its workers, its land and the season.
Each area has a fertility and its own recent weather, and each climate zone has a growth factor for each of the twelve seasons.
<!-- source: msim_economy Estate_Food_Production (dn_fertility, dn_harvest_weather, trel_climate_zone_x_season.dn_growth_factor) -->
In the northern temperate zone, for example, the growth factor is 0.25 in the winter seasons and early spring and 2 through the summer, so an estate there produces about eight times as much food in summer as in winter.
<!-- source: trel_climate_zone_x_season, fi_climate_zone 2 -->
Herders, hunters and fishers are spared most of this: their tillage types ignore the seasons.
<!-- source: tfix_tillage_type db_use_seasonal_productivity = 0 for herding, fishing, fishing and farming, hunting -->
Channing's own note says harvests vary by only about 15% either way, with the extremes about once in ten years.
<!-- source: mysproj/Program & Game Mechanics/Economy/Harvest Yield Variations.txt -->

This is why food is cheap after the harvest and dearer in late winter, and why a cold northern town relies on stores and trade for months at a time.

## Design and reality

The design documents describe a much larger economy than was built.
It helps to know which parts you could count on.

**Implemented and running:** markets and prices, buying and selling, the daily feeding of characters and soldiers, production and consumption in habitations and estates, seasonal harvests, automatic taxes, regional trade and trade routes.
These all appear in the 2004 engine code that ran the live games.

**Only for players' towns:** the effects of shortages on population.
In a habitation owned by a player, a shortage of any kind of goods hurts its people: without food they starve or move away, without arms fighters leave and morale falls, and without luxuries nobles leave.
The game checks this about one day in five, and reports it to the owner.
Habitations owned by no player are spared, and so are all estates, including players'.
<!-- source: msim_day_end (VBA, 2008): Effects_Of_Supply False, False, False, False excludes NPC characters, soldier units, estates and habitations only ("NPC objects currently are *not* affected by supply"); Effects_Of_Population_Supply_Kernel runs with probability 1/cl_EFFECTS_OF_SUPPLY_POPULATION_UPDATE_FREQUENCY ("every 5 days on average"), and its effects block sits inside Case gci_HABITATION, so estates read their supply but nothing is applied; Effects_Of_Population_Supply_Low_Food, _Low_Arms, _Low_Luxury. -->

**Design only:**

- Growth and investment were never built.
  The website says infrastructure can be raised by building programs and that a surplus is invested, but the code's investment step is an empty placeholder, and the daily economic growth rate is marked "not used yet".
  Population does not grow.
  <!-- source: msim_economy Main_Investments (body is only "# TO DO" comments), cn_DAILY_ECONOMIC_GROWTH; Economic Player Rules.txt restriction a) -->
- Rulers cannot set laws, tolls or tax rates.
  The website describes rulers choosing tax rates, tolls on goods leaving town, bans on weapons or magic, head taxes and harbour fees.
  The database has fields for many of these, but no order in the 2008 order list lets a player change them.
  <!-- source: extract/de/popul.txt 1.4; tkey_habitation dn_toll_on_*, db_ban_*; tfix_order (no order sets habitation or estate parameters) -->
  No code changes them either, so a player could only ask the game master through [`special_action`]({{< relref "/handbook/reference/orders/special-action.md" >}}).
  In the surviving game 10 data, no player habitation's taxes, tolls or laws were ever changed that way.
  <!-- source: msim_set_parameter (VBA) has no tax, toll or law parameter; myr_nm1_2004.sqlite tdta_gamemaster_task has no player special_action tasks for taxes, tolls or laws (only one test task from position 1); comparing tkey_habitation against myr_nm_2008.sqlite shows no changes on real player habitations, and all 9 player SPAC rows in tdta_order_to_be_executed failed with user error (status 2). -->
- Collecting taxes by duty does nothing.
  [assign_duty]({{< relref "/handbook/reference/orders/assign-duty.md" >}}) accepts the duty "to collect taxes", and the engine records it, but no code was found that acts on it.
  The duty table still charges three quarters of a day for it.
  <!-- source: msim_duty Assign_Duty/Change_Duty only store the duty; gci_DUTY_TYPE_COLLECT_TAXES is referenced only in mstd_global_constants and report wording; tfix_duty_type.dn_daily_time_cost = 0.75 for duty 11. -->
- An unhappy population always pays its taxes.
  The code carries notes to let an unhappy population refuse to pay, but they were never written.
  <!-- source: msim_economy Habitation_Total_Tax_Rate and Pay_Taxes, "# TO DO: morale check" comments -->

For a player, then, the economy is mostly something to use rather than to manage.
You buy, sell, carry food, hire from the towns' populations and, if you hold land, collect what your residence receives.
