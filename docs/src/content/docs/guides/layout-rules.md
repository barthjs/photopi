---
title: Layout rules
description: How a layout numbers the photos and where its slots may lie.
sidebar:
  order: 6
---

The print and the preview of the editor follow the same rules, so a page prints as the editor shows it.

## Photo numbers

Every slot shows the photo of a run with its number. The numbers count from 1 over all pages without a gap,
so the stacking order of the objects does not decide which photo a slot shows.

- Adding a slot or a page gives the new slot the next number.
- Removing a slot or a page numbers the remaining slots again in their order.
- Giving a slot a number that another slot has swaps the two numbers.
- Reversing the numbers gives the slot with the last number the first one, and so on.
- A new layout numbers its slots row by row from the top left.
- A slot whose photo the run does not have stays empty, and a page without any photo of the run is not printed.

## Boxes and groups

- The box of every slot lies on the page.
- A slot does not turn, since the photo would have to turn with it.
- A group spans its objects and nests at most four levels deep.
- Every page holds at least one slot.
