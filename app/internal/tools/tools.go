// Package tools runs the programs the guided test needs, which are PipeWire's player and recorder,
// libcamera's cam, the volume control and the browser. Every one of them is given a time limit and
// killed at the end of it, because players and recorders have been seen to hang after their last
// sample.
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Have says whether a program is installed.
func Have(names ...string) bool {
	for _, name := range names {
		if _, err := exec.LookPath(name); err != nil {
			return false
		}
	}
	return true
}

// HeadphoneOutput says whether the sound server offers a headphone output on a sound card that is
// part of the computer. known is false where that can't be asked. A laptop with only USB-C ports
// has none, and the kernel's own "Headphone Jack" control says nothing, as the Yoga Slim 7x has
// that control and no socket. USB and Bluetooth sound cards don't count, since an adapter or a pair
// of USB-C headphones is a sound card of its own.
func HeadphoneOutput() (offered, known bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "pactl", "list", "cards")
	command.Env = append(os.Environ(), "LC_ALL=C")
	out, err := command.Output()
	if err != nil || !strings.Contains(string(out), "Card #") {
		return false, false
	}
	return headphonePort(string(out)), true
}

var outputPort = regexp.MustCompile(`(?m)^\s*(?:\[Out\]\s+)?([^:\n]+):([^\n]*)`)
var inputPort = regexp.MustCompile(`(?m)^\s*\[In\]\s+([^:\n]+):([^\n]*)`)
var legacyInputPort = regexp.MustCompile(`(?m)^\s*(analog-input-[^:\s]+):([^\n]*)`)

// headphonePort reads pactl's list of cards for a headphone output on a built-in card.
func headphonePort(cards string) bool {
	for _, card := range strings.Split(cards, "Card #")[1:] {
		if !builtInCard(card) {
			continue
		}
		for _, port := range outputPort.FindAllStringSubmatch(card, -1) {
			trimmed := strings.TrimSpace(port[0])
			if strings.HasPrefix(trimmed, "[In]") || strings.HasPrefix(strings.ToLower(strings.TrimSpace(port[1])), "analog-input-") {
				continue
			}
			rest := port[2]
			if !strings.Contains(rest, "(type: ") {
				continue
			}
			if strings.Contains(rest, "(type: Headphones") || strings.Contains(rest, "(type: Headset") || strings.Contains(strings.ToLower(port[1]), "headphone") {
				return true
			}
		}
	}
	return false
}

// HeadsetMicState describes what the sound server reports for a built-in 3.5 mm headset microphone.
type HeadsetMicState struct {
	// Known is true when the sound server could be queried.
	Known bool
	// Offered is true when a built-in sound card lists a headset microphone input port.
	Offered bool
	// Available is true when a built-in headset microphone port is explicitly marked available.
	Available bool
	// Unavailable is true when the built-in card lists headset mic port(s) and all are explicitly marked not available.
	Unavailable bool
}

// Detected says whether a headset microphone is definitively absent or unavailable.
// It returns false only when the sound server could be queried and confirmed either no headset
// mic port exists on the built-in card or every headset mic port is marked not available.
func (s HeadsetMicState) NotDetected() bool {
	return s.Known && (!s.Offered || s.Unavailable)
}

// HeadsetMicInput says what the sound server reports for a headset microphone input on a built-in
// sound card (whether any port is offered, available, or explicitly not available).
func HeadsetMicInput() HeadsetMicState {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "pactl", "list", "cards")
	command.Env = append(os.Environ(), "LC_ALL=C")
	out, err := command.Output()
	if err != nil || !strings.Contains(string(out), "Card #") {
		return HeadsetMicState{}
	}
	state := headsetMicPort(string(out))
	state.Known = true
	return state
}

func builtInCard(card string) bool {
	name := ""
	if at := strings.Index(card, "Name: "); at >= 0 {
		name = strings.Fields(card[at+len("Name: "):])[0]
	}
	return !strings.Contains(name, ".usb-") && !strings.HasPrefix(name, "bluez")
}

// headsetMicPort reads pactl's list of cards for a headset microphone input on a built-in card.
func headsetMicPort(cards string) HeadsetMicState {
	var state HeadsetMicState
	seenUnavailable := false
	seenUnknown := false
	for _, card := range strings.Split(cards, "Card #")[1:] {
		if !builtInCard(card) {
			continue
		}
		matches := inputPort.FindAllStringSubmatch(card, -1)
		matches = append(matches, legacyInputPort.FindAllStringSubmatch(card, -1)...)
		for _, port := range matches {
			name, rest := strings.ToLower(port[1]), strings.ToLower(port[2])
			isHeadset := strings.Contains(rest, "type: headset") ||
				strings.Contains(rest, "type: headphones") ||
				strings.Contains(name, "headset") ||
				strings.Contains(rest, "headset") ||
				strings.Contains(rest, "mic jack")
			if !isHeadset {
				continue
			}
			state.Offered = true
			switch {
			case strings.Contains(rest, ", available)"):
				state.Available = true
			case strings.Contains(rest, ", not available)"):
				seenUnavailable = true
			default:
				seenUnknown = true
			}
		}
	}
	state.Unavailable = state.Offered && !state.Available && !seenUnknown && seenUnavailable
	return state
}

// Play plays a sound file and returns when it ends, or after limit.
func Play(file string, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	command := exec.CommandContext(ctx, "pw-play", file)
	command.WaitDelay = time.Second
	err := command.Run()
	if ctx.Err() != nil {
		return nil // it played, and hung on the way out
	}
	return err
}

// Recording is a microphone recording in progress.
type Recording struct {
	File    string
	command *exec.Cmd
	done    chan error
	stderr  bytes.Buffer
}

// Record starts recording the default microphone to a mono WAV file.
func Record(file string) (*Recording, error) {
	command := exec.Command("pw-record", "--rate", "48000", "--channels", "1", "--format", "s16", file)
	recording := &Recording{File: file, command: command, done: make(chan error, 1)}
	command.Stderr = &recording.stderr
	if err := command.Start(); err != nil {
		return nil, err
	}
	go func() { recording.done <- command.Wait() }()
	return recording, nil
}

