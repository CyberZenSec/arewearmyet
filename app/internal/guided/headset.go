package guided

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/birkskyum/arewearmyet/app/internal/audio"
	"github.com/birkskyum/arewearmyet/app/internal/report"
	"github.com/birkskyum/arewearmyet/app/internal/tools"
)

// headset tests a wired 4-ring TRRS headset on the 3.5 mm combination jack independently of
// 3-ring TRS headphones: first stereo playback (including swapped channels), then headset
// microphone detection, recording, and playback.
type headset struct {
	run   *report.Run
	dir   string
	phase string // socket, intro, playing, ask, mic-missing, mic-intro, mic-recording, mic-playing, mic-ask
	ask   choice
	// socket asks whether there is one, where the sound server offers no headphone output
	socket     choice
	micMissing choice
	micAsk     choice
	// none is set when the sound server offers no headphone output, and goes with the result
	none bool
	// playback tracks the TRRS hearing test result: "", "works", "swapped", "one-side"
	playback string
	// headset microphone port detection and recording state
	micState  tools.HeadsetMicState
	micChecks int
	recording *tools.Recording
	began     time.Time
	level     int
	loudest   int
	gain      float64
	input     string
	over      bool
}

// headsetMicInput and recordAudio are hooks replaced in tests.
var headsetMicInput = tools.HeadsetMicInput
var recordAudio = tools.Record

const (
	noHeadsetMic          = "the sound server offers no headset microphone input on the built-in sound card"
	unavailableHeadsetMic = "headset microphone port not marked available"
)

func newHeadset(run *report.Run, dir string) *headset {
	h := &headset{
		run:   run,
		dir:   dir,
		phase: "intro",
		ask: choice{
			question: "Where did the tones come from?",
			options: []string{
				"The headset, left then right",
				"The headset, right then left (swapped)",
				"The headset, but only one side",
				"The laptop's speakers, not the headset",
				"Nowhere, I heard nothing",
				"Play them again",
			},
		},
		micMissing: choice{
			question: "What would you like to do?",
			options: []string{
				"Check again (after re-plugging or trying another headset)",
				"Record that the headset microphone was not detected",
				"Try recording anyway",
				"Skip the headset test",
			},
		},
	}
	if offered, known := headphoneOutput(); known && !offered {
		h.none = true
		h.phase = "socket"
		h.socket = choice{
			question: "Does this computer have a headphone socket, the small round one for a 3.5 mm plug?",
			options:  []string{"No, it has none", "Yes, it has one"},
		}
	}
	return h
}

func (h *headset) name() string { return "Headset" }

// start mirrors an absent 3.5 mm jack already recorded by the Headphones step in the same run so
// owners of USB-C-only laptops are not asked twice, and skips repeating the socket question if the
// Headphones step already confirmed a jack exists.
func (h *headset) start() tea.Cmd {
	switch h.run.State("headphones") {
	case report.Absent:
		h.run.Set("headset", report.Absent, report.Owner, h.evidence(), "")
		h.over = true
	case report.Works, report.Partial, report.Broken:
		if h.phase == "socket" {
			h.phase = "intro"
		}
	}
	return nil
}

func (h *headset) done() bool { return h.over }

func (h *headset) cleanup() {
	if h.recording != nil {
		h.recording.Stop()
		h.recording = nil
	}
}

func (h *headset) keys() string {
	switch h.phase {
	case "socket", "ask", "mic-missing", "mic-ask":
		return choiceKeys
	case "intro":
		return "Enter once it's plugged in · s if you have no wired headset at hand · a if it has no headphone jack"
	case "playing":
		return "Playing…"
	case "mic-intro":
		return "Enter to record headset mic · s to skip the headset test"
	case "mic-recording":
		return "Recording…"
	case "mic-playing":
		return "Playing it back…"
	}
	return choiceKeys
}

// play sounds the tone on the left, then on the right.
func (h *headset) play() tea.Cmd {
	h.phase = "playing"
	dir := h.dir
	return func() tea.Msg {
		for _, side := range []int{audio.Left, audio.Right} {
			file := filepath.Join(dir, "headset.wav")
			if err := os.WriteFile(file, audio.Tone(side, 1.5), 0o600); err != nil {
				return playedMsg{err}
			}
			if err := tools.Play(file, 5*time.Second); err != nil {
				return playedMsg{err}
			}
		}
		return playedMsg{}
	}
}

func (h *headset) probeMic() {
	h.micState = headsetMicInput()
	h.micChecks++
	if h.micState.NotDetected() {
		h.micMissing.cursor = 0
		h.phase = "mic-missing"
		return
	}
	h.phase = "mic-intro"
}

func (h *headset) playbackPrefix() string {
	switch h.playback {
	case "swapped":
		return "Left and right headset channels are swapped"
	case "one-side":
		return "Only one side of the headset plays"
	default:
		return "Headset playback works"
	}
}

