package main

// VM console (rule 68): Hyper-V. Hyper-V's own Virtual Machine Connection
// is RDP to port 2179, which a browser page cannot speak, so the console
// window shows the VM through Hyper-V's WMI classes instead, the same way on
// this host and on a remote host: the screen from
// Msvm_VirtualSystemManagementService.GetVirtualSystemThumbnailImage at the
// guest's resolution, keys through Msvm_Keyboard (PressKey, ReleaseKey,
// TypeCtrlAltDel) and the pointer through Msvm_SyntheticMouse. It
// works before the guest has a network (first boot after a cutover) and
// changes no VM setting. Enhanced session (clipboard and drives through RDP)
// and Virtual Machine Connection open as separate windows when wanted.

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// consoleHVLink is the connection to Connect-HyperVConsole.ps1: one JSON
// request, one JSON answer.
type consoleHVLink interface {
	call(request map[string]any, answer any) error
	close() error
}

type consoleHVInfo struct {
	OK         bool   `json:"ok"`
	Error      string `json:"error"`
	Name       string `json:"name"`
	State      int    `json:"state"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Generation int    `json:"generation"`
	Mouse      bool   `json:"mouse"`
	Host       string `json:"host"`
	Enhanced   bool   `json:"enhanced"`
	// EnhancedState is Msvm_ComputerSystem.EnhancedSessionModeState: 2 the
	// VM is ready for an enhanced session, 3 the host does not allow it, 6
	// allowed but Windows in the VM is not ready (0 when not reported).
	EnhancedState int `json:"enhancedState"`
	// EnhancedHost is the host's Enhanced Session Mode Policy (nil unknown).
	EnhancedHost *bool `json:"enhancedHost"`
}

type consoleHVFrame struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
	// Same is true when the picture is the one named by the request's known
	// hash, so nothing needs to travel.
	Same bool   `json:"same"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	Data string `json:"data"`
	// Hash names the picture; MS is how long Hyper-V took to make it and
	// Helper how long the helper spent on the whole request (Hyper-V,
	// hashing and encoding), so the rest of the round trip is the pipe.
	Hash   string `json:"hash"`
	MS     int    `json:"ms"`
	Helper int    `json:"helper"`
}

type consoleHVAnswer struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// consoleHVMaxWidth keeps a screenshot of a very large guest screen
// manageable over WinRM; the pointer is scaled back.
const (
	consoleHVMaxWidth  = 1920
	consoleHVMaxHeight = 1200
)

type consoleHyperVBackend struct {
	link consoleHVLink
	// input carries keys and the pointer through a second helper with its
	// own connection, so they never wait behind a picture (the same link
	// when the second helper could not start).
	input    consoleHVLink
	inputMu  sync.Mutex
	kick     chan struct{}
	moveMu   sync.Mutex
	move     map[string]any
	moveGen  int // raised by every click or wheel, so a move taken before it is dropped
	moveWake chan struct{}
	done     chan struct{}
	lastIn   time.Time
	frame    *consoleFrame
	mu       sync.Mutex
	guestW   int
	guestH   int
	frameW   int
	frameH   int
	buttons  byte
	mouse    bool
	interval time.Duration
	closed   bool
	onCaps   func(change func(*consoleCaps))
	enhanced string
	// morePictures starts another picture helper (nil: none can be added);
	// extra holds the ones started, closed with the console.
	morePictures func() (consoleHVLink, error)
	extra        []consoleHVLink
	rate         string
}

func (b *consoleHyperVBackend) watchCaps(update func(change func(*consoleCaps))) {
	b.mu.Lock()
	b.onCaps = update
	b.mu.Unlock()
}

// noteInfo follows the mouse and enhanced session as the VM starts: a
// Hyper-V VM has no usable synthetic mouse until Windows in it has loaded
// the driver, so the console must not decide once at open (2026-11-28,
// owner: "i can't click things").
func (b *consoleHyperVBackend) noteInfo(info consoleHVInfo) {
	enhanced := consoleHVEnhancedWhy(info)
	b.mu.Lock()
	changed := b.mouse != info.Mouse || b.enhanced != enhanced
	b.mouse, b.enhanced = info.Mouse, enhanced
	update := b.onCaps
	b.mu.Unlock()
	if changed && update != nil {
		update(func(caps *consoleCaps) {
			caps.Mouse, caps.MouseWhy = info.Mouse, consoleHVMouseWhy(info)
			caps.EnhancedWhy = enhanced
		})
	}
}

