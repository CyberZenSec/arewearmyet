// Package guided is the test done with the owner, with keyboard, sound, camera, sleep and a few
// questions, in the terminal. Each part is a step. A step measures what it can and asks only what
// takes eyes or ears.
//
// It runs on machines whose hardware support is unfinished, so nothing a step meets may end the
// test. A step that fails is passed over, the answers are saved from step to step, and a computer
// that goes down in the middle of a step finds its test again on the next run.
package guided

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/birkskyum/arewearmyet/app/internal/deep"
	"github.com/birkskyum/arewearmyet/app/internal/machine"
	"github.com/birkskyum/arewearmyet/app/internal/probe"
	"github.com/birkskyum/arewearmyet/app/internal/report"
	"github.com/birkskyum/arewearmyet/app/internal/tools"
)

// UpdatedError is returned by Run when the owner triggered an in-app self-update from the menu,
// so the caller can re-exec the newly installed binary in place.
type UpdatedError struct {
	Version string
	Target  string
}

func (e *UpdatedError) Error() string { return "updated to hw-test " + e.Version }

// Options are the guided test's settings.
type Options struct {
	API  string
	Send bool
	// Only names the steps to run, as given on the command line. Empty runs them all.
	Only []string
	// Version is the app's, for the brief an agent is given.
	Version string
	// Once ends the test after the steps named in Only, without the last screen. It is for a step an
	// agent opened for the owner, whose result goes back to the agent.
	Once bool
	// Update downloads and installs the newest hw-test release, returning its version and installed
	// path. When set, the opening menu lets the owner press u to update and restart in place.
	Update func() (version, target string, err error)
	// launch opens the agent, which tests replace, and guide fetches the guide for a copy
	// beside the brief, which tests leave out.
	launch func(dir, prompt string) error
	guide  func() ([]byte, error)
}

// Interactive says whether someone is at a terminal to answer.
func Interactive() bool {
	in, err := os.Stdin.Stat()
	out, err2 := os.Stdout.Stat()
	return err == nil && err2 == nil && in.Mode()&os.ModeCharDevice != 0 && out.Mode()&os.ModeCharDevice != 0
}

// step is one part of the test. It writes its results into the run it was made with.
type step interface {
	// name is the step's short name for the progress line.
	name() string
	// start runs when the step comes up.
	start() tea.Cmd
	// update handles a key press or one of the step's own messages.
	update(msg tea.Msg) tea.Cmd
	// view draws the step in the given width and height.
	view(width, height int) string
	// keys is the hint line under the step.
	keys() string
	// done says whether the step is over.
	done() bool
}

// allKeys is implemented by a step that needs every key press, modifiers included, as the
// keyboard step does.
type allKeys interface{ wantsAllKeys() bool }

// pointer is implemented by a step that needs the pointer's movement, clicks and scrolling.
type pointer interface{ wantsMouse() bool }

// opening is implemented by the screens before the test proper, which show no list of steps, since
// the menu on them is the list.
type opening interface{ isOpening() bool }

// cleaner is implemented by a step that has something open to close when the test ends early,
// like the camera's picture window.
type cleaner interface{ cleanup() }

// The words a step can be asked for by on the command line, and the steps each one runs.
var stepWords = []struct {
	word  string
	steps []string
}{
	{"keyboard", []string{"Keyboard", "Volume and brightness keys"}},
	{"keys", []string{"Volume and brightness keys"}},
	{"touchpad", []string{"Touchpad"}},
	{"touchscreen", []string{"Touchscreen"}},
	{"sound", []string{"Sound", "Headphones", "Headset"}},
	{"speakers", []string{"Sound"}},
	{"microphone", []string{"Sound"}},
	{"voice", []string{"Voice"}},
	{"headphones", []string{"Headphones"}},
	{"headset", []string{"Headset"}},
	{"camera", []string{"Camera"}},
	{"usb", []string{"USB ports"}},
	{"screen", []string{"External screen"}},
	{"hdmi", []string{"HDMI port"}},
	{"lid", []string{"Lid"}},
	{"sleep", []string{"Sleep"}},
	{"questions", []string{"Questions"}},
	{"auto", []string{"Sound", "Graphics", "Browser", "Wireless", "Ethernet", "Video decoding", "Temperatures"}},
	{"manual", []string{"Keyboard", "Volume and brightness keys", "Touchpad", "Touchscreen", "Headphones", "Headset", "Camera", "USB ports", "External screen", "HDMI port", "Lid", "Sleep", heatByEar, "Questions"}},
	{"graphics", []string{"Graphics", "Browser"}},
	{"vulkan", []string{"Graphics"}},
	{"browser", []string{"Browser"}},
	{"webgl", []string{"Browser"}},
	{"webgpu", []string{"Browser"}},
	{"wireless", []string{"Wireless"}},
	{"wifi", []string{"Wireless"}},
	{"bluetooth", []string{"Wireless"}},
	{"ethernet", []string{"Ethernet"}},
	{"video", []string{"Video decoding"}},
	{"temperatures", []string{heatAlone, heatByEar}},
	{"fans", []string{heatAlone, heatByEar}},
}

// The words whose tests need nobody at the keyboard and make no sound, so they can run in a
// session without a terminal.
var automaticWords = []string{"auto", "graphics", "vulkan", "browser", "webgl", "webgpu", "wireless", "wifi", "bluetooth", "ethernet", "video", "temperatures", "fans"}