// EarlyError reports whether the recorder exited prematurely with an error before Stop was called.
func (r *Recording) EarlyError() error {
	select {
	case err := <-r.done:
		// Put the error back so a later Stop doesn't block waiting for done.
		r.done <- err
		if err != nil {
			if msg := strings.TrimSpace(r.stderr.String()); msg != "" {
				return fmt.Errorf("%v: %s", err, lastLine(msg))
			}
			return err
		}
		return errors.New("recorder exited early")
	default:
		return nil
	}
}

// Stop ends the recording, asking first and killing after a second, and returns the file's bytes.
func (r *Recording) Stop() []byte {
	_ = r.command.Process.Signal(syscall.SIGINT)
	select {
	case <-r.done:
	case <-time.After(time.Second):
		_ = r.command.Process.Kill()
		// A recorder that can't even be killed is left behind rather than waited for
		select {
		case <-r.done:
		case <-time.After(2 * time.Second):
		}
	}
	data, _ := os.ReadFile(r.File)
	return data
}

// So far returns what has been written to the recording up to now, for a level meter.
func (r *Recording) SoFar() []byte {
	data, _ := os.ReadFile(r.File)
	return data
}

// ErrCameraBusy says another program holds the camera. Outside PipeWire only one can at a time.
var ErrCameraBusy = errors.New("another program is using the camera")

// Shot is a camera frame as a PPM file's bytes, and how the camera got to it.
type Shot struct {
	PPM []byte
	// Took is how long the camera ran before the frame that was kept.
	Took time.Duration
	// Settled is false when the picture was still getting brighter or darker at the end.
	Settled bool
}

// The camera is given this long to adjust to the light. libcamera's software processing raises a
// sensor's gain a step at a time, and from a cold start in a dim room that was measured at
// eight seconds on a Yoga Slim 7x.
const (
	settleFrames = 450
	settleWindow = time.Second
	settleWithin = 2.0
)

type sample struct {
	at   time.Duration
	mean float64
}

// settled says whether the brightness has stopped changing, which is when it moved by no more than
// two of 255 over the last second. The first frames are left out, as the camera's processing has
// only just started on them.
func settled(samples []sample) bool {
	if len(samples) < 4 {
		return false
	}
	samples = samples[2:]
	now := samples[len(samples)-1].at
	if now-samples[0].at < settleWindow {
		return false
	}
	low, high := samples[len(samples)-1].mean, samples[len(samples)-1].mean
	for _, s := range samples {
		if now-s.at <= settleWindow {
			low, high = min(low, s.mean), max(high, s.mean)
		}
	}
	return high-low <= settleWithin
}

// brightness is the mean of a PPM frame's colour values, and whether the frame is whole.
func brightness(ppm []byte) (float64, bool) {
	var width, height, depth, at int
	if n, err := fmt.Sscanf(string(ppm[:min(len(ppm), 40)]), "P6\n%d %d\n%d\n", &width, &height, &depth); n != 3 || err != nil {
		return 0, false
	}
	for newlines := 0; at < len(ppm) && newlines < 3; at++ {
		if ppm[at] == '\n' {
			newlines++
		}
	}
	pixels := ppm[at:]
	if width < 1 || height < 1 || len(pixels) != width*height*3 {
		return 0, false
	}
	step := max(1, len(pixels)/60000)
	sum, count := 0, 0
	for i := 0; i < len(pixels); i += step {
		sum += int(pixels[i])
		count++
	}
	return float64(sum) / float64(count), true
}

// Frame runs a camera until its picture has settled on a brightness, and returns that
// frame. A fixed handful of frames is too few, since the picture starts dark and brightens over
// seconds. cam takes its optional values attached (--capture=450), and a PPM file holds only 24-bit
// pixels, hence the pixel format. Frames are deleted as they come, so a long wait doesn't fill the
// folder.
//
// On laptops with dual-interface USB UVC webcams (an RGB webcam plus an IR sensor), libcamera's
// uvcvideo handler only offers MJPG/YUYV (not BGR888/RGB888), so cam's PPMWriter rejects the RGB
// camera. Rather than falling through to the greyscale IR sensor, Frame falls back to ffmpeg on
// the non-IR V4L2 capture node and only tries IR cameras when no RGB camera exists.
func Frame(dir string) (Shot, error) {
	rgb, ir := classifyCameras()
	var last error
	busy := false
	tryCam := func(cameras []string) (Shot, bool) {
		for _, camera := range cameras {
			for _, format := range []string{"BGR888", "RGB888"} {
				shot, out, err, raw := capture(dir, camera, format)
				if len(shot.PPM) > 0 {
					return shot, true
				}
				if strings.Contains(out, "resource busy") {
					busy = true
					break
				}
				last = camFailure(out, err, raw)
				if strings.Contains(out, "not found") {
					break
				}
			}
		}
		return Shot{}, false
	}

	if shot, ok := tryCam(rgb); ok {
		return shot, nil
	}
	// Try non-IR V4L2/UVC capture devices via ffmpeg before giving up (handles MJPG/YUYV-only
	// webcams that libcamera's cam PPMWriter cannot write directly).
	devices := rgbV4L2Devices()
	if len(devices) > 0 && Have(ffmpegBin) {
		for _, dev := range devices {
			shot, out, err := captureV4L2(dir, dev)
			if len(shot.PPM) > 0 {
				return shot, nil
			}
			if strings.Contains(strings.ToLower(out), "device or resource busy") {
				busy = true
				continue
			}
			if last == nil && err != nil {
				last = fmt.Errorf("ffmpeg gave no frame from %s (%v): %s", dev, err, lastLine(out))
			}
		}
	}
	// Only fall back to IR sensors when no RGB camera was detected at all.
	if len(rgb) == 0 && len(devices) == 0 {
		if shot, ok := tryCam(ir); ok {
			return shot, nil
		}
	}
	if busy {
		return Shot{}, ErrCameraBusy
	}
	if last == nil {
		last = errors.New("no camera gave a frame")
	}
	return Shot{}, last
}

var (
	videoSysRoot = "/sys/class/video4linux"
	videoDevRoot = "/dev"
	ffmpegBin    = "ffmpeg"
	camEntry     = regexp.MustCompile(`^\s*(\d+):\s*(.+)$`)
	camUSBHint   = regexp.MustCompile(`:(\d+\.\d+)-([0-9a-fA-F]{4}):([0-9a-fA-F]{4})`)
	camPixFmt    = regexp.MustCompile(`(?m)^\s*\*\s*Pixelformat:\s*([A-Za-z0-9_]+)`)
	v4l2FourCC   = regexp.MustCompile(`\[\d+\]:\s*'([^']+)'`)
	irCamera     = regexp.MustCompile(`(?i)(^|[^a-z])(ir|infrared|mono|grey|gray|depth)([^a-z]|$)`)
	monoFormat   = regexp.MustCompile(`(?i)^(R8|R10|R12|R16|GREY|Y8|Y10|Y12|Y16|Z16|INVZ)(_|$)`)
)