func newConsoleHyperVBackend(link consoleHVLink, frame *consoleFrame) (*consoleHyperVBackend, consoleHVInfo, error) {
	b := &consoleHyperVBackend{link: link, input: link, frame: frame, interval: consoleHVBusyInterval, kick: make(chan struct{}, 1), moveWake: make(chan struct{}, 1), done: make(chan struct{})}
	info, err := b.info()
	if err != nil {
		link.close()
		return nil, info, err
	}
	if info.State != 2 {
		link.close()
		return nil, info, errors.New("the VM is not running, so it has no screen to show. Start it in Hyper-V first")
	}
	b.mouse, b.enhanced = info.Mouse, consoleHVEnhancedWhy(info)
	go b.sendMoves()
	return b, info, nil
}

// Frame pacing: a picture every consoleHVBusyInterval while the screen
// changes or input arrived in the last consoleHVBusyFor, otherwise every
// consoleHVIdleInterval. Input asks for a picture at once, no sooner than
// consoleHVMinFrameGap after the last one.
const (
	consoleHVBusyInterval = 40 * time.Millisecond
	consoleHVIdleInterval = 400 * time.Millisecond
	consoleHVBusyFor      = 3 * time.Second
	consoleHVMinFrameGap  = 30 * time.Millisecond
)

// Adaptive picture size (2026-11-28, owner: "can you fix it so it's a smooth
// experience?"). Hyper-V's time to make a picture follows its pixel count:
// 200 ms at 1024x768 but 39 ms at 512x384 on the owner's host. While the
// screen changes or input arrives, pictures are asked for at half size and
// scaled up here, so they come about five times as often; once the screen
// has been still for consoleHVSharpAfter one full-size picture follows, so
// text is sharp again.
const (
	consoleHVSharpAfter  = 450 * time.Millisecond
	consoleHVHalfAtWidth = 800 // a guest screen narrower than this is always asked for whole
)

// consoleHVPictureSize is the size to ask Hyper-V for: half of the full
// frame while moving, the full frame otherwise.
func consoleHVPictureSize(fullW, fullH int, moving bool) (int, int) {
	if !moving || fullW < consoleHVHalfAtWidth {
		return fullW, fullH
	}
	return (fullW + 1) / 2, (fullH + 1) / 2
}

// consoleScaleUp stretches a smaller picture to the frame size with
// bilinear filtering, so a half-size picture looks soft rather than blocky.
func consoleScaleUp(src []uint32, sw, sh, dw, dh int) []uint32 {
	if sw == dw && sh == dh {
		return src
	}
	out := make([]uint32, dw*dh)
	if sw <= 0 || sh <= 0 {
		return out
	}
	xs := make([]int, dw)
	xf := make([]uint32, dw)
	for x := 0; x < dw; x++ {
		pos := (x*2+1)*sw*256/(dw*2) - 128
		if pos < 0 {
			pos = 0
		}
		xs[x], xf[x] = pos>>8, uint32(pos&255)
		if xs[x] >= sw-1 {
			xs[x], xf[x] = sw-1, 0
		}
	}
	// Red and blue are blended together in one word, green in another.
	lerp := func(a, b, f uint32) uint32 {
		g := 256 - f
		rb := ((a&0xff00ff)*g + (b&0xff00ff)*f) >> 8 & 0xff00ff
		gg := ((a&0x00ff00)*g + (b&0x00ff00)*f) >> 8 & 0x00ff00
		return rb | gg
	}
	for y := 0; y < dh; y++ {
		pos := (y*2+1)*sh*256/(dh*2) - 128
		if pos < 0 {
			pos = 0
		}
		y0, fy := pos>>8, uint32(pos&255)
		if y0 >= sh-1 {
			y0, fy = sh-1, 0
		}
		y1 := y0 + 1
		if y1 >= sh {
			y1 = y0
		}
		row0, row1 := src[y0*sw:], src[y1*sw:]
		line := out[y*dw : (y+1)*dw]
		for x := range line {
			x0 := xs[x]
			x1 := x0 + 1
			if x1 >= sw {
				x1 = x0
			}
			top := lerp(row0[x0], row0[x1], xf[x])
			bottom := lerp(row1[x0], row1[x1], xf[x])
			line[x] = lerp(top, bottom, fy)
		}
	}
	return out
}

