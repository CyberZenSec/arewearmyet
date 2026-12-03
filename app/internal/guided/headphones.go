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

// headphones plays the tone once wired headphones or a TRRS headset are plugged in, asks where it
// came from (including swapped left/right channels), and optionally tests a TRRS headset microphone.
// Where the sound server offers no headphone output, it asks first whether the computer has a
// headphone socket at all. Many laptops have only USB-C ports, and an owner who plugs USB-C
// headphones in would otherwise report a jack that isn't there as broken.
type headphones struct {
	run   *report.Run
	dir   string
	phase string // socket, intro, playing, ask, headset, mic-intro, mic-recording, mic-playing, mic-ask
	ask   choice
	// socket asks whether there is one, where the sound server offers no headphone output
	socket choice
	// headset asks whether the tester plugged in a 4-ring TRRS headset with a microphone
	headset choice
	micAsk  choice
	// none is set when the sound server offers no headphone output, and goes with the result
	none    bool
	swapped bool
	// headset microphone port detection and recording state
	micOffered   bool
	micAvailable bool
	micKnown     bool
	recording    *tools.Recording
	began        time.Time
	level        int
	loudest      int
	gain         float64
	input        string
	over         bool
}

// headphoneOutput and headsetMicInput are how the step learns whether the built-in sound card
// offers headphone output and headset microphone input ports.
var headphoneOutput = tools.HeadphoneOutput
var headsetMicInput = tools.HeadsetMicInput
var recordAudio = tools.Record

// noOutput and noHeadsetMic are the evidence strings that go with results where a built-in port is missing.
const noOutput = "the sound server offers no headphone output on the built-in sound card"
const noHeadsetMic = "the sound server offers no headset microphone input on the built-in sound card"