// listCameras returns camera indices from cam -l, putting non-IR cameras ahead of IR sensors.
func listCameras() []string {
	rgb, ir := classifyCameras()
	return append(rgb, ir...)
}

// classifyCameras splits cameras from cam -l into RGB and IR/monochrome indices using cam -l
// descriptions, parent USB interface sysfs labels, and libcamera pixel formats from cam -I.
func classifyCameras() (rgb, ir []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "cam", "-l")
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if err != nil {
		return []string{"1"}, nil
	}
	type camDesc struct {
		idx, desc string
	}
	var found []camDesc
	for _, line := range strings.Split(string(out), "\n") {
		if m := camEntry.FindStringSubmatch(line); m != nil {
			found = append(found, camDesc{m[1], m[2]})
		}
	}
	if len(found) == 0 {
		return []string{"1"}, nil
	}
	for _, c := range found {
		if isIRCamera(c.idx, c.desc, len(found) > 1) {
			ir = append(ir, c.idx)
		} else {
			rgb = append(rgb, c.idx)
		}
	}
	return rgb, ir
}

func isIRCamera(idx, desc string, probeFormats bool) bool {
	if irCamera.MatchString(desc) {
		return true
	}
	if usbInterfaceIsIR(desc) {
		return true
	}
	if !probeFormats {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "cam", "-c", idx, "-I")
	cmd.WaitDelay = time.Second
	info, err := cmd.CombinedOutput()
	if err == nil {
		return formatsOnlyMono(camPixFmt.FindAllStringSubmatch(string(info), -1))
	}
	return false
}

// formatsOnlyMono returns true when at least one pixel format is listed and every listed format
// is greyscale/monochrome or depth.
func formatsOnlyMono(matches [][]string) bool {
	if len(matches) == 0 {
		return false
	}
	for _, m := range matches {
		if !monoFormat.MatchString(strings.TrimSpace(m[1])) {
			return false
		}
	}
	return true
}

// usbInterfaceIsIR resolves a cam -l USB identifier (like ":1.2-30c9:00d9") against sysfs video
// devices and checks whether its parent USB interface descriptor names an IR camera.
func usbInterfaceIsIR(desc string) bool {
	m := camUSBHint.FindStringSubmatch(desc)
	if m == nil {
		return false
	}
	wantIface, wantVid, wantPid := ":"+m[1], strings.ToLower(m[2]), strings.ToLower(m[3])
	entries, err := os.ReadDir(videoSysRoot)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "video") {
			continue
		}
		base := filepath.Join(videoSysRoot, e.Name())
		devDir := filepath.Join(base, "device")
		resolved, err := filepath.EvalSymlinks(devDir)
		if err != nil {
			resolved = devDir
		}
		if !strings.HasSuffix(resolved, wantIface) {
			continue
		}
		vid := strings.ToLower(strings.TrimSpace(readText(filepath.Join(resolved, "..", "idVendor"))))
		pid := strings.ToLower(strings.TrimSpace(readText(filepath.Join(resolved, "..", "idProduct"))))
		if (vid != "" || pid != "") && (vid != wantVid || pid != wantPid) {
			continue
		}
		if iface := readText(filepath.Join(resolved, "interface")); irCamera.MatchString(iface) {
			return true
		}
	}
	return false
}

// rgbV4L2Devices lists /dev/video* nodes belonging to non-IR UVC capture cameras, sorted by
// device number. Metadata nodes (index != 0), video codecs, camss subdevices, and IR/greyscale
// nodes are skipped.
func rgbV4L2Devices() []string {
	entries, err := os.ReadDir(videoSysRoot)
	if err != nil {
		return nil
	}
	type devNode struct {
		num  int
		path string
	}
	var nodes []devNode
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "video") {
			continue
		}
		num, err := strconv.Atoi(strings.TrimPrefix(e.Name(), "video"))
		if err != nil {
			continue
		}
		base := filepath.Join(videoSysRoot, e.Name())
		name := readText(filepath.Join(base, "name"))
		lower := strings.ToLower(name)
		if name == "" || strings.Contains(lower, "iris") || strings.Contains(lower, "venus") || strings.Contains(lower, "decoder") ||
			strings.HasPrefix(name, "msm_vfe") || strings.HasPrefix(name, "msm_csi") || strings.Contains(lower, "camss") {
			continue
		}
		if !strings.Contains(lower, "camera") && !strings.Contains(lower, "webcam") && !strings.Contains(name, "UVC") {
			continue
		}
		if idx := readText(filepath.Join(base, "index")); idx != "" && idx != "0" {
			continue
		}
		iface := readText(filepath.Join(base, "device", "interface"))
		if irCamera.MatchString(name) || irCamera.MatchString(iface) {
			continue
		}
		devPath := filepath.Join(videoDevRoot, e.Name())
		if _, err := os.Stat(devPath); err != nil {
			continue
		}
		if Have("v4l2-ctl") {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			out, err := exec.CommandContext(ctx, "v4l2-ctl", "-d", devPath, "--list-formats").CombinedOutput()
			cancel()
			if err == nil && formatsOnlyMono(v4l2FourCC.FindAllStringSubmatch(string(out), -1)) {
				continue
			}
		}
		nodes = append(nodes, devNode{num: num, path: devPath})
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].num < nodes[j].num })
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.path
	}
	return out
}