// The check a crash during a step is recorded for.
var stepCheck = map[string]string{
	"Keyboard": "keyboard", "Volume and brightness keys": "keyboard", "Touchpad": "touchpad", "Touchscreen": "touchscreen",
	"Sound": "speakers", "Voice": "microphones", "Headphones": "headphones", "Headset": "headset", "Camera": "camera",
	"USB ports": "usb", "External screen": "external-display", "HDMI port": "hdmi", "Lid": "lid", "Sleep": "suspend",
	"Graphics": "gpu", "Browser": "webgl", "Ethernet": "ethernet", "Video decoding": "video-decode", heatAlone: "fans", heatByEar: "fans",
}

// StepWords lists the words a single step can be asked for by.
func StepWords() []string {
	var words []string
	for _, entry := range stepWords {
		words = append(words, entry.word)
	}
	return words
}

// KnownStep says whether a word names a step.
func KnownStep(word string) bool {
	for _, entry := range stepWords {
		if entry.word == word {
			return true
		}
	}
	return false
}

type model struct {
	run     *report.Run
	steps   []step
	at      int
	width   int
	height  int
	aborted bool
	summary *summary
	// failed holds steps that hit a fault of the test's own and were passed over.
	failed map[string]string
	// skipped holds the steps the owner passed over with Ctrl+N.
	skipped map[string]bool
	// save writes the test to disk when a step begins. Nil in tests.
	save func(step string)
}

// build makes every step this machine can do, in order.
func build(run *report.Run, facts probe.Facts, dir string) []step {
	var steps []step
	covered := map[string]bool{}
	add := func(checks string, s ...step) {
		steps = append(steps, s...)
		for _, check := range strings.Fields(checks) {
			covered[check] = true
		}
	}
	sys := machine.Real()
	if facts.Keyboard != "" {
		add("keyboard", newKeyboard(run), newEffects(run, facts))
	}
	if facts.Touchpad != "" {
		add("touchpad", newTouchpad(run, facts.Touchpad))
	}
	if facts.Touchscreen != "" {
		add("touchscreen", newTouchscreen(run, sys, facts.Touchscreen, facts.TouchscreenDevice))
	}
	if facts.SoundCard != "" && tools.Have("pw-play", "pw-record") {
		speakers, microphones := newSpeakers(run, dir), newMicrophones(run, dir)
		microphones.speakers = speakers
		// The sound step measures the speakers and the microphones together. The voice step,
		// with the owner speaking, is only for microphones that step couldn't hear anything with
		add("speakers microphones headphones headset", speakers, &skippable{step: microphones, skip: speakers.heardTone}, newHeadphones(run, dir), newHeadset(run, dir))
	}
	if facts.Camera != "" {
		camera := newCamera(run, dir)
		// Without cam the step asks the owner, and tells them how to install it
		if !camera.found() {
			camera.withoutCam()
		}
		add("camera", camera)
	}
	add("usb", newUSB(run, sys))
	add("external-display", newScreen(run, sys))
	add("hdmi", newHDMI(run, sys))
	if facts.Laptop && facts.Lid != "" {
		add("lid suspend", newLid(run, sys), newSleep(run, facts))
	} else {
		// No lid to close, on a desktop or where the lid switch wasn't found, so the step asks for sleep
		// itself
		add("suspend", newSleepAsked(run, facts, sys))
	}
	// Where the fan's speed can't be read, only the owner can say when it starts. The
	// temperature test is then done with them, before the part they can walk away from
	warm := newHeat(run, sys, dir)
	warm.sensor = len(sys.Glob("/sys/class/hwmon/hwmon*/fan*_input")) > 0
	warm.byEar, warm.handsOff = !warm.sensor, warm.sensor
	if warm.byEar {
		steps = append(steps, warm)
	}
	// What has no step of its own on this machine is asked about instead
	steps = append(steps, newQuestions(run, facts, covered))
	// Last, what needs nobody. By then the owner can walk away and come back to the results
	for _, test := range deep.Tests(sys, facts.Wifi, facts.Bluetooth, facts.Ethernet, dir) {
		if test.Name == "Temperatures" {
			// The one test that shows what it reads as it goes
			if !warm.byEar {
				steps = append(steps, warm)
			}
			continue
		}
		steps = append(steps, newAuto(run, test))
	}
	return steps
}

// records says whether any of the steps uses the microphones or the camera, so a round that
// made no recording and no picture doesn't speak of them.
func records(steps []step) bool {
	for _, s := range steps {
		switch s.name() {
		case "Sound", "Voice", "Headset", "Camera":
			return true
		}
	}
	return false
}

// handsOff tells the steps whether the round is the automatic tests alone, which may run with
// nobody there. They then start by themselves and ask nothing they can do without.
func handsOff(steps []step, words []string) {
	alone := false
	for _, word := range words {
		alone = alone || word == "auto"
	}
	for _, s := range steps {
		if step, ok := s.(unattended); ok {
			step.alone(alone)
		}
	}
}

// choose keeps the steps the given words name.
func choose(steps []step, words []string) []step {
	wanted := map[string]bool{}
	for _, word := range words {
		for _, entry := range stepWords {
			if entry.word == word {
				for _, name := range entry.steps {
					wanted[name] = true
				}
			}
		}
	}
	var chosen []step
	for _, s := range steps {
		if wanted[s.name()] {
			chosen = append(chosen, s)
		}
	}
	return chosen
}