// useInputLink sends keys and the pointer through a second helper.
func (b *consoleHyperVBackend) useInputLink(link consoleHVLink) {
	b.inputMu.Lock()
	b.input = link
	b.inputMu.Unlock()
}

// sendInput sends one input request in order with the others and asks for
// a new picture, so the result of a key or click shows at once.
func (b *consoleHyperVBackend) sendInput(request map[string]any) error {
	return b.sendInputIf(request, -1)
}

// sendInputIf sends request unless gen (when not -1) is no longer the
// current move generation: a plain move taken before a click must never
// reach Hyper-V after that click, or it moves the pointer away from where
// the click landed (and drags while a button is held).
func (b *consoleHyperVBackend) sendInputIf(request map[string]any, gen int) error {
	b.inputMu.Lock()
	if gen >= 0 {
		b.moveMu.Lock()
		stale := gen != b.moveGen
		b.moveMu.Unlock()
		if stale {
			b.inputMu.Unlock()
			return nil
		}
	}
	var answer consoleHVAnswer
	err := b.input.call(request, &answer)
	b.inputMu.Unlock()
	b.mu.Lock()
	b.lastIn = time.Now()
	b.mu.Unlock()
	select {
	case b.kick <- struct{}{}:
	default:
	}
	if err != nil {
		return err
	}
	if !answer.OK {
		return errors.New(firstNonEmpty(answer.Error, "Hyper-V refused the request"))
	}
	return nil
}

// sendMoves sends the newest pointer position whenever one is waiting:
// moves arriving while one is sent replace each other instead of queueing,
// which made the pointer trail far behind the mouse.
func (b *consoleHyperVBackend) sendMoves() {
	for {
		select {
		case <-b.done:
			return
		case <-b.moveWake:
		}
		b.moveMu.Lock()
		request, gen := b.move, b.moveGen
		b.move = nil
		b.moveMu.Unlock()
		if request != nil && !b.isClosed() {
			_ = b.sendInputIf(request, gen)
		}
	}
}

func (b *consoleHyperVBackend) info() (consoleHVInfo, error) {
	var info consoleHVInfo
	if err := b.link.call(map[string]any{"op": "info"}, &info); err != nil {
		return info, err
	}
	if !info.OK {
		return info, errors.New(firstNonEmpty(info.Error, "Hyper-V did not answer"))
	}
	b.mu.Lock()
	b.guestW, b.guestH = info.Width, info.Height
	b.mu.Unlock()
	return info, nil
}

// consoleHVFrameSize fits the guest screen in the maximum, keeping its shape.
func consoleHVFrameSize(width, height int) (int, int) {
	if width <= 0 || height <= 0 {
		return 1024, 768
	}
	if width <= consoleHVMaxWidth && height <= consoleHVMaxHeight {
		return width, height
	}
	scale := float64(consoleHVMaxWidth) / float64(width)
	if s := float64(consoleHVMaxHeight) / float64(height); s < scale {
		scale = s
	}
	return int(float64(width) * scale), int(float64(height) * scale)
}

// consoleRGB565 turns Hyper-V's thumbnail bytes (little-endian RGB565) into
// 0xRRGGBB pixels.
func consoleRGB565(data []byte, width, height int) ([]uint32, error) {
	if len(data) < width*height*2 {
		return nil, fmt.Errorf("Hyper-V sent %d bytes for a %dx%d screen", len(data), width, height)
	}
	pixels := make([]uint32, width*height)
	for i := range pixels {
		v := uint32(data[i*2]) | uint32(data[i*2+1])<<8
		r, g, bl := (v>>11)&0x1f, (v>>5)&0x3f, v&0x1f
		pixels[i] = (r<<3|r>>2)<<16 | (g<<2|g>>4)<<8 | (bl<<3 | bl>>2)
	}
	return pixels, nil
}

// consoleHVMaxPictureLinks is how many picture helpers one console may use.
// Hyper-V takes a long time to make each picture (well over 100 ms on a
// busy host), so pictures are asked for from several helpers in turn and
// shown in order (2026-11-28, owner: "console is still very slow. less than
// 1 frame per second").
const (
	consoleHVMaxPictureLinks = 3
	consoleHVMorePicturesAt  = 45 * time.Millisecond
)

