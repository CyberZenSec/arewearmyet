// Pure computation for the public upstream linux-firmware punch list so both
// Astro endpoints (/firmware, /firmware-gaps.json) and Node unit tests share one implementation.

export type StatusModelInput = {
  id: string;
  vendor: string;
  name: string;
  boot: string;
  upstream: {
    firmwareUpstream: string;
    firmwarePosted: string | null;
  };
  variants: { firmwareNeeded?: string[] }[];
};

export type StatusInput = {
  collected: string;
  firmwareRelease: string;
  models: StatusModelInput[];
};

export type RawSourcesInput = {
  firmwareMain?: string[];
};

export type FirmwareSourcesInput = {
  folders?: { path: string }[];
};

export type FindingsInput = {
  models?: Record<string, { checks?: Record<string, { state?: string; note?: string; source?: string }> }>;
};

export type FirmwareGapFolder = {
  path: string;
  modelCount: number;
  vendors: string[];
  models: { id: string; vendor: string; name: string }[];
  missingFiles: string[];
  inFirmwareSources: boolean;
  upstreamPosted: string | null;
};

export type VendorFirmwareGap = {
  vendor: string;
  missingModels: number;
  partialModels: number;
  postedModels: number;
  missingFolders: number;
};

export type WifiBoardGap = {
  modelId: string;
  vendor: string;
  name: string;
  state: string;
  note: string;
  source: string | null;
};

export type FirmwareGapsReport = {
  schemaVersion: 1;
  collected: string;
  firmwareRelease: string;
  summary: {
    uefiModels: number;
    released: number;
    nextRelease: number;
    posted: number;
    partial: number;
    missing: number;
    missingFolders: number;
    sourcedFolders: number;
    wifiBoardGaps: number;
  };
  byVendor: VendorFirmwareGap[];
  folders: FirmwareGapFolder[];
  wifiBoardData: WifiBoardGap[];
};

const WIFI_BOARD_GAP_RE = /board-?2\.bin|board data|board fallback|calibration data|no calibration|board file|no entry for it/i;

export function computeFirmwareGaps(input: {
  status: StatusInput;
  rawSources: RawSourcesInput;
  firmwareSources: FirmwareSourcesInput;
  findings: FindingsInput;
}): FirmwareGapsReport {
  const { status, rawSources, firmwareSources, findings } = input;
  const firmwareMain = new Set<string>(rawSources.firmwareMain ?? []);
  const sourcedFolders = new Set((firmwareSources.folders ?? []).map((f) => f.path));

  const uefi = status.models.filter((m) => m.boot === 'uefi');
  const counts = { released: 0, 'next-release': 0, posted: 0, partial: 0, missing: 0 };

  const folderMap = new Map<
    string,
    {
      vendors: Set<string>;
      models: Map<string, { id: string; vendor: string; name: string }>;
      missingFiles: Set<string>;
      upstreamPosted: string | null;
    }
  >();

  const vendorMap = new Map<
    string,
    { missingModels: number; partialModels: number; postedModels: number; folders: Set<string> }
  >();

  for (const model of uefi) {
    const state = model.upstream.firmwareUpstream as keyof typeof counts;
    if (state in counts) counts[state] += 1;
    if (state === 'released' || state === 'next-release') continue;

    const vEntry = vendorMap.get(model.vendor) ?? {
      missingModels: 0,
      partialModels: 0,
      postedModels: 0,
      folders: new Set<string>(),
    };
    if (state === 'missing') vEntry.missingModels += 1;
    else if (state === 'partial') vEntry.partialModels += 1;
    else if (state === 'posted') vEntry.postedModels += 1;

    const needed = [...new Set(model.variants.flatMap((v) => v.firmwareNeeded ?? []))];
    const missing = needed.filter((file) => !firmwareMain.has(file));

    for (const file of missing) {
      const slash = file.lastIndexOf('/');
      if (slash <= 0) continue;
      const dir = file.slice(0, slash);
      const base = file.slice(slash + 1);
      vEntry.folders.add(dir);

      const fEntry = folderMap.get(dir) ?? {
        vendors: new Set<string>(),
        models: new Map<string, { id: string; vendor: string; name: string }>(),
        missingFiles: new Set<string>(),
        upstreamPosted: null,
      };
      fEntry.vendors.add(model.vendor);
      fEntry.models.set(model.id, { id: model.id, vendor: model.vendor, name: model.name });
      fEntry.missingFiles.add(base);
      if (model.upstream.firmwarePosted && !fEntry.upstreamPosted) {
        fEntry.upstreamPosted = model.upstream.firmwarePosted;
      }
      folderMap.set(dir, fEntry);
    }

    vendorMap.set(model.vendor, vEntry);
  }

  const folders: FirmwareGapFolder[] = [...folderMap.entries()]
    .map(([path, entry]) => ({
      path,
      modelCount: entry.models.size,
      vendors: [...entry.vendors].sort(),
      models: [...entry.models.values()].sort((a, b) => a.id.localeCompare(b.id)),
      missingFiles: [...entry.missingFiles].sort(),
      inFirmwareSources: sourcedFolders.has(path),
      upstreamPosted: entry.upstreamPosted,
    }))
    .sort((a, b) => b.modelCount - a.modelCount || b.missingFiles.length - a.missingFiles.length || a.path.localeCompare(b.path));

  const byVendor: VendorFirmwareGap[] = [...vendorMap.entries()]
    .map(([vendor, entry]) => ({
      vendor,
      missingModels: entry.missingModels,
      partialModels: entry.partialModels,
      postedModels: entry.postedModels,
      missingFolders: entry.folders.size,
    }))
    .sort(
      (a, b) =>
        b.missingModels + b.partialModels + b.postedModels - (a.missingModels + a.partialModels + a.postedModels) ||
        a.vendor.localeCompare(b.vendor),
    );

  const modelIndex = new Map(status.models.map((m) => [m.id, m]));
  const wifiBoardData: WifiBoardGap[] = [];
  for (const [modelId, entry] of Object.entries(findings.models ?? {})) {
    const wifi = entry?.checks?.wifi;
    if (!wifi?.note || !WIFI_BOARD_GAP_RE.test(wifi.note)) continue;
    const model = modelIndex.get(modelId);
    if (!model) continue;
    wifiBoardData.push({
      modelId,
      vendor: model.vendor,
      name: model.name,
      state: wifi.state ?? 'unknown',
      note: wifi.note,
      source: wifi.source ?? null,
    });
  }
  wifiBoardData.sort((a, b) => a.vendor.localeCompare(b.vendor) || a.name.localeCompare(b.name));

  return {
    schemaVersion: 1,
    collected: status.collected,
    firmwareRelease: status.firmwareRelease,
    summary: {
      uefiModels: uefi.length,
      released: counts.released,
      nextRelease: counts['next-release'],
      posted: counts.posted,
      partial: counts.partial,
      missing: counts.missing,
      missingFolders: folders.length,
      sourcedFolders: folders.filter((f) => f.inFirmwareSources).length,
      wifiBoardGaps: wifiBoardData.length,
    },
    byVendor,
    folders,
    wifiBoardData,
  };
}
