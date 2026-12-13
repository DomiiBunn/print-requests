<!--
  How the extension is set up: the portal, e-mail, automatic estimates with
  your PrusaSlicer profile, and the materials the form offers.
-->
<script lang="ts">
  import {
    Alert,
    AlertDescription,
    Badge,
    Button,
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
    CopyField,
    FileDropzone,
    KeyValueList,
    ListingSkeleton,
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
    toast,
  } from '@prusa/connect-ui/primitives';
  import ExternalIcon from '@lucide/svelte/icons/external-link';
  import { onMount } from 'svelte';

  import MaterialPill from '../components/material-pill.svelte';
  import { problemOf } from '../lib/api';
  import { heldApi, heldHost } from '../lib/host';
  import { formatWhen, type Catalog, type Status } from '../lib/types';

  const api = heldApi();
  const namespace = heldHost().namespace;

  let status = $state<Status | undefined>(undefined);
  let catalog = $state<Catalog | undefined>(undefined);
  let problem = $state('');
  let uploading = $state(false);

  const load = async () => {
    try {
      [status, { catalog }] = await Promise.all([api.status(), api.materials()]);
    } catch (error) {
      problem = problemOf(error);
    }
  };

  onMount(load);

  const portal = $derived(
    status?.portal_url || (status?.portal_port ? `http://${location.hostname}:${status.portal_port}` : ''),
  );

  const uploadProfile = async (files: File[]) => {
    const file = files[0];
    if (!file) return;
    uploading = true;
    problem = '';
    try {
      await api.uploadProfile(file);
      toast.success('The profile is saved. New estimates slice with it.');
      await load();
    } catch (error) {
      problem = problemOf(error);
    } finally {
      uploading = false;
    }
  };

  const dropProfile = async () => {
    try {
      await api.dropProfile();
      await load();
    } catch (error) {
      problem = problemOf(error);
    }
  };

  const spoolSync = $derived(status?.materials_source === 'spoolsync');

  const onOff = (on: boolean, failing = false) => (failing ? 'destructive' : on ? 'success' : 'secondary');
</script>

