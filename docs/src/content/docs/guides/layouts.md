---
title: Layouts
description: Arrange the photos of a run on the pages of a print.
sidebar:
  order: 5
---

A layout arranges the photos of a run on one or more pages of a paper size, together with texts and images.
Each slot shows the photo with its number, cropped from its center to the aspect ratio of the slot.
A page that shows none of the photos of a run is not printed. The layout selected for printing is also
used for the collages of the emails and the cloud share. How the photos are numbered and how texts break
and shrink is described in [Layout rules](./layout-rules.md).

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
| Text   | A text with placeholders, in a font and color.                                        |
| Image  | An uploaded PNG or JPEG, whole or cropped to its box.                                 |
| Group  | Several objects that move and scale together. A double click selects an object in it. |

Texts and images can be turned. Slots cannot, since the photo would have to turn with them.
An object under "All pages" appears on every page above the objects of the page.
Slots always belong to one page. Every page needs at least one slot and holds at most 50,
a page, all pages, and a group each hold at most 50 objects, and a layout has at most ten pages.

## Editing a layout

The Editor page arranges the objects on the page. Its file menu creates, imports, exports, and deletes layouts,
and the document button next to it opens the document setup with the name, the paper size, and the safe margin.
A new layout asks for its name, its paper, and the number of slots, which fill the paper in an even grid.

| Part         | Use                                                                                                                  |
| ------------ | -------------------------------------------------------------------------------------------------------------------- |
| Tool column  | Select, move the canvas, zoom, or draw a new slot, text, or image. A click places it in its default size.            |
| Context bar  | The kind and fields of the selected objects and the buttons to move them to all pages, lock, group, and remove them. |
| Page tabs    | Switch, add, and remove the pages above the canvas.                                                                  |
| Canvas       | Drag to move, drag a corner to resize, drag the handle above a text or an image to turn it.                          |
| Context menu | A right click offers copying, the order, grouping, aligning, and removing the selection.                             |
| Transform    | The position and size of the selection in millimeters, and the rotation of a single text or image.                   |
| Layers       | The stacking order, names, visibility, and locks of the objects, those on all pages in a row on top.                 |

The context bar edits several objects of one kind together.
A field whose values differ stays empty, and a value entered there applies to all selected objects.
The button next to the selection selects every object of the kind.
Copy properties keeps the fields of a text or an image,
and paste properties gives them to the selected objects of its kind, which keep their position.
Reversing the numbers turns the photo numbers of all slots around. A click on the name of a panel beside the canvas
collapses it. A double click on a text edits it on the canvas, and the image tool uploads the image it places.
The context bar of an image swaps it for another uploaded one.

The grid and the safe margin of the paper only help in the editor: objects snap to the lines of the grid,
and the safe margin marks the edge a printer may cut or leave white.
The tools and the zoom follow the shortcuts of Affinity, and the help of the editor lists all of them.

The configuration page warns when the selected layout has a different number of slots than a run has photos
and when its paper has another shape than the paper size of the printer.

## Fonts and images

PhotoPi comes with Montserrat in Regular, Italic, Medium, SemiBold, and Bold, and a new text starts in Montserrat.
Texts can also use the fonts installed on the computer PhotoPi runs on, as TTF and OTF files,
and uploaded TTF and OTF files. PhotoPi finds the installed fonts when it starts,
so a font installed later shows after a restart.
Saving a layout keeps a copy of every installed font its texts use among the uploaded fonts,
so the layout keeps its fonts on a computer that lacks them. Free fonts to upload are available
at [Google Fonts](https://fonts.google.com).
Images use uploaded PNG and JPEG files. An image pasted with Ctrl+V in the editor is uploaded
and chosen for the image tool.
Uploaded fonts and images are uploaded and deleted in the context bar of a text or an image
and are available to every layout. An upload of a name that exists asks before it replaces the file.
A font or an image that a layout uses cannot be deleted, and the message names the layouts.

## Sharing layouts

A layout can be exported as a file and imported in another installation, where it replaces a layout with the same
name once it is saved. Images and fonts other than Montserrat are not part of the file
and have to be uploaded there as well.
