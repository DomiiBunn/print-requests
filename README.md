# Print requests

**A 3D printing service for [Prusa Connect](https://github.com/prusa3d/prusa-connect).**
People send print requests from a public web page. You review them in Connect,
lay the parts out on beds, slice each bed in PrusaSlicer and send it to a
printer, all without leaving the server that already runs your printers.

It suits any shared printer fleet: a makerspace, a library, a school, a
company's prototyping room, or a print farm that takes orders.

![The Beds tab: parts move from waiting, to sliced, to printing, to reviewed](docs/images/beds.png)

- [What it does](#what-it-does)
- [How a request moves](#how-a-request-moves)
- [Install](#install)
- [Set it up](#set-it-up)
- [Day to day](#day-to-day)
- [Settings](#settings)
- [Build and develop](#build-and-develop)
- [License](#license)

## What it does

### A request page for anyone

The extension serves its own public page, on a port of its own, so requesters
never need an account in Connect.

- **A form you design.** Title, introduction, terms to accept, and questions of
  your own: text, numbers, dates, choices, checkboxes. Ask them once per request
  or once per part.
- **Several parts per request, each with its own settings.** Layer height,
  infill, supports, copies and a note, for all parts at once or for one part.
  Each model turns in 3D as soon as it is uploaded.
- **Materials you actually have.** The form offers the materials you hold
  spools of in Prusa's Materials extension, or in a
  [SpoolSync](#materials-from-spoolsync) server, with their colours, a search
  box and type filters. Requesters pick a first choice and backups, or no
  preference.
- **Estimates before sending.** With Prusa's server-slicing extension, the
  page slices each model and shows print time and filament, on request and
  again after submitting.
- **Tracking without passwords.** Each request gets a private tracking link,
  and requesters can sign in with a link sent to their e-mail to see all of
  theirs. You choose which e-mail domains may submit.
- **A conversation and a camera.** Requesters write to staff on the tracking
  page, and see a snapshot of the printer while one of their parts prints.

![The request form: who you are, the project, and the models](docs/images/portal-form.png)

![Uploaded models with 3D previews, and materials from the spools in stock](docs/images/portal-models.png)

![Print settings, the estimate and the terms](docs/images/portal-estimate.png)

![A requester's tracking page with its parts and estimates](docs/images/tracking.png)

### A Print requests page in Connect

**Requests.** Approve, ask for changes, reject or cancel. Write to the
requester, change parts and materials, add a file, download everything as a
zip. Filter by stage, sort by stage, submission or deadline, and search.

![The Requests tab with a request open](docs/images/requests.png)

**Beds.** A board that runs *Waiting → To be sliced → Ready to print →
Printing → To review → Done*.

- **Group parts** from one request or many into a bed. Each part shows the
  layer height, infill and supports its requester asked for, and "What to
  slice" sums them up.
- **Open in PrusaSlicer** downloads a project with every part placed and
  named, and each part's settings set on its object. No printer, print or
  filament profile is forced on you: you slice with your own.
- **Upload from PrusaSlicer** straight to the bed, or drop the project and the
  G-code on it. The upload is checked against the requests: a wrong layer
  height, infill, material or printer model is flagged before you print.
- **Send to printer**, with a warning when the G-code was sliced for another
  model.
- **See the plate.** Each bed draws its objects where the slicer put them,
  with the numbers the printer knows them by. Hovering a part lights up its
  object, and objects the printer skipped are crossed out.
- **Take a part off a running print**: reprint it later, or drop it from its
  request, and optionally cancel that object on the printer.
- **Review** a finished bed by ticking the parts that failed, on the list or on
  the plate. They go back to waiting; the rest are marked printed, and their
  requesters are told.

**Form.** A visual builder for the request page: add, reorder and edit
questions, choose their type and whether they are asked per request or per
part, and import or export the whole form as JSON.

![The form builder](docs/images/form.png)

**Materials & setup.** Checks of the portal, mail, cameras and the other
extensions, your PrusaSlicer profile for estimates, and how to connect
PrusaSlicer.

![The setup tab](docs/images/setup.png)

**E-mail** keeps every message about a request in one thread: confirmation,
approval, changes asked for, parts printed, ready for pickup. Without a mail
server the page shows its links instead.

## How a request moves

```mermaid
flowchart LR
  A[Requester sends a request] --> B{Staff review}
  B -- changes --> A
  B -- reject --> X[Not accepted]
  B -- approve --> C[Parts wait for a bed]
  C --> D[Bed sliced in PrusaSlicer]
  D --> E[Printing]
  E --> F{Review}
  F -- reprint --> C
  F -- good --> G[Ready for pickup]
  G --> H[Picked up]
```

When `require_confirmation` is on and a mail server is set, a new request waits
greyed until its requester opens the link in their e-mail. Staff can confirm it
for them. When `pickup_step` is off, a request completes as soon as every part
is printed.

## Install

You need **Prusa Connect v0.1.0-beta.3 or newer**. Two extensions that ship
with Connect make it better:

- **Materials** offers the materials you hold spools of on the form. Without
  it, or a [SpoolSync server](#materials-from-spoolsync) instead, the form has
  no materials to offer.
- **Server slicing** gives automatic print-time and filament estimates.

**From the Extensions page.** Once the extension is listed on the
[Prusa Plugin Marketplace](https://plugin-marketplace.prusa3d.com/connect),
open **Settings → Extensions** in Connect and install **Print requests**.
Connect lists what it asks for before you approve it.

**From a release.** Download `print-requests-<version>.tar.gz` from the
[releases](https://github.com/uf-cpe-design-lab/print-requests/releases),
unpack it, and install the folder:

```bash
prusa-connect module add github.com/uf-cpe-design-lab/print-requests@0.1.1 \
  -config <your config.yaml> -from ./print-requests
```

**With Docker.** [deploy/README.md](deploy/README.md) runs Connect with this
extension, Materials and server slicing, on a server or a Raspberry Pi.

When you install, Connect asks you to approve:

- a data folder for the records and uploaded models;
- **listen tcp 8090** for the request page;
- uploads of up to 512 MiB for models, projects and G-code;
- following, starting and cancelling the prints it sends;
- calls to Materials and Server slicing;
- the mail server, your SpoolSync server if you set one, and your own Connect
  address for camera snapshots, as outside connections.

## Set it up

1. **Name it and open it up.** In **Settings → Extensions → Print requests →
   Settings**, set `service_name`, the public `portal_url` (such as
   `https://print.example.com`), and `allowed_domains` (such as `example.edu`).
   Put a reverse proxy with HTTPS in front of port 8090.
2. **Mail.** Set the `smtp_*` keys (with `portal_url` from step 1) so requesters get
   their links and updates by e-mail and can sign in, and `staff_emails` so you hear about new requests.
3. **Materials.** Install Materials and add your spools, or
   [connect SpoolSync](#materials-from-spoolsync). The form offers what is in
   stock.
4. **The form.** Adjust the questions, introduction and terms on the **Form**
   tab, and press **Open the portal** to see it as requesters do.
5. **Estimates.** With Server slicing installed, estimates work at once with a
   built-in MK4S profile. For your own numbers, export your printer, print and
   filament settings from PrusaSlicer (**File → Export → Export Config**) and
   drop the `.ini` on the **Materials & setup** tab.
6. **PrusaSlicer.** On each computer that slices, add the extension as a
   physical printer: host type **PrusaLink**, the address shown on the
   **Materials & setup** tab, and a Connect API credential with the
   **operate** scope as the API key.
7. **Cameras** (optional). Make a local account that can only view printers,
   create an API credential with the **read** scope as that account, and put
   it in `camera_token`. A requester sees a snapshot of a printer only while it
   prints one of their parts.

## Materials from SpoolSync

[SpoolSync](https://www.spool-sync.com) is a self-hosted filament inventory. If
you track your spools there, the form can offer those instead of the Materials
extension's.

1. In SpoolSync, create an API token with the **`spools:view`** permission and
   no other. A SpoolSync user can give a token only permissions they hold.
2. In the extension's settings, set `spoolsync_url` to the address of the
   SpoolSync web app, such as `https://spools.example.com`, and
   `spoolsync_token` to the token. Use `https` unless the two share a network
   you trust: the token travels with every read.
3. Open **Materials & setup**. The Materials card reads **From SpoolSync** and
   lists what the form offers, or says why it offers nothing.

The stock is read at most once a minute. It is one source or the other: while
`spoolsync_url` is set, the Materials extension is not read.

- A spool counts while it is neither spent nor archived, has arrived (its order
  status is not *ordered*) and has filament left: its current weight less its
  core weight.
- A choice is named by brand, material, filament name and colour, such as
  *Example PLA Basic Black*, without repeating a word the filament name already
  says. Spools whose names come out the same are one choice.
- A spool in a holder attached to a printer counts as loaded.
- SpoolSync keeps no pictures of materials, so the form shows colour swatches.
- A request keeps the material names it was made with. After you change the
  source, older requests may name materials the form no longer offers.

## Day to day

1. **Review** new requests on the **Requests** tab. Approve them, ask for
   changes, or reject them with a reason the requester reads.
2. On the **Beds** tab, press **New bed from these** on waiting parts, or
   **New bed** to pick parts by material.
3. Press **Open in PrusaSlicer**, choose your printer and profiles, slice, and
   **Upload** (or save the project and drop it with the G-code on the bed).
4. Check what the bed flags, then **Send to printer**.
5. If a part fails mid-print, press its **×** to take it off, and cancel its
   object on the printer.
6. When the bed ends, tick what failed and **Save**. Failed parts go back to
   waiting; requesters hear when their parts are ready.
7. Mark requests **Picked up** when they leave the shelf.

## Settings

Settings → Extensions → Print requests → Settings, in Connect.

| Setting | What it does |
| --- | --- |
| `service_name` | The name the request page and the e-mails show. Default "Print service". |
| `portal_url` | The public address of the request page. Every e-mailed link and every download link is built from it, never from a request's Host header. Without it no sign-in or tracking mail is sent and staff cannot download files. |
| `allowed_domains` | E-mail domains that may submit and sign in. `example.edu` also allows `cs.example.edu`. Empty allows all. |
| `require_confirmation` | A request reaches staff only after its requester opens the e-mailed link. Needs a mail server and `portal_url`. |
| `pickup_step` | Printed requests wait as "ready for pickup" until staff mark them picked up. Off, they complete at once. |
| `max_upload_mib`, `max_files` | Upload limits per request. |
| `contact` | Who to contact, shown at the foot of the request page. |
| `staff_emails` | Addresses told about each new request. |
| `smtp_host`, `smtp_port`, `smtp_username`, `smtp_password`, `smtp_from` | The mail server. Port 465 uses TLS, others STARTTLS. E-mail sign-in is on only while `smtp_host` and `portal_url` are both set; without them requesters use their tracking links. |
| `camera_token` | A read-only Connect API credential, for camera snapshots on tracking pages. |
| `spoolsync_url`, `spoolsync_token` | A [SpoolSync server](#materials-from-spoolsync) to take the materials from, and an API token with `spools:view`. Empty uses the Materials extension. |
| `estimate_storage` | The Connect storage automatic estimates slice into. Empty turns them off. |
| `core_url` | Where the extension reaches Connect for camera snapshots. |

Records live in `print-requests.json` in the extension's data folder, next to
the uploaded models and the bed files. The file keeps hashes of tracking and
sign-in links, never the links.

## Build and develop

You need Git, Go 1.26 or newer, and Node 22 or newer.

```bash
scripts/build.sh                 # build, test, and package release/print-requests
scripts/play.sh                  # Connect with three simulated printers and this extension
go run ./cmd/portal-preview -seed  # the request page alone, with sample data
```

The Connect SDK and component library are not on a package registry yet, so
`scripts/build.sh` fetches Prusa Connect at `PRUSA_CONNECT_REF` (default
`v0.1.0-beta.3`) into `.core`.

### Starting the demo quickly

`scripts/play.sh` builds this extension, installs it into a local Connect and
starts it with three simulated printers. Connect itself, its web app and the
example modules and extensions that ship with it do not depend on this
extension, so they are built once and reused. The first start takes a few
minutes. After that a start takes about 8 seconds with `SKIP_TESTS=1`, and the
length of the tests more without it.

| Flag | What it does |
| --- | --- |
| `--fresh` | Forgets the play data (requests, settings, the demo account) first. Connect is not rebuilt. |
| `--rebuild` | Builds Connect, its web app and the example modules again, even when nothing changed. |

The built demo is kept in `.core/bin`, and `.core/bin/demo.rev` records the
Prusa Connect commit it was built from. When `.core` moves to another commit
the next start rebuilds it by itself. Edit files inside `.core` without
committing and nothing notices, so pass `--rebuild` then.

Environment variables, set in front of the command:

| Variable | What it does |
| --- | --- |
| `SKIP_TESTS=1` | Skips the staff-page, portal and Go tests that `scripts/build.sh` runs. `scripts/play.sh` runs them too unless you set this, which is most of the wait of a start that does not need them. |
| `FORCE_LIBS=1` | Rebuilds the UI library and the client SDK. `scripts/build.sh` skips each one while its dist is newer than everything it is built from. |
| `CONNECT_PORT`, `PORTAL_PORT` | The ports of Connect (default 18080) and the request page (default 8090). |
| `PRUSA_CONNECT_REF` | The Prusa Connect release `scripts/build.sh` fetches into `.core`. |
| `PLATFORMS` | The platforms `scripts/build.sh` builds for, such as `linux/arm64`. `scripts/play.sh` builds for this computer only. |

```bash
SKIP_TESTS=1 scripts/play.sh            # the usual quick start
scripts/play.sh --fresh                 # from an empty demo
scripts/play.sh --rebuild               # after changing .core
CONNECT_PORT=18081 PORTAL_PORT=8091 scripts/play.sh
```

```bash
go test ./...                    # the Go half
(cd ui && pnpm test)             # the staff pages
(cd portal-ui && pnpm test)      # the request page
```

| Path | What it holds |
| --- | --- |
| `main.go`, `estimator.go` | The handshake with Connect, the settings and the wiring. |
| `internal/app` | Requests, the form, materials (from Materials or SpoolSync), estimates, beds, checks, e-mail and views. |
| `internal/portal` | The request page on its own port, with its built pages in `static/`. |
| `internal/staff` | The staff routes and the PrusaLink upload routes. |
| `internal/estimate` | Models to 3MF projects, slicing through server slicing, previews. |
| `internal/gcode` | Time, filament, printer model and objects from G-code and binary G-code. |
| `internal/store` | The records, one JSON file in the data folder, and uploaded files. |
| `internal/mail` | SMTP in the background, threaded per request. |
| `ui/` | The staff pages, built into the bundle Connect serves. |
| `portal-ui/` | The request page. |
| `ui/src/vendor/` | Components contributed to Prusa's library, carried here until a release ships them. |

[RELEASING.md](RELEASING.md) says how a release is made and published to the
marketplace. [CHANGELOG.md](CHANGELOG.md) lists what changed.

## License

Print requests is free software under the
[GNU Affero General Public License v3.0](LICENSE).

It builds on parts of Prusa Connect by Prusa Research: the Go SDK and the
`@prusa/connect-ui` component library. Those parts stay under Prusa's own
license, OCL v1.1 + Micro v1 + NoSaaS v1 + SWAtt v1.