func (h *headset) recordMic() tea.Cmd {
	recording, err := recordAudio(filepath.Join(h.dir, "headset-mic.wav"))
	if err != nil {
		note := h.playbackPrefix() + ", and headset microphone recording did not start."
		if h.playback == "works" {
			note = "Headset playback works, but headset microphone recording did not start."
		}
		h.run.Set("headset", report.Partial, report.Owner, h.joinEvidence("headset microphone recording didn't start ("+err.Error()+")"), note)
		h.over = true
		return nil
	}
	h.recording, h.began, h.phase, h.level = recording, time.Now(), "mic-recording", 0
	return h.tickMic()
}

type headsetRecErrMsg struct{ err error }

func (h *headset) tickMic() tea.Cmd {
	rec := h.recording
	began := h.began
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		if rec == nil {
			return nil
		}
		if err := rec.EarlyError(); err != nil {
			return headsetRecErrMsg{err: err}
		}
		if time.Since(began) >= recordFor {
			return recordedMsg{samples: audio.Samples(rec.Stop())}
		}
		samples := audio.Samples(rec.SoFar())
		if len(samples) > audio.Rate/5 {
			samples = samples[len(samples)-audio.Rate/5:]
		}
		return meterMsg{level: audio.Level(samples)}
	})
}

func (h *headset) micSilent() bool { return audio.Decibels(h.loudest) < silentBelow }
func (h *headset) micQuiet() bool {
	return !h.micSilent() && audio.Decibels(h.loudest) < quietBelow
}

func (h *headset) micMeasured() string {
	text := fmt.Sprintf("headset mic recorded at %.0f dB, where the test tone plays at %.0f dB", audio.Decibels(h.loudest), audio.Decibels(audio.ToneLevel))
	if h.input != "" {
		text += ", " + h.input
	}
	return text
}

func (h *headset) evidence() string {
	if h.none {
		return noOutput
	}
	return ""
}

func (h *headset) joinEvidence(extra ...string) string {
	var parts []string
	if h.none {
		parts = append(parts, noOutput)
	}
	if h.micState.Known && !h.micState.Offered {
		parts = append(parts, noHeadsetMic)
	} else if h.micState.Known && h.micState.Unavailable {
		parts = append(parts, unavailableHeadsetMic)
	}
	for _, p := range extra {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "; ")
}

func (h *headset) combineNote(micIssue string) string {
	if h.playback == "works" {
		return "Headset playback works, but " + micIssue
	}
	return h.playbackPrefix() + ", and " + micIssue
}

func (h *headset) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case meterMsg:
		if h.phase == "mic-recording" {
			h.level = msg.level
			return h.tickMic()
		}
	case headsetRecErrMsg:
		if h.phase == "mic-recording" {
			h.recording = nil
			h.run.Set("headset", report.Partial, report.Owner, h.joinEvidence("headset microphone recording failed ("+msg.err.Error()+")"), h.combineNote("headset microphone recording failed."))
			h.over = true
		}
	case recordedMsg:
		if h.phase == "mic-recording" {
			h.recording = nil
			h.loudest = audio.Loudest(msg.samples)
			boosted, gain := audio.Boost(msg.samples)
			h.gain = gain
			h.input = ""
			if volume, muted, ok := tools.InputVolume(); ok {
				h.input = fmt.Sprintf("input volume %d%%", int(volume*100+0.5))
				if muted {
					h.input += ", muted"
				}
			}
			question := "That was your headset microphone recording. Is your voice clear?"
			if gain >= 1.5 {
				question = fmt.Sprintf("That was your headset microphone recording, played %.0f times louder than it was recorded. Is your voice clear?", gain)
			}
			h.micAsk = choice{
				question: question,
				options: []string{
					"Yes, clear",
					"Muffled, distorted or noisy",
					"No voice, or it came from the laptop's built-in mic",
					"Record again",
				},
			}
			h.phase = "mic-playing"
			file := filepath.Join(h.dir, "headset-mic-played.wav")
			if err := os.WriteFile(file, audio.WAV(boosted, 1), 0o600); err != nil {
				return func() tea.Msg { return playedMsg{err} }
			}
			return func() tea.Msg { return playedMsg{err: tools.Play(file, recordFor+3*time.Second)} }
		}
	case playedMsg:
		if h.phase == "mic-playing" {
			h.phase = "mic-ask"
		} else if h.phase == "playing" {
			h.phase = "ask"
		}
	case tea.KeyPressMsg:
		switch h.phase {
		case "socket":
			switch h.socket.update(msg) {
			case 0:
				h.run.Set("headset", report.Absent, report.Owner, noOutput, "")
				h.over = true
			case 1:
				h.phase = "intro"
			}
		case "intro":
			switch msg.String() {
			case "enter", "space":
				return h.play()
			case "a":
				h.run.Set("headset", report.Absent, report.Owner, h.evidence(), "")
				h.over = true
			case "s":
				h.over = true
			}
		case "ask":
			switch h.ask.update(msg) {
			case 0:
				h.playback = "works"
				h.probeMic()
			case 1:
				h.playback = "swapped"
				h.probeMic()
			case 2:
				h.playback = "one-side"
				h.probeMic()
			case 3:
				h.micState = headsetMicInput()
				h.run.Set("headset", report.Broken, report.Owner, h.joinEvidence(), "With a headset plugged in, the sound stays on the speakers.")
				h.over = true
			case 4:
				h.micState = headsetMicInput()
				h.run.Set("headset", report.Broken, report.Owner, h.joinEvidence(), "With a headset plugged in, there is no sound at all.")
				h.over = true
			case 5:
				return h.play()
			}
		case "mic-missing":
			switch h.micMissing.update(msg) {
			case 0:
				h.probeMic()
			case 1:
				h.run.Set("headset", report.Partial, report.Owner, h.joinEvidence(), h.combineNote("no headset microphone was detected."))
				h.over = true
			case 2:
				h.phase = "mic-intro"
			case 3:
				h.over = true
			}
		case "mic-intro":
			switch msg.String() {
			case "enter", "space":
				return h.recordMic()
			case "s":
				h.over = true
			}
		case "mic-ask":
			ev := h.joinEvidence(h.micMeasured())
			switch h.micAsk.update(msg) {
			case 0:
				switch {
				case h.micState.Known && !h.micState.Offered:
					h.run.Set("headset", report.Partial, report.Owner, ev, h.combineNote("the sound server offers no headset microphone input on the built-in sound card."))
				case h.micState.Known && h.micState.Unavailable:
					h.run.Set("headset", report.Partial, report.Owner, ev, h.combineNote("the headset microphone port was not marked available (recording likely used the built-in microphone)."))
				case h.micQuiet():
					h.run.Set("headset", report.Partial, report.Owner, ev, h.combineNote(fmt.Sprintf("the headset microphone records quietly, %.0f dB below the test tone.", audio.Decibels(audio.ToneLevel)-audio.Decibels(h.loudest))))
				case h.playback == "swapped":
					h.run.Set("headset", report.Partial, report.Owner, ev, "Left and right headset channels are swapped; headset microphone works.")
				case h.playback == "one-side":
					h.run.Set("headset", report.Partial, report.Owner, ev, "Only one side of the headset plays; headset microphone works.")
				default:
					h.run.Set("headset", report.Works, report.Owner, ev, "")
				}
				h.over = true
			case 1:
				h.run.Set("headset", report.Partial, report.Owner, ev, h.combineNote("the headset microphone recording is muffled, distorted or noisy."))
				h.over = true
			case 2:
				h.run.Set("headset", report.Partial, report.Owner, ev, h.combineNote("the headset microphone did not record."))
				h.over = true
			case 3:
				return h.recordMic()
			}
		}
	}
	return nil
}

