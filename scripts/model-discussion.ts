// Triages a new thread in the Models Discussions category.
// Matches the submitted model, model number, or CHIDs against src/data/status.json and
// worker/models.json, warns if sensitive data (MSDM or DTS serial-number) was pasted, and posts
// either the model's current board status or a starter data/models.yaml entry for new models.
//
//   node scripts/model-discussion.ts --discussion 29          prints the triage comment
//   node scripts/model-discussion.ts --comment                posts on the event discussion (CI)
//   node scripts/model-discussion.ts --discussion 29 --comment posts on discussion #29

import { execFileSync } from 'node:child_process';
import { readFileSync, realpathSync } from 'node:fs';

const SITE = 'https://arewearmyet.com';
const REPO = 'birkskyum/arewearmyet';
export const MARKER = '<!-- arewearmyet:triage -->';

export type StatusModel = {
  id: string;
  vendor: string;
  name: string;
  generation?: string;
  modelNumbers?: string[];
  chips?: string[];
  bootable?: string;
  outcome?: string;
  discussion?: string | null;
  omarchy?: {
    deviceTree?: string | null;
    ids?: string | null;
    firmware?: string | null;
    firmwareChannel?: string | null;
  } | string;
  upstream?: {
    deviceTree?: string | null;
    ids?: string | null;
    firmware?: string | null;
    acpi?: string | null;
  };
};

export type StatusData = {
  models: StatusModel[];
  nvidia?: StatusModel[];
};

export type WorkerModels = {
  chids: Record<string, number[]>;
  models: { id: string; vendor: string; name: string; modelNumbers?: string[] }[];
};

export type DiscussionInput = {
  title: string;
  url: string;
  body: string;
};

export type Extracted = {
  fields: Record<string, string>;
  runs: string[];
  firmwareCodes: string[];
  hardwareReports: string[];
  chids: string[];
  sensitiveWarnings: string[];
};

export type Match = {
  model: StatusModel;
  by: 'chid' | 'model-number' | 'name';
  nvidia: boolean;
};

const FIELD_MAP: Record<string, string> = {
  model: 'model',
  laptop: 'model',
  'model number': 'modelNumber',
  processor: 'chip',
  distro: 'distro',
  booting: 'boots',
  'test run (hw-test)': 'run',
  'test run (omarchy)': 'run',
  'hardware report (windows)': 'report',
  'firmware report code (optional)': 'firmwareCode',
  'hardware ids': 'hwids',
  'device tree it boots with (linux)': 'devicetree',
  'acpi tables (optional)': 'acpi',
  'driver download': 'drivers',
  'notes (optional)': 'notes',
  testing: 'tester',
};

/** Splits a GitHub YAML form's rendered Markdown body into normalized field values. */
export function parseForm(body: string): Record<string, string> {
  const fields: Record<string, string> = {};
  const lines = body.replace(/\r\n/g, '\n').split('\n');
  let key: string | null = null;
  let buf: string[] = [];

  const flush = () => {
    if (!key) return;
    const value = buf.join('\n').trim();
    if (value && value !== '_No response_') fields[key] = value;
  };

  for (const line of lines) {
    const heading = line.match(/^###\s+(.+?)\s*$/);
    if (heading) {
      flush();
      key = FIELD_MAP[heading[1].toLowerCase()] ?? null;
      buf = [];
    } else if (key) {
      buf.push(line);
    }
  }
  flush();
  return fields;
}

const unique = (items: Iterable<string>) => [...new Set(items)];

/** Extracts structured IDs, links, CHIDs, and accidental sensitive-data markers from a discussion. */
export function extractFacts(title: string, body: string): Extracted {
  const fields = parseForm(body);
  const full = `${title}\n${body}`;
  const runs = unique(full.match(/\bRUN-[0-9A-Z]{10}\b/g) ?? []);
  const firmwareCodes = unique(full.match(/\bFW-[0-9A-Z]{10}\b/g) ?? []);
  const hardwareReports = unique(full.match(/https:\/\/github\.com\/turbineBMW\/omarchy-hardware-reports\/(?:issues|pull)\/\d+/g) ?? []);
  const chids = unique((full.match(/\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b/gi) ?? []).map((u) => u.toLowerCase()));

  const sensitiveWarnings: string[] = [];
  if (/\bMSDM(?:\.dat|\.aml|\.dsl)?\b/.test(fields.acpi ?? '') || /Signature\s*:\s*"?MSDM"?/i.test(body)) {
    sensitiveWarnings.push('An `MSDM` ACPI table appears to be mentioned or attached. `MSDM` holds the Windows product key and should be removed from public posts.');
  }
  if (/^\s*serial-number\s*=\s*"[^"]{3,}"\s*;/m.test(body)) {
    sensitiveWarnings.push('A device tree `serial-number` property appears in this post. Consider removing that line.');
  }

  return { fields, runs, firmwareCodes, hardwareReports, chids, sensitiveWarnings };
}

