// The shapes the module's routes answer, as internal/app writes them.

export interface Options {
  materials: string[];
  needed_by?: string;
  notes?: string;
}

/** One answered question, kept with the label it had. */
export interface Answer {
  id: string;
  label: string;
  type: string;
  value: unknown;
  text: string;
  board?: boolean;
}

/** How the requester asked one file to be printed. */
export interface PrintSettings {
  materials?: string[];
  layer_height?: string;
  infill?: string;
  supports?: string;
  copies: number;
  description?: string;
  answers?: Answer[];
  own?: boolean;
}

export type FieldType =
  | 'text' | 'textarea' | 'number' | 'select' | 'multiselect' | 'checkbox' | 'date' | 'email' | 'url' | 'material';

export interface FormOption {
  value: string;
  label: string;
}

export interface FormField {
  id: string;
  type: FieldType;
  scope: 'request' | 'part';
  builtin?: boolean;
  off?: boolean;
  label: string;
  help?: string;
  placeholder?: string;
  required?: boolean;
  options?: FormOption[];
  default?: string;
  min?: number;
  max?: number;
  step?: number;
  max_length?: number;
  pattern?: string;
  pattern_hint?: string;
  backups?: number;
  any?: string;
  board?: boolean;
}

export interface FormSpec {
  title: string;
  intro?: string;
  terms?: string;
  fields: FormField[];
}

export interface FormAnswer {
  form: FormSpec;
  default: FormSpec;
  types: FieldType[];
  supports: string[];
  estimates: boolean;
  estimates_note: string;
}

export interface Part {
  id: string;
  file_id?: string;
  name: string;
  copy: number;
  status: 'waiting' | 'planned' | 'printing' | 'review' | 'printed' | 'dropped';
  bed_id?: string;
  prints: number;
  materials?: string[];
  note?: string;
}

export interface Estimate {
  state: string;
  seconds?: number;
  grams?: number;
  detail?: string;
  by?: string;
  at: string;
}

export interface Entry {
  at: string;
  who: string;
  kind: 'status' | 'comment' | 'note' | 'system';
  text: string;
  status?: string;
}

export interface FileView {
  id: string;
  name: string;
  size: number;
  added_by?: string;
  added_at: string;
  settings?: PrintSettings;
  estimate?: Estimate;
}

export interface Summary {
  id: string;
  label: string;
  name: string;
  email: string;
  group: string;
  title: string;
  status: string;
  materials: string[];
  needed_by?: string;
  files: number;
  printed: number;
  total: number;
  waiting: number;
  estimate?: Estimate;
  assignee?: string;
  last_comment?: string;
  created_at: string;
  updated_at: string;
}

export interface RequestView {
  id: string;
  label: string;
  number: number;
  email: string;
  name: string;
  group: string;
  title: string;
  status: string;
  status_label: string;
  options: Options;
  answers: Answer[];
  files: FileView[];
  parts: Part[];
  printed: number;
  total: number;
  estimate?: Estimate;
  timeline: Entry[];
  assignee?: string;
  next: string[];
  created_at: string;
  updated_at: string;
}

export interface PartChange {
  id?: string;
  file_id?: string;
  name?: string;
  copies?: number;
  materials?: string[];
  dropped?: boolean;
  note?: string;
}

export interface Candidate {
  request_id: string;
  label: string;
  title: string;
  requester: string;
  needed_by?: string;
  part: Part;
  choices: string[];
  first: boolean;
  options: Options;
  settings?: PrintSettings;
}

export interface BedPart {
  request_id: string;
  part_id: string;
  object?: string;
  material?: string;
  result?: 'printed' | 'reprint' | 'dropped' | 'again' | '';
  cancelled?: boolean;
  label: string;
  title: string;
  requester: string;
  name: string;
  copy: number;
  needed_by?: string;
  status: string;
  request_status?: string;
  notes?: string;
  settings?: PrintSettings;
  choices: string[];
  description?: string;
  answers?: Answer[];
  object_id?: number;
  /** The part's file, for its 3D preview. */
  file_id?: string;
}