// Run shows the guided test and sends its results. Started without a step named, it opens on
// a menu. Every round ends on a choice of going back to that menu or leaving.
func Run(run *report.Run, facts probe.Facts, options Options) error {
	dir, err := os.MkdirTemp("", "hw-test-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	run.Mode = "guided"
	// What the quick check measured, put back before each round, so a part alone reports only itself
	measured := append([]report.Result(nil), run.Results...)
	_ = report.Remember(run, time.Now())
	var said []string
	for round := 0; ; round++ {
		run.Results = append([]report.Result(nil), measured...)
		outcome, err := once(run, facts, options, dir, round == 0)
		if err != nil {
			return err
		}
		if outcome.said != "" {
			said = append(said, outcome.said)
		}
		if !outcome.again {
			break
		}
		// The start is the menu, also after steps that were named on the command line
		options.Only = nil
	}
	if len(said) > 0 {
		fmt.Println(strings.Join(said, "\n"))
	}
	return nil
}

// outcome is how one round of the test ended.
type outcome struct {
	// said is what to leave in the terminal about it.
	said string
	// again is set when the owner chose to go back to the start.
	again bool
}

// once runs the menu and whatever is chosen from it, or the steps named on the command line.
func once(run *report.Run, facts probe.Facts, options Options, dir string, initial bool) (outcome, error) {
	// A run of chosen steps reports those steps only
	if len(options.Only) > 0 {
		run.Results = nil
	}
	all := build(run, facts, dir)
	steps := all
	if len(options.Only) > 0 {
		if steps = choose(all, options.Only); len(steps) == 0 {
			return outcome{}, fmt.Errorf("this computer has nothing to test for %s", strings.Join(options.Only, ", "))
		}
	}
	handsOff(steps, options.Only)

	last := &summary{run: run, options: options, dir: dir, recorded: records(steps), once: options.Once && len(options.Only) > 0}
	m := &model{run: run, summary: last, width: 100, height: 30, failed: map[string]string{}}
	last.failed = m.failed
	sleepMode := machine.Real().Read("/sys/power/mem_sleep")
	m.save = func(step string) { _ = report.SavePending(step, sleepMode, run) }

	// Run without a step named, the test opens on a menu, with all of it or one part alone
	// What the round found is kept on the machine as its latest, whether or not it is sent
	defer func() { _ = report.Remember(run, time.Now()) }()
	start := &welcome{run: run, only: len(options.Only) > 0, kept: report.Local()}
	if options.launch == nil {
		start.thread, _ = report.ThreadFor(Workspace())
	}
	for _, entry := range menu {
		offered := choose(all, []string{entry.word})
		if len(offered) > 0 && (entry.step == "" || offered[0].name() == entry.step) {
			start.parts = append(start.parts, entry)
		}
	}
	start.pick = func(word string) {
		// One part alone reports that part only
		run.Results = nil
		handsOff(all, []string{word})
		chosen := choose(all, []string{word})
		last.recorded = records(chosen)
		m.steps = append(append([]step{start}, chosen...), last)
	}
	start.ask = start.question()
	start.api, start.options = options.API, options

	// A test found on disk stopped before its end, because the computer went down, or the test did. It
	// stays on disk until the owner has gone on from it, so opening the test and leaving again loses
	// nothing.
	var opening step = start
	resuming := false
	// Only the first round looks. Later ones follow a part that just finished
	if pending, found := report.LoadPending(); found && initial && !last.once {
		opening, steps = resume(run, pending, report.BootID(), opening, steps)
		_, resuming = opening.(*resumed)
	}

	m.steps = append(append([]step{opening}, steps...), last)
	final, err := tea.NewProgram(m).Run()
	// Whatever a step left open is closed, however the test ended
	for _, s := range all {
		if open, ok := s.(cleaner); ok {
			open.cleanup()
		}
	}
	if err != nil {
		// The saved test stays, so the next run picks it up
		return outcome{}, err
	}
	ended := final.(*model)
	// A test left on its first screen wasn't begun, so what was saved before it stays as it was
	if !(resuming && ended.at == 0) {
		report.ClearPending()
	}
	switch {
	case start.updated != nil:
		return outcome{}, start.updated
	case ended.aborted:
		return outcome{said: "Stopped. Nothing more was sent."}, nil
	case start.quit:
		return outcome{}, nil
	}
	// Back to the start when the owner chose that on the last screen
	return outcome{said: last.farewell(), again: last.again}, nil
}

// resume picks a stopped test up at the step it stopped in, with its answers restored. boot is this
// boot's id, and a test saved in another boot means the computer restarted since. A saved test
// whose step isn't among these steps is left alone.
func resume(run *report.Run, pending report.Pending, boot string, opening step, steps []step) (step, []step) {
	for at, s := range steps {
		if s.name() != pending.Step {
			continue
		}
		pending.Restore(run)
		next := steps[at+1:]
		back := &resumed{run: run, pending: pending, restarted: pending.Restarted(boot), last: len(next) == 0}
		back.ask = back.question()
		rest := append([]step{&skippable{step: s, skip: func() bool { return back.skip }}}, next...)
		return back, rest
	}
	return opening, steps
}

func (m *model) Init() tea.Cmd { return m.safeStart(m.steps[0]) }

// caught notes a step's own fault, so the step is passed over and the rest of the test, with
// everything answered so far, carries on.
func (m *model) caught(s step) {
	if fault := recover(); fault != nil {
		m.failed[s.name()] = fmt.Sprint(fault)
	}
}

func (m *model) safeStart(s step) (cmd tea.Cmd) {
	defer m.caught(s)
	return s.start()
}

func (m *model) safeUpdate(s step, msg tea.Msg) (cmd tea.Cmd) {
	defer m.caught(s)
	return s.update(msg)
}

func (m *model) over(s step) (done bool) {
	if _, failed := m.failed[s.name()]; failed || m.skipped[s.name()] {
		return true
	}
	defer func() {
		if fault := recover(); fault != nil {
			m.failed[s.name()] = fmt.Sprint(fault)
			done = true
		}
	}()
	return s.done()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.aborted = true
			return m, tea.Quit
		case "ctrl+n":
			// On to the next step from anywhere, whatever the step itself does with its keys.
			// The last step, which sends the results, isn't one to skip.
			if m.at < len(m.steps)-1 {
				if m.skipped == nil {
					m.skipped = map[string]bool{}
				}
				m.skipped[m.steps[m.at].name()] = true
				// What the step had going ends with it, like a load on the processor or an open window
				if open, ok := m.steps[m.at].(cleaner); ok {
					open.cleanup()
				}
			}
			msg = tea.KeyPressMsg{}
		}
	}
	var cmds []tea.Cmd
	if !m.skipped[m.steps[m.at].name()] {
		cmds = append(cmds, m.safeUpdate(m.steps[m.at], msg))
	}
	// On to the next step, past any that has nothing to do on this machine
	for m.over(m.steps[m.at]) {
		if m.at == len(m.steps)-1 {
			return m, tea.Quit
		}
		m.at++
		if m.save != nil {
			m.save(m.steps[m.at].name())
		}
		cmds = append(cmds, m.safeStart(m.steps[m.at]))
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	width := min(m.width, 110)
	current := m.steps[m.at]

	// Where the test is, as every step's name with the current one marked
	var progress []string
	for i, s := range m.steps {
		_, failed := m.failed[s.name()]
		switch {
		case failed:
			progress = append(progress, close_.Render("! "+s.name()))
		case m.skipped[s.name()]:
			progress = append(progress, "– "+s.name())
		case i < m.at:
			progress = append(progress, good.Render("✓ ")+s.name())
		case i == m.at:
			progress = append(progress, accent.Render("● "+s.name()))
		default:
			progress = append(progress, "○ "+s.name())
		}
	}
	machineName := strings.TrimSpace(m.run.Hardware["maker"] + " " + first(m.run.Hardware["family"], m.run.Hardware["product"]))
	lines := []string{title.Render("Are we ARM yet?") + "  " + machineName}
	skip := m.skipHint()
	if start, ok := current.(opening); ok && start.isOpening() {
		// The start screen's menu is the list of what there is, and a second list above it only repeats
		// it
		skip = ""
	} else {
		lines = append(lines, wrapProgress(progress, width-4))
	}
	// Exact rows left for the step body after the padding, title, progress bar, blank lines and hint
	overhead := 4 // Padding(1, 2) takes 2 rows and the blank lines around body take 2
	for _, line := range lines {
		overhead += strings.Count(line, "\n") + 1
	}
	bodyHeight := func(hintRows int) int {
		if m.height <= 0 {
			return 0
		}
		return max(6, m.height-overhead-hintRows)
	}
	body, hint := m.draw(current, width-4, bodyHeight(1))
	wrappedHint := wrapHint(hint+skip+" · Ctrl+C to stop", width-4)
	if hintRows := strings.Count(wrappedHint, "\n") + 1; hintRows > 1 && m.height > 0 {
		body, hint = m.draw(current, width-4, bodyHeight(hintRows))
		wrappedHint = wrapHint(hint+skip+" · Ctrl+C to stop", width-4)
	}
	lines = append(lines, "", body, "", wrappedHint)
	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	view := tea.NewView(lipgloss.NewStyle().Padding(1, 2).Render(content))
	view.AltScreen = true
	if step, ok := current.(allKeys); ok && step.wantsAllKeys() {
		// Every key as its own event, with the key it is on a US keyboard, so the picture
		// of the keyboard lights up by position whatever the layout
		view.KeyboardEnhancements = tea.KeyboardEnhancements{ReportAlternateKeys: true, ReportAllKeysAsEscapeCodes: true, ReportAssociatedText: true}
	}
	if step, ok := current.(pointer); ok && step.wantsMouse() {
		view.MouseMode = tea.MouseModeAllMotion
	}
	return view
}