const norm = (text: string) => text.toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim();

/** Matches the discussion to an existing board entry by CHID, model number, or vendor+name. */
export function matchModel(extracted: Extracted, title: string, status: StatusData, worker?: WorkerModels): Match | null {
  const all: { model: StatusModel; nvidia: boolean }[] = [
    ...status.models.map((model) => ({ model, nvidia: false })),
    ...(status.nvidia ?? []).map((model) => ({ model, nvidia: true })),
  ];
  const byId = new Map(all.map((entry) => [entry.model.id, entry]));

  // 1. Exact CHID match via worker/models.json (ignoring broad family CHIDs shared by >3 models)
  if (worker && extracted.chids.length > 0) {
    const scores = new Map<string, number>();
    for (const chid of extracted.chids) {
      const indices = worker.chids[chid];
      if (!indices || indices.length === 0 || indices.length > 3) continue;
      for (const idx of indices) {
        const target = worker.models[idx];
        if (!target) continue;
        scores.set(target.id, (scores.get(target.id) ?? 0) + (indices.length === 1 ? 3 : 1));
      }
    }
    const ranked = [...scores.entries()].sort((a, b) => b[1] - a[1]);
    if (ranked.length > 0 && (ranked.length === 1 || ranked[0][1] > ranked[1][1])) {
      const hit = byId.get(ranked[0][0]);
      if (hit) return { ...hit, by: 'chid' };
    }
  }

  // 2. Model number match (prefer longest matching model number >= 4 chars)
  const identityText = [title, extracted.fields.model, extracted.fields.modelNumber].filter(Boolean).join(' ').toLowerCase();
  const numberHits: { entry: { model: StatusModel; nvidia: boolean }; len: number }[] = [];
  for (const entry of all) {
    let best = 0;
    for (const num of entry.model.modelNumbers ?? []) {
      const clean = num.trim().toLowerCase();
      if (clean.length < 4) continue;
      const escaped = clean.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
      const pattern = new RegExp(`(?:^|[^a-z0-9])${escaped}(?:$|[^a-z0-9]|-[a-z0-9]+)`, 'i');
      if (pattern.test(identityText) && clean.length > best) best = clean.length;
    }
    if (best > 0) numberHits.push({ entry, len: best });
  }
  numberHits.sort((a, b) => b.len - a.len);
  if (numberHits.length > 0 && (numberHits.length === 1 || numberHits[0].len > numberHits[1].len)) {
    return { ...numberHits[0].entry, by: 'model-number' };
  }

  // 3. Vendor + model name token match
  const haystack = new Set(norm(identityText).split(' ').filter(Boolean));
  const nameHits: { entry: { model: StatusModel; nvidia: boolean }; score: number }[] = [];
  for (const entry of all) {
    const vendorTokens = norm(entry.model.vendor).split(' ').filter(Boolean);
    const nameTokens = norm(entry.model.name).split(' ').filter(Boolean);
    if (!vendorTokens.length || !nameTokens.length) continue;
    if (!vendorTokens.every((t) => haystack.has(t))) continue;
    if (nameTokens.every((t) => haystack.has(t))) {
      nameHits.push({ entry, score: vendorTokens.length + nameTokens.length });
    }
  }
  nameHits.sort((a, b) => b.score - a.score);
  if (nameHits.length > 0 && (nameHits.length === 1 || nameHits[0].score > nameHits[1].score)) {
    return { ...nameHits[0].entry, by: 'name' };
  }

  return null;
}

const KNOWN_VENDORS = ['ASUS', 'Acer', 'Dell', 'HP', 'Huawei', 'Lenovo', 'MSI', 'Microsoft', 'Medion', 'Samsung', 'Xiaomi'];

function splitVendorName(raw: string): { vendor: string; name: string } {
  const clean = raw.trim();
  for (const vendor of KNOWN_VENDORS) {
    if (clean.toLowerCase().startsWith(vendor.toLowerCase() + ' ')) {
      return { vendor, name: clean.slice(vendor.length).trim() };
    }
  }
  const [first, ...rest] = clean.split(/\s+/);
  return { vendor: first || 'Vendor', name: rest.join(' ') || clean || 'Model' };
}

