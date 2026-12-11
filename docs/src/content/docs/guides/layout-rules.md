---
title: Layout rules
description: How a layout numbers the photos, fills its texts, and breaks and shrinks them.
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

## Placeholders

| Placeholder     | Value                                                        |
| --------------- | ------------------------------------------------------------ |
| `{{eventName}}` | The event name of the capture settings                       |
| `{{date}}`      | The date of the first photo of the run, such as `24.11.2026` |
| `{{time}}`      | The time of the first photo of the run, such as `18:30`      |
| `{{page}}`      | The number of the printed page                               |
| `{{pages}}`     | The number of printed pages                                  |

Date and time follow the time zone of the installation. The editor shows the event name of the configuration and the current time.

## Fonts

A text names its font. An installed font prints from its copy among the uploaded fonts
where the computer lacks it, which saving the layout keeps. If the font is missing as well as its copy,
for example in a layout from another installation, the text prints in the font a new text starts with,
and the editor shows it in a font of the browser.

## Line breaks

A text breaks into lines that fit the width of its box:

1. Every line break of the text starts a new line.
2. Words wrap at spaces. A line takes as many words as fit.
3. A word wider than the box breaks between its characters.

The width of a line is the sum of the widths of its characters in the font, without kerning.
The lines are placed at the top, in the middle, or at the bottom of the box. The line height is a multiple
of the font size, and the space a line has beyond the height of the font is split evenly above and below it.

## Fit to box

With "Fit", the font shrinks in steps of 0.5 pt from its size down to 6 pt until the text fits:
the lines are not higher than the box and no word had to break between its characters.
If the text does not fit at 6 pt, it prints at 6 pt and is cut off at the box.
Without "Fit", a text that does not fit is cut off at the box.

## Boxes, groups, and all pages

- The box of every object lies on the page. A turned box may reach beyond the page, and the print cuts it off there.
- Only texts and images turn. A slot does not, since the photo would have to turn with it,
  and a group spans its objects.
- Groups nest at most four levels deep.
- Every page holds at least one slot. The objects on all pages hold no slot.