// skipHint names the key that passes any step over, on every step but the last.
func (m *model) skipHint() string {
	if m.at < len(m.steps)-1 {
		return " · Ctrl+N for the next step"
	}
	return ""
}

// draw is a step's picture and hint line, or a plain note when drawing it fails.
func (m *model) draw(s step, width, height int) (body, hint string) {
	defer func() {
		if fault := recover(); fault != nil {
			m.failed[s.name()] = fmt.Sprint(fault)
			body, hint = "This step ran into a problem of the test's own and is passed over.", "Any key to go on"
		}
	}()
	return s.view(width, height), s.keys()
}

// wrapHint breaks the line of key hints between hints, so none is cut off at the window's
// edge, and a single hint longer than the window wraps like any text.
func wrapHint(hint string, width int) string {
	var lines []string
	line := ""
	for _, item := range strings.Split(hint, " · ") {
		switch {
		case line == "":
			line = item
		case lipgloss.Width(line)+3+lipgloss.Width(item) <= width:
			line += " · " + item
		default:
			lines = append(lines, line)
			line = item
		}
	}
	return wrap(strings.Join(append(lines, line), "\n"), width)
}

// wrapProgress lays the step names out on as many lines as the width needs.
func wrapProgress(items []string, width int) string {
	var lines []string
	line := ""
	for _, item := range items {
		if line != "" && lipgloss.Width(line)+3+lipgloss.Width(item) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += "   "
		}
		line += item
	}
	return strings.Join(append(lines, line), "\n")
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// skippable is a step that may be passed over without being shown.
type skippable struct {
	step
	skip func() bool
}

