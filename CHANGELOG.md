# Changelog

## Unreleased

- The form's materials can come from a [SpoolSync](https://www.spool-sync.com)
  server: set `spoolsync_url` and `spoolsync_token`. Without them they come
  from Prusa's Materials extension, as before.

## 0.1.3

- Every staff route refuses a request the Connect server did not sign in,
  through one wrapper over all of them. Before, who() only labelled the
  history entry and six routes never read it.
- Download links need `portal_url` and say so when it is empty. They no longer
  fall back to the local port, which the extension never declared as an
  address the staff's browser connects to. They are described as what they
  are: valid for 15 minutes, as often as the browser asks.
- The portal page uploads a model to `/api/drafts` and names the file in a
  header, so the address no longer depends on the file.
- The Setup tab says what is true since 0.1.2 about links and sign-in, and the
  screenshots show the whole window.
- `scripts/play.sh` starts a built demo in seconds; see the README.

## 0.1.2

- E-mailed links are built from `portal_url` and nothing else, never from the
  Host header of a request. Without `portal_url` no sign-in or tracking mail is
  sent, and requests are not held for e-mail confirmation.
- Signing in by e-mail needs `smtp_host` and `portal_url`. Without them the
  portal no longer answers a sign-in with its link: anyone could have signed
  in as any address. Tracking links still work. The sign-in page says so.
- The staff pages declare in the manifest that they open the portal's download
  links (`portal_url`) in a new tab.

## 0.1.1

- Sending a bed checks the printer's model on the server too: G-code sliced
  for another printer model is refused unless staff confirm the warning.
- The request page loads in about half the bytes, and each of its pages
  loads on its own.
- The Beds tab has New bed on the tab line and the cameras switch on the
  Printing column.

## 0.1.0

The first release, for Prusa Connect v0.1.0-beta.3.

- A public request portal with a request form you set up, several parts per
  request with their own settings, materials with backups, 3D previews,
  estimates, tracking links and e-mail sign-in.
- A Print requests page in Connect: review requests, talk with requesters,
  group parts on beds, open beds in PrusaSlicer with each part's settings,
  take uploads from PrusaSlicer, check uploads against the requests, send beds
  to printers, drop or reprint parts while they print, and mark beds done.
- A plate view of each bed: its objects where the slicer put them, with the
  printer's numbers, lit together with their parts and crossed out when the
  printer skipped them. Ended beds are reviewed on the plate too.
- A visual builder for the request form.
- Requests sorted by stage, submission or deadline. Requests waiting for their
  requester's e-mail confirmation show greyed, and staff can confirm them.
- Materials from Prusa's Materials extension, and automatic estimates through
  its server-slicing extension.
- Camera snapshots on tracking pages, threaded e-mail, and an optional pickup
  step.