// usePictureFactory lets the console start more picture helpers when
// Hyper-V is slow to make each picture.
func (b *consoleHyperVBackend) usePictureFactory(start func() (consoleHVLink, error)) {
	b.mu.Lock()
	b.morePictures = start
	b.mu.Unlock()
}

type consoleHVResult struct {
	seq    int
	known  string
	link   consoleHVLink
	answer consoleHVFrame
	err    error
	took   time.Duration
}

// consoleHVStats keeps running averages of how long pictures take.
type consoleHVInfoResult struct {
	info consoleHVInfo
	err  error
}

type consoleHVStats struct {
	took, hyperv, helper, apply float64 // milliseconds, averaged
	shown                       []time.Time
}

func consoleAverage(old float64, value float64) float64 {
	if old == 0 {
		return value
	}
	return old*0.8 + value*0.2
}

// consoleHVRateText says how fast pictures arrive and where the time goes,
// so a slow console can be explained with numbers.
func consoleHVRateText(perSecond float64, stats consoleHVStats, links int) string {
	text := fmt.Sprintf("%.1f a second", perSecond)
	if stats.took > 0 {
		text += fmt.Sprintf("; each takes %d ms (Hyper-V %d ms", int(stats.took+stats.apply+0.5), int(stats.hyperv+0.5))
		if stats.helper >= stats.hyperv && stats.helper > 0 {
			text += fmt.Sprintf(", helper %d ms, transfer %d ms, drawing %d ms)", int(stats.helper-stats.hyperv+0.5), int(stats.took-stats.helper+0.5), int(stats.apply+0.5))
		} else {
			text += fmt.Sprintf(", this computer %d ms)", int(stats.took-stats.hyperv+stats.apply+0.5))
		}
	}
	if links > 1 {
		text += fmt.Sprintf("; %d asked at a time", links)
	}
	return text
}

