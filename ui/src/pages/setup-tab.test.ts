import { render, screen, waitFor, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import type { Catalog, Status } from '../lib/types';
import { holdFakeApi, NAMESPACE, ORIGIN, type FakeApi } from '../test/fake-api';
import { choice, status } from '../test/fixtures';
import { resetToasts, toastSpy } from '../test/toast';
import { pillTexts, settle } from '../test/ui';
import SetupTab from './setup-tab.svelte';

vi.mock('@prusa/connect-ui/primitives', async (importOriginal) =>
  (await import('../test/toast')).withToastSpy(await importOriginal<object>()),
);

/** The value cell of a status row, found by its label. */
const row = (label: string) => screen.getByText(label, { selector: 'dt > span' }).closest('dt')!.nextElementSibling as HTMLElement;
const note = (label: string) => screen.getByText(label, { selector: 'dt > span' }).nextElementSibling?.textContent ?? '';

describe('SetupTab', () => {
  let api: FakeApi;

  const show = async (over: Partial<Status> = {}, catalog: Catalog = { ready: true, choices: [] }) => {
    api.status.mockResolvedValue(status(over));
    api.materials.mockResolvedValue({ catalog, any_material: '*' });
    const view = render(SetupTab);
    await settle();
    return view;
  };

  beforeEach(() => {
    resetToasts();
    ({ api } = holdFakeApi());
  });

  it('stands a skeleton while the setup is read', () => {
    api.status.mockReturnValue(new Promise(() => undefined));
    render(SetupTab);

    expect(screen.getByLabelText('Reading the setup')).toBeInTheDocument();
  });

  it('says why the setup cannot be read', async () => {
    api.materials.mockRejectedValue({ problem: { detail: 'Materials extension is not answering.' } });
    render(SetupTab);

    expect(await screen.findByText('Materials extension is not answering.')).toBeInTheDocument();
    expect(screen.queryByLabelText('Reading the setup')).toBeNull();
  });

  describe('status rows', () => {
    it('links the request portal', async () => {
      await show();

      expect(within(row('Request portal')).getByRole('link', { name: 'https://print.example.edu' })).toHaveAttribute(
        'href',
        'https://print.example.edu',
      );
      expect(note('Request portal')).toBe('');
    });

    it('finds the portal by its port and asks for its address', async () => {
      await show({ portal_url: '', portal_port: 8090 });

      expect(within(row('Request portal')).getByRole('link')).toHaveAttribute('href', `http://${location.hostname}:8090`);
      expect(note('Request portal')).toBe('Set portal_url to the address requesters use. Every e-mailed link and every download link is built from it, so without it no sign-in or tracking mail is sent and staff cannot download files.');
    });

    it('says why the portal is not running', async () => {
      await show({ portal_error: 'Port 8090 is taken.' });

      expect(within(row('Request portal')).getByText('Port 8090 is taken.')).toBeInTheDocument();
      expect(within(row('Request portal')).queryByRole('link')).toBeNull();
    });

    it.each([
      [{ mail: true, sign_in: true, mail_error: '' }, 'On', ''],
      [
        { mail: false, sign_in: false, mail_error: '' },
        'Off',
        'Without a mail server nobody is told about changes and requesters cannot sign in; they use their tracking links. Set smtp_host and smtp_from.',
      ],
      [
        { mail: true, sign_in: false, mail_error: '' },
        'On',
        'The mail server is set, but with no portal_url no link is mailed and nobody can sign in. Set portal_url.',
      ],
      [{ mail: true, mail_error: 'SMTP refused the login.' }, 'Failing', 'SMTP refused the login.'],
    ])('draws e-mail %j as %s', async (over, badge, text) => {
      await show(over);

      expect(row('E-mail')).toHaveTextContent(badge);
      expect(note('E-mail')).toBe(text);
    });

    it('lists the allowed e-mail domains, or Any', async () => {
      const first = await show({ allowed_domains: ['example.edu', 'example.org'] });
      expect(row('Allowed e-mail domains')).toHaveTextContent('@example.edu, @example.org');
      first.unmount();

      await show({ allowed_domains: [] });
      expect(row('Allowed e-mail domains')).toHaveTextContent('Any');
    });

    it('says whether new requests wait for confirmation', async () => {
      const first = await show({ confirming: true });
      expect(row('New requests wait for e-mail confirmation')).toHaveTextContent('Yes');
      first.unmount();

      await show({ confirming: false });
      expect(row('New requests wait for e-mail confirmation')).toHaveTextContent('No');
    });

    it('says the camera snapshots are on', async () => {
      await show({ cameras: true });

      expect(row('Camera snapshots for requesters')).toHaveTextContent('On');
      expect(within(row('Camera snapshots for requesters')).queryByRole('link')).toBeNull();
      expect(note('Camera snapshots for requesters')).toMatch(/snapshot of the printer every 20 s/);
    });

    it('points to where to switch the camera snapshots on', async () => {
      await show({ cameras: false });

      const value = row('Camera snapshots for requesters');
      expect(value).toHaveTextContent('Off');
      expect(within(value).getByRole('link', { name: 'Create a token' })).toHaveAttribute('href', '/settings/tokens');
      expect(within(value).getByRole('link', { name: 'Paste it here' })).toHaveAttribute('href', `/settings/extensions/${NAMESPACE}`);
      expect(note('Camera snapshots for requesters')).toMatch(/camera_token setting/);
    });

    it('shows the version', async () => {
      await show({ version: '2.4.0' });

      expect(screen.getByText('print-requests 2.4.0. Built on Prusa Connect by Prusa Research.')).toBeInTheDocument();
    });

    it('gives the PrusaSlicer address to copy', async () => {
      await show();

      expect(screen.getByRole('textbox', { name: 'Address for PrusaSlicer' })).toHaveValue(
        `${ORIGIN}/api/v1/modules/${NAMESPACE}/prusaslicer/`,
      );
    });
  });

  describe('automatic estimates', () => {
    const card = () => screen.getByText('Automatic estimates').closest<HTMLElement>('[data-slot="card"]')!;
    const dropzone = (container: HTMLElement) => container.querySelector<HTMLInputElement>('input[type="file"]')!;

    it('says estimates work with the built-in profile', async () => {
      const { container } = await show({ estimates: true, estimates_note: 'Slicing with PrusaSlicer 2.9.' });

      expect(within(card()).getByText('Working')).toBeInTheDocument();
      expect(within(card()).getByText('Slicing with PrusaSlicer 2.9.')).toHaveClass('text-muted-foreground');
      expect(within(card()).getByText(/No profile is uploaded/)).toBeInTheDocument();
      expect(dropzone(container)).toHaveAccessibleName('Drop the exported .ini');
    });

    it('says why estimates are off', async () => {
      await show({ estimates: false, estimates_note: 'The Server slicing extension is not installed.' });

      expect(within(card()).getByText('Off')).toBeInTheDocument();
      expect(within(card()).getByText('The Server slicing extension is not installed.')).toHaveClass('text-warning-text');
    });

    it('describes the uploaded profile and goes back to the built-in one', async () => {
      const user = userEvent.setup();
      const { container } = await show({
        profile: { name: 'Our MK4S', summary: 'Original Prusa MK4S, 0.4 mm', by: 'user:dana', at: '2026-11-02T09:30:00Z' },
      });
      api.dropProfile.mockResolvedValue({});

      expect(within(card()).getByText('Our MK4S')).toBeInTheDocument();
      expect(within(card()).getByText('Original Prusa MK4S, 0.4 mm')).toBeInTheDocument();
      expect(within(card()).getByText(/ by dana$/)).toBeInTheDocument();
      expect(dropzone(container)).toHaveAccessibleName('Drop a new profile to replace it');

      api.status.mockResolvedValue(status());
      await user.click(screen.getByRole('button', { name: 'Use the built-in profile' }));

      expect(api.dropProfile).toHaveBeenCalledOnce();
      expect(await within(card()).findByText(/No profile is uploaded/)).toBeInTheDocument();
    });

    it('names a profile with no name of its own', async () => {
      await show({ profile: { name: '', summary: '', by: 'user:dana', at: '' } });

      expect(within(card()).getByText('profile.ini')).toBeInTheDocument();
    });

    it('uploads a dropped profile', async () => {
      const user = userEvent.setup();
      const { container } = await show();
      api.uploadProfile.mockResolvedValue({ name: 'Our MK4S', summary: '' });
      const ini = new File(['[print]'], 'config.ini');

      await user.upload(dropzone(container), ini);

      expect(api.uploadProfile).toHaveBeenCalledWith(ini);
      await waitFor(() => expect(toastSpy.success).toHaveBeenCalledWith('The profile is saved. New estimates slice with it.'));
      expect(api.status).toHaveBeenCalledTimes(2);
    });

    it('says why a profile was refused', async () => {
      const user = userEvent.setup();
      const { container } = await show();
      api.uploadProfile.mockRejectedValue({ problem: { detail: 'This is not a PrusaSlicer config.' } });

      await user.upload(dropzone(container), new File(['x'], 'notes.ini'));

      expect(await screen.findByText('This is not a PrusaSlicer config.')).toBeInTheDocument();
      expect(toastSpy.success).not.toHaveBeenCalled();
      expect(dropzone(container)).toBeEnabled();
    });

    it('says why the profile could not be dropped', async () => {
      const user = userEvent.setup();
      await show({ profile: { name: 'Ours', summary: '', by: 'user:dana', at: '' } });
      api.dropProfile.mockRejectedValue(new Error('Read-only storage.'));

      await user.click(screen.getByRole('button', { name: 'Use the built-in profile' }));

      expect(await screen.findByText('Read-only storage.')).toBeInTheDocument();
    });
  });

  describe('materials', () => {
    const card = () => screen.getByText('Materials', { selector: '[data-slot="card-title"]' }).closest<HTMLElement>('[data-slot="card"]')!;

    it('lists the materials in stock with their spools, weight, loaded spools and photo', async () => {
      await show(
        {},
        {
          ready: true,
          choices: [
            choice({ name: 'PLA Orange', id: 'm1', spools: 3, grams: 2450, loaded: 1, photo: true }),
            choice({ name: 'PETG Blue', id: 'm2', type: 'PETG', photo: false }),
            // A name with no entry in the Materials extension is not listed.
            choice({ name: '*' }),
          ],
        },
      );

      expect(within(card()).getByText('From Prusa Materials')).toBeInTheDocument();
      const rows = within(card()).getAllByRole('row').slice(1);
      expect(rows).toHaveLength(2);
      expect(within(rows[0]!).getAllByRole('cell').map((c) => c.textContent.trim()).slice(1, 4)).toEqual(['3', '2.5 kg', '1']);
      expect(pillTexts(rows[0]!)).toEqual(['PLA Orange']);
      expect(within(rows[0]!).getByRole('img', { name: 'Photo of PLA Orange' })).toHaveAttribute(
        'src',
        `${ORIGIN}/api/v1/modules/${NAMESPACE}/materials/images/m1`,
      );
      expect(within(rows[1]!).getAllByRole('cell').map((c) => c.textContent.trim()).slice(1, 5)).toEqual([
        '—',
        '—',
        '0',
        'None in the catalogue',
      ]);
    });

    it('says when no material is in stock, and why', async () => {
      await show({}, { ready: false, detail: 'The Materials extension is not installed.', choices: [] });

      expect(within(card()).getByText('None in stock')).toBeInTheDocument();
      expect(within(card()).getByText('The Materials extension is not installed.')).toBeInTheDocument();
      expect(within(card()).queryByRole('table')).toBeNull();
    });

    it('says the stock is from SpoolSync, with no photos and no Materials button', async () => {
      await show(
        { materials_source: 'spoolsync' },
        { ready: true, choices: [choice({ name: 'PLA Basic Black', id: 'f1', spools: 2, grams: 1600 })] },
      );

      expect(within(card()).getByText('From SpoolSync')).toBeInTheDocument();
      expect(within(card()).queryByRole('button', { name: 'Open Materials' })).toBeNull();
      expect(within(card()).queryByRole('columnheader', { name: 'Photo' })).toBeNull();
      expect(within(within(card()).getAllByRole('row')[1]!).getAllByRole('cell')).toHaveLength(4);
    });

    it('offers to open the Materials extension', async () => {
      await show();

      expect(within(card()).getByRole('button', { name: 'Open Materials' })).toBeInTheDocument();
    });
  });
});