function guessGeneration(chip: string): string {
  const c = chip.toLowerCase();
  if (/\bgb10\b/.test(c)) return 'gb10';
  if (/\bn1x\b|\bn1\b|nvidia/.test(c)) return 'n1x';
  if (/\bx2[ep]?\b|glymur|mahua|kalambo/.test(c)) return 'x2';
  if (/\b8cx\b|sc8280|sc8180/.test(c)) return '8cx';
  if (/\b7c\b|sc7180|sc7280/.test(c)) return '7c';
  if (/\b850\b|\b835\b|sdm850|msm8998/.test(c)) return '835-850';
  return 'x1';
}

function slug(parts: string[]): string {
  return parts
    .join(' ')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .replace(/-{2,}/g, '-');
}

function yamlString(value: string): string {
  return JSON.stringify(value);
}

/** Builds a starter YAML block for data/models.yaml when a discussion is for an unlisted model. */
export function starterYaml(discussion: DiscussionInput, extracted: Extracted): string {
  const rawModel = extracted.fields.model || discussion.title;
  const { vendor, name } = splitVendorName(rawModel);
  const modelNumber = (extracted.fields.modelNumber ?? '').split(/[\s,/|]+/).filter(Boolean)[0] ?? '';
  const chip = extracted.fields.chip?.trim() ?? '';
  const idParts = [vendor, name];
  if (modelNumber && !name.toLowerCase().includes(modelNumber.toLowerCase())) idParts.push(modelNumber);
  const id = slug(idParts) || 'new-model';
  const generation = guessGeneration(chip);

  const lines = [
    `- id: ${id}`,
    `  vendor: ${yamlString(vendor)}`,
    `  name: ${yamlString(name)}`,
    `  generation: ${generation}`,
  ];
  if (modelNumber) lines.push(`  model_numbers: [${yamlString(modelNumber)}]`);
  if (chip) lines.push(`  chips: [${yamlString(chip)}]`);
  lines.push(`  discussion: ${yamlString(discussion.url)}`);
  const sources = [discussion.url, ...extracted.hardwareReports];
  lines.push('  sources:');
  for (const src of sources) lines.push(`    - ${src}`);
  return lines.join('\n');
}

function summaryLine(extracted: Extracted): string[] {
  const items: string[] = [];
  if (extracted.runs.length) items.push(`Test run: ${extracted.runs.map((r) => `\`${r}\``).join(', ')}`);
  if (extracted.firmwareCodes.length) items.push(`Firmware drop: ${extracted.firmwareCodes.map((c) => `\`${c}\``).join(', ')}`);
  if (extracted.hardwareReports.length) items.push(`Hardware report: ${extracted.hardwareReports.join(', ')}`);
  if (extracted.chids.length) items.push(`Hardware IDs: ${extracted.chids.length} CHID${extracted.chids.length === 1 ? '' : 's'} detected`);
  return items;
}

/** Renders the automated triage comment for a Models discussion. */
export function renderTriage(discussion: DiscussionInput, status: StatusData, worker?: WorkerModels): string {
  const extracted = extractFacts(discussion.title, discussion.body);
  const match = matchModel(extracted, discussion.title, status, worker);
  const lines: string[] = [MARKER];

  if (extracted.sensitiveWarnings.length > 0) {
    lines.push('> [!WARNING]');
    for (const warn of extracted.sensitiveWarnings) lines.push(`> ${warn}`);
    lines.push('');
  }

  const detected = summaryLine(extracted);

  if (match) {
    const { model, by, nvidia } = match;
    const page = `${SITE}/models/${model.id}`;
    const how = by === 'chid' ? 'hardware ID' : by === 'model-number' ? 'model number' : 'model name';
    lines.push(`Matched **[${model.vendor} ${model.name}](${page})** on the board (by ${how}).`, '');

    if (!nvidia) {
      const om = typeof model.omarchy === 'object' && model.omarchy ? model.omarchy : undefined;
      const up = model.upstream;
      const pieces = [
        model.bootable ? `Bootable: \`${model.bootable}\`` : null,
        om?.deviceTree ? `Omarchy tree: \`${om.deviceTree}\`` : 'Omarchy tree: none yet',
        om?.ids ? `HWIDs: \`${om.ids}\`` : null,
        om?.firmware ? `Firmware: \`${om.firmware}\`` : null,
        up?.acpi ? `ACPI: \`${up.acpi}\`` : null,
      ].filter(Boolean);
      if (pieces.length) lines.push(`Current status: ${pieces.join(' · ')}`, '');

      if (model.discussion && model.discussion !== discussion.url) {
        lines.push(`There is also an existing thread linked on the model's page: ${model.discussion}`, '');
      }

      const next: string[] = [];
      if (om?.deviceTree && extracted.runs.length === 0) {
        next.push('If Linux boots on this machine, running `hw-test` (`curl -fsSL https://arewearmyet.com/install.sh | sh && hw-test`) puts per-feature results straight onto the model page.');
      }
      if (!om?.deviceTree && up?.acpi === 'none' && extracted.hardwareReports.length === 0) {
        next.push(`This model does not have an ACPI dump yet. If it still has Windows, the [Omarchy Arm Installer](${SITE}/docs/help#windows) can collect and submit the hardware report.`);
      }
      if (next.length) lines.push(...next, '');
    } else if (extracted.runs.length === 0) {
      lines.push('If Linux boots on this machine, running `hw-test` (`curl -fsSL https://arewearmyet.com/install.sh | sh && hw-test`) puts per-feature results straight onto the model page.', '');
    }

    if (detected.length) {
      lines.push('Detected in this post:');
      for (const item of detected) lines.push(`- ${item}`);
    }
  } else {
    lines.push("Thanks for the report. This model doesn't match an entry on [arewearmyet.com](https://arewearmyet.com) yet.", '');
    if (detected.length) {
      lines.push('Detected in this post:');
      for (const item of detected) lines.push(`- ${item}`);
      lines.push('');
    }
    if (extracted.hardwareReports.length === 0 && extracted.chids.length === 0 && !extracted.fields.devicetree) {
      lines.push(`If you still have Windows on it, the [Omarchy Arm Installer](${SITE}/docs/help#windows) collects the ACPI tables, hardware IDs, and firmware list automatically. If it already boots Linux, see [Already on Linux](${SITE}/docs/help#linux).`, '');
    }
    lines.push(
      '<details>',
      '<summary>Starter entry for <code>data/models.yaml</code></summary>',
      '',
      '```yaml',
      starterYaml(discussion, extracted),
      '```',
      '',
      '</details>',
    );
  }

  return lines.join('\n').trim() + '\n';
}