func (s *skippable) done() bool { return s.skip() || s.step.done() }

func (s *skippable) start() tea.Cmd {
	if s.skip() {
		return nil
	}
	return s.step.start()
}

// The wrapped step still gets every key or the pointer when it asks for them.
func (s *skippable) wantsAllKeys() bool {
	inner, ok := s.step.(allKeys)
	return ok && inner.wantsAllKeys()
}

func (s *skippable) wantsMouse() bool {
	inner, ok := s.step.(pointer)
	return ok && inner.wantsMouse()
}

func (s *skippable) cleanup() {
	if inner, ok := s.step.(cleaner); ok {
		inner.cleanup()
	}
}

// menuEntry is a part the opening menu offers, with the word that runs it alone and the checks it
// tests, whose latest results on this machine are the part's status.
type menuEntry struct {
	word, label string
	checks      []string
	// auto is set for what runs by itself, which the menu lists apart from what is done with
	// the owner.
	auto bool
	// about is said after an entry that has no status of its own.
	about string
	// step, when set, is the one step the entry stands for. It is offered only when the machine has
	// that step.
	step string
}

// The menu, in two groups, first what measures itself, then what takes someone at the computer.
var menu = []menuEntry{
	{word: "auto", label: "All of these in one go", auto: true, about: "plays test tones"},
	{word: "speakers", label: "Speakers and microphones", checks: []string{"speakers", "microphones"}, auto: true},
	{word: "graphics", label: "Graphics (Vulkan, WebGL and WebGPU)", checks: []string{"gpu", "webgl", "webgpu"}, auto: true},
	{word: "wireless", label: "Wi-Fi signal and Bluetooth range", checks: []string{"wifi", "bluetooth"}, auto: true},
	{word: "ethernet", label: "Ethernet, with a cable plugged in", checks: []string{"ethernet"}, auto: true, step: "Ethernet"},
	{word: "video", label: "Video decoding", checks: []string{"video-decode"}, auto: true},
	{word: "temperatures", label: "Temperatures and fans", checks: []string{"fans"}, auto: true, step: heatAlone},
	{word: "manual", label: "All of these in one go"},
	{word: "keyboard", label: "Keyboard, volume and brightness keys", checks: []string{"keyboard", "backlight"}},
	{word: "touchpad", label: "Touchpad", checks: []string{"touchpad"}},
	{word: "touchscreen", label: "Touchscreen", checks: []string{"touchscreen"}},
	{word: "headphones", label: "Headphones", checks: []string{"headphones"}},
	{word: "headset", label: "Headset", checks: []string{"headset"}},
	{word: "camera", label: "Camera", checks: []string{"camera"}},
	{word: "usb", label: "USB ports", checks: []string{"usb"}},
	{word: "screen", label: "External screen (USB-C / DisplayPort)", checks: []string{"external-display"}},
	{word: "hdmi", label: "HDMI port", checks: []string{"hdmi"}},
	{word: "lid", label: "Lid switch", checks: []string{"lid"}},
	{word: "sleep", label: "Sleep", checks: []string{"suspend"}},
	{word: "temperatures", label: "Temperatures, and the fan by ear", checks: []string{"fans"}, step: heatByEar},
}

// severity orders states from fine to failing, for a part's or the machine's worst.
var severity = map[string]int{report.Works: 1, report.Absent: 1, report.Partial: 2, report.Broken: 3}

// status is a menu part's standing from the machine's latest results. It is a mark for how its
// worst check stands, and after it when it was tested, and for a part that fails, why.
func (e menuEntry) status(kept map[string]report.Kept) side {
	if len(e.checks) == 0 {
		return side{text: e.about, style: soft}
	}
	var worst report.Kept
	tested := 0
	for _, check := range e.checks {
		if result, ok := kept[check]; ok {
			tested++
			if severity[result.State] > severity[worst.State] {
				worst = result
			}
		}
	}
	if tested == 0 {
		return side{mark: "○", style: soft}
	}
	when := worst.When.Format("2 Jan")
	switch worst.State {
	case report.Partial, report.Broken:
		text := when
		if why := first(worst.Note, worst.Evidence); why != "" {
			// Which of a part's checks it is, where the part has more than one
			if len(e.checks) > 1 {
				why = checkTitle[worst.Check] + ": " + why
			}
			text += " · " + why
		}
		return side{mark: map[string]string{report.Partial: "◐", report.Broken: "✗"}[worst.State], text: text, style: stateStyle(worst.State)}
	}
	// What works but measured something odd says so, as that is what an agent can be asked about
	for _, check := range e.checks {
		if result, ok := kept[check]; ok && worthALook(result.Result) {
			return side{mark: "✓", text: when + " · worth a look. " + strings.TrimRight(result.Look, "."), style: good}
		}
	}
	if tested < len(e.checks) {
		return side{mark: "✓", text: fmt.Sprintf("%s · %d of %d tested", when, tested, len(e.checks)), style: good}
	}
	return side{mark: "✓", text: when, style: good}
}