func readText(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// captureV4L2 captures PPM frames from a V4L2 webcam via ffmpeg using the same settle loop as cam.
func captureV4L2(dir, device string) (Shot, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, ffmpegBin, "-nostdin", "-hide_banner", "-loglevel", "error",
		"-f", "v4l2", "-i", device, "-frames:v", strconv.Itoa(settleFrames),
		"-f", "image2", "-c:v", "ppm", filepath.Join(dir, "frame-%06d.ppm"))
	command.Cancel = func() error { return command.Process.Signal(os.Interrupt) }
	command.WaitDelay = 3 * time.Second
	var out strings.Builder
	command.Stdout, command.Stderr = &out, &out
	if err := command.Start(); err != nil {
		return Shot{}, "", err
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	frames := func() []string {
		found, _ := filepath.Glob(filepath.Join(dir, "frame-*.ppm"))
		sort.Strings(found)
		return found
	}
	var shot Shot
	var samples []sample
	var seen string
	var started time.Time
	var err error
	for running := true; running; {
		select {
		case err = <-done:
			running = false
		case <-time.After(150 * time.Millisecond):
		}
		found := frames()
		if running && len(found) > 0 {
			found = found[:len(found)-1]
		}
		for len(found) > 1 {
			os.Remove(found[0])
			found = found[1:]
		}
		if len(found) == 0 || found[0] == seen {
			continue
		}
		data, readErr := os.ReadFile(found[0])
		mean, whole := brightness(data)
		if readErr != nil || !whole {
			continue
		}
		if started.IsZero() {
			started = time.Now()
		}
		seen = found[0]
		shot.PPM, shot.Took = data, time.Since(started)
		samples = append(samples, sample{shot.Took, mean})
		if running && !shot.Settled && settled(samples) {
			shot.Settled = true
			cancel()
		}
	}
	for _, frame := range frames() {
		os.Remove(frame)
	}
	return shot, out.String(), err
}

func camFailure(out string, err error, raw bool) error {
	detail := camDiagnostic(out)
	if raw {
		if detail != "" {
			return fmt.Errorf("cam wrote non-PPM frames: %s", detail)
		}
		return fmt.Errorf("cam wrote non-PPM frames")
	}
	if detail == "" {
		detail = lastLine(out)
	}
	return fmt.Errorf("cam gave no frame (%v): %s", err, detail)
}

func camDiagnostic(out string) string {
	var hint string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "Stream configuration") || strings.Contains(line, "ERROR") || strings.Contains(line, "Unable to") || strings.Contains(line, "not found") || strings.Contains(line, "Failed") {
			hint = line
		}
	}
	last := lastLine(out)
	if hint != "" && hint != last {
		if len(hint) > 160 {
			hint = hint[:160]
		}
		return hint
	}
	return last
}

func capture(dir, camera, format string) (Shot, string, error, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "cam", "-c", camera, "--capture="+strconv.Itoa(settleFrames), "--stream", "pixelformat="+format, "--file="+filepath.Join(dir, "frame-#.ppm"))
	// Interrupted, cam stops the camera and finishes the frame it is writing
	command.Cancel = func() error { return command.Process.Signal(os.Interrupt) }
	command.WaitDelay = 3 * time.Second
	var out strings.Builder
	command.Stdout, command.Stderr = &out, &out
	if err := command.Start(); err != nil {
		return Shot{}, "", err, false
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	frames := func() []string {
		found, _ := filepath.Glob(filepath.Join(dir, "frame-*.ppm"))
		sort.Strings(found)
		return found
	}
	var shot Shot
	var samples []sample
	var seen string
	var started time.Time
	var err error
	nonPPM := 0
	for running := true; running; {
		select {
		case err = <-done:
			running = false
		case <-time.After(150 * time.Millisecond):
		}
		found := frames()
		// The newest file may be half written, so the one before it is read
		if running && len(found) > 0 {
			found = found[:len(found)-1]
		}
		for len(found) > 1 {
			os.Remove(found[0])
			found = found[1:]
		}
		if len(found) == 0 || found[0] == seen {
			continue
		}
		data, readErr := os.ReadFile(found[0])
		mean, whole := brightness(data)
		if readErr != nil || !whole {
			// A sensor that fell back to raw YUV or greyscale writes non-PPM files; stop early.
			if readErr == nil && started.IsZero() && len(data) >= 16 && !bytes.HasPrefix(data, []byte("P6")) {
				seen = found[0]
				nonPPM++
				if running && nonPPM >= 3 {
					cancel()
				}
			}
			continue
		}
		if started.IsZero() {
			started = time.Now()
		}
		seen = found[0]
		shot.PPM, shot.Took = data, time.Since(started)
		samples = append(samples, sample{shot.Took, mean})
		if running && !shot.Settled && settled(samples) {
			shot.Settled = true
			cancel()
		}
	}
	for _, frame := range frames() {
		os.Remove(frame)
	}
	return shot, out.String(), err, nonPPM > 0 && len(shot.PPM) == 0
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	line := lines[len(lines)-1]
	if len(line) > 160 {
		line = line[:160]
	}
	return line
}

// Volume is the default speakers' volume, 0 to 1 and above, and whether they are muted.
func Volume() (level float64, muted, ok bool) { return volume("@DEFAULT_AUDIO_SINK@") }

// AtHalfVolume sets the speakers to half volume, unmuted, and returns what puts them back as
// they were. A sound test at a known volume gives numbers that can be compared between
// machines and from one kernel to the next. Without a volume control it does nothing.
func AtHalfVolume() (restore func()) {
	level, muted, ok := Volume()
	if !ok {
		return func() {}
	}
	set := func(level float64, muted bool) {
		for _, args := range [][]string{{"set-volume", "@DEFAULT_AUDIO_SINK@", strconv.FormatFloat(level, 'f', 2, 64)}, {"set-mute", "@DEFAULT_AUDIO_SINK@", map[bool]string{true: "1", false: "0"}[muted]}} {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			command := exec.CommandContext(ctx, "wpctl", args...)
			command.WaitDelay = time.Second
			_ = command.Run()
			cancel()
		}
	}
	set(0.5, false)
	return func() { set(level, muted) }
}

// InputVolume is the default microphone's input volume, and whether it is muted.
func InputVolume() (level float64, muted, ok bool) { return volume("@DEFAULT_AUDIO_SOURCE@") }

func volume(device string) (level float64, muted, ok bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "wpctl", "get-volume", device)
	command.WaitDelay = time.Second
	out, err := command.Output()
	if err != nil {
		return 0, false, false
	}
	// "Volume: 0.50" or "Volume: 0.50 [MUTED]"
	fields := strings.Fields(string(out))
	if len(fields) < 2 {
		return 0, false, false
	}
	level, err = strconv.ParseFloat(fields[1], 64)
	return level, strings.Contains(string(out), "MUTED"), err == nil
}

// Viewer is an image viewer showing a picture in a window of its own.
type Viewer struct {
	command *exec.Cmd
	// Closed is closed when the viewer's window has gone.
	Closed chan struct{}
}