func (b *consoleHyperVBackend) Run(ctx context.Context) error {
	lastInfo := time.Now()
	lastChange := time.Now()
	failures := 0
	idle := make(chan consoleHVLink, consoleHVMaxPictureLinks)
	idle <- b.link
	links := 1
	adding := false
	added := make(chan consoleHVLink, 1)
	results := make(chan consoleHVResult, consoleHVMaxPictureLinks)
	seq, applied := 0, 0
	shown := ""
	shownW := 0    // width of the picture shown, to tell a change from a size switch
	sharp := false // the picture shown is full size
	var stats consoleHVStats
	var lastStart time.Time
	wake := time.NewTimer(0)
	defer wake.Stop()
	// results holds one answer per helper, so a request still running when
	// the console closes never blocks.
	var kickAt time.Time
	// The VM's state is read beside the pictures, never in their way: a
	// busy host can take seconds to answer the CIM queries behind it.
	infoDone := make(chan consoleHVInfoResult, 1)
	reading := false
	handle := func(r consoleHVResult) error {
		idle <- r.link
		err := r.err
		answer := r.answer
		if err == nil && !answer.OK {
			err = errors.New(firstNonEmpty(answer.Error, "Hyper-V did not send the screen"))
		}
		if err != nil {
			shown = ""
			if b.isClosed() {
				return nil
			}
			failures++
			if failures >= 5 {
				return err
			}
			return nil
		}
		failures = 0
		stats.took = consoleAverage(stats.took, float64(r.took.Milliseconds()))
		if answer.MS > 0 {
			stats.hyperv = consoleAverage(stats.hyperv, float64(answer.MS))
		}
		if answer.Helper > 0 {
			stats.helper = consoleAverage(stats.helper, float64(answer.Helper))
		}
		if r.seq < applied {
			return nil // a newer picture is already shown
		}
		b.mu.Lock()
		fullW, fullH := consoleHVFrameSize(b.guestW, b.guestH)
		b.mu.Unlock()
		if answer.Same {
			if r.known != shown {
				shown = "" // the screen went back to an older picture: ask for it whole
				return nil
			}
			applied = r.seq
			stats.shown = append(stats.shown, time.Now())
			return nil
		}
		started := time.Now()
		raw, err := base64.StdEncoding.DecodeString(answer.Data)
		if err == nil {
			var pixels []uint32
			pixels, err = consoleRGB565(raw, answer.W, answer.H)
			if err == nil {
				w, h := answer.W, answer.H
				if w < fullW && h < fullH {
					// A half-size picture taken while the screen moves.
					pixels, w, h = consoleScaleUp(pixels, answer.W, answer.H, fullW, fullH), fullW, fullH
				}
				b.mu.Lock()
				b.frameW, b.frameH = w, h
				b.mu.Unlock()
				b.frame.SetFull(w, h, pixels)
			}
		}
		if err != nil {
			shown = ""
			failures++
			if failures >= 5 {
				return err
			}
			return nil
		}
		stats.apply = consoleAverage(stats.apply, float64(time.Since(started).Milliseconds()))
		applied, shown = r.seq, answer.Hash
		if answer.W == shownW {
			lastChange = time.Now() // the screen changed, not only the picture size
		}
		shownW, sharp = answer.W, answer.W >= fullW
		stats.shown = append(stats.shown, time.Now())
		return nil
	}
	for ctx.Err() == nil {
		if !reading && time.Since(lastInfo) > 5*time.Second {
			reading = true
			go func() {
				info, err := b.info()
				infoDone <- consoleHVInfoResult{info: info, err: err}
			}()
		}
		b.mu.Lock()
		lastIn := b.lastIn
		start := b.morePictures
		b.mu.Unlock()
		// Ask for more helpers while Hyper-V is slow to make pictures.
		if !adding && start != nil && links < consoleHVMaxPictureLinks && stats.took > float64(consoleHVMorePicturesAt.Milliseconds()) {
			adding = true
			go func() {
				link, err := start()
				if err != nil {
					b.mu.Lock()
					b.morePictures = nil
					b.mu.Unlock()
					added <- nil
					return
				}
				added <- link
			}()
		}
		wait := consoleHVIdleInterval
		if time.Since(lastChange) < consoleHVBusyFor || time.Since(lastIn) < consoleHVBusyFor {
			wait = b.interval
		}
		moving := time.Since(lastChange) < consoleHVSharpAfter || time.Since(lastIn) < consoleHVSharpAfter
		if !moving && !sharp {
			wait = 0 // the screen settled: the sharp picture comes at once
		}
		// Spread the requests over the helpers so pictures arrive evenly.
		if links > 0 && stats.took > 0 {
			if even := time.Duration(stats.took/float64(links)) * time.Millisecond; even > wait {
				wait = even
			}
		}
		due := lastStart.Add(wait)
		if !kickAt.IsZero() && kickAt.Before(due) {
			due = kickAt
		}
		if lastStart.IsZero() || !time.Now().Before(due) {
			select {
			case link := <-idle:
				seq++
				lastStart, kickAt = time.Now(), time.Time{}
				b.mu.Lock()
				width, height := consoleHVFrameSize(b.guestW, b.guestH)
				b.mu.Unlock()
				width, height = consoleHVPictureSize(width, height, moving)
				request := map[string]any{"op": "frame", "w": width, "h": height}
				if shown != "" {
					request["known"] = shown
				}
				go func(seq int, known string, link consoleHVLink, started time.Time) {
					var answer consoleHVFrame
					err := link.call(request, &answer)
					results <- consoleHVResult{seq: seq, known: known, link: link, answer: answer, err: err, took: time.Since(started)}
				}(seq, shown, link, lastStart)
				continue
			default:
			}
		}
		if !wake.Stop() {
			select {
			case <-wake.C:
			default:
			}
		}
		if d := time.Until(due); d > 0 {
			wake.Reset(d)
		} else {
			wake.Reset(time.Second) // every helper is busy: wait for an answer
		}
		select {
		case <-ctx.Done():
		case <-wake.C:
		case r := <-results:
			if err := handle(r); err != nil {
				return err
			}
		case r := <-infoDone:
			reading, lastInfo = false, time.Now()
			if r.err != nil {
				if b.isClosed() {
					return nil
				}
				return r.err
			}
			if r.info.State != 2 {
				return errors.New("the VM is no longer running")
			}
			b.noteInfo(r.info)
			b.noteRate(&stats, links)
		case link := <-added:
			adding = false
			if link != nil {
				if b.isClosed() {
					link.close()
					break
				}
				b.mu.Lock()
				b.extra = append(b.extra, link)
				b.mu.Unlock()
				links++
				idle <- link
			}
		case <-b.kick:
			// Input arrived: show its result soon, after a short gap so a
			// burst of keys is one picture.
			kickAt = lastStart.Add(consoleHVMinFrameGap)
			if now := time.Now(); kickAt.Before(now) {
				kickAt = now
			}
		}
	}
	return nil
}

