---
title: "Cast a Spell"
weight: 50
---

<!-- source: cast_spell, cast_item_spell and list in tfix_order; mysticora.com magic.html (2005); spell formula delimiter from msim_magic_generator_spell_symbol (VBA, newest copy Modules_2004_11_25_00) -->

This guide shows how to cast a spell, and how to use the magic in an item.

## Before you cast

A caster needs:

- **A magic skill.**
  Each magic skill has its own set of spell symbols.
- **The spell symbols.**
  A spell's formula is made of symbols, and the caster must know each one.
  A caster of the scholastic school can also cast from symbols written in a book or scroll they carry.
- **Ingredients**, for symbols that need them.
  The caster must have them.
- **Aura**, which casting uses up.

A character can only cast with the symbols they started with, bought when you set up your position: no order teaches new ones.
See [Magic]({{< relref "/handbook/explanation/magic.md#the-three-schools" >}}).

<!-- source: no order or engine routine learns spell symbols (see the comments in magic.md). -->

The more a spell is meant to do, the more effort it takes.
If the caster puts in too little, the spell does less than intended, or only works by chance.

In some towns, magic is forbidden.
Casting there can bring the guards down on the caster.

## Cast a spell

Write the formula as the symbol names joined by plus signs:

```text
cast_spell("c#125","prana vata+agni kapha")
```

Character 125 casts the spell made of the symbols prana vata and agni kapha, on themselves.

Two plus signs in a row repeat the symbol before them, without using up its ingredients again.
`"prana vata++agni kapha"` is cast as `"prana vata+prana vata+agni kapha"`.

{{< callout type="info" >}}
Older rules write formulas with dashes, such as `zal-gog-nixfor`.
The game only accepts plus signs.
{{< /callout >}}

## Choose the targets

Without targets, the spell is cast on the caster.
To aim it elsewhere, give the targets as a list after the casting time:

```text
cast_spell("c#125","prana vata+agni kapha",,list("c#123","c#124"))
```

You can also name a kind of target with a constant, such as `$OWN_GROUP` or `$ALL_ENEMY_COMBATANTS`.
See [cast_spell]({{< relref "/handbook/reference/orders/cast-spell.md" >}}) for the full list.

Give the targets as a `list(...)` if you want to use any of the options after them.

## Control the effort

These options come after the targets, in this order:

1. **Focus item:** an item to use as a focus.
2. **Ingredients:** a `list(...)` of the ingredients to use, in order of preference.
   Without it, the ingredients the symbols need are taken from what the caster carries.
3. **Aura to use:** a percentage of the caster's maximum aura, from 0 to 200; 100 by default.
4. **Go below 0% aura:** `$YES` lets the caster overreach; `$NO` by default.
5. **Urgent:** how urgently the spell should be cast.
6. **Effect factor:** caps the spell's effect, which saves aura.
   Without it, the spell is cast as strongly as possible.

The casting time, before the targets, can lengthen the casting, but not shorten it below what the symbols need.
Give it in days, or as text such as `"15 seconds"` or `"2 minutes"`.

## Use a magic item

To release the magic in an item the character carries:

```text
cast_item_spell("c#125","i#555",list("c#123"))
```

Character 125 uses item 555 on character 123.
Using an item usually needs a particular skill to activate it.
Without it, nothing happens.