var imageViewers = []string{"imv", "loupe", "eog", "gwenview", "feh", "nsxiv", "sxiv", "ristretto", "xdg-open"}

// CanView reports whether an image viewer is available to show a camera frame at full size.
func CanView() bool {
	for _, viewer := range imageViewers {
		if Have(viewer) {
			return true
		}
	}
	return false
}

// View opens a picture in imv (Omarchy's viewer) or the first installed Linux image viewer.
// It returns nil when no viewer is available.
func View(file string) *Viewer {
	chosen := ""
	for _, viewer := range imageViewers {
		if Have(viewer) {
			chosen = viewer
			break
		}
	}
	if chosen == "" {
		return nil
	}
	command := exec.Command(chosen, file)
	if command.Start() != nil {
		return nil
	}
	viewer := &Viewer{command: command, Closed: make(chan struct{})}
	go func() {
		_ = command.Wait()
		close(viewer.Closed)
	}()
	return viewer
}

// InstallHint returns a distro-appropriate install command for a helper package.
func InstallHint(pkg string) string {
	switch {
	case Have("pacman"):
		return "sudo pacman -S " + pkg
	case Have("apt-get"):
		return "sudo apt install " + pkg
	case Have("dnf"):
		return "sudo dnf install " + pkg
	case Have("zypper"):
		return "sudo zypper install " + pkg
	case Have("nix-shell"):
		nixPkg := pkg
		if pkg == "libcamera-tools" {
			nixPkg = "libcamera"
		}
		return "nix-shell -p " + nixPkg
	default:
		return "sudo pacman -S " + pkg
	}
}

// Close shuts the viewer's window if it is still open.
func (v *Viewer) Close() {
	if v == nil {
		return
	}
	select {
	case <-v.Closed:
	default:
		if v.command != nil && v.command.Process != nil {
			_ = v.command.Process.Kill()
		}
	}
}

// Open shows a web page in the default browser, without waiting for it.
func Open(url string) {
	command := exec.Command("xdg-open", url)
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if command.Start() == nil {
		go command.Wait()
	}
}

// ErrNoTerminal says there is no way here to open a terminal window.
var ErrNoTerminal = errors.New("no terminal window can be opened from here")

// Terminal opens a terminal window on the owner's desktop running the given program, the way
// Omarchy opens its own screens, and returns once it is on its way.
func Terminal(program string, args ...string) error { return TerminalIn("", program, args...) }

// TerminalIn is Terminal with the folder the program starts in.
func TerminalIn(dir, program string, args ...string) error {
	var line []string
	// A terminal the owner named themselves is taken at its word
	named := false
	switch custom := strings.Fields(os.Getenv("HW_TEST_TERMINAL")); {
	case len(custom) > 0:
		line, named = custom, true
	case Have("omarchy-launch-tui"):
		line = []string{"omarchy-launch-tui", "--app-id=org.omarchy.hw-test"}
	case Have("xdg-terminal-exec"):
		line = []string{"xdg-terminal-exec", "-e"}
	case Have("kitty"):
		line = []string{"kitty", "--"}
	case Have("alacritty"):
		line = []string{"alacritty", "-e"}
	case Have("ghostty"):
		line = []string{"ghostty", "-e"}
	case Have("foot"):
		line = []string{"foot", "--"}
	case Have("konsole"):
		line = []string{"konsole", "-e"}
	case Have("ptyxis"):
		line = []string{"ptyxis", "--"}
	case Have("kgx"):
		line = []string{"kgx", "-e"}
	case Have("gnome-terminal"):
		line = []string{"gnome-terminal", "--"}
	case Have("xfce4-terminal"):
		line = []string{"xfce4-terminal", "-x"}
	case Have("xterm"):
		line = []string{"xterm", "-e"}
	default:
		return ErrNoTerminal
	}
	// The launcher starting says nothing about a window. Over ssh, or before anyone has logged
	// in, there is no desktop to open one on, and the launcher still starts. So the program is
	// wrapped to leave a mark the moment it runs, and a window that never does is no window.
	mark := filepath.Join(os.TempDir(), fmt.Sprintf("hw-test-window-%d-%d", os.Getpid(), time.Now().UnixNano()))
	wrapped := append([]string{"sh", "-c", `: > "$0"; exec "$@"`, mark, program}, args...)
	if named {
		wrapped = append([]string{program}, args...)
	}
	command := exec.Command(line[0], append(line[1:], wrapped...)...)
	command.Dir = dir
	command.Env = OwnersEnv(os.Environ())
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return err
	}
	go command.Wait()
	if named {
		return nil
	}
	for waited := time.Duration(0); waited < WindowWait; waited += 50 * time.Millisecond {
		if _, err := os.Stat(mark); err == nil {
			os.Remove(mark)
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return ErrNoTerminal
}

// WindowWait is how long a window gets to come up before it counts as not opened.
var WindowWait = 10 * time.Second

// OwnersEnv is an environment for a window the owner looks at, made from one that may be an
// agent's. Agents run their commands with colours off and paging off, which suits their
// reading and makes a window opened from there come up grey and bare.
func OwnersEnv(env []string) []string {
	var kept []string
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		switch {
		case name == "NO_COLOR", name == "CLICOLOR" && value == "0", name == "FORCE_COLOR" && value == "0", name == "TERM" && value == "dumb":
		case (name == "PAGER" || name == "GIT_PAGER") && value == "cat":
		default:
			kept = append(kept, entry)
		}
	}
	return kept
}

// Session is a conversation of the owner's agent, as its own program names it. People use
// different agents, by whichever subscription they have, and each keeps its conversations
// its own way. Going on in the same one keeps everything the agent has learnt so far.
type Session struct {
	// Kind is the program that holds it, either t3 (a T3 Code thread) or herdr (a herdr pane), which
	// both run whatever agent the owner has inside them, or codex or claude for those two started
	// plainly in a terminal.
	Kind string `json:"kind,omitempty"`
	ID   string `json:"id,omitempty"`
}

// holders are the programs that say which conversation this is, and how. The ones that hold other
// agents inside them come first, since their thread or pane is what the owner looks at.
var holders = [][2]string{{"T3CODE_THREAD_ID", "t3"}, {"HERDR_PANE_ID", "herdr"}, {"CODEX_THREAD_ID", "codex"}, {"CLAUDE_CODE_SESSION_ID", "claude"}}

