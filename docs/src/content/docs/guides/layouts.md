---
title: Layouts
description: Arrange the photos of a run on the pages of a print.
sidebar:
  order: 5
---

A layout arranges the photos of a run on one or more pages of a paper size. The photos fill the slots in order,
each cropped from its center to the aspect ratio of its slot. A run with more photos than the first page holds
continues on the next page, and pages without a photo are not printed. The layout selected for printing is also
used for the collages of the emails and the cloud share.

PhotoPi ships three layouts on the paper of photo printers: a single photo and four photos on 4 × 6 inches,
both in landscape, and a single photo on 4 × 4 inches. A layout is renamed by saving it under a new name.
The layout in use for printing can be neither deleted nor renamed.

The name of a layout is also its file name, so it cannot contain any of `/ \ < > : " | ? *`
or be a name Windows keeps for a device, such as `CON` or `NUL`.

## Editing a layout

The Layouts page arranges the slots on the page. A slot is moved and resized by dragging or by exact values
in millimeters. A branding with the event name and the date can be placed anywhere on the page. The order
of the slots in the list sets the order in which the photos fill them. The help of the editor explains the tools.

The configuration page warns when the selected layout has a different number of slots than a run has photos
and when its paper has another shape than the paper size of the printer.

## Sharing layouts

A layout can be downloaded as a file and imported in another installation, where it replaces a layout with the same
name once it is saved.