{#snippet row(label: string, note: string, value: import('svelte').Snippet)}
  <div class="flex flex-col gap-2 py-3 first:pt-0 last:pb-0 @md:flex-row @md:items-center @md:justify-between @md:gap-6">
    <dt class="flex min-w-0 flex-col gap-0.5">
      <span class="text-sm">{label}</span>
      {#if note}<span class="text-xs text-muted-foreground">{note}</span>{/if}
    </dt>
    <dd class="flex shrink-0 items-center gap-2 @md:justify-end">{@render value()}</dd>
  </div>
{/snippet}

{#snippet portalValue()}
  {#if status?.portal_error}
    <span class="text-sm text-destructive-text">{status.portal_error}</span>
  {:else if portal}
    <a class="text-sm text-link hover:underline" href={portal} target="_blank" rel="noopener">{portal}</a>
  {/if}
{/snippet}
{#snippet mailValue()}
  <Badge variant={onOff(status!.mail, !!status!.mail_error)}>{status!.mail_error ? 'Failing' : status!.mail ? 'On' : 'Off'}</Badge>
{/snippet}
{#snippet domainsValue()}
  <span class="text-sm">{status!.allowed_domains.length ? status!.allowed_domains.map((d) => '@' + d).join(', ') : 'Any'}</span>
{/snippet}
{#snippet confirmValue()}<Badge variant={onOff(status!.confirming)}>{status!.confirming ? 'Yes' : 'No'}</Badge>{/snippet}
{#snippet cameraValue()}
  <span class="flex flex-wrap items-center justify-end gap-2">
    {#if !status!.cameras}
      <a class="text-sm text-link hover:underline" href="/settings/tokens">Create a token</a>
      <a class="text-sm text-link hover:underline" href="/settings/extensions/{namespace}">Paste it here</a>
    {/if}
    <Badge variant={onOff(status!.cameras)}>{status!.cameras ? 'On' : 'Off'}</Badge>
  </span>
{/snippet}

<div class="flex flex-col gap-4">
  {#if problem}
    <Alert variant="destructive"><AlertDescription>{problem}</AlertDescription></Alert>
  {/if}

  {#if !status}
    {#if !problem}<ListingSkeleton label="Reading the setup" rows={6} />{/if}
  {:else}
    <div class="flex flex-col gap-4">
      <Card>
        <CardHeader>
          <CardTitle>Portal and e-mail</CardTitle>
          <CardDescription>Change these in the extension's settings, under Settings → Extensions → Print requests.</CardDescription>
        </CardHeader>
        <CardContent>
          <dl class="flex flex-col divide-y divide-border">
            {@render row('Request portal', status.portal_url ? '' : 'Set portal_url to the address requesters use. Every e-mailed link and every download link is built from it, so without it no sign-in or tracking mail is sent and staff cannot download files.', portalValue)}
            {@render row('E-mail', status.mail_error || (!status.mail ? 'Without a mail server nobody is told about changes and requesters cannot sign in; they use their tracking links. Set smtp_host and smtp_from.' : !status.sign_in ? 'The mail server is set, but with no portal_url no link is mailed and nobody can sign in. Set portal_url.' : ''), mailValue)}
            {@render row('Allowed e-mail domains', '', domainsValue)}
            {@render row('New requests wait for e-mail confirmation', '', confirmValue)}
            {@render row(
              'Camera snapshots for requesters',
              status.cameras
                ? 'While one of their parts prints, the tracking page shows a snapshot of the printer every 20 s.'
                : "To let requesters see the printer while their part prints, create a read-only API token in Settings → API credentials and paste it into this extension's camera_token setting.",
              cameraValue,
            )}
          </dl>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle class="flex items-center gap-2">
            Automatic estimates
            <Badge variant={status.estimates ? 'success' : 'warning'}>{status.estimates ? 'Working' : 'Off'}</Badge>
          </CardTitle>
          <CardDescription>
            Each model is sliced by Prusa's Server slicing extension with your profile and the part's layer height, infill and supports.
          </CardDescription>
        </CardHeader>
        <CardContent class="flex flex-col gap-4">
          {#if status.estimates_note}
            <p class="text-sm {status.estimates ? 'text-muted-foreground' : 'text-warning-text'}">{status.estimates_note}</p>
          {/if}
          {#if status.profile}
            <KeyValueList
              rows={[
                { id: 'name', label: 'Profile', value: status.profile.name || 'profile.ini' },
                { id: 'summary', label: 'Prints on', value: status.profile.summary },
                { id: 'at', label: 'Uploaded', value: `${formatWhen(status.profile.at)} by ${status.profile.by.replace(/^user:/, '')}` },
              ]}
            />
            <div class="flex gap-2">
              <Button variant="ghost" size="sm" onclick={dropProfile}>Use the built-in profile</Button>
            </div>
          {:else}
            <p class="text-sm">
              No profile is uploaded, so estimates use an approximate built-in MK4S profile. For real numbers, export your
              printer, print and filament settings from PrusaSlicer with <strong>File → Export → Export Config</strong> and drop the .ini here.
            </p>
          {/if}
          <FileDropzone
            compact
            accept=".ini,.txt,.config"
            label={uploading ? 'Uploading…' : status.profile ? 'Drop a new profile to replace it' : 'Drop the exported .ini'}
            disabled={uploading}
            onFiles={uploadProfile}
          />
        </CardContent>
      </Card>
    </div>

    <Card>
      <CardHeader>
        <CardTitle>PrusaSlicer</CardTitle>
        <CardDescription>
          Slice beds in PrusaSlicer 2.4 or later and send the G-code straight to the bed. Set this up once on each computer that slices.
        </CardDescription>
      </CardHeader>
      <CardContent class="flex flex-col gap-4">
        <ol class="flex list-decimal flex-col gap-2 ps-5 text-sm">
          <li>In PrusaSlicer, click <strong>Add physical printer</strong> next to the printer profile.</li>
          <li>Set <strong>Host type</strong> to <strong>PrusaLink</strong> and paste this address into <strong>Hostname, IP or URL</strong>:</li>
        </ol>
        <CopyField label="Address for PrusaSlicer" value={api.prusaSlicerUrl()} />
        <ol start="3" class="flex list-decimal flex-col gap-2 ps-5 text-sm">
          <li>
            Set <strong>Authorization type</strong> to <strong>API key</strong>. Create a key with the <strong>operate</strong> scope under
            <a class="text-link hover:underline" href="/settings/tokens">Settings → API credentials</a> and paste it.
          </li>
          <li>Click <strong>Test</strong>.</li>
          <li>
            On the Beds tab, press <strong>Open in PrusaSlicer</strong> on a bed. The file holds only the parts, each named after its request, with
            the infill, supports and layer height its requester asked for. PrusaSlicer opens it with the printer, print and filament presets you have
            selected, so choose the printer, then press <strong>A</strong> to arrange the parts for its bed.
          </li>
          <li>
            Slice it, then press <strong>Upload</strong>. The G-code lands on
            that bed; Upload and Print does the same and starts nothing, since staff send each bed to a printer from the Beds tab.
          </li>
          <li>To keep your changes for a reprint, save the project in PrusaSlicer and upload it on the bed.</li>
        </ol>
        <p class="text-xs text-muted-foreground">
          The G-code finds its bed by the start of its name, <code>bed-…</code>, which PrusaSlicer takes from the project's name. Keep it when you rename the file.
        </p>
      </CardContent>
    </Card>

    <Card>
      <CardHeader>
        <CardTitle class="flex items-center gap-2">
          Materials
          <Badge variant={catalog?.ready ? 'success' : 'warning'}>{catalog?.ready ? (spoolSync ? 'From SpoolSync' : 'From Prusa Materials') : 'None in stock'}</Badge>
        </CardTitle>
        {#if spoolSync}
          <CardDescription>
            The form offers every material with a spool in stock in the SpoolSync server at <code>spoolsync_url</code>, with
            its colour. Add spools and manage the stock there, and clear <code>spoolsync_url</code> to use Prusa's Materials
            extension instead.
          </CardDescription>
        {:else}
          <CardDescription>
            The form offers every material with a spool in stock in Prusa's Materials extension, with its colour and catalogue photo.
            Add spools and manage the stock there.
          </CardDescription>
          <div>
            <Button variant="secondary" size="sm" onclick={() => (location.href = '/m/com.github.aux.prusa3d.materials/materials')}>
              <ExternalIcon aria-hidden="true" /> Open Materials
            </Button>
          </div>
        {/if}
      </CardHeader>
      <CardContent class="flex flex-col gap-4">
        {#if catalog?.detail}
          <Alert variant="warning"><AlertDescription>{catalog.detail}</AlertDescription></Alert>
        {/if}
        {#if catalog && catalog.choices.some((c) => c.id)}
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Material</TableHead>
                <TableHead>Spools</TableHead>
                <TableHead>Left</TableHead>
                <TableHead>Loaded</TableHead>
                {#if !spoolSync}<TableHead>Photo</TableHead>{/if}
              </TableRow>
            </TableHeader>
            <TableBody>
              {#each catalog.choices.filter((c) => c.id) as c (c.name)}
                <TableRow>
                  <TableCell><MaterialPill name={c.name} choice={c} /></TableCell>
                  <TableCell class="tabular-nums">{c.spools ?? '—'}</TableCell>
                  <TableCell class="tabular-nums">{c.grams ? `${(c.grams / 1000).toFixed(1)} kg` : '—'}</TableCell>
                  <TableCell class="tabular-nums">{c.loaded ?? 0}</TableCell>
                  {#if !spoolSync}
                    <TableCell>
                      {#if c.photo && c.id}
                        <img src={api.imageUrl(c.id)} alt="Photo of {c.name}" class="size-9 rounded-input border border-border bg-white object-contain" loading="lazy" />
                      {:else}
                        <span class="text-xs text-muted-foreground">None in the catalogue</span>
                      {/if}
                    </TableCell>
                  {/if}
                </TableRow>
              {/each}
            </TableBody>
          </Table>
        {/if}
      </CardContent>
    </Card>

    <p class="text-xs text-muted-foreground">print-requests {status.version}. Built on Prusa Connect by Prusa Research.</p>
  {/if}
</div>
