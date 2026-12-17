package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var store = newStore()
var win *mygo.Window

// App 界面状态
type App struct {
	prompts []Prompt
	// open 控制新增/编辑对话框
	open bool
	// editing 是被编辑条目的 ID，"" 表示新增
	editing string
	// settingsOpen 控制设置对话框
	settingsOpen bool
	name         string
	icon         string
	content      string
	status       string
	// 设置项：mode 是 Segmented 的下标，0 = 仅填入，1 = 直接发送
	paste    int
	delay    string
	mode     int
	settings string
}

func main() {
	st := store.LoadSettings()
	a := &App{
		prompts: store.LoadPrompts(),
		paste:   pasteIndex(st.Paste),
		delay:   strconv.Itoa(st.EnterDelayMs),
		mode:    modeIndex(st.Mode),
	}
	mygo.App.WhenReady(func() {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "提示词",
			Width:     420,
			Height:    480,
			MinWidth:  340,
			MinHeight: 320,
			// 始终置顶。不用 Panel：那会去掉系统标题栏的关闭按钮
			AlwaysOnTop: true,
			Content:     ui.View(a.view),
		})
		registerGlobalShortcut()
		// 点击本窗口会夺走前台，所以要在此之前就记下别的窗口
		watchForeground(win.NativeHandle())
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (a *App) view(c *ui.Context) {
	ui.Column(c).Children(func() {
		ui.Row(c).Children(func() {
			ui.Text(c, "提示词").FontSize(15).Bold()
			ui.Row(c).Grow(1)
			if ui.Button(c, "添加").Clicked() {
				a.addNew()
			}
			if ui.Button(c, "设置").Clicked() {
				a.openSettings()
			}
			if ui.Button(c, "关闭").Clicked() {
				mygo.App.Quit()
			}
		}).Padding(8).Gap(6)

		ui.Column(c).Children(func() {
			for _, p := range a.prompts {
				ui.Row(c).Children(func() {
					label := p.Name
					if p.Icon != "" {
						label = p.Icon + " " + p.Name
					}
					if ui.Button(c, label).Clicked() {
						a.send(c, p)
					}
					ui.Row(c).Grow(1)
					if ui.Button(c, "改").Clicked() {
						a.edit(p)
					}
					if ui.Button(c, "复制").Clicked() {
						a.duplicate(p)
					}
					if ui.Button(c, "删").Clicked() {
						a.del(p.ID)
					}
				}).Padding(4).Gap(4)
			}
		}).Gap(4)

		ui.Row(c).Children(func() {
			ui.Text(c, a.status).FontSize(12)
		}).Padding(6)
	}).Padding(12).Gap(8)

	// 新增 / 编辑
	ui.Modal(c, &a.open, func() {
		ui.Column(c).Children(func() {
			title := "新增提示词"
			if a.editing != "" {
				title = "编辑提示词"
			}
			ui.Text(c, title).Bold()
			ui.TextInput(c, &a.icon).Placeholder("图标（可选，贴一个 emoji）")
			ui.TextInput(c, &a.name).Placeholder("名称")
			ui.TextArea(c, &a.content).Placeholder("完整内容").Lines(3, 6)
			ui.Row(c).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.open = false
				}
				if ui.Button(c, "保存").Clicked() {
					a.save()
				}
			}).Gap(8)
		}).Padding(12).Gap(8)
	})

	// 设置
	ui.Modal(c, &a.settingsOpen, func() {
		ui.Column(c).Children(func() {
			ui.Text(c, "设置").Bold()
			ui.Text(c, "发送方式").FontSize(12)
			ui.Segmented(c, &a.mode, "仅填入输入框", "直接发送").FillEqually()
			ui.Text(c, "粘贴快捷键").FontSize(12)
			ui.Segmented(c, &a.paste, "Shift+Insert", "Ctrl+V").FillEqually()
			ui.Text(c, fmt.Sprintf("直接发送时的回车延迟（毫秒，默认 %d）", defaultEnterDelayMs)).FontSize(12)
			ui.TextInput(c, &a.delay).Placeholder("0 表示不等待")
			ui.Text(c, a.settings).FontSize(12)
			ui.Row(c).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.settingsOpen = false
				}
				if ui.Button(c, "保存").Clicked() {
					a.saveSettings()
				}
			}).Gap(8)
		}).Padding(12).Gap(8)
	})
}

