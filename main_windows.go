package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	defaultWidth    = 420
	defaultHeight   = 104
	defaultFontSize = 21
	clockTimer      = 1
	refreshMS       = 16
)

type clockWindow struct {
	dpi, fontSize, transparency int32
	dateFont, stampFont         uintptr
	dateWidth, stampWidth       int32
	surface                     clockSurface
	closePressed                bool
	rendering                   bool
}

func main() {
	runtime.LockOSThread()
	if err := run(); err != nil {
		messageBox.Call(
			0,
			uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("悬浮时钟启动失败。\n" + err.Error()))),
			uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("桌面时间戳"))),
			0x10, // MB_ICONERROR
		)
	}
}

func run() error {
	clock := clockWindow{dpi: 96}
	setProcessDPIAware.Call()
	if getDpiForSystem.Find() == nil {
		if value, _, _ := getDpiForSystem.Call(); value != 0 {
			clock.dpi = int32(value)
		}
	}
	if err := clock.surface.open(); err != nil {
		return err
	}
	defer clock.surface.close()
	defer clock.releaseFonts()
	if err := clock.setFonts(defaultFontSize); err != nil {
		return err
	}

	instance, _, err := getModuleHandle.Call(0)
	if instance == 0 {
		return fmt.Errorf("GetModuleHandleW: %w", err)
	}
	cursor, _, _ := loadCursor.Call(0, idcArrow)
	class := wndClass{
		proc:     syscall.NewCallback(clock.windowProc),
		instance: instance,
		cursor:   cursor,
		name:     syscall.StringToUTF16Ptr("DesktopTimestampClock"),
	}
	atom, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassW: %w", err)
	}

	w := maxInt32(clock.scale(defaultWidth), clock.minWidth())
	h := maxInt32(clock.scale(defaultHeight), clock.minHeight())
	work := rect{}
	gap := clock.scale(16)
	x, y := gap, gap
	if ok, _, _ := systemParametersInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&work)), 0); ok != 0 {
		x = maxInt32(work.left, work.right-w-gap)
		y = work.top + gap
	}
	title := syscall.StringToUTF16Ptr("桌面时间戳")
	window, _, err := createWindow.Call(
		wsExTopmost|wsExToolWindow|wsExLayered, atom, uintptr(unsafe.Pointer(title)), wsPopup|wsThickFrame,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, instance, 0,
	)
	if window == 0 {
		return fmt.Errorf("CreateWindowExW: %w", err)
	}
	if err := clock.render(window); err != nil {
		destroyWindow.Call(window)
		return err
	}
	if id, _, err := setTimer.Call(window, clockTimer, refreshMS, 0); id == 0 {
		destroyWindow.Call(window)
		return fmt.Errorf("SetTimer: %w", err)
	}

	showWindow.Call(window, swShowNoActivate)
	var msg message
	for {
		status, _, err := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		switch int32(status) {
		case -1:
			destroyWindow.Call(window)
			return fmt.Errorf("GetMessageW: %w", err)
		case 0:
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (clock *clockWindow) windowProc(window uintptr, id, wParam, lParam uintptr) uintptr {
	switch id {
	case wmNCCalcSize:
		// Extend the client area to the outer edges of the resizable frame.
		return 0
	case wmGetMinMaxInfo:
		if lParam == 0 {
			return 0
		}
		info := (*minMaxInfo)(unsafe.Pointer(lParam))
		info.minTrackSize = point{clock.minWidth(), clock.minHeight()}
		info.maxTrackSize = point{clock.scale(1000), clock.scale(360)}
		return 0
	case wmNCHitTest:
		p := messagePoint(lParam)
		screenToClient.Call(window, uintptr(unsafe.Pointer(&p)))
		size := clientSize(window)
		return clock.hitTest(p, size)
	case wmNCRButtonUp, wmRButtonUp, wmContextMenu:
		p := point{}
		if ok, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&p))); ok != 0 {
			clock.showSettings(window, p)
		}
		return 0
	case wmNCRButtonDown:
		return 0
	case wmLButtonDown:
		if clock.closeButton(clientSize(window)).contains(messagePoint(lParam)) {
			clock.closePressed = true
			setCapture.Call(window)
			clock.render(window)
		}
		return 0
	case wmLButtonUp:
		if clock.closePressed {
			clock.closePressed = false
			releaseCapture.Call()
			if clock.closeButton(clientSize(window)).contains(messagePoint(lParam)) {
				destroyWindow.Call(window)
				return 0
			}
			clock.render(window)
		}
		return 0
	case wmCaptureChanged:
		clock.closePressed = false
	case wmSize:
		clock.render(window)
	case wmTimer:
		if wParam == clockTimer {
			clock.render(window)
			return 0
		}
	case wmDestroy:
		killTimer.Call(window, clockTimer)
		postQuitMessage.Call(0)
		return 0
	}
	result, _, _ := defWindowProc.Call(window, id, wParam, lParam)
	return result
}

func (clock *clockWindow) hitTest(p, size point) uintptr {
	if p.x < 0 || p.y < 0 || p.x >= size.x || p.y >= size.y {
		return htNowhere
	}
	edge := clock.scale(7)
	corner := clock.scale(14)
	left, right := p.x < edge, p.x >= size.x-edge
	top, bottom := p.y < edge, p.y >= size.y-edge
	switch {
	case (top && p.x < corner) || (left && p.y < corner):
		return htTopLeft
	case (top && p.x >= size.x-corner) || (right && p.y < corner):
		return htTopRight
	case (bottom && p.x < corner) || (left && p.y >= size.y-corner):
		return htBottomLeft
	case (bottom && p.x >= size.x-corner) || (right && p.y >= size.y-corner):
		return htBottomRight
	case left:
		return htLeft
	case right:
		return htRight
	case top:
		return htTop
	case bottom:
		return htBottom
	case clock.closeButton(size).contains(p):
		return htClient
	default:
		return htCaption
	}
}

func (clock *clockWindow) minWidth() int32 {
	return maxInt32(clock.dateWidth+clock.scale(64), clock.stampWidth+clock.scale(36))
}

func (clock *clockWindow) minHeight() int32 {
	date, stamp := clock.rowHeights()
	return date + stamp + clock.scale(20)
}

func (clock *clockWindow) rowHeights() (int32, int32) {
	return clock.scale(clock.fontSize + 9), clock.scale(stampSize(clock.fontSize) + 9)
}

func (clock *clockWindow) closeButton(size point) rect {
	return rect{size.x - clock.scale(40), clock.scale(8), size.x - clock.scale(8), clock.scale(40)}
}

func (clock *clockWindow) scale(value int32) int32 {
	return (value*clock.dpi + 48) / 96
}

func clientSize(window uintptr) point {
	var area rect
	getClientRect.Call(window, uintptr(unsafe.Pointer(&area)))
	return point{area.right, area.bottom}
}

func messagePoint(value uintptr) point {
	return point{int32(int16(value)), int32(int16(value >> 16))}
}

func maxInt32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

func minInt32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}
