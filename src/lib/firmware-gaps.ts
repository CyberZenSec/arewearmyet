import { parse } from 'yaml';
import status from '../data/status.json';
import rawSources from '../../data/sources.json';
import firmwareSourcesRaw from '../../data/firmware-sources.yaml?raw';
import findingsRaw from '../../data/findings.yaml?raw';
import { computeFirmwareGaps, type FirmwareGapsReport } from './firmware-gaps-core';

export type { FirmwareGapFolder, FirmwareGapsReport, VendorFirmwareGap, WifiBoardGap } from './firmware-gaps-core';

export function buildFirmwareGaps(): FirmwareGapsReport {
  return computeFirmwareGaps({
    status,
    rawSources,
    firmwareSources: parse(firmwareSourcesRaw),
    findings: parse(findingsRaw),
  });
}
