package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var store = newStore()
var win *mygo.Window

// App 界面状态
type App struct {
	prompts *ui.Signal[[]Prompt]
	// open 控制新增/编辑对话框
	open *ui.Signal[bool]
	// editing 是被编辑条目的 ID，"" 表示新增
	editing *ui.Signal[string]
	// settingsOpen 控制设置对话框
	settingsOpen *ui.Signal[bool]
	name         *ui.Signal[string]
	icon         *ui.Signal[string]
	content      *ui.Signal[string]
	status       *ui.Signal[string]
	// 设置项：mode 是 Segmented 的下标，0 = 仅填入，1 = 直接发送
	paste    *ui.Signal[int]
	delay    *ui.Signal[string]
	mode     *ui.Signal[int]
	settings *ui.Signal[string]
}

func main() {
	st := store.LoadSettings()
	a := &App{
		prompts:      ui.NewSignalFunc(store.LoadPrompts(), slices.Equal[[]Prompt]),
		open:         ui.NewSignal(false),
		editing:      ui.NewSignal(""),
		settingsOpen: ui.NewSignal(false),
		name:         ui.NewSignal(""),
		icon:         ui.NewSignal(""),
		content:      ui.NewSignal(""),
		status:       ui.NewSignal(""),
		paste:        ui.NewSignal(pasteIndex(st.Paste)),
		delay:        ui.NewSignal(strconv.Itoa(st.EnterDelayMs)),
		mode:         ui.NewSignal(modeIndex(st.Mode)),
		settings:     ui.NewSignal(""),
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

func (a *App) view() {
	ui.Column().Children(func() {
		ui.Row().Children(func() {
			ui.Text("提示词").Style(s.FontSize(15), s.FontWeight(s.Bold))
			ui.Row().Style(s.Grow(1))
			ui.Button("添加").OnClick(a.addNew)
			ui.Button("设置").OnClick(a.openSettings)
			ui.Button("关闭").OnClick(func() { mygo.App.Quit() })
		}).Style(s.Padding(8), s.Gap(6))

		ui.Column().Children(func() {
			ui.For(a.prompts, func(p Prompt) string { return p.ID }, func(p Prompt) {
				ui.Row().Children(func() {
					label := p.Name
					if p.Icon != "" {
						label = p.Icon + " " + p.Name
					}
					ui.Button(label).OnClick(func() { a.send(p) })
					ui.Row().Style(s.Grow(1))
					ui.Button("改").OnClick(func() { a.edit(p) })
					ui.Button("复制").OnClick(func() { a.duplicate(p) })
					ui.Button("删").OnClick(func() { a.del(p.ID) })
				}).Style(s.Padding(4), s.Gap(4))
			})
		}).Style(s.Gap(4))

		ui.Row().Children(func() {
			ui.Text(a.status).Style(s.FontSize(12))
		}).Style(s.Padding(6))
	}).Style(s.Padding(12), s.Gap(8))

	// 新增 / 编辑
	ui.Dialog(a.open, func(panel ui.Element) {
		ui.Column().Children(func() {
			title := "新增提示词"
			if a.editing.Get() != "" {
				title = "编辑提示词"
			}
			ui.Text(title).Style(s.FontWeight(s.Bold))
			ui.TextInput(a.icon).Placeholder("图标（可选，贴一个 emoji）")
			ui.TextInput(a.name).Placeholder("名称")
			ui.TextArea(a.content).Placeholder("完整内容").Lines(3, 6)
			ui.Row().Children(func() {
				ui.Button("取消").OnClick(func() { a.open.Set(false) })
				ui.Button("保存").OnClick(a.save)
			}).Style(s.Gap(8))
		}).Style(s.Padding(12), s.Gap(8))
	})

	// 设置
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		ui.Column().Children(func() {
			ui.Text("设置").Style(s.FontWeight(s.Bold))
			ui.Text("发送方式").Style(s.FontSize(12))
			ui.Segmented(a.mode, "仅填入输入框", "直接发送").FillEqually()
			ui.Text("粘贴快捷键").Style(s.FontSize(12))
			ui.Segmented(a.paste, "Shift+Insert", "Ctrl+V").FillEqually()
			ui.Text(fmt.Sprintf("直接发送时的回车延迟（毫秒，默认 %d）", defaultEnterDelayMs)).Style(s.FontSize(12))
			ui.TextInput(a.delay).Placeholder("0 表示不等待")
			ui.Text(a.settings).Style(s.FontSize(12))
			ui.Row().Children(func() {
				ui.Button("取消").OnClick(func() { a.settingsOpen.Set(false) })
				ui.Button("保存").OnClick(a.saveSettings)
			}).Style(s.Gap(8))
		}).Style(s.Padding(12), s.Gap(8))
	})
}

