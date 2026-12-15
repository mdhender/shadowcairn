---
title: "Calendar"
weight: 90
---

<!-- source: tfix_month, tfix_season, tfix_daytime in myr_nm_2008.sqlite; ../game/calendar/calendar.go (Parse, Format, FormatFancy, SeasonOf, OppositeHemisphereSeason), ported from mstd_date -->

The months, seasons and date formats of the Nolya Maeg calendar.
[Turns and the Calendar]({{< relref "/handbook/explanation/turns-and-the-calendar.md" >}}) explains how dates drive play.

## The year

A year has 361 days: twelve moons of 30 days each, then Darkday.
Years count from the revelation of Hans the Holy, marked A.R. in English reports and n.E. in German ones.
Games of this scenario start in the year 501 or a few years later.

| # | Month | German | Days | Days of the year |
|---:|---|---|---:|---|
| 1 | Frost moon | Frostmond | 30 | 1–30 |
| 2 | Snow moon | Schneemond | 30 | 31–60 |
| 3 | Ice moon | Eismond | 30 | 61–90 |
| 4 | Seed moon | Saatmond | 30 | 91–120 |
| 5 | Flower moon | Blütenmond | 30 | 121–150 |
| 6 | Tree moon | Baummond | 30 | 151–180 |
| 7 | Unicorn moon | Einhornmond | 30 | 181–210 |
| 8 | Lion moon | Löwenmond | 30 | 211–240 |
| 9 | Dragon moon | Drachenmond | 30 | 241–270 |
| 10 | Harvest moon | Erntemond | 30 | 271–300 |
| 11 | Redleaf moon | Rotblattmond | 30 | 301–330 |
| 12 | Storm moon | Sturmmond | 30 | 331–360 |
| 13 | Darkday | Dunkeltag | 1 | 361 |

## Writing a date in an order

Write a date as day, month and year, in quotation marks: `"2-Frost moon-501"`.

- Separate the parts with `-`, `:`, `/` or `.`.
- Give the month as its number or by its name in English or German.
  Only the first three letters count, so `"2-Fro-501"` and `"2-Frost-501"` are the same day.
- A two-digit year is taken to be in the game's starting century, so `"2.1.01"` is 2 Frost moon 501.
- Darkday is month 13, day 1: `"1-13-501"` or `"1-Dar-501"`.

These all name the same day:

```text
"2-Frost moon-501"
"2-Frost-501"
"2.1.501"
"2/1/01"
"2-Fro-501"
```

An unknown month, or a day the month doesn't have, such as `"31-Ice-501"`, is a syntax error, and the compiler drops the line.

<!-- source: ../docs/order-compiler.md, "An unknown month or an impossible day in a date is a syntax error. The legacy code turned it into an arbitrary day number." -->

In an order's date parameter, a plain number instead of a date means that many days after the default date.
See [leading parameters]({{< relref "/handbook/reference/orders/_index.md#leading-parameters" >}}).

## Dates in reports

Reports write dates in full:

| Language | Example |
|---|---|
| English | 16th of Ice moon 501 A.R. |
| German | 16. Eismond 501 n.E. |

## Seasons

Each season covers about one month, starting with early spring on 1 Frost moon.
Seasons are a little over 30 days long, so later in the year a season starts a day after its month does.
The table also gives how much the fields of an estate in the temperate north yield in each season, as a factor of the normal harvest.

| Month | Season | German | Harvest, temperate north |
|---|---|---|---:|
| Frost moon | early spring | Frühlingsanfang | 0.25 |
| Snow moon | spring | Frühling | 0.5 |
| Ice moon | late spring | Spätfrühling | 1 |
| Seed moon | early summer | Frühsommer | 2 |
| Flower moon | summer | Sommer | 2 |
| Tree moon | late summer | Spätsommer | 2 |
| Unicorn moon | early fall | Herbstanfang | 2 |
| Lion moon | fall | Herbst | 1 |
| Dragon moon | late fall | Spätherbst | 0.5 |
| Harvest moon | early winter | Frühwinter | 0.25 |
| Redleaf moon | winter | Winter | 0.25 |
| Storm moon | late winter | Spätwinter | 0.25 |

Darkday counts as late winter.
Each climate zone has its own harvest factors; the tropics yield twice the normal harvest all year.
The southern zones are warm when the northern ones are cold, but their harvest factors follow the same months as their northern counterparts.

<!--
source: mstd_date.Get_Season (ported as ../game/calendar SeasonOf: 12 seasons over 361 days, so each season is a month to within a day); gci_SEASON_EARLY_SPRING = 1 (mstd_global_constants, 2004); trel_climate_zone_x_season.dn_growth_factor in myr_nm_2008.sqlite (zone 2, North Temperate; zone 9, South Temperate, has the same factors), used by msim_economy Estate_Food_Production (2004).
Conflict: calendar1.html (2006) says Frost moon is January; the handbook follows the engine.
-->

## Day and night

Each game day has a day and a night (`Tag` and `Nacht` in German).
Travel orders let you choose whether travelers go on through the night.