// welcome is the opening screen, with what the test does and a menu of all of it or one part.
type welcome struct {
	run *report.Run
	// only is set when the steps were named on the command line, which need no menu.
	only bool
	// parts are the menu's entries for what this machine has.
	parts []menuEntry
	// kept is the machine's latest result for each check, which the menu shows as its status.
	kept map[string]report.Kept
	// pick narrows the test to one part.
	pick func(word string)
	ask  choice
	// api is the site, asked which model this computer is so its page can be shown.
	api string
	// model is the site's answer, and looked whether it has answered.
	model   report.Model
	looked  bool
	started bool
	// part is the word of the part chosen from the menu, or "" for the whole test.
	part string
	// quit is set when the owner chose to leave from the menu.
	quit bool
	// options are the test's, for handing a failing part to an agent, and handed how that went.
	options Options
	handed  string
	// newer is the newest release when this isn't it, and updating/updateErr/updated track an
	// in-app self-update triggered from the menu.
	newer     string
	updating  bool
	updateErr string
	updated   *UpdatedError
	// offer is the choice put up for a part that fails or is worth a look, which is to test it again
	// or have an agent look into it. Nil when the menu is up.
	offer *choice
	// thread is the conversation the owner's agent has going for the hardware work, when there
	// is one, and show is what takes the owner to it, which tests replace.
	thread report.Thread
	show   func(report.Thread) error
}

// agentLine says what the owner's agent is on and how to get to it, or nothing.
func (w *welcome) agentLine() string {
	if w.thread.ID == "" {
		return ""
	}
	var titles []string
	for _, check := range w.thread.Checks {
		titles = append(titles, strings.ToLower(first(checkTitle[check], check)))
	}
	on := "the hardware work"
	if len(titles) > 0 {
		on = strings.Join(titles, ", ")
	}
	where := map[string]string{"t3": " in T3 Code", "herdr": " in herdr"}[w.thread.Kind]
	return fmt.Sprintf("Your agent is on %s%s, since %s. Press g to go to it.", on, where, w.thread.When.Format("15:04 on 2 Jan"))
}

// releaseMsg carries the newest release, when it is newer than the running one.
type releaseMsg struct{ newer string }

// updatedMsg carries the outcome of an in-app self-update triggered by pressing u in the menu.
type updatedMsg struct {
	version string
	target  string
	err     error
}

// modelMsg is the site's answer to which model this computer is.
type modelMsg struct {
	model report.Model
	err   error
}

func (w *welcome) question() choice {
	options, sides := []string{"Everything"}, []side{{text: "about fifteen minutes", style: soft}}
	heads := map[int]string{}
	for at, part := range w.parts {
		// The two groups, each under its own line
		switch {
		case part.auto && (at == 0 || !w.parts[at-1].auto):
			heads[len(options)] = "Runs by itself"
		case !part.auto && (at == 0 || w.parts[at-1].auto):
			heads[len(options)] = "Needs you"
		}
		options, sides = append(options, part.label), append(sides, part.status(w.kept))
	}
	heads[len(options)] = ""
	return choice{question: "What would you like to test?", options: append(options, "Quit"), sides: append(sides, side{}), heads: heads}
}

// standing is where the machine stands over all checks, with how many work, and what doesn't that
// no part of the menu covers, like something only measured.
func (w *welcome) standing(width int) string {
	counts := map[string]int{}
	var failing []string
	inMenu := map[string]bool{}
	for _, part := range w.parts {
		for _, check := range part.checks {
			inMenu[check] = true
		}
	}
	for check := range checkTitle {
		result, ok := w.kept[check]
		if !ok {
			counts["untested"]++
			continue
		}
		switch severity[result.State] {
		case 1:
			counts["works"]++
		case 2:
			counts["partly"]++
		case 3:
			counts["broken"]++
		}
		if severity[result.State] > 1 && !inMenu[check] {
			mark := map[int]string{2: "◐ ", 3: "✗ "}[severity[result.State]]
			line := mark + checkTitle[check] + ": " + first(result.Note, result.Evidence, stateLabel[result.State])
			if letters := []rune(line); len(letters) > width-2 && width > 20 {
				line = string(letters[:width-3]) + "…"
			}
			failing = append(failing, stateStyle(result.State).Render(line))
		}
	}
	sort.Strings(failing)
	line := fmt.Sprintf("%s · %s · %s · %d not tested",
		good.Render(fmt.Sprintf("%d working", counts["works"])), close_.Render(fmt.Sprintf("%d partly", counts["partly"])), bad.Render(fmt.Sprintf("%d broken", counts["broken"])), counts["untested"])
	if counts["partly"]+counts["broken"]+counts["untested"] == 0 {
		line = good.Render("Everything works on this computer, all green.")
	}
	if len(failing) > 5 {
		failing = append(failing[:5], fmt.Sprintf("and %d more, which hw-test status lists", len(failing)-5))
	}
	return strings.Join(append([]string{line}, failing...), "\n")
}

func (w *welcome) name() string    { return "Start" }
func (w *welcome) done() bool      { return w.started || w.only }
func (w *welcome) isOpening() bool { return true }

func (w *welcome) keys() string {
	if w.offer != nil {
		return choiceKeys + " · Esc to go back"
	}
	keys := menuKeys
	if len(w.failing()) > 0 {
		keys += " · a to let an agent look into it"
	}
	if w.model.Page != "" {
		keys += " · o to open this computer's page"
	}
	if w.newer != "" && w.options.Update != nil && !w.updating {
		keys += " · u to update"
	}
	return keys
}

// failing lists what an agent would be handed from where the cursor is, which is the checks of the
// part under it that fail or are worth a look. An agent takes one part at a time, so a part that
// can't be fixed doesn't hold up the others, and on any other line there is nothing to hand over.
func (w *welcome) failing() []string {
	all := Failing(w.kept)
	at := w.ask.cursor - 1
	if at < 0 || at >= len(w.parts) || len(w.parts[at].checks) == 0 {
		return nil
	}
	var part []string
	for _, check := range all {
		for _, tested := range w.parts[at].checks {
			if tested == check {
				part = append(part, check)
			}
		}
	}
	return part
}

