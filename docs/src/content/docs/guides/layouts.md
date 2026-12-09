---
title: Layouts
description: Arrange the photos of a run on the pages of a print.
sidebar:
  order: 5
---

A layout arranges the photos of a run on one or more pages of a paper size.
Each slot shows the photo with its number, cropped from its center to the aspect ratio of the slot.
A page that shows none of the photos of a run is not printed. The layout selected for printing is also
used for the collages of the emails and the cloud share. How the photos are numbered is described
in [Layout rules](./layout-rules.md).

PhotoPi ships three layouts on the paper of photo printers: a single photo and four photos on 4 × 6 inches,
both in landscape, and a single photo on 4 × 4 inches. A layout is renamed by saving it under a new name.
The layout in use for printing can be neither deleted nor renamed.

The name of a layout is also its file name, so it cannot contain any of `/ \ < > : " | ? *`
or be a name Windows keeps for a device, such as `CON` or `NUL`.

## Objects

A page holds objects, stacked in the order of the layer list, the topmost first.

| Object | Content                                                                               |
| ------ | ------------------------------------------------------------------------------------- |
| Slot   | One photo of the run, chosen by its number.                                           |
| Group  | Several objects that move and scale together. A double click selects an object in it. |

Slots cannot be turned, since the photo would have to turn with them. Every page needs at least one slot
and holds at most 50, and a layout has at most ten pages.

## Editing a layout

The Editor page arranges the objects on the page. Its file menu creates, imports, exports, and deletes layouts,
and the document button next to it opens the document setup with the name, the paper size, and the safe margin.
A new layout asks for its name, its paper, and the number of slots, which fill the paper in an even grid.

| Part         | Use                                                                                                    |
| ------------ | ------------------------------------------------------------------------------------------------------ |
| Tool column  | Select, move the canvas, zoom, or draw a new slot. A click places it in its default size.              |
| Context bar  | The name and the photo of a single slot, the shape of the selected slots, locking, grouping, removing. |
| Page tabs    | Switch, add, and remove the pages above the canvas.                                                    |
| Canvas       | Drag to move, drag a corner to resize. Several selected objects scale together like a group.           |
| Context menu | A right click offers copying, the order, grouping, aligning, and removing the selection.               |
| Transform    | The position and size of the selection in millimeters.                                                 |
| Layers       | The stacking order, names, visibility, and locks of the objects.                                       |

The context bar edits several slots together, for example to give all of them one shape,
and the button next to the selection selects every object of the kind. Reversing the numbers turns the photo numbers
of all slots around. A click on the name of a panel beside the canvas collapses it.

The grid and the safe margin of the paper only help in the editor: objects snap to the lines of the grid,
and the safe margin marks the edge a printer may cut or leave white.
The tools and the zoom follow the shortcuts of Affinity, and the help of the editor lists all of them.

The configuration page warns when the selected layout has a different number of slots than a run has photos
and when its paper has another shape than the paper size of the printer.

## Sharing layouts

A layout can be exported as a file and imported in another installation, where it replaces a layout with the same
name once it is saved.
