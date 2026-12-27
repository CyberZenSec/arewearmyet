package deep

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/birkskyum/arewearmyet/app/internal/machine"
	"github.com/birkskyum/arewearmyet/app/internal/report"
)

// with is a machine whose programs answer as given, by name, or by name and an argument.
func with(t *testing.T, answers map[string]string) machine.System {
	t.Helper()
	sys := machine.Fixture(t.TempDir())
	sys.Command = func(name string, args ...string) (string, error) {
		if name == "which" {
			if _, ok := answers[args[0]]; ok {
				return "/usr/bin/" + args[0], nil
			}
			return "", os.ErrNotExist
		}
		for _, arg := range args {
			if out, ok := answers[name+" "+arg]; ok {
				return out, nil
			}
		}
		if out, ok := answers[name]; ok {
			return out, nil
		}
		return "", os.ErrNotExist
	}
	return sys
}

func one(t *testing.T, results []report.Result, check string) report.Result {
	t.Helper()
	for _, result := range results {
		if result.Check == check {
			return result
		}
	}
	t.Fatalf("no result for %s in %+v", check, results)
	return report.Result{}
}

// What vulkaninfo --summary prints on the Yoga Slim 7x, and with only the processor to draw on.
const adreno = `Devices:
========
GPU0:
	apiVersion         = 1.4.335
	driverVersion      = 26.2.3
	vendorID           = 0x5143
	deviceID           = 0x43050c01
	deviceType         = PHYSICAL_DEVICE_TYPE_INTEGRATED_GPU
	deviceName         = Adreno X1-85
	driverID           = DRIVER_ID_MESA_TURNIP
	driverName         = turnip Mesa driver
GPU1:
	deviceType         = PHYSICAL_DEVICE_TYPE_CPU
	deviceName         = llvmpipe (LLVM 21.1.6, 128 bits)
	driverName         = llvmpipe
`

const onlyTheProcessor = `Devices:
GPU0:
	deviceType         = PHYSICAL_DEVICE_TYPE_CPU
	deviceName         = llvmpipe (LLVM 21.1.6, 128 bits)
	driverName         = llvmpipe
`

func TestGraphicsTellsTheGPUFromARendererOnTheProcessor(t *testing.T) {
	gpu := one(t, Graphics(with(t, map[string]string{"vulkaninfo": adreno})), "gpu")
	if gpu.State != report.Works || gpu.Evidence != "Vulkan draws on Adreno X1-85 (turnip Mesa driver)" || gpu.How != report.Measured {
		t.Errorf("on the GPU: %+v", gpu)
	}
	gpu = one(t, Graphics(with(t, map[string]string{"vulkaninfo": onlyTheProcessor})), "gpu")
	if gpu.State != report.Partial || !strings.Contains(gpu.Evidence, "llvmpipe") || !strings.Contains(gpu.Note, "not the GPU") {
		t.Errorf("on the processor: %+v", gpu)
	}
	gpu = one(t, Graphics(with(t, map[string]string{"vulkaninfo": "Devices:\n========\n"})), "gpu")
	if gpu.State != report.Broken {
		t.Errorf("no device: %+v", gpu)
	}
	// Without vulkaninfo there is nothing to say
	if results := Graphics(with(t, nil)); results != nil {
		t.Errorf("without the tool: %+v", results)
	}
}

// browser is a machine whose Chromium answers the test page one way as it comes, and another
// when started with the switches that turn WebGPU on. It fetches the page and sends its answer
// back the way the page's script does. An empty answer is a browser that never answers.
func browser(t *testing.T, plain, switched string) machine.System {
	sys := machine.Fixture(t.TempDir())
	sys.Command = func(name string, args ...string) (string, error) {
		if name != "chromium" {
			return "", os.ErrNotExist
		}
		answer, url, profile, gpu := plain, args[len(args)-1], "", false
		for _, arg := range args {
			if arg == "--enable-unsafe-webgpu" {
				answer = switched
			}
			if arg == "--enable-gpu" {
				gpu = true
			}
			if dir, ok := strings.CutPrefix(arg, "--user-data-dir="); ok {
				profile = dir
			}
		}
		if !gpu {
			t.Errorf("headless browser started without --enable-gpu: %v", args)
		}
		// A profile of its own, and never the owner's
		if info, err := os.Stat(profile); err != nil || !info.IsDir() {
			t.Errorf("the browser has no profile of its own: %q", profile)
		}
		got, err := http.Get(url)
		if err != nil {
			t.Errorf("the page isn't served: %v", err)
			return "", err
		}
		body, _ := io.ReadAll(got.Body)
		got.Body.Close()
		if !strings.Contains(string(body), "requestAdapter") || !strings.Contains(string(body), "getImageData") {
			t.Errorf("the page doesn't ask for WebGPU and read back a canvas: %s", body)
		}
		if answer != "" {
			sent, err := http.Post(url+"result", "text/plain", strings.NewReader(answer))
			if err != nil {
				t.Errorf("the answer can't be sent: %v", err)
				return "", err
			}
			sent.Body.Close()
		}
		return "", nil
	}
	return sys
}

// chromium is the browser most of these tests drive.
var chromium = Engine{Name: "Chromium", Command: "chromium"}

