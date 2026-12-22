//go:build darwin && !ios

package darwin

import (
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

type observerTestAppHandler struct {
	platform.AppHandler
	theme    int
	displays int
	locale   int
	power    []string
}

func (h *observerTestAppHandler) ThemeChanged()           { h.theme++ }
func (h *observerTestAppHandler) DisplaysChanged()        { h.displays++ }
func (h *observerTestAppHandler) LocaleChanged()          { h.locale++ }
func (h *observerTestAppHandler) PowerEvent(event string) { h.power = append(h.power, event) }

type observerTestTrayHandler struct {
	platform.TrayHandler
	appearance int
	visible    []bool
}

func (h *observerTestTrayHandler) AppearanceChanged()      { h.appearance++ }
func (h *observerTestTrayHandler) VisibleChanged(vis bool) { h.visible = append(h.visible, vis) }

type observerTestWindowHandler struct {
	platform.WindowHandler
	titles []string
}

func (h *observerTestWindowHandler) TitleChanged(title string) { h.titles = append(h.titles, title) }

func pendingMainQueueLen() int {
	mainQueueMu.Lock()
	defer mainQueueMu.Unlock()
	return len(mainQueue)
}

func runOffMain(t *testing.T, b *Backend, fn func()) {
	t.Helper()
	var wg sync.WaitGroup
	var spawn func(hold chan struct{})
	spawn = func(hold chan struct{}) {
		defer wg.Done()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if b.IsMainThread() {
			next := make(chan struct{})
			wg.Add(1)
			go spawn(next)
			<-next
			return
		}
		withPool(fn)
		if hold != nil {
			close(hold)
		}
	}
	wg.Add(1)
	go spawn(nil)
	wg.Wait()
}

func TestAppDelegateObserversMarshalToMainThread(t *testing.T) {
	load()
	if !hasClass("MyGoAppDelegate") {
		registerAppDelegate()
	}

	h := &observerTestAppHandler{}
	b := New()
	b.h = h
	previous := theBackend
	theBackend = b
	delegate := alloc("MyGoAppDelegate")
	t.Cleanup(func() {
		withPool(func() {
			drainMainQueue()
			release(delegate)
		})
		theBackend = previous
	})

	runOffMain(t, b, func() {
		send(delegate, "preferencesChanged:", 0)
		send(delegate, "screensChanged:", 0)
		send(delegate, "localeChanged:", 0)

		sleepNote := send(class("NSNotification"), "notificationWithName:object:", uintptr(nsString("NSWorkspaceWillSleepNotification")), 0)
		send(delegate, "mygoPowerNotification:", uintptr(sleepNote))
		unknownNote := send(class("NSNotification"), "notificationWithName:object:", uintptr(nsString("NSWorkspaceScreensDidSleepNotification")), 0)
		send(delegate, "mygoPowerNotification:", uintptr(unknownNote))

		send(delegate, "observeValueForKeyPath:ofObject:change:context:", uintptr(nsString("effectiveAppearance")), 0, 0, 0)
		send(delegate, "observeValueForKeyPath:ofObject:change:context:", uintptr(nsString("otherKey")), 0, 0, 0)
	})

	if h.theme != 0 || h.displays != 0 || h.locale != 0 || len(h.power) != 0 {
		t.Fatalf("callbacks ran off the main thread: theme=%d displays=%d locale=%d power=%v", h.theme, h.displays, h.locale, h.power)
	}
	if got := pendingMainQueueLen(); got != 5 {
		t.Fatalf("pending mainQueue items = %d, want 5", got)
	}

	withPool(drainMainQueue)

	if h.theme != 2 {
		t.Errorf("ThemeChanged count = %d, want 2", h.theme)
	}
	if h.displays != 1 {
		t.Errorf("DisplaysChanged count = %d, want 1", h.displays)
	}
	if h.locale != 1 {
		t.Errorf("LocaleChanged count = %d, want 1", h.locale)
	}
	if !slices.Equal(h.power, []string{"suspend"}) {
		t.Errorf("PowerEvent = %v, want [suspend]", h.power)
	}
	if got := pendingMainQueueLen(); got != 0 {
		t.Errorf("pending mainQueue items after drain = %d, want 0", got)
	}
}

func TestTrayAndWindowKVOMarshalToMainThread(t *testing.T) {
	load()
	if !hasClass("MyGoTrayTarget") {
		registerTrayTarget()
	}
	if !hasClass("MyGoWindowDelegate") {
		registerWindowClasses()
	}

	b := New()
	previous := theBackend
	theBackend = b
	trayObs := alloc("MyGoTrayTarget")
	winDel := alloc("MyGoWindowDelegate")
	t.Cleanup(func() {
		withPool(func() {
			drainMainQueue()
			release(trayObs)
			release(winDel)
		})
		theBackend = previous
	})

	th := &observerTestTrayHandler{}
	tr := &tray{b: b, h: th, dark: true, visible: true}
	const fakeButton id = 1
	const fakeItem id = 2
	b.trays[fakeButton] = tr
	b.trayItems[fakeItem] = tr

	wh := &observerTestWindowHandler{}
	b.byDelegate[winDel] = &window{b: b, h: wh}

	runOffMain(t, b, func() {
		send(trayObs, "observeValueForKeyPath:ofObject:change:context:", uintptr(nsString("effectiveAppearance")), uintptr(fakeButton), 0, 0)
		send(trayObs, "observeValueForKeyPath:ofObject:change:context:", uintptr(nsString("visible")), uintptr(fakeItem), 0, 0)
		send(winDel, "observeValueForKeyPath:ofObject:change:context:", uintptr(nsString("title")), 0, 0, 0)
	})

	if th.appearance != 0 || len(th.visible) != 0 || len(wh.titles) != 0 {
		t.Fatalf("KVO callbacks ran off the main thread: appearance=%d visible=%v titles=%v", th.appearance, th.visible, wh.titles)
	}
	if got := pendingMainQueueLen(); got != 3 {
		t.Fatalf("pending mainQueue items = %d, want 3", got)
	}

	withPool(drainMainQueue)

	if th.appearance != 1 {
		t.Errorf("AppearanceChanged count = %d, want 1", th.appearance)
	}
	if !slices.Equal(th.visible, []bool{false}) {
		t.Errorf("VisibleChanged = %v, want [false]", th.visible)
	}
	if !slices.Equal(wh.titles, []string{""}) {
		t.Errorf("TitleChanged = %v, want [\"\"]", wh.titles)
	}
}
