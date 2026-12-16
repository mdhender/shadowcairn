---
title: "Estates"
weight: 70
---

<!--
source: Mys-Spiel010-Runde004-rpt_player_estate_german.pdf and Runde005 (German 2003, filled-in estate report); Pos0172 Feb 2008 tbl_estate.htm and tbl_rural_pop_group.htm (English field names); morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Fill_All_Report_Tables ("estates") and Fill_Report_Table cases ttmp_rpt_estate and ttmp_rpt_rural_pop_group.
-->

The report "Status - Estates" gives the state of each estate your position rules: its land, rulers, produce, supplies and rural population.
[Economy]({{< relref "/handbook/explanation/economy.md#estates-and-habitations" >}}) explains how estates work.

## When you get it

Every turn, unless your position's **Show Estate Data?** setting is off.
If your position rules no estate, the report says "No Estates".

## Fields

### The estate

| Field | What it shows |
|---|---|
| Estate ID | The ID to use in orders, as `e#` and the number. |
| Estate Name | |
| Map, Coordinates | The map number and the area, such as `22 / 15`. |
| Number of Villages | How many villages stand on the estate. |
| Appearance Picture | A picture of the estate, if there is one. |
| Infrastructure | The state of the estate's infrastructure. |
| Food Production Base | The base capacity for growing food. |
| Tillage Type | How the land is worked, such as mixed farming. |
| Size (ha) | The estate's area in hectares. |
| Passage Toll | The road toll charged to travelers passing through. |
| Appearance Text | What the estate looks like. |

### Rulers and produce

| Field | What it shows |
|---|---|
| Current Ruler | The title that currently rules the estate. |
| Ruler Residence | The building from which the estate is ruled, such as a manor house. |
| Traditional Ruler | The title that traditionally holds the estate. |
| Bailiff Character | The character acting as bailiff, or `no title (#0)`. |
| Bailiff Type | The kind of bailiff overseeing the estate, such as ordinary. |
| Special Produce | Any specialty good produced on the estate, such as wool, with its item ID. |
| Special Produce Percentage | The share of production devoted to the special produce. |
| Estate Tax | The estate's tax rate. |
| Special Produce Base | The base output of the special produce. |
| Special Produce Storage | How much special produce is currently stored. |
| Estate Military Duty | The estate's military duty level. |

### Supplies

| Field | What it shows |
|---|---|
| Arms | Arms supply level, as a percentage. |
| Food | Food supply level, as a percentage. |
| Refuse Payment? | Whether the estate is refusing to pay taxes. |
| Raw Materials | Raw materials supply level, as a percentage. |
| Luxury Goods | Luxury goods supply level, as a percentage. |
| Manufactured Goods | Manufactured goods supply level, as a percentage. |

### Rural population

| Field | What it shows |
|---|---|
| Inhabitants | Total number of people living on the estate. |
| Rural Population | One row per rural population group, showing its People, Race, Faith, shares of Children, Grown Females, Grown Males and Elderly, Morale, Loyalty and Tax Rate. |

When a position exports its reports as data tables, `tbl_rural_pop_group` also includes a **pay with produce?** flag for each group.

## Sample

A shortened estate, with made-up names:

```text
                       Status - Estates
               Game Date: 5th of Seed moon 501 A.R.
Estate ID  Estate Name                     Map  Coordinates
      412  Millbrook                        10      22 / 15
Number of Villages     Infrastructure     Food Production Base
                 2                  1                   483.81
Tillage Type           Size (ha)          Passage Toll
mixed farming            9532.67                     0
Current Ruler                     Ruler Residence
Baron of Millbrook (#412)         manor house in Millbrook (#412)
Special Produce        Special Produce Percentage   Estate Tax
wool (#49)                                  2.50%            0
Arms      Food     Raw Materials   Luxury Goods   Manufactured Goods
0.00%  756.08%           100.00%          0.00%              109.26%
Inhabitants
        500
Rural Population
People             Race        Faith                Children  Females  Males  Elderly  Morale  Loyalty  Tax
Milllanders (#12)  human (#1)  Church of Light (#7)   45.00%   25.00%  25.00%   5.00%    1.75     3.05  7.10%
```