func newHeadphones(run *report.Run, dir string) *headphones {
	h := &headphones{
		run:   run,
		dir:   dir,
		phase: "intro",
		ask: choice{
			question: "Where did the tones come from?",
			options: []string{
				"The headphones, left then right",
				"The headphones, right then left (swapped)",
				"The headphones, but only one side",
				"The laptop's speakers, not the headphones",
				"Nowhere, I heard nothing",
				"Play them again",
			},
		},
		headset: choice{
			question: "Does this plug have a built-in microphone (a 4-ring TRRS headset)?",
			options: []string{
				"No, headphones only (or skip headset mic)",
				"Yes, test the headset microphone",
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

func (h *headphones) name() string   { return "Headphones" }
func (h *headphones) start() tea.Cmd { return nil }
func (h *headphones) done() bool     { return h.over }

func (h *headphones) keys() string {
	switch h.phase {
	case "socket", "headset", "mic-ask":
		return choiceKeys
	case "intro":
		return "Enter once they're plugged in · s if you have none at hand · a if it has no headphone jack"
	case "playing":
		return "Playing…"
	case "mic-intro":
		return "Enter to record headset mic · s to skip headset mic"
	case "mic-recording":
		return "Recording…"
	case "mic-playing":
		return "Playing it back…"
	}
	return choiceKeys
}

// play sounds the tone on the left, then on the right.
func (h *headphones) play() tea.Cmd {
	h.phase = "playing"
	dir := h.dir
	return func() tea.Msg {
		for _, side := range []int{audio.Left, audio.Right} {
			file := filepath.Join(dir, "headphones.wav")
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

func (h *headphones) recordMic() tea.Cmd {
	recording, err := recordAudio(filepath.Join(h.dir, "headset-mic.wav"))
	if err != nil {
		note := "Headphones play cleanly, but headset microphone recording did not start."
		if h.swapped {
			note = "Left and right headphone channels are swapped, and headset microphone recording did not start."
		}
		h.run.Set("headphones", report.Partial, report.Owner, h.joinEvidence("headset microphone recording didn't start ("+err.Error()+")"), note)
		h.over = true
		return nil
	}
	h.recording, h.began, h.phase, h.level = recording, time.Now(), "mic-recording", 0
	return h.tickMic()
}

func (h *headphones) tickMic() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		if time.Since(h.began) >= recordFor {
			return recordedMsg{samples: audio.Samples(h.recording.Stop())}
		}
		samples := audio.Samples(h.recording.SoFar())
		if len(samples) > audio.Rate/5 {
			samples = samples[len(samples)-audio.Rate/5:]
		}
		return meterMsg{level: audio.Level(samples)}
	})
}

func (h *headphones) micSilent() bool { return audio.Decibels(h.loudest) < silentBelow }
func (h *headphones) micQuiet() bool {
	return !h.micSilent() && audio.Decibels(h.loudest) < quietBelow
}

func (h *headphones) micMeasured() string {
	text := fmt.Sprintf("headset mic recorded at %.0f dB, where the test tone plays at %.0f dB", audio.Decibels(h.loudest), audio.Decibels(audio.ToneLevel))
	if h.input != "" {
		text += ", " + h.input
	}
	return text
}

func (h *headphones) joinEvidence(extra ...string) string {
	var parts []string
	if h.none {
		parts = append(parts, noOutput)
	}
	if h.micKnown && !h.micOffered {
		parts = append(parts, noHeadsetMic)
	} else if h.micKnown && h.micOffered && !h.micAvailable {
		parts = append(parts, "headset microphone port not marked available")
	}
	for _, p := range extra {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "; ")
}

func (h *headphones) finishPlaybackOnly() {
	if h.swapped {
		h.run.Set("headphones", report.Partial, report.Owner, h.evidence(), "Left and right headphone channels are swapped.")
	} else {
		h.run.Set("headphones", report.Works, report.Owner, h.evidence(), "")
	}
	h.over = true
}

func (h *headphones) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case meterMsg:
		if h.phase == "mic-recording" {
			h.level = msg.level
			return h.tickMic()
		}
	case recordedMsg:
		if h.phase == "mic-recording" {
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
		} else {
			h.phase = "ask"
		}
	case tea.KeyPressMsg:
		switch h.phase {
		case "socket":
			switch h.socket.update(msg) {
			case 0:
				h.run.Set("headphones", report.Absent, report.Owner, noOutput, "")
				h.over = true
			case 1:
				h.phase = "intro"
			}
		case "intro":
			switch msg.String() {
			case "enter", "space":
				return h.play()
			case "a":
				h.run.Set("headphones", report.Absent, report.Owner, h.evidence(), "")
				h.over = true
			case "s":
				h.over = true
			}
		case "ask":
			set := func(state, note string) {
				h.run.Set("headphones", state, report.Owner, h.evidence(), note)
				h.over = true
			}
			switch h.ask.update(msg) {
			case 0:
				h.swapped = false
				h.phase = "headset"
			case 1:
				h.swapped = true
				h.phase = "headset"
			case 2:
				set(report.Partial, "Only one side of the headphones plays.")
			case 3:
				set(report.Broken, "With headphones plugged in, the sound stays on the speakers.")
			case 4:
				set(report.Broken, "With headphones plugged in, there is no sound at all.")
			case 5:
				return h.play()
			}
		case "headset":
			switch h.headset.update(msg) {
			case 0:
				h.finishPlaybackOnly()
			case 1:
				h.micOffered, h.micAvailable, h.micKnown = headsetMicInput()
				h.phase = "mic-intro"
			}
		case "mic-intro":
			switch msg.String() {
			case "enter", "space":
				return h.recordMic()
			case "s":
				h.finishPlaybackOnly()
			}
		case "mic-ask":
			ev := h.joinEvidence(h.micMeasured())
			switch h.micAsk.update(msg) {
			case 0:
				switch {
				case h.micKnown && !h.micOffered:
					note := "Headphones play cleanly, but the sound server offers no headset microphone input on the built-in sound card."
					if h.swapped {
						note = "Left and right headphone channels are swapped, and the sound server offers no headset microphone input on the built-in sound card."
					}
					h.run.Set("headphones", report.Partial, report.Owner, ev, note)
				case h.micQuiet():
					note := fmt.Sprintf("Headphones play cleanly, but the headset microphone records quietly, %.0f dB below the test tone.", audio.Decibels(audio.ToneLevel)-audio.Decibels(h.loudest))
					if h.swapped {
						note = fmt.Sprintf("Left and right headphone channels are swapped, and the headset microphone records quietly, %.0f dB below the test tone.", audio.Decibels(audio.ToneLevel)-audio.Decibels(h.loudest))
					}
					h.run.Set("headphones", report.Partial, report.Owner, ev, note)
				case h.swapped:
					h.run.Set("headphones", report.Partial, report.Owner, ev, "Left and right headphone channels are swapped; headset microphone works.")
				default:
					h.run.Set("headphones", report.Works, report.Owner, ev, "")
				}
				h.over = true
			case 1:
				note := "Headphones play cleanly, but the headset microphone recording is muffled, distorted or noisy."
				if h.swapped {
					note = "Left and right headphone channels are swapped, and the headset microphone recording is muffled, distorted or noisy."
				}
				h.run.Set("headphones", report.Partial, report.Owner, ev, note)
				h.over = true
			case 2:
				note := "Headphones play cleanly, but the headset microphone did not record."
				if h.swapped {
					note = "Left and right headphone channels are swapped, and the headset microphone did not record."
				}
				h.run.Set("headphones", report.Partial, report.Owner, ev, note)
				h.over = true
			case 3:
				return h.recordMic()
			}
		}
	}
	return nil
}

// evidence says that no headphone output is offered, where that is so. A socket that is there with
// no output behind it is a fault of its own, which an agent can start from.
func (h *headphones) evidence() string {
	if h.none {
		return noOutput
	}
	return ""
}

func (h *headphones) view(width, height int) string {
	switch h.phase {
	case "socket":
		return wrap("Now the headphone jack. Linux offers no headphone output on this computer, as on laptops that have only USB-C ports. USB-C headphones and adapters are sound cards of their own and are not this test.", width) + "\n\n" + h.socket.view(width)
	case "intro":
		return wrap("Now the headphone jack, the small round socket for a 3.5 mm plug. Plug in wired headphones (3-ring TRS) or a headset with a microphone (4-ring TRRS) and press Enter. A short tone plays on the left, then on the right. USB-C headphones and adapters are sound cards of their own and are not this test.", width)
	case "playing":
		return accent.Render("▶ Playing a tone on the left, then on the right")
	case "headset":
		return h.headset.view(width)
	case "mic-intro":
		text := "Headset microphone test. Press Enter, then say a few words into the headset microphone (not the laptop). It records four seconds, measures the level, and plays it back through your headphones."
		if h.micKnown && !h.micOffered {
			text = "Linux offers no headset microphone input on the built-in sound card, so recording may pick up the laptop's built-in microphone or silence. Press Enter to record four seconds anyway, or s to finish without the headset mic test."
		} else if h.micKnown && !h.micAvailable {
			text = "Linux lists a headset microphone input on the built-in sound card, though it did not mark the plug as connected. Press Enter to record four seconds anyway, or s to skip."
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