func (h *headset) view(width, height int) string {
	switch h.phase {
	case "socket":
		return wrap("Now a wired headset on the 3.5 mm jack. Linux offers no headphone output on this computer, as on laptops that have only USB-C ports. USB-C and Bluetooth headsets are sound cards of their own and are not this test.", width) + "\n\n" + h.socket.view(width)
	case "intro":
		return wrap("Now a wired headset on the 3.5 mm jack (a 4-ring TRRS plug with a built-in microphone). Plug in your wired headset and press Enter. First a short tone plays on the left, then on the right, and then the headset microphone is tested. USB-C and Bluetooth headsets are sound cards of their own and are not this test.", width)
	case "playing":
		return accent.Render("▶ Playing a tone on the left, then on the right")
	case "mic-missing":
		headline := "No headset microphone was detected."
		if h.micChecks > 1 {
			headline = fmt.Sprintf("Checked again (attempt %d): still no headset microphone detected.", h.micChecks)
		}
		detail := "Linux offers no headset microphone input on the built-in sound card."
		if h.micState.Offered && h.micState.Unavailable {
			detail = "Linux lists a headset microphone input on the built-in sound card, but it is marked unavailable (the jack did not switch to it, so input stays on the internal microphone)."
		}
		return close_.Render(wrap(headline, width)) + "\n\n" + wrap(detail, width) + "\n\n" + h.micMissing.view(width)
	case "mic-intro":
		text := "Headset microphone test. Press Enter, then say a few words into the headset microphone (not the laptop). It records four seconds, measures the level, and plays it back through your headset."
		if h.micState.NotDetected() {
			text = "No headset microphone was detected on the built-in sound card, so recording may pick up the laptop's built-in microphone or silence. Press Enter to record four seconds anyway, or s to skip."
		} else if h.micState.Known && h.micState.Offered && !h.micState.Available {
			text = "Linux lists a headset microphone input on the built-in sound card, though its plug state is unknown. Press Enter, then say a few words into the headset microphone (not the laptop) to record four seconds."
		}
		return wrap(text, width) + "\n\n" + private(width)
	case "mic-recording":
		left := recordFor - time.Since(h.began)
		return accent.Render(fmt.Sprintf("● Recording headset mic, speak now  (%.0f s left)", math.Max(0, left.Seconds()))) + "\n\n" + meter(h.level, min(width, 60)) + "\n\n" + soft.Render("Only on this computer. Not sent.")
	case "mic-playing":
		return accent.Render("▶ Playing your headset recording back")
	case "mic-ask":
		return h.micAsk.view(width) + "\n\n" + soft.Render(wrap("The test measured "+h.micMeasured()+". Only these numbers are sent, not the recording.", width))
	}
	return h.ask.view(width)
}
