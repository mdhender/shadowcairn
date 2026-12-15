---
title: "Trade at Market"
weight: 40
---

<!-- source: market_prices, buy, sell, transfer_item in tfix_order; BeginnersGuide1.doc and BeginnersGuide2.doc -->

This guide shows how to find out market prices, and buy and sell goods.
Markets are in towns, so your trader must be inside one.

Send someone with the trading skill if you can.
Prices are haggled over, and a skilled trader finds out more about prices, and more accurately.
If you send a group, it picks the member best suited to the job.

## Find out prices

```text
market_prices(,,1,"c#124")
```

Character 124 goes round the markets and reports the prices of the goods on sale.
The repeat makes the character check twice, so you can compare the two reports for a better idea of the real price.

## Buy goods

For each kind of item, give the amount, the item, and the highest price you will pay for each:

```text
buy("c#124",10,2,4,3,124,5)
```

Character 124 buys 10 food (item 2) at up to 4 shillings each, and 3 daggers (item 124) at up to 5 shillings each.
The character buys until they have the amount or the price goes above the limit.

You can give an item by its number or its name.
Amounts can be fractions, such as 2.5 food, but some goods can't be sold in parts: nobody sells three quarters of a sword.

Always give a highest price.
Without one, the character pays whatever it takes.

## Sell goods

For each kind of item, give the amount, the item, and the lowest price you will accept:

```text
sell("c#124",2,124,8)
sell("c#124",$ALL,"furs",3)
```

Character 124 sells 2 daggers for at least 8 shillings each, then all of their furs for at least 3 each.

## Give a trader money or goods

The trader pays from what they carry, and sells what they carry.
Hand over shillings (item 1) or goods first with `transfer_item`:

```text
transfer_item("The Rat Pack","c#124",,50,1)
```

The Rat Pack gives character 124 fifty shillings.
The empty place is whether the order is urgent.

