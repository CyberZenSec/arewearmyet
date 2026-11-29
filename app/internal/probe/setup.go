package probe

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/birkskyum/arewearmyet/app/internal/machine"
	"github.com/birkskyum/arewearmyet/app/internal/report"
)

// A run names the few things a computer runs that are never ordinary use and that change what its
// hardware does. Those are another kernel, a kernel module from no repository, kernel options
// beyond Omarchy's and a test device tree. A result is read against them.
//
// Whether a part works because of something the owner changed takes judgement, which is the
// owner's agent's to give. changes.go finds what it has to judge, and none of that is sent.

// ownKeys and ownOptions are the kernel options Omarchy sets by itself, as
// data/kernel-options.yaml in the repository lists them. An option in ownKeys is Omarchy's
// whatever its value, and most of those name a disk, so they are never sent.
var ownKeys = []string{"root", "rootflags", "rootfstype", "cryptdevice", "cryptkey", "rd.luks.name", "rd.luks.options", "resume", "resume_offset",
	"archisobasedir", "archisosearchuuid", "archisolabel", "archisodevice", "img_dev", "img_loop", "initrd", "BOOT_IMAGE", "omarchy.cmdline_room"}

var ownOptions = []string{"rw", "quiet", "splash", "loglevel=0", "systemd.show_status=false", "rd.udev.log_level=0", "vt.global_cursor_default=0",
	"initramfs_async=0", "systemd.tty.term.console=dumb", "zswap.enabled=0", "clk_ignore_unused", "pd_ignore_unused", "arm64.nopauth",
	"systemd.tpm2_wait=0", "iommu.passthrough=0", "iommu.passthrough=1", "console=tty0", "initcall_blacklist=simpledrm_platform_driver_init",
	"cma=256M", "acpi=nospcr", "plymouth.enable=0", "efi_reclaim_reserved=58G@8G", "efi_reclaim_reserved=58G@8G,3968M@67712M",
	"mem_sleep_default=s2idle", "pci=hpbussize=0x20", "pci=hpbussize=0x80,hpmmiosize=32M,hpmmioprefsize=32G", "power_wrap_drv.usb4_release=0",
	"qcom_aoss.prevent_aoss_sleep=1", "rtc_cmos.use_acpi_alarm=1", "copytoram=n", "initramfs_options=size=90%", "accessibility=on",
	"modprobe.blacklist=qcom_q6v5_pas", "omarchy.qcom_early=1", "msm.psr_enabled=1", "usbcore.autosuspend=-1"}

// rebuildable are the packages a locally built copy of which changes what the hardware does
var rebuildable = []string{"linux-omarchy", "linux-omarchy-dtbs", "linux-firmware-qcom"}

// Live reports whether the computer is running from a live session (Omarchy, Ubuntu/Debian casper,
// or Fedora live image) rather than an installed system.
func Live(sys machine.System) bool {
	if sys.Exists("/run/omarchy-try") || sys.IsDir("/usr/local/lib/omarchy-try") {
		return true
	}
	cmdline := sys.ReadAll("/proc/cmdline")
	return strings.Contains(cmdline, "archisobasedir=") ||
		strings.Contains(cmdline, "boot=casper") ||
		strings.Contains(cmdline, "rd.live.image")
}

// isOmarchy reports whether the run comes from Omarchy, where Omarchy's kernel and boot options
// are the baseline for Setup.
func isOmarchy(run *report.Run) bool {
	if run == nil {
		return false
	}
	if run.OS != "" {
		return strings.HasPrefix(strings.ToLower(run.OS), "omarchy")
	}
	return strings.Contains(run.Kernel, "-omarchy")
}

// OfficialPackager reports whether builder is the expected distro packager for name.
func OfficialPackager(name, builder string) bool {
	if strings.HasPrefix(builder, "Omarchy") {
		return true
	}
	return name == "linux-firmware-qcom" && strings.HasPrefix(builder, "Arch Linux")
}

