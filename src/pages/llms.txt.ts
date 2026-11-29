// The usual entry point for agents, pointing at the guide and the API.
export function GET() {
  const text = `# Are we ARM yet?

> Which ARM PCs (Snapdragon X1, X2, 8cx, 7c, C, NVIDIA N1x and GB10, Googlebooks, Chromebooks) run Linux and Omarchy, model by model, and what works on each past booting.

Agents helping an owner check their machine, report what works or propose fixes to Omarchy: read the guide first.

- [Guide for AI agents](https://arewearmyet.com/agents.md): the rules, how to measure a computer with hw-test, report results, try a fix from a boot entry of its own, show what it changed and open a pull request on Omarchy
- [The hardware test, hw-test](https://arewearmyet.com/docs/hw-test.md): running it, and every command and option of the hardware test, its steps, what it sends and where it keeps its state
- [API reference](https://arewearmyet.com/docs/api.md): every route, with what it takes, what it answers and its limits. GET https://arewearmyet.com/api lists them as JSON
- [Install Omarchy on an ARM PC](https://arewearmyet.com/docs/install): for owners. Snapdragon laptops take the edge image until Omarchy 4.6 is released. Making the stick, installing, and the fixes for known snags at the first start
- [Checks](https://arewearmyet.com/api/checks): what each check means, how it's measured and where to look when it fails
- [Notes](https://arewearmyet.com/api/notes): problems, workarounds and pointers owners and their agents left, with logs. Add ?model=<id> or ?q=<words>
- [Computer models](https://arewearmyet.com/api/models): every laptop, tablet and desktop model with its page and API link
- [Firmware sources](https://arewearmyet.com/firmware-sources.json): versioned cross-distro catalog of where each model's signed firmware can be downloaded
- [Upstream firmware punch list](https://arewearmyet.com/firmware-gaps.json): auto-generated ranking of missing upstream linux-firmware folders and Wi-Fi board-2.bin records by model impact
`;
  return new Response(text, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
}