func (a *App) addNew() {
	a.editing = ""
	a.name = ""
	a.icon = ""
	a.content = ""
	a.open = true
}

func (a *App) edit(p Prompt) {
	a.editing = p.ID
	a.name = p.Name
	a.icon = p.Icon
	a.content = p.Content
	a.open = true
}

func (a *App) duplicate(p Prompt) {
	ps := append(slices.Clone(a.prompts), Prompt{
		ID:      newID(),
		Name:    p.Name + " 副本",
		Icon:    p.Icon,
		Content: p.Content,
	})
	a.prompts = ps
	_ = store.SavePrompts(ps)
	a.status = "已复制 " + p.Name
}

func (a *App) openSettings() {
	st := store.LoadSettings()
	a.delay = strconv.Itoa(st.EnterDelayMs)
	a.mode = modeIndex(st.Mode)
	a.paste = pasteIndex(st.Paste)
	a.settings = ""
	a.settingsOpen = true
}

func (a *App) saveSettings() {
	delay, err := strconv.Atoi(strings.TrimSpace(a.delay))
	if err != nil || delay < 0 || delay > maxEnterDelayMs {
		a.settings = fmt.Sprintf("请输入 0 到 %d 之间的整数", maxEnterDelayMs)
		return
	}
	st := Settings{
		EnterDelayMs: delay,
		Paste:        pasteOptions[a.paste],
		Mode:         modeValue(a.mode),
	}
	if err := store.SaveSettings(st); err != nil {
		a.settings = "保存失败：" + err.Error()
		return
	}
	a.settingsOpen = false
	a.status = "✓ 设置已保存"
}

func (a *App) send(ctx *ui.Context, p Prompt) {

	st := store.LoadSettings()
	var self uintptr
	if win != nil {
		self = win.NativeHandle()
	}
	method, err := sendToAgent(p.Content, st, self)
	if err != nil {
		a.status = "✗ " + err.Error()
		ctx.Toast("发送失败：" + err.Error())
		return
	}
	action := "仅填入"
	if st.Mode == "send" {
		action = "含回车"
	}
	a.status = method + " · " + action + " · " + p.Name
}

func (a *App) del(id string) {
	ps := a.prompts
	for i, p := range ps {
		if p.ID == id {
			a.prompts = append(slices.Clone(ps[:i]), ps[i+1:]...)
			_ = store.SavePrompts(a.prompts)
			return
		}
	}
}

func (a *App) save() {
	name := strings.TrimSpace(a.name)
	content := strings.TrimSpace(a.content)
	if name == "" || content == "" {
		return
	}
	icon := strings.TrimSpace(a.icon)
	ps := slices.Clone(a.prompts)
	if id := a.editing; id != "" {
		for i, p := range ps {
			if p.ID == id {
				ps[i] = Prompt{ID: id, Name: name, Icon: icon, Content: content}
				break
			}
		}
	} else {
		ps = append(ps, Prompt{ID: newID(), Name: name, Icon: icon, Content: content})
	}
	a.prompts = ps
	_ = store.SavePrompts(ps)
	a.open = false
	a.editing = ""
	a.name = ""
	a.icon = ""
	a.content = ""
}

func modeIndex(mode string) int {
	if mode == "send" {
		return 1
	}
	return 0
}

func modeValue(i int) string {
	if i == 1 {
		return "send"
	}
	return "fill"
}

func newID() string {
	return fmt.Sprintf("p%d", time.Now().UnixNano())
}

var pasteOptions = [...]string{"shift-insert", "ctrl-v"}

func pasteIndex(value string) int {
	for i, v := range pasteOptions {
		if v == value {
			return i
		}
	}
	return 0
}