// The browser that is tested is the one the desktop opens for a link, since each browser reads
// switches of its own. On Omarchy Chrome is the default, and testing Chromium there sent an agent
// to fix the wrong browser. A default this test can't drive is stood in for, by name.
func TestTheDefaultBrowserIsTheOneTested(t *testing.T) {
	desktop := func(entry string, installed ...string) machine.System {
		sys := machine.Fixture(t.TempDir())
		sys.Command = func(name string, args ...string) (string, error) {
			switch {
			case name == "omarchy-cmd-default-browser" && entry != "":
				return entry + "\n", nil
			case name == "which":
				for _, have := range installed {
					if have == args[0] {
						return "/usr/bin/" + have, nil
					}
				}
			}
			return "", os.ErrNotExist
		}
		return sys
	}
	for _, c := range []struct {
		entry     string
		installed []string
		want      Engine
		found     bool
	}{
		{"google-chrome.desktop", []string{"google-chrome-stable", "chromium"}, Engine{Name: "Chrome", Command: "google-chrome-stable"}, true},
		{"chromium.desktop", []string{"google-chrome-stable", "chromium"}, Engine{Name: "Chromium", Command: "chromium"}, true},
		// Firefox can't be driven, so Chromium stands in, and the result will say so
		{"firefox.desktop", []string{"firefox", "chromium"}, Engine{Name: "Chromium", Command: "chromium", Instead: "firefox"}, true},
		// The default's entry is there but its program is gone
		{"google-chrome.desktop", []string{"chromium"}, Engine{Name: "Chromium", Command: "chromium", Instead: "google-chrome"}, true},
		// Nothing says what the default is, so whichever can be driven
		{"", []string{"google-chrome-stable"}, Engine{Name: "Chrome", Command: "google-chrome-stable"}, true},
		{"firefox.desktop", []string{"firefox"}, Engine{}, false},
	} {
		if got, found := Which(desktop(c.entry, c.installed...)); got != c.want || found != c.found {
			t.Errorf("default %q with %v: %+v, %v", c.entry, c.installed, got, found)
		}
	}

	// Every result names the browser it is about, and says when another stood in
	onGPU := `{"webgl":"ANGLE (Qualcomm, Adreno X1-85, OpenGL ES 3.2)","webglVersion":"WebGL 2.0","webgpu":"qualcomm adreno-7xx","device":true}`
	chrome := browser(t, onGPU, onGPU)
	inner := chrome.Command
	chrome.Command = func(name string, args ...string) (string, error) {
		if name == "google-chrome-stable" {
			return inner("chromium", args...)
		}
		return "", os.ErrNotExist
	}
	results := Browser(chrome, Engine{Name: "Chrome", Command: "google-chrome-stable"}, t.TempDir())
	if webgpu := one(t, results, "webgpu"); webgpu.State != report.Works || webgpu.Evidence != "Chrome offers WebGPU on qualcomm adreno-7xx" || webgpu.Note != "" {
		t.Errorf("webgpu in Chrome: %+v", webgpu)
	}
	results = Browser(browser(t, onGPU, onGPU), Engine{Name: "Chromium", Command: "chromium", Instead: "firefox"}, t.TempDir())
	if webgl := one(t, results, "webgl"); !strings.HasPrefix(webgl.Evidence, "Chromium on ANGLE") || !strings.Contains(webgl.Note, "default browser here (firefox)") {
		t.Errorf("webgl with Chromium standing in: %+v", webgl)
	}
}

func TestTheBrowserReportsWebGLAndWhetherWebGPUNeedsSwitchingOn(t *testing.T) {
	onGPU := `"webgl":"ANGLE (Qualcomm, Adreno X1-85, OpenGL ES 3.2)","webglVersion":"WebGL 2.0 (OpenGL ES 3.0 Chromium)"`
	adapter := `"webgpu":"qualcomm adreno-7xx","device":true`
	dir := t.TempDir()

	// As on the Yoga, with WebGL on the GPU and WebGPU only with the switches
	results := Browser(browser(t, `{`+onGPU+`,"webgpuWhy":"no adapter"}`, `{`+onGPU+`,`+adapter+`}`), chromium, dir)
	webgl, webgpu := one(t, results, "webgl"), one(t, results, "webgpu")
	if webgl.State != report.Works || !strings.Contains(webgl.Evidence, "Adreno X1-85") {
		t.Errorf("webgl: %+v", webgl)
	}
	if webgpu.State != report.Partial || !strings.Contains(webgpu.Evidence, "--enable-unsafe-webgpu") || !strings.Contains(webgpu.Evidence, "no adapter") || !strings.Contains(webgpu.Note, "doesn't offer WebGPU by itself") {
		t.Errorf("webgpu with switches: %+v", webgpu)
	}

	// WebGPU as the browser comes
	if webgpu = one(t, Browser(browser(t, `{`+onGPU+`,`+adapter+`,"present":true}`, `{}`), chromium, dir), "webgpu"); webgpu.State != report.Works || !strings.Contains(webgpu.Evidence, "qualcomm adreno-7xx") {
		t.Errorf("webgpu by itself: %+v", webgpu)
	}

	// An adapter and device that fail to draw and read back a canvas don't count as working
	badPresent := `{` + onGPU + `,` + adapter + `,"presentWhy":"canvas readback was rgba(0,0,0,0)"}`
	if webgpu = one(t, Browser(browser(t, badPresent, `{`+onGPU+`,`+adapter+`,"present":true}`), chromium, dir), "webgpu"); webgpu.State != report.Partial || !strings.Contains(webgpu.Evidence, "canvas readback was rgba(0,0,0,0)") {
		t.Errorf("broken plain present fixed by switches: %+v", webgpu)
	}
	if webgpu = one(t, Browser(browser(t, badPresent, badPresent), chromium, dir), "webgpu"); webgpu.State != report.Broken || !strings.Contains(webgpu.Evidence, "canvas readback was rgba(0,0,0,0)") {
		t.Errorf("broken present also with switches: %+v", webgpu)
	}
	soft := `{"webgl":"ANGLE (Google, Vulkan 1.3.0 (SwiftShader Device (LLVM 10.0.0)), SwiftShader driver)","webglVersion":"WebGL 2.0","webgpu":"google swiftshader","fallback":true,"device":true}`
	if webgpu = one(t, Browser(browser(t, soft, badPresent), chromium, dir), "webgpu"); webgpu.State != report.Broken || !strings.Contains(webgpu.Evidence, "canvas readback was rgba(0,0,0,0)") {
		t.Errorf("software plain with broken GPU present on switches: %+v", webgpu)
	}

	// No GPU behind either. WebGL runs on the processor, and an adapter on the processor isn't WebGPU
	// working, whether or not it calls itself a fallback
	for _, fallback := range []string{"true", "false"} {
		software := `{"webgl":"ANGLE (Google, Vulkan 1.3.0 (SwiftShader Device (LLVM 10.0.0)), SwiftShader driver)","webglVersion":"WebGL 2.0","webgpu":"google swiftshader","fallback":` + fallback + `,"device":true}`
		results = Browser(browser(t, software, software), chromium, dir)
		if webgl = one(t, results, "webgl"); webgl.State != report.Partial || !strings.Contains(webgl.Note, "processor") {
			t.Errorf("webgl on the processor: %+v", webgl)
		}
		if webgpu = one(t, results, "webgpu"); webgpu.State != report.Broken || !strings.Contains(webgpu.Evidence, "runs on the processor (google swiftshader)") {
			t.Errorf("webgpu on the processor, fallback %s: %+v", fallback, webgpu)
		}
	}

	// No WebGL at all
	none := `{"webgl":"","webgpuWhy":"navigator.gpu is missing"}`
	results = Browser(browser(t, none, none), chromium, dir)
	if webgl = one(t, results, "webgl"); webgl.State != report.Broken {
		t.Errorf("no webgl: %+v", webgl)
	}
	if webgpu = one(t, results, "webgpu"); webgpu.State != report.Broken || !strings.Contains(webgpu.Evidence, "navigator.gpu is missing") {
		t.Errorf("no webgpu: %+v", webgpu)
	}

	// A browser that goes away without answering reports nothing, at once, and nothing of the
	// test is left behind
	began := time.Now()
	if results := Browser(browser(t, "", ""), chromium, dir); results != nil {
		t.Errorf("no answer: %+v", results)
	}
	if waited := time.Since(began); waited > 5*time.Second {
		t.Errorf("it waited %s for a browser that was gone", waited)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("%d files left behind", len(left))
	}
}

