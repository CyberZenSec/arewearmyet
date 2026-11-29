package probe

import (
	"regexp"
	"strings"

	"github.com/birkskyum/arewearmyet/app/internal/machine"
)

// installedPackages collects versions of the hardware-relevant system packages accepted by the
// arewearmyet API across Arch/Omarchy (pacman), Debian/Ubuntu (dpkg-query), Fedora/openSUSE (rpm),
// and NixOS or other distros (CLI --version fallback).
func installedPackages(sys machine.System, kernel string) map[string]string {
	out := map[string]string{}

	// 1. Arch Linux / Omarchy (pacman)
	for _, name := range packages {
		if fields := strings.Fields(sys.Run("pacman", "-Q", name)); len(fields) == 2 {
			out[name] = fields[1]
		}
	}
	if len(out) > 0 {
		return out
	}

	// 2. Debian / Ubuntu (dpkg-query)
	if sys.Has("dpkg-query") {
		fillDebianPackages(sys, kernel, out)
		if len(out) > 0 {
			fillFallbackVersions(sys, out)
			return out
		}
	}

	// 3. Fedora / openSUSE / RHEL (rpm)
	if sys.Has("rpm") {
		fillRPMPackages(sys, out)
		if len(out) > 0 {
			fillFallbackVersions(sys, out)
			return out
		}
	}

	// 4. NixOS and other distributions without pacman/dpkg/rpm
	fillFallbackVersions(sys, out)
	return out
}

func fillDebianPackages(sys machine.System, kernel string, out map[string]string) {
	query := func(names ...string) map[string]string {
		args := append([]string{"-W", "-f=${Package}\t${Version}\n"}, names...)
		found := map[string]string{}
		for _, line := range strings.Split(sys.Run("dpkg-query", args...), "\n") {
			pkg, ver, ok := strings.Cut(strings.TrimSpace(line), "\t")
			if ok && pkg != "" && ver != "" {
				found[pkg] = ver
			}
		}
		return found
	}

	candidates := []struct {
		canonical string
		names     []string
	}{
		{"linux", nonEmpty("linux-image-"+kernel, "linux-image-generic", "linux-image-arm64")},
		{"linux-firmware", []string{"linux-firmware"}},
		{"linux-firmware-qcom", []string{"firmware-qcom-soc"}},
		{"mesa", []string{"libgl1-mesa-dri", "mesa-vulkan-drivers"}},
		{"systemd", []string{"systemd"}},
		{"hyprland", []string{"hyprland"}},
		{"pipewire", []string{"pipewire"}},
		{"alsa-ucm-conf", []string{"alsa-ucm-conf"}},
		{"bluez", []string{"bluez"}},
		{"libcamera", []string{"libcamera-tools", "libcamera0.5", "libcamera0.4", "libcamera0.3", "libcamera0.2"}},
	}
	var all []string
	for _, c := range candidates {
		all = append(all, c.names...)
	}
	have := query(all...)
	for _, c := range candidates {
		for _, name := range c.names {
			if ver := have[name]; ver != "" {
				out[c.canonical] = ver
				break
			}
		}
	}
}

func fillRPMPackages(sys machine.System, out map[string]string) {
	candidates := []struct {
		canonical string
		names     []string
	}{
		{"linux", []string{"kernel-core", "kernel-default", "kernel"}},
		{"linux-firmware", []string{"linux-firmware"}},
		{"linux-firmware-qcom", []string{"qcom-firmware", "kernel-firmware-qcom"}},
		{"mesa", []string{"mesa-dri-drivers", "mesa-vulkan-drivers", "Mesa-dri"}},
		{"systemd", []string{"systemd"}},
		{"hyprland", []string{"hyprland"}},
		{"pipewire", []string{"pipewire"}},
		{"alsa-ucm-conf", []string{"alsa-ucm"}},
		{"bluez", []string{"bluez"}},
		{"libcamera", []string{"libcamera"}},
	}
	for _, c := range candidates {
		for _, name := range c.names {
			ver := strings.TrimSpace(sys.Run("rpm", "-q", "--qf", "%{VERSION}-%{RELEASE}", name))
			if ver != "" && !strings.Contains(ver, "not installed") && !strings.Contains(ver, " ") {
				out[c.canonical] = ver
				break
			}
		}
	}
}

var semverLike = regexp.MustCompile(`(?:^|[^0-9.])(\d+\.\d+(?:\.\d+)?(?:[.\-~+][A-Za-z0-9]+)?)`)
var systemdVer = regexp.MustCompile(`^systemd\s+(\d+(?:\.\d+)*)`)

func fillFallbackVersions(sys machine.System, out map[string]string) {
	if out["systemd"] == "" {
		if m := systemdVer.FindStringSubmatch(strings.TrimSpace(sys.Run("systemctl", "--version"))); m != nil {
			out["systemd"] = m[1]
		}
	}
	if out["pipewire"] == "" {
		if m := semverLike.FindStringSubmatch(sys.Run("pipewire", "--version")); m != nil {
			out["pipewire"] = m[1]
		}
	}
	if out["bluez"] == "" {
		if ver := strings.TrimSpace(sys.Run("bluetoothd", "--version")); ver != "" {
			if m := semverLike.FindStringSubmatch(ver); m != nil {
				out["bluez"] = m[1]
			}
		}
	}
	if out["libcamera"] == "" {
		if m := semverLike.FindStringSubmatch(sys.Run("cam", "--version")); m != nil {
			out["libcamera"] = m[1]
		}
	}
}

func nonEmpty(items ...string) []string {
	var kept []string
	for _, s := range items {
		if s != "" && !strings.HasSuffix(s, "-") {
			kept = append(kept, s)
		}
	}
	return kept
}
