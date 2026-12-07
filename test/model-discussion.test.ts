// Automated triage for new Models Discussions (scripts/model-discussion.ts).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  MARKER,
  extractFacts,
  matchModel,
  parseForm,
  renderTriage,
  type StatusData,
  type WorkerModels,
} from '../scripts/model-discussion.ts';

const status: StatusData = {
  models: [
    {
      id: 'asus-vivobook-14-x1407qa',
      vendor: 'ASUS',
      name: 'Vivobook 14',
      generation: 'x1',
      modelNumbers: ['X1407QA', 'F1407QA'],
      bootable: 'workaround',
      discussion: 'https://github.com/birkskyum/arewearmyet/discussions/35',
      omarchy: { deviceTree: 'stable', ids: 'stable', firmware: 'shipped' },
      upstream: { deviceTree: 'out-of-tree', ids: 'posted', firmware: 'download', acpi: 'collected' },
    },
    {
      id: 'lenovo-yoga-slim-7x-14q8x9',
      vendor: 'Lenovo',
      name: 'Yoga Slim 7x',
      generation: 'x1',
      modelNumbers: ['83ED'],
      bootable: 'works',
      omarchy: { deviceTree: 'stable', ids: 'stable', firmware: 'shipped' },
      upstream: { deviceTree: '6.11', ids: '257', firmware: 'shipped', acpi: 'collected' },
    },
  ],
  nvidia: [
    {
      id: 'asus-proart-p16-n1x',
      vendor: 'ASUS',
      name: 'ProArt P16',
      generation: 'n1x',
      modelNumbers: ['H7607NA'],
    },
  ],
};

const worker: WorkerModels = {
  chids: {
    '11111111-2222-3333-4444-555555555555': [0],
    'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee': [0, 1, 2, 3], // too broad (>3 models), ignored
  },
  models: [
    { id: 'asus-vivobook-14-x1407qa', vendor: 'ASUS', name: 'Vivobook 14', modelNumbers: ['X1407QA', 'F1407QA'] },
    { id: 'lenovo-yoga-slim-7x-14q8x9', vendor: 'Lenovo', name: 'Yoga Slim 7x', modelNumbers: ['83ED'] },
  ],
};

test('parses GitHub discussion form fields and skips _No response_', () => {
  const body = [
    '### Model',
    '',
    'ASUS Vivobook 14',
    '',
    '### Model number',
    '',
    'X1407QA-LY034W',
    '',
    '### Driver download',
    '',
    '_No response_',
    '',
    '### Firmware report code (optional)',
    '',
    'FW-K7Q2M9XH4P',
  ].join('\n');

  const fields = parseForm(body);
  assert.equal(fields.model, 'ASUS Vivobook 14');
  assert.equal(fields.modelNumber, 'X1407QA-LY034W');
  assert.equal(fields.drivers, undefined);
  assert.equal(fields.firmwareCode, 'FW-K7Q2M9XH4P');
});

test('matches an existing model by CHID and links its board page and existing discussion', () => {
  const discussion = {
    title: 'Vivobook report',
    url: 'https://github.com/birkskyum/arewearmyet/discussions/99',
    body: [
      '### Model',
      '',
      'Unknown laptop',
      '',
      '### Hardware IDs',
      '',
      '11111111-2222-3333-4444-555555555555',
      'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee',
      '',
      '### Test run (hw-test)',
      '',
      'RUN-K7Q2M9XH4P',
    ].join('\n'),
  };

  const facts = extractFacts(discussion.title, discussion.body);
  assert.deepEqual(facts.runs, ['RUN-K7Q2M9XH4P']);
  const match = matchModel(facts, discussion.title, status, worker);
  assert.equal(match?.model.id, 'asus-vivobook-14-x1407qa');
  assert.equal(match?.by, 'chid');

  const comment = renderTriage(discussion, status, worker);
  assert.ok(comment.startsWith(MARKER));
  assert.match(comment, /https:\/\/arewearmyet\.com\/models\/asus-vivobook-14-x1407qa/);
  assert.match(comment, /by hardware ID/);
  assert.match(comment, /discussions\/35/);
  assert.match(comment, /`RUN-K7Q2M9XH4P`/);
});

test('matches by model number variant suffix', () => {
  const body = '### Model\n\nAsus Vivobook 14\n\n### Model number\n\nX1407QA-LY034W\n';
  const facts = extractFacts('Asus Vivobook 14', body);
  const match = matchModel(facts, 'Asus Vivobook 14', status, worker);
  assert.equal(match?.model.id, 'asus-vivobook-14-x1407qa');
  assert.equal(match?.by, 'model-number');
});

test('renders starter data/models.yaml entry for an unknown model and flags sensitive data', () => {
  const discussion = {
    title: 'Dell Inspiron 14 Plus 7441',
    url: 'https://github.com/birkskyum/arewearmyet/discussions/100',
    body: [
      '### Model',
      '',
      'Dell Inspiron 14 Plus',
      '',
      '### Model number',
      '',
      '7441',
      '',
      '### Processor',
      '',
      'Snapdragon X2 Elite X2E-88-100',
      '',
      '### Hardware report (Windows)',
      '',
      'https://github.com/turbineBMW/omarchy-hardware-reports/issues/88',
      '',
      '### ACPI tables (optional)',
      '',
      'Attached MSDM.dat and DSDT.dat',
      '',
      '### Device tree it boots with (Linux)',
      '',
      'serial-number = "ABC123456";',
    ].join('\n'),
  };

  const comment = renderTriage(discussion, status, worker);
  assert.match(comment, /\[!WARNING\]/);
  assert.match(comment, /MSDM/);
  assert.match(comment, /serial-number/);
  assert.match(comment, /id: dell-inspiron-14-plus-7441/);
  assert.match(comment, /generation: x2/);
  assert.match(comment, /discussion: "https:\/\/github\.com\/birkskyum\/arewearmyet\/discussions\/100"/);
  assert.match(comment, /omarchy-hardware-reports\/issues\/88/);
});