func (w *welcome) start() tea.Cmd {
	if w.only {
		return nil
	}
	var asks []tea.Cmd
	if api, run := w.api, w.run; api != "" {
		asks = append(asks, func() tea.Msg {
			model, err := report.Match(api, run)
			return modelMsg{model, err}
		})
	}
	// Whether a newer release is out, asked beside the rest so the menu is up at once
	if version := w.options.Version; version != "" {
		asks = append(asks, func() tea.Msg { return releaseMsg{report.Newer(version, time.Now())} })
	}
	return tea.Batch(asks...)
}

func (w *welcome) update(msg tea.Msg) tea.Cmd {
	if answer, ok := msg.(modelMsg); ok {
		w.looked = true
		if answer.err == nil {
			w.model = answer.model
		}
		return nil
	}
	if answer, ok := msg.(handedMsg); ok {
		w.handed = answer.handed.Said
		return nil
	}
	if answer, ok := msg.(releaseMsg); ok {
		w.newer = answer.newer
		return nil
	}
	if answer, ok := msg.(updatedMsg); ok {
		w.updating = false
		if answer.err != nil {
			w.updateErr = answer.err.Error()
			return nil
		}
		w.updated = &UpdatedError{Version: answer.version, Target: answer.target}
		return tea.Quit
	}
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	if w.updating {
		return nil
	}
	if press.String() == "u" && w.newer != "" && w.options.Update != nil && w.offer == nil {
		w.updating = true
		w.updateErr = ""
		doUpdate := w.options.Update
		return func() tea.Msg {
			v, target, err := doUpdate()
			return updatedMsg{version: v, target: target, err: err}
		}
	}
	if press.String() == "o" && w.model.Page != "" {
		tools.Open(w.model.Page)
		return nil
	}
	// To the conversation the agent already has, in its window or as the same conversation opened
	// again
	if press.String() == "g" && w.thread.ID != "" && w.offer == nil {
		show := w.show
		if show == nil {
			show = func(thread report.Thread) error {
				return tools.Show(tools.Session{Kind: thread.Kind, ID: thread.ID}, Workspace())
			}
		}
		if err := show(w.thread); err != nil {
			w.handed = "Your agent's conversation couldn't be opened (" + err.Error() + ")."
		} else {
			w.handed = "Your agent's conversation is open."
		}
		return nil
	}
	failing := w.failing()
	hand := func() tea.Cmd {
		w.handed = "Writing the brief and opening your agent…"
		return handOver(w.run, w.options, w.model, failing)
	}
	// The choice for a part with something to look into. Nothing has to be tested again to have an
	// agent work on it
	if w.offer != nil {
		picked := w.offer.update(press)
		if press.String() == "esc" {
			picked = 2
		}
		switch picked {
		case 0:
			w.offer = nil
			w.part = w.parts[w.ask.cursor-1].word
			w.pick(w.part)
			w.started = true
		case 1:
			w.offer = nil
			return hand()
		case 2:
			w.offer = nil
		}
		return nil
	}
	if press.String() == "a" && len(failing) > 0 {
		return hand()
	}
	if len(w.ask.options) == 0 {
		w.ask = w.question()
	}
	picked := w.ask.update(press)
	switch {
	case picked < 0:
		return nil
	case picked > len(w.parts):
		w.quit = true
		return tea.Quit
	case picked > 0 && w.pick != nil:
		// A part that fails, or works with something worth a look, can go to an agent as it stands
		if failing = w.failing(); len(failing) > 0 {
			w.offer = &choice{question: strings.Join(Summed(w.kept, failing), "\n"), options: []string{"Test it again", "Let an agent look into it", "Back to the list"}}
			return nil
		}
		w.part = w.parts[picked-1].word
		w.pick(w.part)
	}
	w.started = true
	return nil
}

func (w *welcome) view(width, height int) string {
	if len(w.ask.options) == 0 {
		w.ask = w.question()
	}
	if w.offer != nil {
		return w.offer.view(width)
	}
	// What this is, and where this computer's results are once the site has said which model it is
	intro := wrap("Checks what works on this computer and puts it on its page on arewearmyet.com.", width)
	switch {
	case w.model.Page != "":
		intro += "\n" + accent.Hyperlink(w.model.Page).Render(w.model.Page)
	case w.looked && w.model.ID == "" && w.api != "":
		intro += "\n" + wrap("The board doesn't have this computer yet. Sending a test adds what it finds, with a form to put the model on the board.", width)
	}
	switch {
	case w.updating:
		intro += "\n" + accent.Render(wrap(fmt.Sprintf("Updating to hw-test %s…", w.newer), width))
	case w.updateErr != "":
		intro += "\n" + bad.Render(wrap(fmt.Sprintf("Update failed (%s). Run hw-test update to try again.", w.updateErr), width))
	case w.newer != "" && w.options.Update != nil:
		intro += "\n" + close_.Render(wrap(fmt.Sprintf("hw-test %s is out, and this is %s. Press u to update now, or run hw-test update later.", w.newer, w.options.Version), width))
	case w.newer != "":
		intro += "\n" + close_.Render(wrap(fmt.Sprintf("hw-test %s is out, and this is %s. Leave with Quit and run hw-test update to get it.", w.newer, w.options.Version), width))
	}
	standing := wrap(w.standing(width), width)
	if line := w.agentLine(); line != "" {
		standing += "\n" + accent.Render(wrap(line, width))
	}
	// The command that goes straight to the part the cursor is on
	tip := wrap("Add a part's name to the command to go straight to it, like hw-test camera.", width)
	if at := w.ask.cursor - 1; at >= 0 && at < len(w.parts) {
		tip = wrap("hw-test "+w.parts[at].word+" goes straight to this part.", width)
		// Why the part under the cursor fails, in full, since beside it there is only room for the start
		if status := w.parts[at].status(w.kept); status.mark == "◐" || status.mark == "✗" {
			tip = status.style.Render(wrap(status.mark+" "+status.text, width)) + "\n" + tip
		}
	}
	if w.handed != "" {
		tip = accent.Render(wrap(w.handed, width))
	}
	private := wrap("Only results are sent. A picture or recording the test makes never leaves this computer.", width)

	// In a window too short for all of it, the menu comes first. What is only said around it gives
	// way, and a menu that still doesn't fit scrolls with the cursor
	lines := func(texts ...string) int {
		total := 0
		for _, text := range texts {
			if text != "" {
				total += strings.Count(text, "\n") + 2
			}
		}
		return total
	}
	menu := w.ask.view(width)
	foot := func() string { return strings.TrimSpace(tip + "\n" + private) }
	for _, text := range []*string{&tip, &private, &intro} {
		if lines(intro, standing, menu, foot()) <= height+1 {
			break
		}
		*text = ""
	}
	if over := lines(intro, standing, menu, foot()) - (height + 1); over > 0 {
		// Only the line of counts is left of where the machine stands
		standing, _, _ = strings.Cut(standing, "\n")
		menu = w.ask.viewIn(width, max(6, height+1-lines(intro, standing, foot())-1))
	}
	var shown []string
	for _, text := range []string{intro, standing, menu, foot()} {
		if text != "" {
			shown = append(shown, text)
		}
	}
	return strings.Join(shown, "\n\n")
}

