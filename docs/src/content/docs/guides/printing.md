---
title: Printing
description: Print the photos of a run on a photo printer.
sidebar:
  order: 4
---

With printing enabled, the share screen offers guests a print of their photos in the selected [layout](./layouts.md).

## Print system

| Setting | Use                                                                                    |
| ------- | -------------------------------------------------------------------------------------- |
| `cups`  | The default. PhotoPi prints on a CUPS queue of the computer.                           |
| `log`   | Every print goes to the log instead of a printer, for trying out a layout without one. |

## Setting up the printer

The queue is set up in CUPS with the driver of the printer. Dye-sublimation photo printers, such as those of DNP,
Mitsubishi, Canon SELPHY, or Citizen, need Gutenprint, which also reports their state and supplies to CUPS.
On Debian or Raspberry Pi OS:

```sh
sudo apt install cups printer-driver-gutenprint
sudo usermod -aG lpadmin photopi
sudo lpinfo -v
lpinfo -m | grep -i <model>
sudo lpadmin -p <queue> -E -v '<address>' -m '<driver>'
```

Restart the service of PhotoPi after adding it to `lpadmin`. A photo printer needs the address that starts
with `gutenprint`, not a driverless one. If `ipp-usb` is installed, it can claim the printer first,
so remove it or stop its service.

Keep the error policy `stop-printer`, the default of CUPS. It keeps a job when the printer fails, for example
without paper, and prints it once the queue is resumed. With `abort-job`, the guest gets no print.

## Paper size

The print fills the selected paper size and is turned to lie like it, so a layout of another shape loses its edges.
A size with a suffix such as `-div2` has the printer cut the page into two halves.

## Queue

A queue that is missing, stopped, or already holds more than three jobs refuses a print.
A print that is in the queue waits while the queue is stopped and prints once it is resumed.
A job that leaves the queue counts as printed, also when it was canceled.

## Media roll

With the prints per roll set, PhotoPi counts every page it hands to the queue until the roll is replaced,
also the pages of a job that is canceled later.

## Alerts

`capture.admin_email` receives an email when the queue stops and when 15 prints are left on the roll,
each once until the queue prints again or the roll is replaced. PhotoPi checks the queue every 30 seconds.
