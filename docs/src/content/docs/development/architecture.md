---
title: Architecture
description: How the backend, the web interface, and the documentation are structured.
sidebar:
  order: 2
---

PhotoPi is one Go binary. It controls the camera, stores the photos, sends them to guests, and serves the web interface
and this documentation, which are built beforehand and embedded.

## Layers

Requests and commands pass through three layers, and a layer only calls the layer below it:

| Layer    | Package                        | Role                                                                |
| -------- | ------------------------------ | ------------------------------------------------------------------- |
| Input    | `internal/api`, `internal/cli` | Read and validate requests and commands, then call a service.       |
| Services | `internal/service`             | Hold the rules and call the stores and the infrastructure packages. |
| Stores   | `internal/store`               | Read and write the data.                                            |

Domain types in `internal/domain` are only used inside the backend. The API reads request types
and writes response types, so its format does not change when the internal model does.

## Assembly

`internal/app` is the only place that wires the layers and the packages together. The server and the feature tests
start the application through `app.New`. A command that needs only some parts builds just those.

The configuration in `internal/config` reads the settings from their sources. The services and the API read
no configuration themselves. They take their own options, which `internal/app` fills from the configuration.
Only the service and the handlers that manage the configuration itself use its types.

## Packages

Self-contained parts of the domain have packages of their own, since they import nothing from the API or the services:

| Package           | Role                                                                 |
| ----------------- | -------------------------------------------------------------------- |
| `internal/camera` | Streams the live preview and takes the photos of the camera drivers. |
| `internal/share`  | Uploads the photos of a run to a cloud provider.                     |

Infrastructure packages hold no business logic and import neither `config` nor the domain types:

| Package                | Role                                                                                |
| ---------------------- | ----------------------------------------------------------------------------------- |
| `internal/server`      | Runs the HTTP server with its middleware and security headers.                      |
| `internal/media`       | Stores files locally or in S3.                                                      |
| `internal/session`     | Keeps the sessions of the login in memory.                                          |
| `internal/ratelimiter` | Limits requests in fixed windows.                                                   |
| `internal/scheduler`   | Runs tasks on a schedule in the memory of the process.                              |
| `internal/sdnotify`    | Reports the start, the stop, and the liveness of the process to systemd.            |
| `internal/health`      | Answers the liveness and readiness probes.                                          |
| `internal/logging`     | Writes the log to the standard output, a rotating file, or both.                    |
| `internal/update`      | Replaces the binary with the latest release.                                        |
| `internal/i18n`        | Translates the texts the backend produces.                                          |
| `internal/crypto`      | Wraps cryptographic primitives behind small functions.                              |
| `internal/mailer`      | Renders and sends localized emails.                                                 |
| `internal/printer`     | Prints PDF documents through CUPS or the log and follows the queues and their jobs. |
| `internal/collage`     | Composes photos, texts, and images onto pages of a physical paper size.             |
| `internal/textlayout`  | Breaks a text into lines that fit a box and shrinks it to fit.                      |

## Conventions

Constructors and functions take their parameters in this order:

1. `ctx context.Context`
2. the logger
3. configuration values or an options struct of the package
4. infrastructure dependencies, such as the storage
5. services and stores
6. callbacks, such as a function that stops the application
7. functional options as the variadic last parameter

Services use the concrete stores. An interface only exists where there are several implementations,
or where a test replaces something outside the process, such as the camera or the mail transport.

## Web interface

The web interface in `web/` is a Vue application with Nuxt UI and Tailwind CSS:

| Folder            | Content                                                                 |
| ----------------- | ----------------------------------------------------------------------- |
| `src/api`         | The client of the API with one repository per resource.                 |
| `src/pages`       | One component per page, with the layouts in `src/layouts`.              |
| `src/components`  | Components by feature, with reusable blocks such as `table` and `form`. |
| `src/composables` | Reusable logic of the components.                                       |
| `src/lib`         | Functions without Vue.                                                  |
| `src/stores`      | Pinia stores for state that several pages share.                        |
| `src/locales`     | The texts of the interface in every language.                           |

The screens for the guests run in the kiosk browser or on any device, and the admin pages manage the booth.
Everything goes through the JSON API under `/api`, which the [API reference](/api/) describes,
except what the server announces itself through the websocket under `/api/ws`:

| Message  | Sent                                            | Data                                                           |
| -------- | ----------------------------------------------- | -------------------------------------------------------------- |
| `hello`  | on connect                                      | the version and a hash of the settings the web interface reads |
| `health` | on connect and when the camera fails or returns | the state of every dependency, as `/readyz` names it           |

- A page reloads once `hello` names another version or other settings, as soon as a reload loses nothing
  and nobody reads the page, since it is hidden or its route sets `meta.unattended`. Until then, it offers the reload,
  and the next navigation loads a new page. Unsaved changes that `useUnloadGuard` or `useDiscardConfirm` watch,
  and every other `useReloadHold`, keep it from reloading on its own.
- An uncaught error shows a screen that reloads the page after 10 seconds, and after twice as long for every error
  that returns. A navigation that finds a module of an older build missing loads its target as a new page.
- A navigation without an answer from the server, or with a gateway error of a reverse proxy in front of it,
  shows the offline page of the service worker, which tries again every 10 seconds.

### Editor

The editor is built from blocks in `components/editor`, `composables/editor`, and `lib/editor`.
The layout editor describes each kind of object in `LAYOUT_KINDS` of `lib/layout/layoutElements.ts`
by the type `ElementKind` of `lib/editor/kinds.ts`, and the blocks ask the kind instead of the object:

| Field        | Meaning                                                                              |
| ------------ | ------------------------------------------------------------------------------------ |
| `shape`      | `box` with position, size, and rotation, or `quad` with four free corners            |
| `transforms` | What the editor offers beside moving: `resize`, `rotate`, and `distort` for a `quad` |
| `groupable`  | Whether an object of the kind may stand in a group                                   |
| `count`      | An optional minimum and maximum per page or per document                             |
| `icon`       | The Lucide icon in the tool column, the layers, and the properties                   |

The photo numbers of the slots are a sequence of `lib/editor/sequence.ts`, which numbers objects from 1 without gaps
apart from their stacking order, and `gridCells` of `lib/editor/placement.ts` places the slots of a new layout.

Objects with a box share `lib/editor/boxes.ts`, which keeps boxes as fractions of the content and measures them
in its units, so the layout editor passes the paper in millimeters. `useBoxDrag` moves and resizes the boxes
through a model of the editor, which `useLayoutForm` provides as `boxModel`, and `EditorSelectionFrame` draws
the frames and handles of the selection, which turn a box that turns. The context bar shows the fields of the kind
all selected objects share, which `KIND_FIELDS` in `LayoutContextBar.vue` maps to one component per kind.
`sharedData` of `lib/editor/shared.ts` lets these fields edit the data of several objects together.

The fields of texts and images, `EditorTextFields` and `EditorImageFields`, know no layouts. The layout editor passes
its placeholders, each with a label and the value the canvas shows, and the fonts and images of `useEditorFiles`,
which also loads the fonts into the page. `EditorTextView` breaks a text with `lib/editor/textLayout.ts`
by the rules of `internal/textlayout`, so the canvas breaks a text like the print.

The editor loads every font as a TTF or OTF file from the backend, which draws the print with the same files.
The build copies the fonts that come with PhotoPi from their npm packages into `web/dist/fonts`,
as `web/vite.config.ts` lists them, and the backend offers them like the fonts of the operating system.
`internal/fontinfo` parses every font without its kerning tables, since `sfnt` fails on some of them
and the print measures single characters without kerning anyway.

## Translations

The web interface and the backend are translated into every supported language:

| Texts                           | Files                                         | Test                             |
| ------------------------------- | --------------------------------------------- | -------------------------------- |
| Web interface                   | `web/src/locales/*.json`                      | `web/src/locales.test.ts`        |
| Backend, such as error messages | `internal/i18n/locales/*.json`                | `TestLocales` in `internal/i18n` |
| Documentation                   | see [Languages](./documentation.md#languages) |                                  |

- English is the default language.
- Every text exists in every language with the same keys, and the tests fail for a missing key.
- A new or changed text updates every language in the same change.
- German texts address the user with "du". Texts under shared keys, such as `errors.*` and `common.*`, stay generic.

## Documentation

The documentation in `docs/` is an Astro site with Starlight, built into `docs/dist` and embedded into the binary
like the web interface. [Documentation](./documentation.md) describes how it is written and built.