// CurrentSessions are the conversations this program was started from, outermost first. A Codex
// running in a T3 Code thread is both, and the thread is tried first.
func CurrentSessions() []Session {
	var held []Session
	for _, known := range holders {
		if id := strings.TrimSpace(os.Getenv(known[0])); id != "" {
			held = append(held, Session{Kind: known[1], ID: id})
		}
	}
	return held
}

// CurrentSession is the outermost of them, or none.
func CurrentSession() Session {
	if held := CurrentSessions(); len(held) > 0 {
		return held[0]
	}
	return Session{}
}

// T3 Code runs whichever agent the owner has, by its own name for it. These are its names for
// the agents Omarchy can set as the default.
var t3Drivers = map[string]string{"codex": "codex", "claude": "claudeAgent", "agy": "antigravity", "opencode": "opencode", "cursor-agent": "cursor", "grok": "grok"}

// t3Model picks the agent and model a new T3 Code thread runs, which is the owner's default agent
// in Omarchy, on the model T3 Code lists for it first. HW_TEST_T3_MODEL, as provider/model, says
// otherwise. Empty means T3 Code's own default for the project.
func t3Model() (provider, model string) {
	if given := strings.SplitN(os.Getenv("HW_TEST_T3_MODEL"), "/", 2); len(given) == 2 {
		return given[0], given[1]
	}
	chosen, _ := exec.Command("omarchy-default-agent").Output()
	provider = t3Drivers[strings.TrimSpace(string(chosen))]
	if provider == "" {
		return "", ""
	}
	home := os.Getenv("T3CODE_HOME")
	if home == "" {
		user, _ := os.UserHomeDir()
		home = filepath.Join(user, ".t3")
	}
	var listed struct {
		Manifest struct {
			CurrentModels map[string][]string `json:"currentModels"`
			Providers     map[string]struct {
				Defaults map[string]string `json:"defaults"`
			} `json:"providers"`
		} `json:"manifest"`
	}
	if data, err := os.ReadFile(filepath.Join(home, "userdata", "model-manifest.json")); err == nil {
		_ = json.Unmarshal(data, &listed)
	}
	if model = listed.Manifest.Providers[provider].Defaults["chat"]; model == "" && len(listed.Manifest.CurrentModels[provider]) > 0 {
		model = listed.Manifest.CurrentModels[provider][0]
	}
	if model == "" {
		return "", ""
	}
	return provider, model
}

// t3Wait is how long T3 Code is given to come up once it has been started.
var t3Wait = 40 * time.Second

// t3Up makes sure T3 Code's own server answers, starting the app when it is installed but
// not running. Someone who uses T3 Code wants their agent there, not in a terminal, just
// because the app happened to be closed.
func t3Up(dir string) bool {
	answers := func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, "t3", "thread", "list", "--project", dir)
		out, err := command.CombinedOutput()
		// A folder that is no project yet is still an answer from a running server
		return err == nil || !strings.Contains(string(out), "No running T3 Code server")
	}
	if answers() {
		return true
	}
	if !t3Launch() {
		return false
	}
	for waited := time.Duration(0); waited < t3Wait; waited += time.Second {
		time.Sleep(time.Second)
		if answers() {
			return true
		}
	}
	return false
}

// t3Scope is how long the launcher is given to hand T3 Code over to a group of its own.
var t3Scope = 5 * time.Second

// t3Launch starts T3 Code's app in a control group of its own, as the desktop's launcher does.
// The app is an AppImage, which serves its own files from a helper process, and that helper
// stays in the group of whoever started the app. Started straight from the service that brings
// an agent back after a restart, the helper was stopped when that service ended a few seconds
// later, and the app's window died with it while its thread went on. Where no such group can
// be made, the app is started as before.
func t3Launch() bool {
	launch := []string{"gtk-launch", "t3code.desktop"}
	if !Have(launch[0]) {
		return false
	}
	start := func(line []string) *exec.Cmd {
		command := exec.Command(line[0], line[1:]...)
		command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if command.Start() != nil {
			return nil
		}
		return command
	}
	if Have("systemd-run") {
		if scoped := start(append([]string{"systemd-run", "--user", "--scope", "--collect", "--quiet", "--"}, launch...)); scoped != nil {
			done := make(chan error, 1)
			go func() { done <- scoped.Wait() }()
			select {
			case err := <-done:
				if err == nil {
					return true
				}
			case <-time.After(t3Scope):
				return true
			}
		}
	}
	plain := start(launch)
	if plain == nil {
		return false
	}
	go plain.Wait()
	return true
}

// t3Restore is how long T3 Code is given to bring a thread back once its server answers,
// t3Alive how long a thread it shows at work is watched for a sign of it, and t3Look how often
// the thread is looked at.
var t3Restore, t3Alive, t3Look = 15 * time.Second, 30 * time.Second, 2 * time.Second

// t3State reads a thread's status from T3 Code, a mark that changes whenever the thread moves
// on, and the thread's title.
func t3State(id, dir string) (status, mark, title string, ok bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "t3", "thread", "show", "--json", "--messages", "1", id)
	command.Dir = dir
	out, err := command.Output()
	start := strings.IndexByte(string(out), '{')
	if err != nil || start < 0 {
		return "", "", "", false
	}
	var shown struct {
		Thread struct {
			Status    string `json:"status"`
			Title     string `json:"title"`
			ItemCount int    `json:"itemCount"`
			UpdatedAt string `json:"updatedAt"`
		} `json:"thread"`
	}
	if json.Unmarshal(out[start:], &shown) != nil || shown.Thread.Status == "" {
		return "", "", "", false
	}
	return shown.Thread.Status, fmt.Sprintf("%d %s", shown.Thread.ItemCount, shown.Thread.UpdatedAt), shown.Thread.Title, true
}

