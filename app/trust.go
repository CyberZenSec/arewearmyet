package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/birkskyum/arewearmyet/app/internal/guided"
	"github.com/birkskyum/arewearmyet/app/internal/report"
	"github.com/birkskyum/arewearmyet/app/internal/tools"
)

// trustRule is the one file hw-test trust writes outside the owner's home folder on non-Omarchy
// systems (where Omarchy's own omarchy-sudo-passwordless isn't present).
const trustRule = "/etc/sudoers.d/hw-test-trust"

// The longest the owner's word holds, and how long when they name no time.
const trustMost, trustUsual = 7 * 24, 8

var trustUser = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// trustScript writes the rule that lets one user run sudo without a password until a time. The
// time is in the rule itself, so the rule stops working then with nothing left to run, also
// across restarts. It is checked before it is put in place, since a broken file there would
// lock sudo for everyone.
func trustScript(name string, until time.Time) string {
	return `set -eu
rule=` + trustRule + `
new=$(mktemp)
trap 'rm -f "$new"' EXIT
cat > "$new" <<'RULE'
# Written by hw-test trust. Until the time in the line below, in UTC, sudo asks this user for no
# password. After it the line does nothing. hw-test trust --end removes this file.
` + name + ` ALL=(ALL:ALL) NOTAFTER=` + until.UTC().Format("20060102150405") + `Z NOPASSWD: ALL
RULE
visudo -cf "$new"
install -m 0440 -o root -g root "$new" "$rule"
echo "sudo asks ` + name + ` for no password until ` + until.Local().Format("15:04 on 2 January") + `."
`
}

// trustHours reads how long the owner said, in hours ("12") or in days ("3d"), a week at most.
func trustHours(word string) (int, bool) {
	each := 1
	if days, found := strings.CutSuffix(word, "d"); found {
		word, each = days, 24
	}
	given, err := strconv.Atoi(word)
	if err != nil || given < 1 || given*each > trustMost {
		return 0, false
	}
	return given * each, true
}

// sudoFree says whether sudo runs a command now without asking for a password.
func sudoFree() bool { return tools.SudoFree() }

// runTrustInOwnerWindow opens hw-test trust in a terminal window for the owner when called
// non-interactively (such as from an agent), and waits until the owner finishes.
func runTrustInOwnerWindow(dir string, trustArgs []string, what string) int {
	self, _ := os.Executable()
	quote := func(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }
	var quotedArgs []string
	for _, a := range trustArgs {
		quotedArgs = append(quotedArgs, quote(a))
	}
	cmdArgs := strings.Join(quotedArgs, " ")
	answered := filepath.Join(dir, ".trust.done")
	os.Remove(answered)
	line := fmt.Sprintf("cd %s && HW_TEST_OWNER_WINDOW=1 %s trust %s; echo $? > %s; echo; read -n1 -rsp 'Press a key to close this window.'", quote(dir), quote(self), cmdArgs, quote(answered))
	if err := tools.Terminal("bash", "-c", line); err == nil {
		fmt.Fprintf(os.Stderr, "This %s. It needs the owner to confirm, so it is open for them in a window of its own. Waiting until they are through, fifteen minutes at most.\n", what)
		for waited := time.Duration(0); waited < 15*time.Minute; waited += 500 * time.Millisecond {
			if data, err := os.ReadFile(answered); err == nil && len(strings.TrimSpace(string(data))) > 0 {
				os.Remove(answered)
				if code := strings.TrimSpace(string(data)); code != "0" {
					fmt.Fprintf(os.Stderr, "hw-test: it didn't go through in the owner's window (it ended with %s)\n", code)
					return 1
				}
				fmt.Fprintln(os.Stderr, "Done in the owner's window.")
				return 0
			}
			time.Sleep(500 * time.Millisecond)
		}
		fmt.Fprintln(os.Stderr, "hw-test: the owner didn't get to it")
		return 1
	}
	fmt.Fprintf(os.Stderr, "This step needs the owner, and there is no terminal here to ask them.\nAsk the owner to run this in their own terminal:\n\n  hw-test trust %s\n\nIt %s.\n", strings.Join(trustArgs, " "), what)
	return 3
}