// noteRate shows how fast pictures arrive in the console's status line.
func (b *consoleHyperVBackend) noteRate(stats *consoleHVStats, links int) {
	cut := time.Now().Add(-10 * time.Second)
	kept := stats.shown[:0]
	for _, at := range stats.shown {
		if at.After(cut) {
			kept = append(kept, at)
		}
	}
	stats.shown = kept
	perSecond := float64(len(kept)) / 10
	text := consoleHVRateText(perSecond, *stats, links)
	b.mu.Lock()
	changed := text != b.rate
	b.rate = text
	update := b.onCaps
	b.mu.Unlock()
	if changed && update != nil {
		update(func(caps *consoleCaps) { caps.Rate = text })
	}
}

func (b *consoleHyperVBackend) isClosed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

func (b *consoleHyperVBackend) Key(keysym uint32, down bool) error {
	vk := consoleKeysymToVK(keysym)
	if vk == 0 {
		return nil
	}
	return b.simple(map[string]any{"op": "key", "vk": vk, "down": down})
}

// simple sends a key, typing or button request in order, after any pointer
// move still waiting.
func (b *consoleHyperVBackend) simple(request map[string]any) error {
	b.moveMu.Lock()
	move := b.move
	b.move = nil
	b.moveMu.Unlock()
	if move != nil {
		if err := b.sendInput(move); err != nil {
			return err
		}
	}
	return b.sendInput(request)
}

// Pointer scales from the shown frame to the guest's screen and sends button
// changes one by one (1 left, 2 right, 3 middle in Msvm_SyntheticMouse).
func (b *consoleHyperVBackend) Pointer(x, y int, buttons byte) error {
	b.mu.Lock()
	if !b.mouse {
		b.mu.Unlock()
		return nil
	}
	gx, gy := x, y
	if b.frameW > 0 && b.frameH > 0 && b.guestW > 0 && b.guestH > 0 {
		gx, gy = x*b.guestW/b.frameW, y*b.guestH/b.frameH
	}
	previous := b.buttons
	b.buttons = buttons
	b.mu.Unlock()
	request := map[string]any{"op": "mouse", "x": gx, "y": gy}
	changes := []map[string]any{}
	for _, button := range []struct {
		mask byte
		id   int
	}{{1, 1}, {4, 2}, {2, 3}} {
		if (previous^buttons)&button.mask != 0 {
			changes = append(changes, map[string]any{"button": button.id, "down": buttons&button.mask != 0})
		}
	}
	if len(changes) > 0 {
		request["buttons"] = changes
	}
	if buttons&(8|16) != 0 && previous&(8|16) == 0 {
		request["wheel"] = map[bool]int{true: 120, false: -120}[buttons&8 != 0] // one wheel notch
	}
	if len(changes) == 0 && request["wheel"] == nil {
		// A plain move: keep only the newest one waiting.
		b.moveMu.Lock()
		b.move = request
		b.moveMu.Unlock()
		select {
		case b.moveWake <- struct{}{}:
		default:
		}
		return nil
	}
	b.moveMu.Lock()
	b.move = nil // this request moves the pointer there too
	b.moveGen++  // and a move already taken by sendMoves is now stale
	b.moveMu.Unlock()
	return b.sendInput(request)
}

// consoleHVMinGap is the least time between characters typed into Hyper-V:
// each key is a WMI call, and keys sent faster than a sign-in screen takes
// them are dropped.
const consoleHVMinGap = 20 * time.Millisecond

// consoleHVModifierVKs are released before typing: generic, left and right
// Shift, Ctrl and Alt, and both Windows keys.
var consoleHVModifierVKs = []int{0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0x5B, 0x5C}