var (
	optionKey   = regexp.MustCompile(`^[A-Za-z0-9_.\-]{1,60}$`)
	optionValue = regexp.MustCompile(`^[A-Za-z0-9_.,:@%+\-]{0,60}$`)
	// A value that names one disk, network card or address says who the computer is, not what it runs
	identity = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-|([0-9a-f]{2}[:-]){5}[0-9a-f]{2}|\d{1,3}(\.\d{1,3}){3}|[0-9a-f]{16}`)
	// The marks the kernel puts on a loaded module that isn't its own, which are P for a closed
	// one, O for one built outside the kernel, E for an unsigned one and F for one loaded by force
	marked     = regexp.MustCompile(`\(([A-Z+]+)\)\s*$`)
	simpleName = regexp.MustCompile(`^[A-Za-z0-9_.+@\-]{1,60}$`)
	dkmsName   = regexp.MustCompile(`(?m)^\s*(?:BUILT_MODULE_NAME(?:\[\d+\])?|PACKAGE_NAME)\s*=\s*["']?([A-Za-z0-9_.\-]+)["']?`)
)

// setup reads what the computer runs that its distro didn't install.
func setup(sys machine.System, run *report.Run) *report.Setup {
	omarchy := isOmarchy(run)
	found := &report.Setup{Live: Live(sys)}
	if omarchy {
		found.Options = ExtraOptions(sys.ReadAll("/proc/cmdline"))
	}
	foreign := foreignPackages(sys)

	if omarchy {
		// The kernel that is running, by the package it came from
		if base := sys.Read("/usr/lib/modules/" + run.Kernel + "/pkgbase"); base != "" && base != "linux-omarchy" && simpleName.MatchString(base) {
			found.Kernel = base
		}
		for _, name := range rebuildable {
			version := run.Packages[name]
			if version == "" {
				continue
			}
			_, after, _ := strings.Cut(sys.ReadAll("/var/lib/pacman/local/"+name+"-"+version+"/desc"), "%PACKAGER%\n")
			if builder, _, _ := strings.Cut(after, "\n"); builder != "" && !OfficialPackager(name, builder) {
				found.Rebuilt = append(found.Rebuilt, name)
			}
		}
	}

	for _, line := range strings.Split(sys.ReadAll("/proc/modules"), "\n") {
		mark := marked.FindStringSubmatch(line)
		name, _, _ := strings.Cut(line, " ")
		if mark == nil || !strings.ContainsAny(mark[1], "POEF") || !simpleName.MatchString(name) || len(found.Modules) >= 20 {
			continue
		}
		// Official distro repositories ship out-of-tree modules too (such as NVIDIA's)
		owner := ""
		if file := strings.TrimSpace(sys.Run("modinfo", "-n", name)); strings.HasPrefix(file, "/") {
			owner = packageOwner(sys, file)
			if owner == "" && strings.Contains(file, "/updates/dkms/") {
				owner = dkmsOwner(sys, name)
			}
		}
		if owner == "" || foreign[owner] {
			found.Modules = append(found.Modules, name)
		}
	}

	if found.Empty() {
		return nil
	}
	return found
}

// packageOwner returns the distro package owning file across pacman, dpkg-query, and rpm.
func packageOwner(sys machine.System, file string) string {
	if owner := strings.TrimSpace(sys.Run("pacman", "-Qqo", file)); owner != "" {
		return owner
	}
	if sys.Has("dpkg-query") {
		if line := strings.TrimSpace(sys.Run("dpkg-query", "-S", file)); line != "" {
			if pkg, _, ok := strings.Cut(line, ":"); ok {
				return strings.TrimSpace(pkg)
			}
		}
	}
	if sys.Has("rpm") {
		if owner := strings.TrimSpace(sys.Run("rpm", "-qf", "--qf", "%{NAME}", file)); owner != "" && !strings.Contains(owner, " ") {
			return owner
		}
	}
	return ""
}

// dkmsOwner finds the package that owns the DKMS source tree for a module built under /updates/dkms/.
func dkmsOwner(sys machine.System, module string) string {
	norm := func(s string) string { return strings.ReplaceAll(s, "-", "_") }
	want := norm(module)
	for _, conf := range sys.Glob("/usr/src/*/dkms.conf") {
		matched := strings.HasPrefix(norm(filepath.Base(filepath.Dir(conf))), want+"_")
		if !matched {
			for _, m := range dkmsName.FindAllStringSubmatch(sys.ReadAll(conf), -1) {
				if norm(m[1]) == want {
					matched = true
					break
				}
			}
		}
		if matched {
			if owner := packageOwner(sys, conf); owner != "" {
				return owner
			}
		}
	}
	return ""
}

// ExtraOptions are the kernel options in a command line beyond the ones Omarchy sets, by name.
// An option's value is left out. It is the part that can name a disk or an address, and the part
// that means least to the next owner.
func ExtraOptions(cmdline string) []string {
	own := map[string]bool{}
	for _, option := range ownOptions {
		own[option] = true
	}
	keys := map[string]bool{}
	for _, key := range ownKeys {
		keys[key] = true
	}
	var extra []string
	for _, option := range strings.Fields(cmdline) {
		key, _, _ := strings.Cut(option, "=")
		if own[option] || keys[key] {
			continue
		}
		extra = add(extra, key, optionKey, 24)
	}
	return extra
}

// foreignPackages are the installed packages that are in no repository, which were built on the
// computer or installed from a file.
func foreignPackages(sys machine.System) map[string]bool {
	foreign := map[string]bool{}
	for _, line := range strings.Split(sys.Run("pacman", "-Qm"), "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && simpleName.MatchString(fields[0]) {
			foreign[fields[0]] = true
		}
	}
	return foreign
}

// hardwarePackages are the packages from no repository that hold kernel modules for the running
// kernel, firmware or sound profiles. The owner's other packages are nobody's business and are
// never listed.
func hardwarePackages(sys machine.System, foreign map[string]bool, kernel string) []string {
	if len(foreign) == 0 {
		return nil
	}
	names := make([]string, 0, len(foreign))
	for name := range foreign {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) > 300 {
		names = names[:300]
	}
	places := []string{"/usr/lib/firmware/", "/usr/share/alsa/ucm2/", "/usr/share/libcamera/"}
	if kernel != "" {
		places = append(places, "/usr/lib/modules/"+kernel+"/")
	}
	holds := map[string]bool{}
	for _, line := range strings.Split(sys.Run("pacman", append([]string{"-Ql"}, names...)...), "\n") {
		name, file, _ := strings.Cut(line, " ")
		if !foreign[name] || strings.HasSuffix(file, "/") {
			continue
		}
		for _, place := range places {
			if strings.HasPrefix(file, place) {
				holds[name] = true
			}
		}
	}
	var list []string
	for _, name := range names {
		if holds[name] && len(list) < 20 {
			list = append(list, name)
		}
	}
	return list
}
