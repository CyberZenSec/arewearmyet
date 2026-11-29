// Auto-generated upstream linux-firmware punch list for Qualcomm, OEMs, and distro maintainers.
import { buildFirmwareGaps } from '../lib/firmware-gaps';

export function GET() {
  return new Response(JSON.stringify(buildFirmwareGaps(), null, 1) + '\n', {
    headers: { 'Content-Type': 'application/json' },
  });
}