/** What an uploaded G-code or project does not agree on with the parts. */
export interface BedCheck {
  level: 'warning' | 'info';
  source: 'gcode' | 'project';
  text: string;
  parts?: string[];
}

export interface Bed {
  id: string;
  checks?: BedCheck[];
  name: string;
  status: 'draft' | 'prepared' | 'sending' | 'printing' | 'finished' | 'reviewed' | 'archived';
  material?: string;
  model?: string;
  gcode?: {
    name: string;
    size: number;
    seconds?: number;
    grams?: number;
    labels?: string[];
    /** The objects with their printer numbers and, when the slicer wrote them, their outlines. */
    objects?: { id: number; name: string; polygon?: [number, number][] }[];
    /** The printable area's outline in millimetres. */
    bed?: [number, number][];
  };
  project?: BedProject;
  parts: BedPart[];
  device?: string;
  job_id?: string;
  outcome?: string;
  objects?: { id: number; name: string; cancelled: boolean }[];
  note?: string;
  created_by: string;
  created_at: string;
  started_by?: string;
  started_at?: string;
  ended_at?: string;
  updated_at: string;
}

/** The PrusaSlicer project of a bed. */
export interface BedProject {
  name: string;
  size: number;
  generated: boolean;
  by: string;
  at: string;
  skipped?: string[];
  outside?: string[];
}

export interface BedInput {
  name: string;
  material: string;
  note: string;
  parts: { request_id: string; part_id: string; object?: string }[];
}

export interface Choice {
  name: string;
  label?: string;
  id?: string;
  photo?: boolean;
  url?: string;
  type?: string;
  color?: string;
  spools?: number;
  grams?: number;
  loaded?: number;
  in_stock: boolean;
  note?: string;
}

export interface Catalog {
  ready: boolean;
  detail?: string;
  choices: Choice[];
}

/** The kept value of the material choice that leaves it to staff. */
export const ANY_MATERIAL = '*';

/** What people read for a kept material name. */
export const materialLabel = (name: string, choice?: Choice): string => choice?.label || (name === ANY_MATERIAL ? 'No preference' : name);

export interface Status {
  version: string;
  portal_port: number;
  portal_url: string;
  portal_error: string;
  mail: boolean;
  /** Whether e-mail sign-in and mailed links are on: a mail server and portal_url. */
  sign_in: boolean;
  mail_error: string;
  confirming: boolean;
  allowed_domains: string[];
  cameras: boolean;
  materials: boolean;
  materials_note: string;
  /** Where the materials come from: Prusa's Materials extension, or SpoolSync with spoolsync_url set. */
  materials_source: 'materials' | 'spoolsync';
  estimates: boolean;
  estimates_note: string;
  profile?: { name: string; summary: string; by: string; at: string } | null;
}

export const STATUS_LABEL: Record<string, string> = {
  unconfirmed: 'Awaiting e-mail',
  submitted: 'New',
  changes: 'Changes asked',
  approved: 'Approved',
  printing: 'Printing',
  ready: 'Ready for pickup',
  picked_up: 'Picked up',
  completed: 'Completed',
  rejected: 'Rejected',
  canceled: 'Canceled',
};

export const DECISION_LABEL: Record<string, string> = {
  submitted: 'Back to new',
  approved: 'Approve',
  changes: 'Ask for changes',
  rejected: 'Reject',
  canceled: 'Cancel',
  ready: 'Mark ready',
  picked_up: 'Picked up',
};

/** What a decision reads as from the status a request is in: approving a
 * finished request reopens it so a part can print again. */
export const decisionLabel = (next: string, from: string): string =>
  next === 'approved' && ['ready', 'picked_up', 'completed'].includes(from)
    ? 'Reopen to reprint'
    : next === 'submitted' && from === 'unconfirmed'
      ? 'Confirm for them'
      : (DECISION_LABEL[next] ?? next);