func (a *App) addNew() {
	a.editing.Set("")
	a.name.Set("")
	a.icon.Set("")
	a.content.Set("")
	a.open.Set(true)
}

func (a *App) edit(p Prompt) {
	a.editing.Set(p.ID)
	a.name.Set(p.Name)
	a.icon.Set(p.Icon)
	a.content.Set(p.Content)
	a.open.Set(true)
}

func (a *App) duplicate(p Prompt) {
	ps := append(slices.Clone(a.prompts.Get()), Prompt{
		ID:      newID(),
		Name:    p.Name + " 副本",
		Icon:    p.Icon,
		Content: p.Content,
	})
	a.prompts.Set(ps)
	_ = store.SavePrompts(ps)
	a.status.Set("已复制 " + p.Name)
}

func (a *App) openSettings() {
	st := store.LoadSettings()
	a.delay.Set(strconv.Itoa(st.EnterDelayMs))
	a.mode.Set(modeIndex(st.Mode))
	a.paste.Set(pasteIndex(st.Paste))
	a.settings.Set("")
	a.settingsOpen.Set(true)
}

func (a *App) saveSettings() {
	delay, err := strconv.Atoi(strings.TrimSpace(a.delay.Get()))
	if err != nil || delay < 0 || delay > maxEnterDelayMs {
		a.settings.Set(fmt.Sprintf("请输入 0 到 %d 之间的整数", maxEnterDelayMs))
		return
	}
	st := Settings{
		EnterDelayMs: delay,
		Paste:        pasteOptions[a.paste.Get()],
		Mode:         modeValue(a.mode.Get()),
	}
	if err := store.SaveSettings(st); err != nil {
		a.settings.Set("保存失败：" + err.Error())
		return
	}
	a.settingsOpen.Set(false)
	a.status.Set("✓ 设置已保存")
}

func (a *App) send(p Prompt) {
	ctx := ui.Current()
	st := store.LoadSettings()
	var self uintptr
	if win != nil {
		self = win.NativeHandle()
	}
	method, err := sendToAgent(p.Content, st, self)
	if err != nil {
		a.status.Set("✗ " + err.Error())
		ctx.Toast("发送失败：" + err.Error())
		return
	}
	action := "仅填入"
	if st.Mode == "send" {
		action = "含回车"
	}
	a.status.Set(method + " · " + action + " · " + p.Name)
}

func (a *App) del(id string) {
	ps := a.prompts.Get()
	for i, p := range ps {
		if p.ID == id {
			a.prompts.Set(append(slices.Clone(ps[:i]), ps[i+1:]...))
			_ = store.SavePrompts(a.prompts.Get())
			return
		}
	}
}

func (a *App) save() {
	name := strings.TrimSpace(a.name.Get())
	content := strings.TrimSpace(a.content.Get())
	if name == "" || content == "" {
		return
	}
	icon := strings.TrimSpace(a.icon.Get())
	ps := slices.Clone(a.prompts.Get())
	if id := a.editing.Get(); id != "" {
		for i, p := range ps {
			if p.ID == id {
				ps[i] = Prompt{ID: id, Name: name, Icon: icon, Content: content}
				break
			}
		}
	} else {
		ps = append(ps, Prompt{ID: newID(), Name: name, Icon: icon, Content: content})
	}
	a.prompts.Set(ps)
	_ = store.SavePrompts(ps)
	a.open.Set(false)
	a.editing.Set("")
	a.name.Set("")
	a.icon.Set("")
	a.content.Set("")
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