// confirmOwnerWindow asks the owner explicitly when hw-test trust was opened from an agent
// window and no other interactive password/gum prompt is going to run.
func confirmOwnerWindow(what string) bool {
	if os.Getenv("HW_TEST_OWNER_WINDOW") != "1" {
		return true
	}
	fmt.Fprintf(os.Stderr, "This %s.\nAllow this? [y/N] ", what)
	line, err := terminal.ReadString('\n')
	if err != nil && line == "" {
		return false
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}

func runInteractiveTool(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func runDisableTool(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if guided.Interactive() {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	} else {
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	}
	return cmd.Run()
}

// trust is the owner's word that their agent works on its own for some hours. On Omarchy it
// delegates to Omarchy's built-in passwordless sudo (and optionally --boot for passwordless
// boot) instead of maintaining a separate sudoers file; elsewhere it writes a timed sudoers
// rule. An agent that runs it gets a window opened for the owner, who decides there.
func trust(words []string, show, end, boot, asJSON bool) int {
	fail := func(text string) int {
		fmt.Fprintln(os.Stderr, "hw-test: "+text)
		return 2
	}
	now := time.Now()
	record, inForce := report.TrustRecord(now)
	until := record.Until
	said := func() string {
		text := "Your agent works on its own until " + until.Local().Format("15:04 on 2 January") + ". It restarts and changes system settings without asking first, and sudo asks for no password."
		if tools.OmarchyBootActive() {
			text += " Passwordless boot is on, so restarts need no disk password."
		}
		return text + " Your files, the disk and firmware stay off limits. hw-test trust --end takes it back."
	}
	switch {
	case show:
		sudoNow := sudoFree()
		haveOmarchySudo := tools.HaveOmarchySudo()
		omarchySudo := tools.OmarchySudoActive()
		haveOmarchyBoot := tools.HaveOmarchyBoot()
		bootNow := tools.OmarchyBootActive()
		last, hasLast := report.LastTrust()
		if asJSON {
			state := map[string]any{"inForce": inForce, "sudo": sudoNow}
			if inForce {
				state["until"] = until.UTC().Format(time.RFC3339)
				if record.SudoVia != "" {
					state["sudoVia"] = record.SudoVia
				}
				if record.ManagedBoot {
					state["managedBoot"] = true
				}
			}
			if haveOmarchySudo {
				state["omarchySudo"] = omarchySudo
			}
			if haveOmarchyBoot {
				state["passwordlessBoot"] = bootNow
			}
			data, _ := json.MarshalIndent(state, "", "  ")
			fmt.Println(string(data))
			return 0
		}
		if inForce {
			fmt.Fprintln(os.Stderr, said())
			return 0
		}
		if omarchySudo || sudoNow || bootNow {
			var parts []string
			parts = append(parts, "Nothing is in force in hw-test, so the agent asks before a restart or a system change.")
			switch {
			case omarchySudo && hasLast && last.SudoVia == "omarchy":
				parts = append(parts, "Omarchy's passwordless sudo is still on from an earlier hw-test trust; hw-test trust --end or Omarchy's menu bar turns it off.")
			case omarchySudo:
				parts = append(parts, "Omarchy's passwordless sudo is on, so sudo runs without your password.")
			case sudoNow:
				parts = append(parts, "sudo currently runs without your password.")
			default:
				parts = append(parts, "sudo asks for your password.")
			}
			if bootNow {
				parts = append(parts, "Omarchy's passwordless boot is on, so restarts need no disk password.")
			}
			parts = append(parts, "hw-test trust lets the agent work on its own for some hours.")
			fmt.Fprintln(os.Stderr, strings.Join(parts, " "))
			return 0
		}
		fmt.Fprintln(os.Stderr, "Nothing is in force. The agent asks before a restart or a system change, and sudo asks for your password. hw-test trust changes that for some hours.")
		return 0

	case end:
		last, _ := report.LastTrust()
		report.EndTrust()

		// Disable passwordless boot FIRST while passwordless sudo is still active, and only if
		// hw-test trust --boot enabled it itself.
		bootNote := ""
		if last.ManagedBoot && tools.HaveOmarchyBoot() && tools.OmarchyBootActive() {
			if runDisableTool(tools.OmarchyBootCmd, "--disable") == nil && !tools.OmarchyBootActive() {
				bootNote = " Passwordless boot is off again."
			} else {
				bootNote = " Passwordless boot couldn't be turned off from here; disable it with: " + tools.OmarchyBootCmd + " --disable"
			}
		}

		switch last.SudoVia {
		case "existing":
			fmt.Fprintf(os.Stderr, "Taken back. The agent asks first again. Passwordless sudo was already on before hw-test trust, so it was left as you had it.%s\n", bootNote)
			return 0
		case "omarchy":
			// Clean up any legacy hw-test sudoers file too if one was left behind.
			_ = exec.Command("sudo", "-n", "rm", "-f", trustRule).Run()
			if tools.HaveOmarchySudo() && tools.OmarchySudoActive() {
				if runDisableTool(tools.OmarchySudoCmd, "--disable") == nil && !tools.OmarchySudoActive() {
					_ = exec.Command("sudo", "-k").Run()
					fmt.Fprintf(os.Stderr, "Taken back. The agent asks first again, and Omarchy's passwordless sudo is off.%s\n", bootNote)
					return 0
				}
				fmt.Fprintf(os.Stderr, "Taken back, and the agent asks first again. Omarchy's passwordless sudo couldn't be turned off from here; disable it with: %s --disable%s\n", tools.OmarchySudoCmd, bootNote)
				return 0
			}
			fmt.Fprintf(os.Stderr, "Taken back. The agent asks first again, and sudo asks for your password.%s\n", bootNote)
			return 0
		}

		// Non-Omarchy or legacy sudoers rule: while the rule holds, it takes itself away without a
		// password. Once it has run out it does nothing any more, and its file needs the owner's
		// password to remove.
		if exec.Command("sudo", "-n", "rm", "-f", trustRule).Run() == nil {
			_ = exec.Command("sudo", "-k").Run()
			fmt.Fprintf(os.Stderr, "Taken back. The agent asks first again, and sudo asks for your password.%s\n", bootNote)
			return 0
		}
		if guided.Interactive() {
			remove := exec.Command("sudo", "rm", "-f", trustRule)
			remove.Stdin, remove.Stdout, remove.Stderr = os.Stdin, os.Stderr, os.Stderr
			if remove.Run() == nil {
				fmt.Fprintf(os.Stderr, "Taken back. The agent asks first again, and sudo asks for your password.%s\n", bootNote)
				return 0
			}
		}
		fmt.Fprintf(os.Stderr, "Taken back, and the agent asks first again. sudo's rule has run out or couldn't be removed from here. A rule that has run out does nothing. Its file goes with: sudo rm %s%s\n", trustRule, bootNote)
		return 0
	}

	hours := trustUsual
	if len(words) > 0 {
		given, ok := trustHours(words[0])
		if !ok {
			return fail(fmt.Sprintf("trust takes a number of hours from 1 to %d, as in hw-test trust 12, or days from 1d to %dd, as in hw-test trust 3d. Without one it is %d hours.", trustMost, trustMost/24, trustUsual))
		}
		hours = given
	}
	if boot && !tools.HaveOmarchyBoot() {
		return fail("--boot uses Omarchy's passwordless login tool (" + tools.OmarchyBootCmd + "), which isn't installed here")
	}
	// An agent doesn't lengthen its own time. The owner does that at their own terminal.
	if inForce && !guided.Interactive() {
		fmt.Fprintln(os.Stderr, said())
		fmt.Fprintln(os.Stderr, "Only the owner makes it longer, with hw-test trust in their own terminal.")
		return 0
	}

	dir := report.StateDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fail(err.Error())
	}
	until = now.Add(time.Duration(hours) * time.Hour).Truncate(time.Second)
	what := "lets your agent work on its own until " + until.Local().Format("15:04 on 2 January") + ". It may then restart the computer and change system settings without asking first, and run commands as root without your password"
	if boot {
		what += ", with passwordless boot enabled so restarts need no disk password"
	}
	what += ". Your files, the disk and firmware stay off limits, and hw-test trust --end takes it back"

	// Non-Omarchy validation happens before opening an owner window so misconfigured systems fail early.
	useOmarchy := tools.HaveOmarchySudo()
	var ownerName string
	if !useOmarchy && !tools.SudoPasswordless() {
		owner, err := user.Current()
		if err != nil || !trustUser.MatchString(owner.Username) || owner.Username == "root" {
			return fail("this user's name can't be written into a sudo rule, so nothing was changed")
		}
		if _, err := exec.LookPath("visudo"); err != nil {
			return fail("visudo isn't here to check the rule with, so nothing was changed")
		}
		ownerName = owner.Username
	}

	if !guided.Interactive() {
		windowArgs := []string{strconv.Itoa(hours)}
		if boot {
			windowArgs = append(windowArgs, "--boot")
		}
		code := runTrustInOwnerWindow(dir, windowArgs, what)
		if code != 0 {
			return code
		}
		if record, inForce = report.TrustRecord(time.Now()); inForce {
			until = record.Until
			fmt.Fprintln(os.Stderr, said())
		}
		return 0
	}

	// Interactive owner session: use Omarchy's native tools when available, otherwise fall back
	// to a timed /etc/sudoers.d/hw-test-trust rule.
	if useOmarchy {
		sudoVia := ""
		if tools.OmarchySudoActive() || tools.SudoPasswordless() {
			if !confirmOwnerWindow(what) {
				fmt.Fprintln(os.Stderr, "Nothing was changed.")
				return 1
			}
			sudoVia = "existing"
			fmt.Fprintln(os.Stderr, "Passwordless sudo is already on, so hw-test will use it as configured.")
		} else {
			fmt.Fprintf(os.Stderr, "This %s.\nUsing Omarchy's passwordless sudo (%s permanent) so it survives restarts and shows in your bar.\n\n", what, tools.OmarchySudoCmd)
			if err := runInteractiveTool(tools.OmarchySudoCmd, "permanent"); err != nil || !tools.OmarchySudoActive() {
				fmt.Fprintln(os.Stderr, "hw-test: passwordless sudo wasn't turned on, so nothing was changed.")
				return 1
			}
			sudoVia = "omarchy"
		}
		managedBoot := false
		if boot {
			if tools.OmarchyBootActive() {
				fmt.Fprintln(os.Stderr, "Passwordless boot is already on.")
			} else {
				fmt.Fprintf(os.Stderr, "\nEnabling Omarchy passwordless boot (%s)...\n\n", tools.OmarchyBootCmd)
				if err := runInteractiveTool(tools.OmarchyBootCmd); err == nil && tools.OmarchyBootActive() {
					managedBoot = true
				} else {
					fmt.Fprintln(os.Stderr, "hw-test: passwordless boot wasn't turned on; continuing with passwordless sudo only.")
				}
			}
		}
		if err := report.SetTrustRecord(report.Trust{Until: until, SudoVia: sudoVia, ManagedBoot: managedBoot}); err != nil {
			return fail(err.Error())
		}
		if record, inForce = report.TrustRecord(time.Now()); inForce {
			until = record.Until
			fmt.Fprintln(os.Stderr, said())
		}
		return 0
	}

	// Non-Omarchy distro fallback: reuse an existing NOPASSWD rule or install a timed sudoers file.
	if tools.SudoPasswordless() {
		if !confirmOwnerWindow(what) {
			fmt.Fprintln(os.Stderr, "Nothing was changed.")
			return 1
		}
		if err := report.SetTrustRecord(report.Trust{Until: until, SudoVia: "existing"}); err != nil {
			return fail(err.Error())
		}
		if record, inForce = report.TrustRecord(time.Now()); inForce {
			until = record.Until
			fmt.Fprintln(os.Stderr, said())
		}
		return 0
	}

	code, here := asOwnerRan(dir, "trust", strings.TrimSpace(strconv.Itoa(hours)), "trust.sh", trustScript(ownerName, until), what, false)
	if code != 0 {
		return code
	}
	if here {
		if err := report.SetTrustRecord(report.Trust{Until: until, SudoVia: "sudoers"}); err != nil {
			return fail(err.Error())
		}
	}
	if record, inForce = report.TrustRecord(time.Now()); inForce {
		until = record.Until
		fmt.Fprintln(os.Stderr, said())
	}
	return 0
}