export const statusTone = (status: string): 'default' | 'success' | 'warning' | 'info' | 'destructive' | 'secondary' => {
  switch (status) {
    case 'ready':
      return 'success';
    case 'changes':
    case 'unconfirmed':
      return 'warning';
    case 'rejected':
      return 'destructive';
    case 'completed':
      return 'success';
    case 'picked_up':
    case 'canceled':
      return 'secondary';
    case 'printing':
    case 'approved':
      return 'info';
    default:
      return 'default';
  }
};

export const formatDuration = (seconds?: number): string => {
  if (!seconds) return '—';
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  return h ? `${h} h ${String(m).padStart(2, '0')} m` : `${Math.max(m, 1)} m`;
};

export const formatWhen = (iso?: string): string =>
  iso ? new Date(iso).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' }) : '';

export const formatSize = (bytes: number): string =>
  bytes < 1 << 20 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / (1 << 20)).toFixed(1)} MB`;

/** The few print settings staff slice by, in one line. */
export const settingsLine = (settings?: PrintSettings): string => {
  if (!settings) return '';
  const out: string[] = [];
  if (settings.layer_height) out.push(`${settings.layer_height} mm`);
  if (settings.infill) out.push(`${settings.infill}% infill`);
  if (settings.supports) out.push(SUPPORTS_LABEL[settings.supports] ?? settings.supports);
  if (settings.copies > 1) out.push(`×${settings.copies}`);
  return out.join(' · ');
};

export const SUPPORTS_LABEL: Record<string, string> = {
  none: 'No supports',
  everywhere: 'Supports everywhere',
  buildplate: 'Supports from the build plate',
  blockers: 'Support blockers (see note)',
};

export const partLabel = (part: Pick<Part, 'name' | 'copy'>): string => (part.copy > 1 ? `${part.name} #${part.copy}` : part.name);

/** A model's 3D preview, as the mesh routes answer it. */
export interface PreviewMesh {
  vertices: number[];
  triangles: number[];
  parts: { name?: string; triangles: number }[];
  bounds: { x: number; y: number; z: number };
  simplified: boolean;
  triangles_total: number;
}

/** A model's size, such as "120 × 80 × 40 mm". */
export const sizeLine = (b: { x: number; y: number; z: number }): string =>
  `${Math.round(b.x)} × ${Math.round(b.y)} × ${Math.round(b.z)} mm`;

/**
 * Whether G-code sliced for one printer model suits a printer of this server.
 * PrusaSlicer writes models such as MK4S, COREONE or XL5; Connect names its
 * printers MK4S, CoreOne or XL. A model with more letters after the printer's
 * own (XL5 on an XL) fits; MK4 G-code on an MK4S does not.
 */
export const printerFit = (sliced?: string, printer?: string): 'match' | 'other' | 'unknown' => {
  const norm = (text?: string) => (text ?? '').toUpperCase().replace(/[^A-Z0-9]/g, '');
  // PrusaSlicer marks input-shaper profiles with IS: XLIS, XL5IS, MINIIS.
  const a = norm(sliced).replace(/(.{2,})IS$/, '$1');
  const b = norm(printer);
  if (!a || !b) return 'unknown';
  if (a === b || (a.startsWith(b) && /^\d+[A-Z]*$/.test(a.slice(b.length)))) return 'match';
  return 'other';
};

/**
 * Why a part on a bed that has not finished may not need printing: its request
 * is already done, or the part is printed or dropped. "" when it needs printing.
 */
export const stalePart = (part: { status: string; request_status?: string }, bedStatus: string): string => {
  if (!['draft', 'prepared', 'sending', 'printing'].includes(bedStatus)) return '';
  switch (part.request_status) {
    case 'ready':
      return 'Its request is already ready for pickup.';
    case 'picked_up':
      return 'Its request was already picked up.';
    case 'completed':
      return 'Its request is already completed.';
    case 'rejected':
      return 'Its request was not accepted.';
    case 'canceled':
      return 'Its request was canceled.';
  }
  if (part.status === 'printed') return 'This part is already printed.';
  if (part.status === 'dropped') return 'This part was dropped from its request.';
  return '';
};
