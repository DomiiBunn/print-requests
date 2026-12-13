// Records shaped as the module's routes answer them, with neutral example
// data. Each builder takes the fields a test cares about.
import type { Device } from '@prusa/connect-ui/domain';

import type {
  Bed,
  BedPart,
  Candidate,
  Choice,
  Entry,
  FileView,
  FormAnswer,
  FormField,
  FormSpec,
  Part,
  RequestView,
  Status,
  Summary,
} from '../lib/types';

export const WHEN = '2026-11-02T09:30:00Z';

export const summary = (over: Partial<Summary> = {}): Summary => ({
  id: 'r1',
  label: 'PR-1',
  name: 'Alice Example',
  email: 'alice@example.edu',
  group: 'Design team',
  title: 'Bracket for the shelf',
  status: 'submitted',
  materials: ['PLA Orange'],
  files: 1,
  printed: 0,
  total: 1,
  waiting: 1,
  created_at: WHEN,
  updated_at: WHEN,
  ...over,
});

export const part = (over: Partial<Part> = {}): Part => ({
  id: 'p1',
  file_id: 'f1',
  name: 'bracket.stl',
  copy: 1,
  status: 'waiting',
  prints: 0,
  ...over,
});

export const file = (over: Partial<FileView> = {}): FileView => ({
  id: 'f1',
  name: 'bracket.stl',
  size: 250 * 1024,
  added_by: 'requester',
  added_at: WHEN,
  ...over,
});

export const entry = (over: Partial<Entry> = {}): Entry => ({
  at: WHEN,
  who: 'requester',
  kind: 'comment',
  text: 'Thanks!',
  ...over,
});

export const request = (over: Partial<RequestView> = {}): RequestView => ({
  id: 'r1',
  label: 'PR-1',
  number: 1,
  email: 'alice@example.edu',
  name: 'Alice Example',
  group: 'Design team',
  title: 'Bracket for the shelf',
  status: 'submitted',
  status_label: 'New',
  options: { materials: ['PLA Orange'] },
  answers: [],
  files: [file()],
  parts: [part()],
  printed: 0,
  total: 1,
  timeline: [],
  next: ['approved', 'changes', 'rejected'],
  created_at: WHEN,
  updated_at: WHEN,
  ...over,
});

export const choice = (over: Partial<Choice> = {}): Choice => ({
  name: 'PLA Orange',
  type: 'PLA',
  color: '#fa6831ff',
  in_stock: true,
  ...over,
});

export const bedPart = (over: Partial<BedPart> = {}): BedPart => ({
  request_id: 'r1',
  part_id: 'p1',
  label: 'PR-1',
  title: 'Bracket for the shelf',
  requester: 'Alice Example',
  name: 'bracket.stl',
  copy: 1,
  status: 'planned',
  request_status: 'approved',
  choices: ['PLA Orange'],
  ...over,
});

export const bed = (over: Partial<Bed> = {}): Bed => ({
  id: 'b1',
  name: 'Bed 1',
  status: 'draft',
  parts: [bedPart()],
  created_by: 'user:staff',
  created_at: WHEN,
  updated_at: WHEN,
  ...over,
});

export const candidate = (over: Partial<Candidate> = {}): Candidate => ({
  request_id: 'r1',
  label: 'PR-1',
  title: 'Bracket for the shelf',
  requester: 'Alice Example',
  part: part(),
  choices: ['PLA Orange'],
  first: true,
  options: { materials: ['PLA Orange'] },
  ...over,
});

export const status = (over: Partial<Status> = {}): Status => ({
  version: '1.2.3',
  portal_port: 8090,
  portal_url: 'https://print.example.edu',
  portal_error: '',
  mail: true,
  sign_in: true,
  mail_error: '',
  confirming: true,
  allowed_domains: ['example.edu'],
  cameras: true,
  materials: true,
  materials_note: '',
  materials_source: 'materials',
  estimates: true,
  estimates_note: '',
  profile: null,
  ...over,
});

export const field = (over: Partial<FormField> = {}): FormField => ({
  id: 'course',
  type: 'text',
  scope: 'request',
  label: 'Course',
  ...over,
});

export const formSpec = (over: Partial<FormSpec> = {}): FormSpec => ({
  title: 'Request a print',
  intro: 'Send your models.',
  terms: '',
  fields: [
    field({ id: 'title', label: 'Title', builtin: true, required: true }),
    field({ id: 'course', label: 'Course', help: 'Which course is it for?' }),
    field({ id: 'team', label: 'Team' }),
    field({
      id: 'layer_height',
      type: 'select',
      scope: 'part',
      label: 'Layer height',
      builtin: true,
      options: [
        { value: '0.15', label: 'Fine' },
        { value: '0.2', label: 'Normal' },
      ],
    }),
    field({ id: 'colour_note', scope: 'part', label: 'Colour note' }),
  ],
  ...over,
});

export const formAnswer = (over: Partial<FormAnswer> = {}): FormAnswer => ({
  form: formSpec(),
  default: formSpec({ title: 'Default form', fields: [field({ id: 'title', label: 'Title', builtin: true })] }),
  types: ['text', 'textarea', 'number', 'select', 'multiselect', 'checkbox', 'date', 'email', 'url', 'material'],
  supports: ['none', 'everywhere', 'buildplate', 'blockers'],
  estimates: true,
  estimates_note: '',
  ...over,
});

/** A printer of the fleet, idle and connected unless told otherwise. */
export const device = (over: Partial<Device> & { state?: Record<string, unknown> } = {}): Device =>
  ({
    id: 'd1',
    name: 'Printer One',
    model: 'MK4S',
    connected: true,
    capabilities: ['core.command.cancel_object'],
    state: { '/state': 'IDLE' },
    ...over,
  }) as Device;
