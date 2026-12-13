# Run Prusa Connect with print requests in Docker

For a server or a Raspberry Pi with a 64-bit system, Docker and Docker Compose.
Podman with `podman compose` works the same way.

## 1. Get the extension

Download `print-requests-<version>.tar.gz` from the
[releases](https://github.com/uf-cpe-design-lab/print-requests/releases) and
unpack it, or build it with `scripts/build.sh` and take
`release/print-requests`.

## 2. Put three things in one folder on the server

```
prusa-connect/
  compose.yaml        # from this folder
  config.yaml         # from this folder: Connect's config with the extension listed
  print-requests/     # the release folder from step 1
```

For example, from the computer that has the files:

```bash
ssh my-server mkdir -p prusa-connect
scp deploy/compose.yaml deploy/config.yaml my-server:prusa-connect/
scp -r release/print-requests my-server:prusa-connect/
```

## 3. Start Connect

```bash
cd prusa-connect
docker compose up -d
docker compose ps        # healthy within 30 seconds
```

Open `http://<server>:8080/` and answer the setup wizard.

## 4. Turn on the extensions

In Connect, open **Settings → Extensions**.

1. Install **Materials** and add your spools there, so the form can offer
   them. If you keep them in SpoolSync, set `spoolsync_url` instead; see the
   [README](../README.md#materials-from-spoolsync).
2. Install **Server slicing** for automatic estimates.
3. Install **Print requests** and approve what it asks for:
   - a data folder for its records and the uploaded models;
   - **listen tcp 8090** for the public portal;
   - uploads of up to 512 MiB for models, projects and G-code;
   - following, starting and cancelling the prints it sends;
   - calls to Materials and Server slicing;
   - the mail server, and your SpoolSync server if you set one, as outside
     connections.

Then open its **Settings** and set at least `service_name`, `portal_url`,
`allowed_domains` and the `smtp_*` keys. The **Materials & setup** tab on the
Print requests page shows whether the portal, the mail server, the cameras and
the other extensions work.

The portal is at `http://<server>:8090/`.

## 5. Add printers

Add each printer from **Add a printer** in Connect, then approve it. Add a
printer's camera on its Cameras tab for the snapshots on tracking pages.

## Behind HTTPS

Put a reverse proxy (Caddy, nginx, Traefik) in front of port 8090 for an
address such as `https://print.example.com`. Make it send
`X-Forwarded-Proto: https`, and set `portal_url` to that address. The portal
then marks its sign-in cookie secure.

## Update the extension

Copy the new release folder over `print-requests/` on the server, and press
**Update** on the extension's card in Settings → Extensions. Records stay.

## Back up

The extension keeps everything in the `prusa-connect_prusa_connect_data`
volume, under `module-data/print-requests`. Back up that volume, and
`prusa-connect_prusa_connect_config` for Connect itself.