// T3TookUp says whether T3 Code went on with a thread by itself after its app started again,
// and gives the thread's title. T3 Code brings a thread that was at work back when the app
// starts. A message sent to it then only waits in the thread's queue, and reaches the agent a
// turn later, when it has long gone on and is told to start over. So a thread that is at work
// and moving needs no message. One that is shown at work and stands still doesn't count,
// since a message is then the one thing that may still reach its agent.
func T3TookUp(id, dir string) (title string, took bool) {
	if id == "" || !Have("t3") || !t3Up(dir) {
		return "", false
	}
	// A thread counts as at work from the moment T3 Code prepares its turn
	atWork := map[string]bool{"running": true, "starting": true, "preparing": true, "queued": true}
	status, first, title, ok := t3State(id, dir)
	if !ok {
		return "", false
	}
	// T3 Code's server answers a moment before it has brought its threads back, so a thread that
	// isn't at work yet is given that moment. One that comes to work while it is watched was
	// brought back by T3 Code, since nothing else was sent to it
	for waited := time.Duration(0); !atWork[status] && waited < t3Restore; waited += t3Look {
		time.Sleep(t3Look)
		if status, _, _, ok = t3State(id, dir); !ok {
			return title, false
		}
		if atWork[status] {
			return title, true
		}
	}
	if !atWork[status] {
		return title, false
	}
	// At work from the first look on, which a thread cut off by the restart may still be shown
	// as. Only one that moves is counted
	for waited := time.Duration(0); waited < t3Alive; waited += t3Look {
		time.Sleep(t3Look)
		status, mark, _, ok := t3State(id, dir)
		if !ok || !atWork[status] {
			return title, false
		}
		if mark != first {
			return title, true
		}
	}
	return title, false
}

// T3Show brings T3 Code's window to the front, so the owner sees their agent's thread in its list.
// T3 Code has no way from outside to open one given thread. What it offers, t3 app, always opens a
// new, empty one for the folder, which would hide the thread that is at work.
func T3Show(dir string) {
	if Have("omarchy-hyprland-focus-app") {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = exec.CommandContext(ctx, "omarchy-hyprland-focus-app", "T3Code").Run()
	}
}

// t3Threads lists the threads T3 Code has for a folder's project, by id, with their titles.
func t3Threads(dir string) map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "t3", "thread", "list", "--json", "--project", dir)
	out, err := command.Output()
	listed := map[string]string{}
	if err != nil {
		return listed
	}
	var rows []struct {
		Thread string `json:"threadId"`
		ID     string `json:"id"`
		Title  string `json:"title"`
	}
	if at := strings.IndexAny(string(out), "[{"); at >= 0 && out[at] == '[' {
		_ = json.Unmarshal(out[at:], &rows)
	}
	for _, row := range rows {
		listed[first(row.Thread, row.ID)] = row.Title
	}
	return listed
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// activeWindow is the class of the window that has the keyboard.
func activeWindow() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "hyprctl", "activewindow", "-j").Output()
	if err != nil {
		return ""
	}
	var window struct {
		Class string `json:"class"`
	}
	_ = json.Unmarshal(out, &window)
	return window.Class
}

// t3Settle is how long T3 Code's window is given to come forward before it is typed into,
// and t3Appear how long a typed thread is looked for afterwards.
var t3Settle, t3Appear = 1500 * time.Millisecond, 20 * time.Second

// T3Type opens a new thread for the folder in T3 Code's own window and types the message into it,
// as the owner would. T3 Code can only be told from outside to open a new, empty thread, never an
// existing one. So this is the way to have the thread the owner is looking at be the one at work,
// with nothing to hunt for. It needs the desktop in front of it. It types only while T3 Code's
// window has the keyboard, and gives up otherwise.
func T3Type(dir, message string) (id, title string, err error) {
	if !Have("t3", "wtype", "hyprctl", "omarchy-hyprland-focus-app") {
		return "", "", ErrNoSession
	}
	// T3 Code refuses to open its window for a caller that came in over ssh
	if os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" {
		return "", "", ErrNoSession
	}
	if !t3Up(dir) {
		return "", "", fmt.Errorf("T3 Code isn't running and couldn't be started")
	}
	run := func(wait time.Duration, name string, args ...string) error {
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		defer cancel()
		command := exec.CommandContext(ctx, name, args...)
		command.Dir = dir
		return command.Run()
	}
	before := t3Threads(dir)
	if err := run(30*time.Second, "t3", "app", dir); err != nil {
		return "", "", fmt.Errorf("T3 Code didn't open the folder: %v", err)
	}
	// Its window is asked forward until it has the keyboard, which takes a moment longer when
	// it sits on another workspace. Then the new thread's box is given time to be ready
	typing := func() bool { return strings.Contains(activeWindow(), "T3Code") }
	for tries := 0; tries < 10 && !typing(); tries++ {
		_ = run(3*time.Second, "omarchy-hyprland-focus-app", "T3Code")
		time.Sleep(t3Settle / 3)
	}
	if !typing() {
		return "", "", fmt.Errorf("T3 Code's window didn't come to the front")
	}
	time.Sleep(t3Settle)
	if err := run(20*time.Second, "wtype", strings.Join(strings.Fields(message), " ")); err != nil {
		return "", "", fmt.Errorf("the message couldn't be typed: %v", err)
	}
	time.Sleep(300 * time.Millisecond)
	if !typing() {
		return "", "", fmt.Errorf("T3 Code's window lost the keyboard while the message was typed, so it wasn't sent")
	}
	if err := run(5*time.Second, "wtype", "-k", "Return"); err != nil {
		return "", "", fmt.Errorf("the message couldn't be sent: %v", err)
	}
	// The thread exists once its first message is in. It is the one that wasn't there before
	for waited := time.Duration(0); waited < t3Appear; waited += time.Second {
		time.Sleep(time.Second)
		for thread, named := range t3Threads(dir) {
			if _, was := before[thread]; !was {
				return thread, named, nil
			}
		}
	}
	return "", "", nil
}

// T3Start starts a thread in T3 Code for the work in a folder and returns its id. T3 Code
// keeps the thread, so the same conversation can be written to again later, whatever agent
// runs in it. It fails where T3 Code isn't installed or its app isn't running.
func T3Start(dir, title, message string) (string, error) {
	if !Have("t3") {
		return "", ErrNoSession
	}
	if !t3Up(dir) {
		return "", fmt.Errorf("T3 Code isn't running and couldn't be started")
	}
	run := func(args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, "t3", args...)
		command.Dir = dir
		return command.CombinedOutput()
	}
	// The folder has to be a project of T3 Code's. Adding one that is there already changes nothing
	_, _ = run("project", "add", dir)
	args := []string{"thread", "start", "--json", "--title", title}
	if provider, model := t3Model(); provider != "" {
		args = append(args, "--provider", provider, "--model", model)
	}
	out, err := run(append(args, dir, message)...)
	var started struct {
		Thread string `json:"threadId"`
	}
	if at := strings.LastIndex(string(out), "{"); err == nil && at >= 0 {
		_ = json.Unmarshal(out[at:], &started)
	}
	if err != nil || started.Thread == "" {
		return "", fmt.Errorf("T3 Code didn't start a thread (%v): %s", err, lastLine(string(out)))
	}
	return started.Thread, nil
}

