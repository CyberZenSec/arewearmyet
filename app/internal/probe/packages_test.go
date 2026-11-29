package probe

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/birkskyum/arewearmyet/app/internal/machine"
)

func TestCrossDistroPackageAndChidCollection(t *testing.T) {
	// Ubuntu / Debian using dpkg-query + wudrivers CHID fallback (systemd < 258)
	root := copied(t)
	write(t, root, "etc/os-release", "NAME=\"Ubuntu\"\nPRETTY_NAME=\"Ubuntu 26.04 LTS\"\n")
	write(t, root, "cmd/uname-r", "6.19.0-12-generic\n")
	write(t, root, "proc/cmdline", "BOOT_IMAGE=/vmlinuz root=UUID=11111111-2222-3333-4444-555555555555 ro quiet splash\n")
	write(t, root, "proc/modules", "out_of_tree_ubuntu 16384 0 - Live 0x0000000000000000 (OE)\n")

	sys := machine.Fixture(root)
	baseCmd := sys.Command
	sys.Command = func(name string, args ...string) (string, error) {
		switch name {
		case "which":
			if len(args) > 0 && (args[0] == "dpkg-query" || args[0] == "wudrivers") {
				return "/usr/bin/" + args[0], nil
			}
			return "", os.ErrNotExist
		case "pacman", "systemd-analyze", "rpm":
			return "", os.ErrNotExist
		case "dpkg-query":
			if len(args) > 0 && args[0] == "-W" {
				return strings.Join([]string{
					"linux-image-6.19.0-12-generic\t6.19.0-12.12",
					"linux-firmware\t20261124.git0000-0ubuntu1",
					"libgl1-mesa-dri\t26.2.1-1ubuntu1",
					"systemd\t257.4-1ubuntu1",
					"pipewire\t1.4.2-1",
					"alsa-ucm-conf\t1.2.14-1ubuntu1",
					"bluez\t5.80-1",
					"libcamera0.4\t0.4.0-2",
				}, "\n") + "\n", nil
			}
			if len(args) == 2 && args[0] == "-S" {
				return "linux-modules-extra-6.19.0-12-generic: " + args[1] + "\n", nil
			}
			return "", os.ErrNotExist
		case "wudrivers":
			return strings.Join([]string{
				"{5315f3e1-1fa9-5592-bf05-75e8124d1f8a}\t<- #3   Manufacturer + Family + ProductName + ProductSku + BaseboardManufacturer + BaseboardProduct",
				"{89a6ea33-85de-52aa-ad21-64eba70c0823}\t<- #17  Manufacturer + ProductSku + EDID",
			}, "\n") + "\n", nil
		case "modinfo":
			return "/lib/modules/6.19.0-12-generic/kernel/extra/out_of_tree_ubuntu.ko\n", nil
		}
		return baseCmd(name, args...)
	}

	run, _, err := Quick(sys)
	if err != nil {
		t.Fatal(err)
	}
	if run.OS != "Ubuntu 26.04 LTS" {
		t.Fatalf("OS = %q", run.OS)
	}
	wantPkgs := map[string]string{
		"linux":          "6.19.0-12.12",
		"linux-firmware": "20261124.git0000-0ubuntu1",
		"mesa":           "26.2.1-1ubuntu1",
		"systemd":        "257.4-1ubuntu1",
		"pipewire":       "1.4.2-1",
		"alsa-ucm-conf":  "1.2.14-1ubuntu1",
		"bluez":          "5.80-1",
		"libcamera":      "0.4.0-2",
	}
	if !reflect.DeepEqual(run.Packages, wantPkgs) {
		t.Fatalf("Ubuntu packages = %v\nwant %v", run.Packages, wantPkgs)
	}
	wantChids := []string{
		"3:5315f3e1-1fa9-5592-bf05-75e8124d1f8a",
		"ext2:89a6ea33-85de-52aa-ad21-64eba70c0823",
	}
	if !reflect.DeepEqual(run.Chids, wantChids) {
		t.Fatalf("CHID fallback = %v\nwant %v", run.Chids, wantChids)
	}
	// Stock Ubuntu boot options and dpkg-owned module must not produce a bogus Setup
	if run.Setup != nil {
		t.Fatalf("stock Ubuntu got non-nil Setup: %+v", run.Setup)
	}
}

func TestFedoraRPMAndNixFallbackPackages(t *testing.T) {
	// Fedora RPM
	rpmSys := machine.System{
		Command: func(name string, args ...string) (string, error) {
			if name == "which" && len(args) > 0 && args[0] == "rpm" {
				return "/usr/bin/rpm", nil
			}
			if name == "rpm" && len(args) == 4 && args[0] == "-q" {
				versions := map[string]string{
					"kernel-core":      "7.2.5-200.fc44",
					"linux-firmware":   "20261124-1.fc44",
					"mesa-dri-drivers": "26.2.1-1.fc44",
					"systemd":          "259.1-1.fc44",
					"pipewire":         "1.4.3-1.fc44",
					"alsa-ucm":         "1.2.14-1.fc44",
					"bluez":            "5.80-1.fc44",
					"libcamera":        "0.5.0-1.fc44",
				}
				if v, ok := versions[args[3]]; ok {
					return v + "\n", nil
				}
			}
			return "", os.ErrNotExist
		},
	}
	gotRPM := installedPackages(rpmSys, "7.2.5-200.fc44.aarch64")
	if gotRPM["linux"] != "7.2.5-200.fc44" || gotRPM["alsa-ucm-conf"] != "1.2.14-1.fc44" || gotRPM["mesa"] != "26.2.1-1.fc44" {
		t.Fatalf("Fedora packages = %v", gotRPM)
	}

	// NixOS / generic --version fallback
	nixSys := machine.System{
		Command: func(name string, args ...string) (string, error) {
			switch name {
			case "systemctl":
				return "systemd 259 (259.2)\n+PAM +AUDIT\n", nil
			case "pipewire":
				return "pipewire\nCompiled with libpipewire 1.4.3\nLinked with libpipewire 1.4.3\n", nil
			case "bluetoothd":
				return "5.80\n", nil
			case "cam":
				return "libcamera v0.5.0\n", nil
			}
			return "", os.ErrNotExist
		},
	}
	gotNix := installedPackages(nixSys, "7.2.5")
	wantNix := map[string]string{
		"systemd":   "259",
		"pipewire":  "1.4.3",
		"bluez":     "5.80",
		"libcamera": "0.5.0",
	}
	if !reflect.DeepEqual(gotNix, wantNix) {
		t.Fatalf("NixOS fallback packages = %v\nwant %v", gotNix, wantNix)
	}
}

func TestLiveDetectsUbuntuAndFedoraLiveSessions(t *testing.T) {
	for _, cmdline := range []string{"boot=casper quiet splash", "rd.live.image quiet"} {
		dir := t.TempDir()
		write(t, dir, "proc/cmdline", cmdline)
		if !Live(machine.System{Root: dir}) {
			t.Errorf("Live(%q) = false, want true", cmdline)
		}
	}
}