// TypeText lets go of every modifier (the generic Shift, Ctrl and Alt too,
// which consoleTypeKeys does not name), then types every character as a held
// key press through Msvm_Keyboard.PressKey and ReleaseKey, the same calls the
// keyboard uses, with Shift held where a US keyboard needs it. It used
// Msvm_Keyboard.TypeText, one call per character, until 2026-11-28: on the
// owner's host (MATCHC-DC02, 3.3.3-test.1) neither Paste as typing nor
// Ctrl+V typed anything while keys typed by hand did.
func (b *consoleHyperVBackend) TypeText(ctx context.Context, text string, delay time.Duration) error {
	for _, vk := range consoleHVModifierVKs[:3] {
		_ = b.simple(map[string]any{"op": "key", "vk": vk, "down": false})
	}
	return consoleTypeKeysWith(ctx, b, text, delay, consoleHVMinGap)
}

func (b *consoleHyperVBackend) Special(name string) error {
	if name == "ctrlaltdel" {
		return b.simple(map[string]any{"op": "cad"})
	}
	return consoleSendCombo(b, consoleSpecialKeys[name])
}

func (b *consoleHyperVBackend) Close() error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	b.mu.Unlock()
	close(b.done)
	b.inputMu.Lock()
	input := b.input
	b.inputMu.Unlock()
	if input != b.link {
		input.close()
	}
	b.mu.Lock()
	extra := b.extra
	b.extra = nil
	b.mu.Unlock()
	for _, link := range extra {
		link.close()
	}
	return b.link.close()
}

// consoleHyperVCaps says what the WMI console offers on this VM.
func consoleHyperVCaps(info consoleHVInfo, local bool) consoleCaps {
	caps := consoleCaps{
		Display:     "snapshots",
		Keyboard:    true,
		Mouse:       info.Mouse,
		TypeText:    true,
		ClipFromWhy: "Hyper-V's basic console has no clipboard. Use Enhanced session for copy and paste both ways once Windows in the VM is running, read text from the screen, or (on the Hyper-V host) save the text to a file in the VM and read it here.",
		Native:      []string{"enhanced"},
		Notes: []string{
			"Shown through Hyper-V's own screen and keyboard interfaces (WMI), so it works before the VM has a network. The picture is a snapshot Hyper-V makes on request, up to 25 a second and at once after a key or click. While the screen moves, pictures are taken at half size (Hyper-V makes those about five times faster) and look slightly soft; a sharp full-size picture follows as soon as the screen is still. The status line shows how fast pictures arrive and where the time goes.",
		},
		KeyboardNote: "Paste as typing presses each key through Hyper-V's keyboard, as if typed on a US keyboard, so it works on sign-in screens.",
	}
	caps.MouseWhy = consoleHVMouseWhy(info)
	caps.EnhancedWhy = consoleHVEnhancedWhy(info)
	if local {
		caps.FilesTo, caps.FilesFrom = true, true
		caps.FilesHow = "Through PowerShell Direct from this Hyper-V host (Windows 10 or Windows Server 2016 and later in the VM). Needs a user name and password of Windows in the VM. Nothing is installed in the VM."
		caps.Native = append(caps.Native, "vmconnect")
	} else {
		caps.FilesWhy = "Files are copied through PowerShell Direct, which runs only on the Hyper-V host itself. From this computer, open Enhanced session and use its shared drives."
		caps.Native = append(caps.Native, "vmconnect")
	}
	if info.Generation > 0 {
		caps.Notes = append(caps.Notes, fmt.Sprintf("Generation %d VM on %s.", info.Generation, firstNonEmpty(info.Host, "this host")))
	}
	return caps
}

// consoleHVMouseWhy says why the mouse is off ("" when it works).
func consoleHVMouseWhy(info consoleHVInfo) string {
	if info.Mouse {
		return ""
	}
	return "The VM has no mouse device Hyper-V can move yet. It turns on by itself once Windows in the VM has started; until then use the keyboard."
}

// consoleHVEnhancedWhy says why an enhanced session cannot open yet ("" when
// it can, or when the host did not say).
func consoleHVEnhancedWhy(info consoleHVInfo) string {
	if info.EnhancedHost != nil && !*info.EnhancedHost || info.EnhancedState == 3 {
		host := firstNonEmpty(info.Host, "the Hyper-V host")
		return "Enhanced session is turned off on " + host + ". Turn on Allow enhanced session mode in that host's Hyper-V Settings (Enhanced Session Mode Policy), or run Set-VMHost -EnableEnhancedSessionMode $true there. This application does not change host settings."
	}
	if info.EnhancedState == 6 {
		return "Windows in the VM is not ready for an enhanced session yet. It needs Windows 8.1 or Windows Server 2012 R2 or later, started to its sign-in screen, with the Remote Desktop Services service running. Use this window or Virtual Machine Connection meanwhile."
	}
	return ""
}

