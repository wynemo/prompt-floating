//go:build windows

package main

import (
	"errors"
	"syscall"
	"time"

	"github.com/egoist/mygo"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procIsIconic    = user32.NewProc("IsIconic")
	procSetFg       = user32.NewProc("SetForegroundWindow")
	procForeground  = user32.NewProc("GetForegroundWindow")
	procShowWindow  = user32.NewProc("ShowWindow")
	procKeybdEvent  = user32.NewProc("keybd_event")
	procGetAncestor = user32.NewProc("GetAncestor")
)

// gaRoot 让 GetAncestor 取顶层窗口
const gaRoot = 2

const (
	vkControl = 0x11
	vkV       = 0x56
	vkReturn  = 0x0D
	keyup     = 0x02
	swRestore = 9
)

// topLevel 返回 hwnd 所属的顶层窗口，自身不是顶层窗口时向上找
func topLevel(hwnd uintptr) uintptr {
	if hwnd == 0 {
		return 0
	}
	if r, _, _ := procGetAncestor.Call(hwnd, gaRoot); r != 0 {
		return r
	}
	return hwnd
}

// lastForeground 是最近一个不是本程序的窗口，在它还是前台时记下。
//
// 点击本程序的窗口会把它变成前台，此时再去查 GetForegroundWindow 只会
// 拿到自己，所以真正的目标必须在失去焦点前就记住。
var lastForeground uintptr

// watchForeground 跟踪前台窗口的变化，把不是本程序的那些记进
// lastForeground。应当先于任何点击调用：本程序有焦点时它什么也不做。
func watchForeground(self uintptr) {
	self = topLevel(self)
	go func() {
		for {
			if fg, _, _ := procForeground.Call(); fg != 0 {
				if top := topLevel(fg); top != 0 && top != self {
					lastForeground = top
				}
			}
			time.Sleep(120 * time.Millisecond)
		}
	}()
}

// findAgentWindow 返回发送目标：最近一次不是本程序的前台窗口。
//
// self 是本程序自己的窗口，避免把提示词发回自己。
func findAgentWindow(self uintptr) (uintptr, error) {
	self = topLevel(self)
	if fg := lastForeground; fg != 0 && topLevel(fg) != self {
		return fg, nil
	}
	return 0, errors.New("还没有可用的目标窗口：先切到要发送过去的窗口再回来")
}

// pressPaste 激活目标窗口并粘贴
func pressPaste(hwnd uintptr) {
	// 面板窗口不抢焦点，前台窗口本来就是要粘贴的那个；只在确实不是它
	// 时才去抢一次焦点，避免多余的窗口切换闪烁
	if fg, _, _ := procForeground.Call(); topLevel(fg) != hwnd {
		procSetFg.Call(hwnd)
		time.Sleep(150 * time.Millisecond)
	}
	procKeybdEvent.Call(vkControl, 0, 0, 0)
	time.Sleep(30 * time.Millisecond)
	procKeybdEvent.Call(vkV, 0, 0, 0)
	time.Sleep(30 * time.Millisecond)
	procKeybdEvent.Call(vkV, 0, keyup, 0)
	procKeybdEvent.Call(vkControl, 0, keyup, 0)
}

// pressEnter 向前台窗口发送回车
func pressEnter() {
	procKeybdEvent.Call(vkReturn, 0, 0, 0)
	time.Sleep(30 * time.Millisecond)
	procKeybdEvent.Call(vkReturn, 0, keyup, 0)
}

// sendToAgent 把内容投递到目标窗口
func sendToAgent(content, mode string, self uintptr) error {
	hwnd, err := findAgentWindow(self)
	if err != nil {
		return err
	}

	// 目标最小化时先还原
	if r, _, _ := procIsIconic.Call(hwnd); r != 0 {
		procShowWindow.Call(hwnd, swRestore)
		time.Sleep(150 * time.Millisecond)
	}

	// 写入剪贴板 → 激活目标窗口 → 粘贴
	mygo.Clipboard.WriteText(content)
	pressPaste(hwnd)

	if mode == "send" {
		time.Sleep(100 * time.Millisecond)
		pressEnter()
	}
	return nil
}