function gh(args: string[]): string {
  return execFileSync('gh', args, { encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
}

type GqlDiscussion = {
  id: string;
  title: string;
  url: string;
  body: string;
  comments: { nodes: { body: string }[] };
};

function fetchDiscussion(number: number): GqlDiscussion {
  const [owner, name] = REPO.split('/');
  const query = `query($owner:String!,$name:String!,$number:Int!){repository(owner:$owner,name:$name){discussion(number:$number){id title url body comments(first:50){nodes{body}}}}}`;
  const raw = gh(['api', 'graphql', '-f', `query=${query}`, '-f', `owner=${owner}`, '-f', `name=${name}`, '-F', `number=${number}`]);
  const discussion = JSON.parse(raw).data?.repository?.discussion as GqlDiscussion | null;
  if (!discussion) throw new Error(`Discussion #${number} not found in ${REPO}`);
  return discussion;
}

function postComment(discussionId: string, body: string) {
  const mutation = `mutation($id:ID!,$body:String!){addDiscussionComment(input:{discussionId:$id,body:$body}){comment{url}}}`;
  const raw = gh(['api', 'graphql', '-f', `query=${mutation}`, '-f', `id=${discussionId}`, '-f', `body=${body}`]);
  return JSON.parse(raw).data?.addDiscussionComment?.comment?.url as string;
}

function main() {
  const args = process.argv.slice(2);
  const doComment = args.includes('--comment');
  const numIdx = args.indexOf('--discussion');
  let discussionNumber: number | null = numIdx >= 0 ? Number(args[numIdx + 1]) : null;

  if (!discussionNumber && process.env.GITHUB_EVENT_PATH) {
    const event = JSON.parse(readFileSync(process.env.GITHUB_EVENT_PATH, 'utf8'));
    if (event.discussion?.number) discussionNumber = Number(event.discussion.number);
  }
  if (!discussionNumber || Number.isNaN(discussionNumber)) {
    throw new Error('Pass --discussion <number> or set GITHUB_EVENT_PATH.');
  }

  const status = JSON.parse(readFileSync('src/data/status.json', 'utf8')) as StatusData;
  const worker = JSON.parse(readFileSync('worker/models.json', 'utf8')) as WorkerModels;
  const discussion = fetchDiscussion(discussionNumber);
  const comment = renderTriage(discussion, status, worker);

  if (!doComment) {
    console.log(comment);
    return;
  }
  if (discussion.comments.nodes.some((c) => c.body.includes(MARKER))) {
    console.log(`Discussion #${discussionNumber} already has a triage comment.`);
    return;
  }
  if (discussion.comments.nodes.length > 0 && !args.includes('--force')) {
    console.log(`Discussion #${discussionNumber} already has comments; skipping automated triage (pass --force to override).`);
    return;
  }
  const url = postComment(discussion.id, comment);
  console.log(`Posted triage comment: ${url}`);
}

if (process.argv[1] && realpathSync(process.argv[1]) === import.meta.filename) main();