// resumed opens a test that stopped before its end. When the computer has restarted since, it asks
// what happened. A restart in the middle of a step is what that step found, but only the owner
// knows whether the computer went down by itself.
type resumed struct {
	run       *report.Run
	pending   report.Pending
	restarted bool
	// last is set when the step it stopped in is the test's last, so the results come next
	last bool
	ask  choice
	// skip is set when the step it stopped in is to be passed over.
	skip bool
	over bool
}

func (r *resumed) question() choice {
	step := r.pending.Step
	if r.restarted {
		return choice{question: "The last test stopped during its " + step + " step, and the computer has restarted since. Your answers up to there are kept. What happened?",
			options: []string{"The computer crashed or restarted by itself during that step", "I restarted it or closed the test myself"}}
	}
	return choice{question: "The last test stopped during its " + step + " step. Your answers up to there are kept.",
		options: []string{"Try the " + step + " step again", "Skip the " + step + " step"}}
}

func (r *resumed) name() string    { return "Welcome back" }
func (r *resumed) isOpening() bool { return true }
func (r *resumed) start() tea.Cmd  { return nil }
func (r *resumed) done() bool      { return r.over }
func (r *resumed) keys() string    { return choiceKeys }

func (r *resumed) update(msg tea.Msg) tea.Cmd {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	picked := r.ask.update(press)
	if picked < 0 {
		return nil
	}
	r.over = true
	switch {
	case r.restarted && picked == 0:
		// It went down by itself. That is the step's result, and the step isn't run again
		r.skip = true
		if check := stepCheck[r.pending.Step]; check != "" {
			r.pending.Crashed(r.run, check)
		}
	case !r.restarted && picked == 1:
		r.skip = true
	}
	return nil
}

func (r *resumed) view(width, height int) string {
	text := r.ask.view(width)
	switch {
	case r.restarted && r.last:
		text += "\n\n" + wrap("A crash during a step is recorded as what that step found. It was the test's last step, so the whole test's results come next.", width)
	case r.restarted:
		text += "\n\n" + wrap("A crash during a step is recorded as what that step found, and the test goes on with the next step.", width)
	case r.last:
		text += "\n\n" + wrap("It is the test's last step, so the whole test's results come after it.", width)
	}
	return text
}

// Status lists the machine's latest result for every check, for `hw-test status`. That is what
// works here, what doesn't and why, and what hasn't been tested, without running anything.
func Status(kept map[string]report.Kept) string {
	var checks []string
	for check := range checkTitle {
		checks = append(checks, check)
	}
	// What fails first, then what works, then what is untested, and by name within each
	rank := func(check string) int {
		result, ok := kept[check]
		if !ok {
			return 0
		}
		return severity[result.State]
	}
	sort.Slice(checks, func(a, b int) bool {
		if rank(checks[a]) != rank(checks[b]) {
			return rank(checks[a]) > rank(checks[b])
		}
		return checkTitle[checks[a]] < checkTitle[checks[b]]
	})
	var lines []string
	counts := map[int]int{}
	for _, check := range checks {
		result, ok := kept[check]
		counts[rank(check)]++
		if !ok {
			lines = append(lines, fmt.Sprintf("  ○ %-30s not tested", checkTitle[check]))
			continue
		}
		mark := map[int]string{1: "✓", 2: "◐", 3: "✗"}[severity[result.State]]
		line := fmt.Sprintf("  %s %-30s %-18s %s  %s", mark, checkTitle[check], stateLabel[result.State], result.When.Format("2006-01-02"), result.Kernel)
		if why := first(result.Note, result.Evidence); why != "" && severity[result.State] > 1 {
			line += "\n      " + why
		}
		lines = append(lines, line)
	}
	head := fmt.Sprintf("%d working, %d partly, %d broken, %d not tested", counts[1], counts[2], counts[3], counts[0])
	return head + "\n\n" + strings.Join(lines, "\n")
}