// AgentWindowOpen says whether a window of the owner's agent is open on the desktop.
func AgentWindowOpen() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "hyprctl", "clients", "-j").Output()
	if err != nil {
		return false
	}
	var windows []struct {
		Class string `json:"class"`
	}
	_ = json.Unmarshal(out, &windows)
	for _, window := range windows {
		if strings.HasPrefix(window.Class, "org.omarchy.agent") || window.Class == "org.omarchy.codex" || window.Class == "org.omarchy.claude" {
			return true
		}
	}
	return false
}

// FocusAgentWindow brings the agent's window to the front, where Omarchy has a way to.
func FocusAgentWindow() {
	if Have("omarchy-hyprland-focus-app") {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = exec.CommandContext(ctx, "omarchy-hyprland-focus-app", "org.omarchy.agent").Run()
	}
}

// ErrAgentOpen says the conversation is open in a window that can't be written to from outside.
var ErrAgentOpen = errors.New("the agent's window is open and can't be written to from here")

// Show takes the owner to a conversation of their agent without saying anything in it, in the
// window it is open in, or in a new window on the same conversation.
func Show(session Session, dir string) error {
	switch {
	case session.ID == "":
		return ErrNoSession
	case session.Kind == "t3" && Have("t3"):
		if !t3Up(dir) {
			return fmt.Errorf("T3 Code isn't running and couldn't be started")
		}
		T3Show(dir)
		return nil
	case (session.Kind == "codex" || session.Kind == "claude") && AgentWindowOpen():
		FocusAgentWindow()
		return nil
	case session.Kind == "codex" && Have("codex"):
		return TerminalIn(dir, "codex", "--approve-for-me", "resume", session.ID)
	case session.Kind == "claude" && Have("claude"):
		return TerminalIn(dir, "claude", "--permission-mode", "auto", "--resume", session.ID)
	}
	return ErrNoSession
}

// ErrNoSession says there is no earlier session to go on in.
var ErrNoSession = errors.New("there is no earlier agent session to go on in")

// Continue gives a message to an earlier session of the owner's agent, in the way of the
// program that holds it. A T3 Code thread and a herdr pane take it where they are. Codex and
// Claude Code open again in a terminal window, on the same conversation.
func Continue(session Session, dir, message string) error {
	// told runs a program that passes the message on, and says why when it wouldn't
	told := func(name string, args ...string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, args[0], args[1:]...)
		command.Dir = dir
		if out, err := command.CombinedOutput(); err != nil {
			return fmt.Errorf("%s didn't take the message (%v): %s", name, err, lastLine(string(out)))
		}
		return nil
	}
	switch {
	case session.ID == "":
		return ErrNoSession
	case session.Kind == "t3" && Have("t3"):
		if !t3Up(dir) {
			return fmt.Errorf("T3 Code isn't running and couldn't be started")
		}
		return told("T3 Code", "t3", "thread", "send", session.ID, message)
	case session.Kind == "herdr" && Have("herdr"):
		return told("herdr", "herdr", "agent", "prompt", session.ID, message)
	case session.Kind == "codex" && Have("codex"):
		// An open Codex takes a message into the conversation it is showing. A closed one
		// opens again on it
		if AgentWindowOpen() {
			if err := told("Codex", "codex", "queue", "--thread", session.ID, "--message", message); err != nil {
				return err
			}
			FocusAgentWindow()
			return nil
		}
		return TerminalIn(dir, "codex", "--approve-for-me", "resume", session.ID, message)
	case session.Kind == "claude" && Have("claude"):
		if AgentWindowOpen() {
			return ErrAgentOpen
		}
		return TerminalIn(dir, "claude", "--permission-mode", "auto", "--resume", session.ID, "--", message)
	}
	return ErrNoSession
}

// ErrNoAgent says Omarchy has no agent chosen to launch.
var ErrNoAgent = errors.New("no default agent is chosen")

// ErrNotOmarchy says there is no Omarchy agent launcher on this system.
var ErrNotOmarchy = errors.New("this system has no omarchy-agent")

// Agent opens the owner's chosen coding agent in a window of its own, in the given folder
// and with the given first message, the way Omarchy's own menu does.
func Agent(dir, prompt string) error { return agent(dir, prompt, 0) }

// AgentHandedOver opens the agent as Agent does, and returns only once its launcher has handed the
// window over to the desktop, or after a while. A caller that ends right away needs this, since a
// service's leftover processes are stopped with it, and a launcher stopped halfway opens nothing.
func AgentHandedOver(dir, prompt string) error { return agent(dir, prompt, 30*time.Second) }

func agent(dir, prompt string, wait time.Duration) error {
	// started lets the launcher go on by itself, or waits for it to finish its part
	started := func(command *exec.Cmd) error {
		if err := command.Start(); err != nil {
			return err
		}
		done := make(chan error, 1)
		go func() { done <- command.Wait() }()
		if wait == 0 {
			return nil
		}
		select {
		case err := <-done:
			// A launcher often hands the rest to a child and is gone at once. The child needs
			// a moment to get its window registered before the caller ends too
			time.Sleep(3 * time.Second)
			return err
		case <-time.After(wait):
			return nil
		}
	}
	// Another way of opening an agent than Omarchy's, for other distros. It is a command line that
	// gets the first message as its last argument, like HW_TEST_AGENT="foot -e claude"
	if line := strings.Fields(os.Getenv("HW_TEST_AGENT")); len(line) > 0 {
		command := exec.Command(line[0], append(line[1:], prompt)...)
		command.Dir = dir
		command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		return started(command)
	}
	if !Have("omarchy-agent", "omarchy-default-agent") {
		return ErrNotOmarchy
	}
	chosen, _ := exec.Command("omarchy-default-agent").Output()
	if strings.TrimSpace(string(chosen)) == "" {
		return ErrNoAgent
	}
	command := exec.Command("omarchy-agent", "--prompt", prompt)
	command.Dir = dir
	command.Env = OwnersEnv(os.Environ())
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return started(command)
}