func TestABrowserThatHangsIsGivenUpOn(t *testing.T) {
	before := answerWait
	answerWait = 150 * time.Millisecond
	defer func() { answerWait = before }()
	release := make(chan struct{})
	sys := machine.Fixture(t.TempDir())
	sys.Command = func(string, ...string) (string, error) {
		<-release
		return "", nil
	}
	done := make(chan []report.Result, 1)
	go func() { done <- Browser(sys, chromium, t.TempDir()) }()
	time.Sleep(400 * time.Millisecond)
	// The wait is over by now, and the program itself is ended by the limit on a real machine
	close(release)
	select {
	case results := <-done:
		if results != nil {
			t.Errorf("a hung browser reported %+v", results)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the test never gave up")
	}
}

const link = `Connected to aa:bb:cc:dd:ee:ff (on wlan0)
	SSID: HomeNetwork
	freq: 5180.0
	RX: 120394 bytes (812 packets)
	signal: -48 dBm
	rx bitrate: 2401.9 MBit/s
	tx bitrate: 2401.9 MBit/s 160MHz EHT-MCS 11
`

const scan = `SetDiscoveryFilter success
Discovery started
[CHG] Controller 11:22:33:44:55:66 Discovering: yes
[NEW] Device AA:BB:CC:00:11:22 Living Room TV
[NEW] Device AA:BB:CC:00:11:33 AA-BB-CC-00-11-33
[CHG] Device AA:BB:CC:00:11:22 RSSI: 0xffffffc4 (-60)
[NEW] Device aa:bb:cc:00:11:44 Someone's Headphones
`

func TestWirelessKeepsTheSignalAndOnlyHowManyDevicesWereHeard(t *testing.T) {
	results := Wireless(with(t, map[string]string{"iw": link, "bluetoothctl": scan}), "wlan0", "hci0")
	wifi, bluetooth := one(t, results, "wifi"), one(t, results, "bluetooth")
	if wifi.State != report.Works || wifi.Evidence != "connected at 5180 MHz, signal -48 dBm, sending at 2401.9 Mb/s" {
		t.Errorf("wifi: %+v", wifi)
	}
	if bluetooth.State != report.Works || bluetooth.Evidence != "heard 3 Bluetooth devices nearby in 3 s" {
		t.Errorf("bluetooth: %+v", bluetooth)
	}
	// Nothing that names the network, the router or a neighbour's device leaves the machine
	for _, result := range results {
		text := strings.ToLower(result.Evidence + result.Note)
		for _, private := range []string{"homenetwork", "aa:bb", "living room", "headphones", "11:22"} {
			if strings.Contains(text, private) {
				t.Errorf("%s gives away %q: %s", result.Check, private, text)
			}
		}
	}

	// A weak signal still works, with a word on what it may be
	weak := one(t, Wireless(with(t, map[string]string{"iw": strings.Replace(link, "-48", "-88", 1)}), "wlan0", ""), "wifi")
	if weak.State != report.Works || !strings.Contains(weak.Note, "very weak") {
		t.Errorf("weak: %+v", weak)
	}
	// Not connected, and nothing heard. Neither says the radio is broken, so nothing is reported
	if results := Wireless(with(t, map[string]string{"iw": "Not connected.\n", "bluetoothctl": "Discovery started\n"}), "wlan0", "hci0"); len(results) != 0 {
		t.Errorf("nothing to go on: %+v", results)
	}
	// Where nothing is heard at first, it is listened for longer before that is taken for an answer
	var scans []string
	quiet := machine.System{Command: func(name string, args ...string) (string, error) {
		if name != "bluetoothctl" {
			return "", os.ErrNotExist
		}
		if scans = append(scans, args[1]); args[1] == "3" {
			return "Discovery started\n", nil
		}
		return scan, nil
	}}
	if heard := one(t, Wireless(quiet, "", "hci0"), "bluetooth"); strings.Join(scans, " ") != "3 8" || !strings.Contains(heard.Evidence, "in 8 s") {
		t.Errorf("a quiet place: listened for %v s, %+v", scans, heard)
	}
	// A machine without the radio isn't asked about it
	if results := Wireless(with(t, map[string]string{"iw": link, "bluetoothctl": scan}), "", ""); len(results) != 0 {
		t.Errorf("no radios: %+v", results)
	}
}

// On an NVIDIA machine the clip is decoded on the GPU, through NVDEC and, failing that, VA-API.
// The Snapdragon decoder isn't asked for there, where it would always be reported as broken.
func TestVideoIsDecodedOnTheGPUOfAnNvidiaMachine(t *testing.T) {
	gpu := func(answers map[string]string) machine.System {
		sys := machine.Fixture(t.TempDir())
		card := filepath.Join(sys.Root, "sys/bus/pci/devices/0000:01:00.0")
		if err := os.MkdirAll(card, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range map[string]string{"vendor": "0x10de", "class": "0x030000", "device": "0x2e06"} {
			if err := os.WriteFile(filepath.Join(card, name), []byte(text+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		sys.Command = func(name string, args ...string) (string, error) {
			if name != "ffmpeg" {
				return "", os.ErrNotExist
			}
			for _, arg := range args {
				if arg == "h264_v4l2m2m" {
					t.Error("the Snapdragon decoder was asked for on an NVIDIA machine")
				}
				if out, ok := answers[arg]; ok {
					if strings.Contains(out, "frame=") {
						return out, nil
					}
					return out, errors.New("exit status 1")
				}
			}
			return "", nil // the clip was made
		}
		return sys
	}
	dir := t.TempDir()
	all := "frame=   60 fps=0.0 q=-0.0 Lsize=N/A time=00:00:02.00\n"
	video := one(t, Video(gpu(map[string]string{"nvdec": all}), dir), "video-decode")
	if video.State != report.Works || !strings.Contains(video.Evidence, "decoded on the GPU through NVDEC") {
		t.Errorf("through NVDEC: %+v", video)
	}
	video = one(t, Video(gpu(map[string]string{"nvdec": "Device creation failed: -12.\n", "vaapi": all}), dir), "video-decode")
	if video.State != report.Works || !strings.Contains(video.Evidence, "through VA-API") {
		t.Errorf("through VA-API when NVDEC fails: %+v", video)
	}
	video = one(t, Video(gpu(map[string]string{"nvdec": "Device creation failed: -12.\n", "vaapi": "Failed to initialise VAAPI connection: -1 (unknown libva error).\n"}), dir), "video-decode")
	if video.State != report.Broken || !strings.Contains(video.Evidence, "NVDEC (Device creation failed") || !strings.Contains(video.Evidence, "VA-API (Failed to initialise") {
		t.Errorf("neither way: %+v", video)
	}
}

func TestVideoCountsTheFramesTheHardwareDecoderGave(t *testing.T) {
	decoder := func(output string, err error) machine.System {
		sys := machine.Fixture(t.TempDir())
		sys.Command = func(name string, args ...string) (string, error) {
			for _, arg := range args {
				if arg == "h264_v4l2m2m" {
					return output, err
				}
			}
			return "", nil // the clip was made
		}
		return sys
	}
	dir := t.TempDir()
	// ffmpeg rewrites its progress line in place, so the last count is the one that stands
	video := one(t, Video(decoder("frame=   21 fps=0.0 q=-0.0 size=N/A\rframe=   60 fps=0.0 q=-0.0 Lsize=N/A time=00:00:02.00\n", nil), dir), "video-decode")
	if video.State != report.Works || !strings.Contains(video.Evidence, "60 frames of 720p H.264") {
		t.Errorf("all frames: %+v", video)
	}
	if video = one(t, Video(decoder("frame=   12 fps=0.0 q=-0.0 Lsize=N/A\n", nil), dir), "video-decode"); video.State != report.Partial || !strings.Contains(video.Evidence, "12 of 60") {
		t.Errorf("some frames: %+v", video)
	}
	video = one(t, Video(decoder("[h264_v4l2m2m @ 0xaaaa] Could not find a valid device\nError while opening decoder: Invalid argument\n", errors.New("exit status 234")), dir), "video-decode")
	if video.State != report.Broken || !strings.Contains(video.Evidence, "Could not find a valid device") || !strings.Contains(video.Evidence, "Error while opening decoder") {
		t.Errorf("no decoder: %+v", video)
	}
	video = one(t, Video(decoder("[h264_v4l2m2m @ 0xaaaa] Could not find a valid device\nError opening output files: Invalid argument\n", errors.New("exit status 234")), dir), "video-decode")
	if video.State != report.Broken || !strings.Contains(video.Evidence, "Could not find a valid device") {
		t.Errorf("keeps decoder cause before generic output error: %+v", video)
	}
	// When an iris/venus node lacks a maker-signed firmware-name, or the file is absent, say so
	noSigned := decoder("Error opening output files: Invalid argument\n", errors.New("exit status 234"))
	if err := os.MkdirAll(filepath.Join(noSigned.Root, "sys/class/video4linux/video0/device/of_node"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(noSigned.Root, "sys/class/video4linux/video0/name"), []byte("qcom-iris-decoder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	video = one(t, Video(noSigned, dir), "video-decode")
	if !strings.Contains(video.Note, "no maker-signed video firmware") {
		t.Errorf("missing firmware-name note: %+v", video)
	}
	missingFile := decoder("Error opening output files: Invalid argument\n", errors.New("exit status 234"))
	if err := os.MkdirAll(filepath.Join(missingFile.Root, "sys/class/video4linux/video0/device/of_node"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(missingFile.Root, "sys/class/video4linux/video0/name"), []byte("qcom-iris-decoder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(missingFile.Root, "sys/class/video4linux/video0/device/of_node/firmware-name"), []byte("qcom/x1e80100/ASUSTeK/zenbook-a14/qcvss8380.mbn\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	video = one(t, Video(missingFile, dir), "video-decode")
	if !strings.Contains(video.Note, "missing from /usr/lib/firmware") {
		t.Errorf("missing firmware file note: %+v", video)
	}
	// Without ffmpeg there is no clip to decode, and nothing to report
	if results := Video(with(t, nil), dir); results != nil {
		t.Errorf("without ffmpeg: %+v", results)
	}
}

func TestTheLoadShowsOnTheSensorsAndTheFan(t *testing.T) {
	if fans := one(t, Heat{}.Report(), "fans"); fans.State != report.Broken {
		t.Errorf("no sensors: %+v", fans)
	}
	hot := Heat{Sensors: 59, Rest: 38, Peak: 68, After: 47, Loaded: 95 * time.Second, Slowest: 1}

	// Nothing showed a fan. The sensors work, and whether there is a fan is still open
	fans := one(t, hot.Report(), "fans")
	if fans.State != report.Partial || fans.Note != FanUnseen || !strings.Contains(fans.Evidence, "59 temperature sensors. The hottest went from 38 to 68 °C in 95 s with every core busy, and back to 47 °C") || !strings.Contains(fans.Evidence, "back to 47 °C") {
		t.Errorf("no fan seen: %+v", fans)
	}
	// The temperature fell under steady work, so a fan started, measured with no sensor for its speed
	kicked := hot
	kicked.Kicked = &Kick{At: 90 * time.Second, From: 68, To: 62}
	if fans = one(t, kicked.Report(), "fans"); fans.State != report.Works || fans.How != report.Measured || !strings.Contains(fans.Evidence, "fell from 68 to 62 °C while the processor worked on at the same rate") || !strings.Contains(fans.Note, "speed can't be read") {
		t.Errorf("a fan seen by its cooling: %+v", fans)
	}
	// The owner heard it
	heard := hot
	heard.Heard = &Sample{At: 88 * time.Second, Hot: 67}
	if fans = one(t, heard.Report(), "fans"); fans.State != report.Works || fans.How != report.Owner || !strings.Contains(fans.Evidence, "heard the fan speed up at 67 °C, 88 s in") {
		t.Errorf("a fan heard: %+v", fans)
	}
	// No fan to wait for
	fanless := hot
	fanless.NoFan = true
	if fans = one(t, fanless.Report(), "fans"); fans.State != report.Works || fans.How != report.Owner || !strings.Contains(fans.Note, "no fan") {
		t.Errorf("no fan: %+v", fans)
	}
	// Sensors that stay where they were, whatever the owner heard
	still := Heat{Sensors: 59, Rest: 52, Peak: 53, After: 52.5, Loaded: 2 * time.Minute, Heard: &Sample{Hot: 53}}
	if fans = one(t, still.Report(), "fans"); fans.State != report.Partial || !strings.Contains(fans.Note, "barely moved") {
		t.Errorf("sensors that don't move: %+v", fans)
	}
	// A machine that was already warm rises little, and shows the heat by cooling after
	warm := Heat{Sensors: 59, Rest: 66, Peak: 69, After: 52, Loaded: 40 * time.Second, Kicked: &Kick{From: 69, To: 65}}
	if fans = one(t, warm.Report(), "fans"); fans.State != report.Works {
		t.Errorf("already warm: %+v", fans)
	}
	// A fan whose speed can be read
	read := Heat{Sensors: 8, Rest: 45, Peak: 68, After: 50, Fan: "thinkpad", FanRest: 0, FanPeak: 3200}
	if fans = one(t, read.Report(), "fans"); fans.State != report.Works || fans.Note != "" || !strings.Contains(fans.Evidence, "from 0 to 3200 rpm") {
		t.Errorf("a fan that speeds up: %+v", fans)
	}
	read.FanRest, read.FanPeak = 2100, 2150
	if fans = one(t, read.Report(), "fans"); fans.State != report.Partial || !strings.Contains(fans.Note, "didn't rise") {
		t.Errorf("a fan that stays: %+v", fans)
	}
	// What did the heating is said, with what it drew where the battery tells
	loaded := hot
	loaded.Graphics, loaded.Watts = true, 31.8
	if fans = one(t, loaded.Report(), "fans"); !strings.Contains(fans.Evidence, "with every core and the GPU busy, drawing up to 32 W from the battery") {
		t.Errorf("the load: %+v", fans)
	}
	// A processor slowed down to stay cool is said, as it is what the owner feels
	slowed := hot
	slowed.Slowest = 0.6
	if fans = one(t, slowed.Report(), "fans"); !strings.Contains(fans.Evidence, "slowed to 60% of its speed") {
		t.Errorf("slowed: %+v", fans)
	}
}

// readings is a load whose samples are given, as if it had run.
func readings(rest float64, samples ...Sample) *Warming {
	w := &Warming{}
	w.heat.Rest, w.heat.Peak = rest, rest
	for at, sample := range samples {
		sample.At = time.Duration(at+1) * time.Second
		w.heat.Samples = append(w.heat.Samples, sample)
		if sample.Hot > w.heat.Peak {
			w.heat.Peak, w.peakAt = sample.Hot, at
		}
	}
	return w
}

func TestAFanIsSeenByTheTemperatureItBringsDownUnderSteadyWork(t *testing.T) {
	climb := []Sample{{Hot: 50, Rate: 1}, {Hot: 56, Rate: 1}, {Hot: 60, Rate: 1}, {Hot: 63, Rate: 1}, {Hot: 65, Rate: 1}, {Hot: 67, Rate: 1}, {Hot: 68, Rate: 1}}
	with := func(rate float64, hot ...float64) *Warming {
		samples := append([]Sample(nil), climb...)
		for _, degrees := range hot {
			samples = append(samples, Sample{Hot: degrees, Rate: rate})
		}
		return readings(38, samples...)
	}
	// Still climbing, or level, so no fan yet
	if kick := readings(38, climb...).kicked(); kick != nil {
		t.Errorf("a fan seen while it climbs: %+v", kick)
	}
	if kick := with(1, 67.5, 67.8, 67.6, 67.9).kicked(); kick != nil {
		t.Errorf("a fan seen in a level temperature: %+v", kick)
	}
	// It falls and stays down while the work goes on as before, which is the fan
	kick := with(1, 66, 63, 62, 62.4).kicked()
	if kick == nil || kick.From != 68 || kick.To > 63 || kick.At != 7*time.Second {
		t.Fatalf("the fan wasn't seen: %+v", kick)
	}
	// It falls because the processor was slowed down, which is throttling, not a fan
	if kick := with(0.6, 66, 63, 62, 62.4).kicked(); kick != nil {
		t.Errorf("throttling taken for a fan: %+v", kick)
	}
	// One low reading isn't a fall
	if kick := with(1, 63).kicked(); kick != nil {
		t.Errorf("one reading taken for a fan: %+v", kick)
	}
	// A machine that never got warm has nothing to cool
	if kick := readings(38, Sample{Hot: 41, Rate: 1}, Sample{Hot: 42, Rate: 1}, Sample{Hot: 38, Rate: 1}, Sample{Hot: 38, Rate: 1}, Sample{Hot: 38, Rate: 1}, Sample{Hot: 38, Rate: 1}).kicked(); kick != nil {
		t.Errorf("a fan seen on a cool machine: %+v", kick)
	}
}

// thermal is a machine with two sensors, one of which can't be read, and a way to set the other.
func thermal(t *testing.T, degrees int) (machine.System, func(int)) {
	root := t.TempDir()
	set := func(path, text string) {
		os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755)
		os.WriteFile(filepath.Join(root, path), []byte(text), 0o644)
	}
	set("sys/class/thermal/thermal_zone0/temp", "31000\n")
	// A sensor that can't be read, as on a tree that names one the hardware lacks
	set("sys/class/thermal/thermal_zone2/temp", "-274000\n")
	heat := func(degrees int) { set("sys/class/thermal/thermal_zone1/temp", strconv.Itoa(degrees*1000)+"\n") }
	heat(degrees)
	return machine.Fixture(root), heat
}

func TestTheTemperatureTestRunsThroughByItself(t *testing.T) {
	beforePace, beforeLoad, beforeCool := pace, MaxLoad, CoolFirst
	pace, MaxLoad, CoolFirst = 5*time.Millisecond, 300*time.Millisecond, 40*time.Millisecond
	defer func() { pace, MaxLoad, CoolFirst = beforePace, beforeLoad, beforeCool }()

	sys, heat := thermal(t, 41)
	var said []string
	found := Warm(sys, "", func(line string) { said = append(said, line) })
	if found.Sensors != 2 || found.Rest != 41 || found.Peak != 41 || found.Fan != "" || len(found.Samples) < 2 || found.Loaded < MaxLoad {
		t.Errorf("found %+v", found)
	}
	if len(said) == 0 || !strings.Contains(said[len(said)-1], "41 °C") {
		t.Errorf("said %q", said)
	}
	// A machine that is warm already is given time to cool, and the test starts all the same
	heat(72)
	said = nil
	began := time.Now()
	if found = Warm(sys, "", func(line string) { said = append(said, line) }); found.Rest != 72 || time.Since(began) < CoolFirst {
		t.Errorf("warm at the start: %+v after %s", found, time.Since(began))
	}
	if !strings.Contains(strings.Join(said, "\n"), "letting it cool first, now at 72 °C") {
		t.Errorf("said %q", said)
	}
	if degrees, cool := Resting(sys); degrees != 72 || cool {
		t.Errorf("resting %v, %v", degrees, cool)
	}

	// The owner's word is kept with the reading it came at, and the load ends when told to
	w := StartWarming(sys, "")
	w.Step()
	w.Heard()
	w.Heard()
	w.Stop()
	w.Stop()
	if found = w.Heat(); found.Heard == nil || found.Heard.Hot != 72 || found.Loaded <= 0 {
		t.Errorf("heard: %+v", found)
	}

	// A processor at 96 °C is at work, not in danger, so the load goes on. It ends only when a sensor
	// comes close to the temperature its own shutdown is set at
	file := func(root, path, text string) {
		os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755)
		os.WriteFile(filepath.Join(root, path), []byte(text), 0o644)
	}
	root := t.TempDir()
	file(root, "sys/class/thermal/thermal_zone0/temp", "96000\n")
	file(root, "sys/class/thermal/thermal_zone0/trip_point_0_type", "critical\n")
	file(root, "sys/class/thermal/thermal_zone0/trip_point_0_temp", "115000\n")
	// A cooler part of the machine with a lower limit of its own
	file(root, "sys/class/thermal/thermal_zone1/temp", "48000\n")
	file(root, "sys/class/thermal/thermal_zone1/trip_point_0_type", "passive\n")
	file(root, "sys/class/thermal/thermal_zone1/trip_point_0_temp", "50000\n")
	file(root, "sys/class/thermal/thermal_zone1/trip_point_1_type", "critical\n")
	file(root, "sys/class/thermal/thermal_zone1/trip_point_1_temp", "70000\n")
	hotMachine := machine.Fixture(root)
	w = StartWarming(hotMachine, "")
	if _, over := w.Step(); over || w.Heat().TooHot {
		t.Errorf("the load ended at 96 °C with the shutdown at 115: %+v", w.Heat())
	}
	file(root, "sys/class/thermal/thermal_zone0/temp", "108000\n")
	if _, over := w.Step(); !over || !w.Heat().TooHot {
		t.Errorf("the load went on at 108 °C with the shutdown at 115")
	}
	w.Stop()
	file(root, "sys/class/thermal/thermal_zone0/temp", "96000\n")
	file(root, "sys/class/thermal/thermal_zone1/temp", "63000\n")
	w = StartWarming(hotMachine, "")
	if _, over := w.Step(); !over {
		t.Errorf("the load went on with a cooler part at 63 °C and its shutdown at 70")
	}
	w.Stop()
	if fans := one(t, w.Heat().Report(), "fans"); !strings.Contains(fans.Evidence, "close to the temperature the computer shuts down at") {
		t.Errorf("why it ended isn't said: %+v", fans)
	}

	// Machines that expose temperatures only under hwmon still report sensors and respect temp*_crit
	hwRoot := t.TempDir()
	file(hwRoot, "sys/class/hwmon/hwmon0/temp1_input", "47000\n")
	file(hwRoot, "sys/class/hwmon/hwmon0/temp1_crit", "85000\n")
	hwMachine := machine.Fixture(hwRoot)
	if deg, n := hottest(hwMachine); deg != 47 || n != 1 {
		t.Errorf("hwmon hottest: %v, %d", deg, n)
	}
	if near(hwMachine, limits(hwMachine)) {
		t.Error("hwmon at 47 °C was considered near 85 °C limit")
	}
	file(hwRoot, "sys/class/hwmon/hwmon0/temp1_input", "78000\n")
	if !near(hwMachine, limits(hwMachine)) {
		t.Error("hwmon at 78 °C was not stopped before 85 °C limit")
	}

	// What the battery gives is what the computer draws only with no charger in
	power := func(status, online string) float64 {
		root := t.TempDir()
		for path, text := range map[string]string{"sys/class/power_supply/bat/power_now": "-31793000\n", "sys/class/power_supply/bat/status": status + "\n", "sys/class/power_supply/usb/online": online + "\n"} {
			os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755)
			os.WriteFile(filepath.Join(root, path), []byte(text), 0o644)
		}
		return watts(machine.Fixture(root))
	}
	if got := power("Discharging", "0"); got < 31.7 || got > 31.9 {
		t.Errorf("on battery: %v W", got)
	}
	if got := power("Discharging", "1"); got != 0 {
		t.Errorf("with a weak charger in: %v W", got)
	}
	if got := power("Charging", "1"); got != 0 {
		t.Errorf("charging: %v W", got)
	}

	// Where there is a Chromium, the GPU works too, in a profile of its own, and nothing of
	// it is left behind when the load ends
	dir := t.TempDir()
	started := make(chan []string, 1)
	sys.Command = func(name string, args ...string) (string, error) {
		if name == "which" && args[0] == "chromium" {
			return "/usr/bin/chromium", nil
		}
		if name == "chromium" {
			// The page is there for as long as the browser runs
			page, _ := os.ReadFile(strings.TrimPrefix(args[len(args)-1], "file://"))
			started <- append(args, string(page))
		}
		return "", os.ErrNotExist
	}
	w = StartWarming(sys, dir)
	select {
	case args := <-started:
		joined := strings.Join(args, " ")
		if !strings.Contains(joined, "drawArrays") || !strings.Contains(joined, "--user-data-dir="+dir) || !strings.Contains(joined, "--headless=new") || !strings.Contains(joined, "--enable-gpu") {
			t.Errorf("the GPU's load: %s", joined)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the GPU wasn't put to work")
	}
	w.Stop()
	if !w.Heat().Graphics {
		t.Error("the GPU's part isn't noted")
	}
	for range 100 {
		if left, _ := os.ReadDir(dir); len(left) == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the GPU's page was left behind")
}

func TestOnlyTheTestsThisMachineCanRunAreOffered(t *testing.T) {
	names := func(tests []Test) string {
		var out []string
		for _, test := range tests {
			out = append(out, test.Name)
			if test.Doing == "" || test.About == "" || test.Nothing == "" || len(test.Checks) == 0 || test.Run == nil {
				t.Errorf("%s is missing a part: %+v", test.Name, test)
			}
		}
		return strings.Join(out, ", ")
	}
	everything := with(t, map[string]string{"vulkaninfo": "", "chromium": "", "iw": "", "bluetoothctl": "", "ffmpeg": ""})
	if got := names(Tests(everything, "wlan0", "hci0", "", t.TempDir())); got != "Graphics, Browser, Wireless, Video decoding, Temperatures" {
		t.Errorf("with every tool: %s", got)
	}
	// A bare system still has its sensors to read
	if got := names(Tests(with(t, nil), "wlan0", "hci0", "", t.TempDir())); got != "Temperatures" {
		t.Errorf("with no tools: %s", got)
	}
	// The tools without a radio to use them on
	if got := names(Tests(with(t, map[string]string{"iw": "", "bluetoothctl": ""}), "", "", "", t.TempDir())); got != "Temperatures" {
		t.Errorf("with no radios: %s", got)
	}
}

func TestTheNetworkCableIsTestedByReachingTheRouterThroughIt(t *testing.T) {
	cable := func(carrier string, answers map[string]string) machine.System {
		sys := with(t, answers)
		for file, text := range map[string]string{"carrier": carrier, "speed": "1000"} {
			path := filepath.Join(sys.Root, "sys/class/net/enp1s0", file)
			os.MkdirAll(filepath.Dir(path), 0o755)
			os.WriteFile(path, []byte(text+"\n"), 0o644)
		}
		return sys
	}
	route := "default via 192.168.1.1 proto dhcp src 192.168.1.20 metric 100\n"

	// No cable, so nothing to say either way
	if results := Wired(cable("0", map[string]string{"ip": route}), "enp1s0"); len(results) != 0 {
		t.Errorf("without a cable: %+v", results)
	}
	// The router answers through the socket, and its address stays on the computer
	works := one(t, Wired(cable("1", map[string]string{"ip": route, "ping": "3 packets transmitted, 3 received, 0% packet loss, time 2003ms\n"}), "enp1s0"), "ethernet")
	if works.State != report.Works || !strings.Contains(works.Evidence, "connected at 1000 Mb/s, and the router answered 3 of 3 pings") || strings.Contains(works.Evidence, "192.168") {
		t.Errorf("with an answer: %+v", works)
	}
	// A link the router doesn't answer over
	silent := one(t, Wired(cable("1", map[string]string{"ip": route, "ping": "3 packets transmitted, 0 received, 100% packet loss, time 2040ms\n"}), "enp1s0"), "ethernet")
	if silent.State != report.Partial || !strings.Contains(silent.Evidence, "didn't answer") {
		t.Errorf("without an answer: %+v", silent)
	}
	// A link the network gave no address
	bare := one(t, Wired(cable("1", map[string]string{"ip": ""}), "enp1s0"), "ethernet")
	if bare.State != report.Partial || !strings.Contains(bare.Evidence, "no address or route") {
		t.Errorf("without a route: %+v", bare)
	}

	// The test is offered where there is a socket
	offered := Tests(with(t, map[string]string{"ip": "", "ping": ""}), "", "", "enp1s0", t.TempDir())
	if len(offered) != 2 || offered[0].Name != "Ethernet" {
		t.Errorf("offered: %+v", offered)
	}
}

func TestAMachineIsWaitedForAsLongAsItCools(t *testing.T) {
	settled := func(at func(second int) float64) int {
		var cooling Cooling
		for second := range 60 {
			if cooling.Settled(at(second)) {
				return second
			}
		}
		return 60
	}
	if got := settled(func(second int) float64 { return 80 - float64(second)*0.1 }); got != 60 {
		t.Errorf("given up on after %d s while it cooled", got)
	}
	// Sensors jump about by a degree or two, which is not cooling
	if got := settled(func(second int) float64 { return 55 + float64(second%3) }); got > 20 {
		t.Errorf("waited %d s for a machine that idles at 55 °C", got)
	}
	if got := settled(func(second int) float64 { return max(80-2*float64(second), 56) }); got < 20 || got > 32 {
		t.Errorf("stopped waiting after %d s, and it stopped cooling after 12", got)
	}
}

func TestCoolingDoesNotOverrideSteadyFanReadings(t *testing.T) {
	for _, rpm := range []int64{0, 1800} {
		h := Heat{Sensors: 76, Rest: 42, Peak: 93, After: 51, Loaded: 33 * time.Second, Fan: "surface_fan", FanRest: rpm, FanPeak: rpm,
			Kicked: &Kick{At: 25 * time.Second, From: 93, To: 90}}
		got := one(t, h.Report(), "fans")
		if got.State != report.Partial || !strings.Contains(got.Evidence, "fell from 93 to 90") || strings.Contains(got.Evidence, "as when a fan starts") {
			t.Errorf("%d rpm: %+v", rpm, got)
		}
	}
}

func TestStepWaitsForFanRiseWhenFanSensorPresent(t *testing.T) {
	newMachine := func(withFan bool) (machine.System, func(int), func(int)) {
		root := t.TempDir()
		set := func(path, text string) {
			os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755)
			os.WriteFile(filepath.Join(root, path), []byte(text), 0o644)
		}
		setTemp := func(c int) { set("sys/class/thermal/thermal_zone0/temp", strconv.Itoa(c*1000)+"\n") }
		setFan := func(rpm int) {
			if withFan {
				set("sys/class/hwmon/hwmon0/name", "hp_omnibook_ec\n")
				set("sys/class/hwmon/hwmon0/fan1_input", strconv.Itoa(rpm)+"\n")
			}
		}
		setTemp(65)
		setFan(3000)
		return machine.Fixture(root), setTemp, setFan
	}

	stepAt := func(w *Warming, step int) (Sample, bool) {
		// Simulate steady 100% processor work across 1-second intervals without spinning cores.
		w.began = time.Now().Add(-time.Duration(step) * time.Second)
		w.lastAt = time.Now().Add(-time.Second)
		w.work.Add(1000)
		return w.Step()
	}

	// With a fan sensor, a temperature dip while the fan is still mid-ramp (< 15%) must not stop
	// the load early; once the fan clears 15%, Step ends the load and Report returns Works.
	sys, setTemp, setFan := newMachine(true)
	w := &Warming{sys: sys, began: time.Now(), stop: make(chan struct{}), limits: limits(sys)}
	w.heat.Rest, w.heat.Sensors = hottest(sys)
	w.heat.Peak, w.heat.Slowest = w.heat.Rest, 1
	w.heat.Fan, w.heat.FanRest = fanSpeed(sys)
	w.heat.FanPeak = w.heat.FanRest

	profile := []struct {
		temp, rpm int
	}{
		{72, 3000}, {78, 3050}, {82, 3100}, {84, 3200},
		{80, 3300}, {80, 3350}, {80, 3400}, {80, 3400},
	}
	for i, p := range profile {
		setTemp(p.temp)
		setFan(p.rpm)
		if _, over := stepAt(w, i+1); over {
			t.Fatalf("stopped early at step %d with fan sensor mid-ramp (%d -> %d rpm, kicked=%+v)", i+1, w.heat.FanRest, w.heat.FanPeak, w.heat.Kicked)
		}
	}
	if w.heat.Kicked == nil {
		t.Fatal("expected Kicked to be detected during cooling dip")
	}
	setFan(3600)
	if _, over := stepAt(w, len(profile)+1); !over {
		t.Fatalf("expected Step to finish once fan rose >= 15%% (%d -> %d rpm)", w.heat.FanRest, w.heat.FanPeak)
	}
	setTemp(67)
	w.Cooled()
	if got := one(t, w.Heat().Report(), "fans"); got.State != report.Works {
		t.Errorf("with fan sensor rising after cooling dip: %+v", got)
	}

	// Without a fan sensor, the same cooling dip still stops the load early and reports Works.
	noFanSys, setTemp2, _ := newMachine(false)
	w2 := &Warming{sys: noFanSys, began: time.Now(), stop: make(chan struct{}), limits: limits(noFanSys)}
	w2.heat.Rest, w2.heat.Sensors = hottest(noFanSys)
	w2.heat.Peak, w2.heat.Slowest = w2.heat.Rest, 1
	stoppedOnKick := false
	for i, p := range profile {
		setTemp2(p.temp)
		if _, over := stepAt(w2, i+1); over {
			stoppedOnKick = w2.heat.Kicked != nil
			break
		}
	}
	if !stoppedOnKick {
		t.Fatalf("expected load without fan sensor to stop early on Kicked (kicked=%+v)", w2.heat.Kicked)
	}
	setTemp2(67)
	w2.Cooled()
	if got := one(t, w2.Heat().Report(), "fans"); got.State != report.Works {
		t.Errorf("without fan sensor on cooling dip: %+v", got)
	}
}

func TestAccessoryPowerDoesNotCountAsSystemDraw(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sys/class/power_supply/accessory")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"scope": "Device", "status": "Discharging", "power_now": "250000"} {
		if err := os.WriteFile(filepath.Join(dir, k), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := watts(machine.Fixture(root)); got != 0 {
		t.Errorf("counted peripheral power: %v W", got)
	}
}
