// Tests for the upstream linux-firmware punch list (src/lib/firmware-gaps-core.ts)

import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parse } from 'yaml';
import { computeFirmwareGaps } from '../src/lib/firmware-gaps-core.ts';

test('ranks missing linux-firmware folders by model impact and flags Wi-Fi board-2.bin gaps', () => {
  const report = computeFirmwareGaps({
    status: JSON.parse(readFileSync('src/data/status.json', 'utf8')),
    rawSources: JSON.parse(readFileSync('data/sources.json', 'utf8')),
    firmwareSources: parse(readFileSync('data/firmware-sources.yaml', 'utf8')),
    findings: parse(readFileSync('data/findings.yaml', 'utf8')),
  });

  assert.equal(report.schemaVersion, 1);
  assert.ok(report.summary.uefiModels > 50);
  assert.ok(report.summary.missingFolders > 20);
  assert.ok(report.summary.sourcedFolders > 20);
  assert.ok(report.byVendor.length > 5);
  assert.ok(report.wifiBoardData.length >= 5);
  // Folders are sorted descending by modelCount
  for (let i = 1; i < report.folders.length; i++) {
    assert.ok(report.folders[i - 1].modelCount >= report.folders[i].modelCount);
  }
  assert.ok(report.folders[0].modelCount >= 2);
});