// consoleKeysymToVK maps X11 keysyms to Windows virtual-key codes for
// Msvm_Keyboard. Shifted symbols map to their key, since Shift is held.
func consoleKeysymToVK(keysym uint32) int {
	switch {
	case keysym >= 'a' && keysym <= 'z':
		return int(keysym - 'a' + 'A')
	case keysym >= 'A' && keysym <= 'Z', keysym >= '0' && keysym <= '9':
		return int(keysym)
	case keysym >= ksF1 && keysym <= ksF1+23:
		return 0x70 + int(keysym-ksF1)
	case keysym >= 0xffb0 && keysym <= 0xffb9:
		return 0x60 + int(keysym-0xffb0)
	}
	if vk, ok := consoleVKMap[keysym]; ok {
		return vk
	}
	return 0
}

var consoleVKMap = map[uint32]int{
	' ': 0x20, ksBackSpace: 0x08, ksTab: 0x09, ksReturn: 0x0D, 0xff8d: 0x0D, ksEscape: 0x1B,
	ksDelete: 0x2E, ksInsert: 0x2D, ksHome: 0x24, ksEnd: 0x23, ksPageUp: 0x21, ksPageDown: 0x22,
	ksLeft: 0x25, ksUp: 0x26, ksRight: 0x27, ksDown: 0x28, ksPrint: 0x2C, 0xff13: 0x13,
	ksShiftL: 0xA0, 0xffe2: 0xA1, ksControlL: 0xA2, 0xffe4: 0xA3, ksAltL: 0xA4, 0xffea: 0xA5,
	ksSuperL: 0x5B, 0xffec: 0x5C, ksMenu: 0x5D, 0xffe5: 0x14, 0xff7f: 0x90, 0xff14: 0x91,
	0xffaa: 0x6A, 0xffab: 0x6B, 0xffad: 0x6D, 0xffae: 0x6E, 0xffaf: 0x6F,
	';': 0xBA, ':': 0xBA, '=': 0xBB, '+': 0xBB, ',': 0xBC, '<': 0xBC, '-': 0xBD, '_': 0xBD,
	'.': 0xBE, '>': 0xBE, '/': 0xBF, '?': 0xBF, '`': 0xC0, '~': 0xC0, '[': 0xDB, '{': 0xDB,
	'\\': 0xDC, '|': 0xDC, ']': 0xDD, '}': 0xDD, '\'': 0xDE, '"': 0xDE,
	'!': '1', '@': '2', '#': '3', '$': '4', '%': '5', '^': '6', '&': '7', '*': '8', '(': '9', ')': '0',
}

// consoleEnhancedRDP writes the .rdp file that opens a Hyper-V VM's enhanced
// session (VMConnect's RDP on port 2179 with the VM's ID as the
// pre-connection blob) with the clipboard and this computer's drives shared.
// It holds no password; Windows asks for the Hyper-V host's account.
func consoleEnhancedRDP(host, vmID string) (string, error) {
	vmID = strings.Trim(strings.TrimSpace(vmID), "{}")
	if !consoleGUIDPattern(vmID) {
		return "", errors.New("the Hyper-V VM ID is not a GUID")
	}
	host = strings.TrimSpace(host)
	if host == "" || strings.ContainsAny(host, "\r\n:;\"") {
		return "", errors.New("the Hyper-V host name is not valid")
	}
	lines := []string{
		"full address:s:" + host,
		"server port:i:2179",
		"pcb:s:" + vmID + ";EnhancedMode=1",
		"negotiate security layer:i:0", // port 2179 does not answer RDP security negotiation
		"authentication level:i:2",
		"enablecredsspsupport:i:1",
		"prompt for credentials on client:i:1",
		"redirectclipboard:i:1",
		"drivestoredirect:s:*",
		"audiomode:i:0",
		"screen mode id:i:1",
		"smart sizing:i:1",
		"dynamic resolution:i:1",
		"autoreconnection enabled:i:1",
	}
	return strings.Join(lines, "\r\n") + "\r\n", nil
}

func consoleGUIDPattern(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i, r := range value {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return false
			}
		}
	}
	return true
}
