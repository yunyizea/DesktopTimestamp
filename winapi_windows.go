package main

import "syscall"

const (
	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmGetMinMaxInfo  = 0x0024
	wmContextMenu    = 0x007B
	wmNCCalcSize     = 0x0083
	wmNCHitTest      = 0x0084
	wmNCRButtonDown  = 0x00A4
	wmNCRButtonUp    = 0x00A5
	wmTimer          = 0x0113
	wmLButtonDown    = 0x0201
	wmLButtonUp      = 0x0202
	wmRButtonUp      = 0x0205
	wmCaptureChanged = 0x0215

	wsPopup          = 0x80000000
	wsThickFrame     = 0x00040000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExLayered      = 0x00080000
	swShowNoActivate = 4
	spiGetWorkArea   = 0x0030
	swpNoZOrder      = 0x0004
	swpNoActivate    = 0x0010

	htNowhere     = 0
	htClient      = 1
	htCaption     = 2
	htLeft        = 10
	htRight       = 11
	htTop         = 12
	htTopLeft     = 13
	htTopRight    = 14
	htBottom      = 15
	htBottomLeft  = 16
	htBottomRight = 17
	idcArrow      = 32512

	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtNoPrefix   = 0x0800
	transparent  = 1
	antialiased  = 4
	blackness    = 0x00000042
	ulwAlpha     = 2
	acSrcAlpha   = 1

	mfChecked          = 0x0008
	mfPopup            = 0x0010
	tpmRightButton     = 0x0002
	tpmNoNotify        = 0x0080
	tpmReturnCmd       = 0x0100
	monitorDefaultNear = 2
)

type point struct {
	x, y int32
}

type rect struct {
	left, top, right, bottom int32
}

func (r rect) contains(p point) bool {
	return p.x >= r.left && p.x < r.right && p.y >= r.top && p.y < r.bottom
}

type wndClass struct {
	style                   uint32
	proc                    uintptr
	classExtra, windowExtra int32
	instance, icon, cursor  uintptr
	background              uintptr
	menu, name              *uint16
}

type message struct {
	window         uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	position       point
	private        uint32
}

type minMaxInfo struct {
	reserved, maxSize, maxPosition, minTrackSize, maxTrackSize point
}

type monitorInfo struct {
	size          uint32
	monitor, work rect
	flags         uint32
}

type bitmapInfo struct {
	headerSize               uint32
	width, height            int32
	planes, bitCount         uint16
	compression, size        uint32
	xResolution, yResolution int32
	colorsUsed, important    uint32
	color                    uint32
}

type blendFunction struct {
	operation, flags, constantAlpha, alphaFormat byte
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	getModuleHandle       = kernel32.NewProc("GetModuleHandleW")
	getDpiForSystem       = user32.NewProc("GetDpiForSystem")
	setProcessDPIAware    = user32.NewProc("SetProcessDPIAware")
	systemParametersInfo  = user32.NewProc("SystemParametersInfoW")
	loadCursor            = user32.NewProc("LoadCursorW")
	registerClass         = user32.NewProc("RegisterClassW")
	createWindow          = user32.NewProc("CreateWindowExW")
	showWindow            = user32.NewProc("ShowWindow")
	destroyWindow         = user32.NewProc("DestroyWindow")
	defWindowProc         = user32.NewProc("DefWindowProcW")
	getMessage            = user32.NewProc("GetMessageW")
	translateMessage      = user32.NewProc("TranslateMessage")
	dispatchMessage       = user32.NewProc("DispatchMessageW")
	postQuitMessage       = user32.NewProc("PostQuitMessage")
	setTimer              = user32.NewProc("SetTimer")
	killTimer             = user32.NewProc("KillTimer")
	drawText              = user32.NewProc("DrawTextW")
	screenToClient        = user32.NewProc("ScreenToClient")
	setCapture            = user32.NewProc("SetCapture")
	releaseCapture        = user32.NewProc("ReleaseCapture")
	messageBox            = user32.NewProc("MessageBoxW")
	getClientRect         = user32.NewProc("GetClientRect")
	getWindowRect         = user32.NewProc("GetWindowRect")
	getCursorPos          = user32.NewProc("GetCursorPos")
	setWindowPos          = user32.NewProc("SetWindowPos")
	updateLayeredWindow   = user32.NewProc("UpdateLayeredWindow")
	monitorFromWindow     = user32.NewProc("MonitorFromWindow")
	getMonitorInfo        = user32.NewProc("GetMonitorInfoW")
	createPopupMenu       = user32.NewProc("CreatePopupMenu")
	appendMenu            = user32.NewProc("AppendMenuW")
	trackPopupMenu        = user32.NewProc("TrackPopupMenuEx")
	destroyMenu           = user32.NewProc("DestroyMenu")
	setForegroundWindow   = user32.NewProc("SetForegroundWindow")

	createFont             = gdi32.NewProc("CreateFontW")
	selectObject           = gdi32.NewProc("SelectObject")
	deleteObject           = gdi32.NewProc("DeleteObject")
	createCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	createDIBSection       = gdi32.NewProc("CreateDIBSection")
	deleteDC               = gdi32.NewProc("DeleteDC")
	patBlt                 = gdi32.NewProc("PatBlt")
	gdiFlush               = gdi32.NewProc("GdiFlush")
	setBkMode              = gdi32.NewProc("SetBkMode")
	setTextColor           = gdi32.NewProc("SetTextColor")
	getTextExtent          = gdi32.NewProc("GetTextExtentPoint32W")
)
