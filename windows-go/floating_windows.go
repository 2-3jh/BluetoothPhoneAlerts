//go:build windows

package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed ui/floating.html
var floatingHTML string

var floatingView webview2.WebView
var floatingWindow, floatingOriginalProc, floatingCallback uintptr
var floatingPrefs struct {
	X          int32 `json:"x"`
	Y          int32 `json:"y"`
	Positioned bool  `json:"positioned"`
	Hidden     bool  `json:"hidden"`
}

func floatingPrefsPath() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "BluetoothPhoneAlerts", "floating-window.json")
}

func saveFloatingPrefs() {
	var bounds rect
	if floatingWindow != 0 && call(user32.NewProc("GetWindowRect"), floatingWindow, uintptr(unsafe.Pointer(&bounds))) != 0 {
		floatingPrefs.X, floatingPrefs.Y, floatingPrefs.Positioned = bounds.left, bounds.top, true
	}
	data, err := json.Marshal(floatingPrefs)
	if err == nil {
		path := floatingPrefsPath()
		if os.MkdirAll(filepath.Dir(path), 0700) == nil {
			_ = os.WriteFile(path, data, 0600)
		}
	}
}

func showFloating(visible bool) {
	if floatingWindow == 0 {
		return
	}
	floatingPrefs.Hidden = !visible
	if visible {
		call(showWindow, floatingWindow, SW_SHOWNOACTIVATE)
	} else {
		call(showWindow, floatingWindow, SW_HIDE)
	}
	saveFloatingPrefs()
}

func floatingProcedure(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if msg == WM_CLOSE {
		showFloating(false)
		return 0
	}
	if msg == 0x0232 {
		saveFloatingPrefs()
	} // WM_EXITSIZEMOVE
	return call(callWindowProc, floatingOriginalProc, hwnd, uintptr(msg), wParam, lParam)
}

func initFloating() {
	data, _ := os.ReadFile(floatingPrefsPath())
	_ = json.Unmarshal(data, &floatingPrefs)
	floatingView = webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:      filepath.Join(os.Getenv("LOCALAPPDATA"), "BluetoothPhoneAlerts", "WebView2"),
		WindowOptions: webview2.WindowOptions{Title: "蓝牙互联悬浮窗", Width: 364, Height: 186},
	})
	if floatingView == nil {
		logUI("悬浮窗创建失败，可继续使用主窗口")
		return
	}
	floatingWindow = uintptr(floatingView.Window())
	floatingCallback = syscall.NewCallback(floatingProcedure)
	floatingOriginalProc = call(setWindowLongPtr, floatingWindow, ^uintptr(3), floatingCallback)
	// Borderless popup, omitted from taskbar; keep it above ordinary windows.
	call(setWindowLongPtr, floatingWindow, ^uintptr(15), WS_POPUP|WS_VISIBLE)
	call(setWindowLongPtr, floatingWindow, ^uintptr(19), 0x80) // WS_EX_TOOLWINDOW
	x, y := int32(call(getSystemMetrics, SM_CXSCREEN))-390, int32(100)
	if floatingPrefs.Positioned {
		var bounds rect
		bounds.left, bounds.top = floatingPrefs.X, floatingPrefs.Y
		bounds.right, bounds.bottom = bounds.left+364, bounds.top+186
		if call(user32.NewProc("MonitorFromRect"), uintptr(unsafe.Pointer(&bounds)), 0) != 0 {
			x, y = bounds.left, bounds.top
		}
	}
	call(setWindowPos, floatingWindow, HWND_TOPMOST, uintptr(x), uintptr(y), 364, 186, 0x20|SWP_NOACTIVATE)
	corner := uint32(2)
	call(dwmSetAttribute, floatingWindow, 33, uintptr(unsafe.Pointer(&corner)), 4)
	_ = floatingView.Bind("floatState", func() map[string]string {
		webStateMu.Lock()
		defer webStateMu.Unlock()
		return map[string]string{"status": webCurrentStatus, "battery": webBattery}
	})
	_ = floatingView.Bind("floatHide", func() { floatingView.Dispatch(func() { showFloating(false) }) })
	_ = floatingView.Bind("floatOpen", func() {
		floatingView.Dispatch(func() {
			call(showWindow, webWindow, SW_RESTORE)
			call(user32.NewProc("SetForegroundWindow"), webWindow)
		})
	})
	_ = floatingView.Bind("floatDrag", func() {
		floatingView.Dispatch(func() { call(user32.NewProc("ReleaseCapture")); call(sendMessage, floatingWindow, 0x00A1, 2, 0) })
	})
	floatingView.SetHtml(floatingHTML)
	if floatingPrefs.Hidden {
		call(showWindow, floatingWindow, SW_HIDE)
	}
}
