package main

import "kzzirgb/internal/kb"

// texts are the app's own strings, Chinese then English; the original
// driver's strings (tc_ IDs) come from its tables.
var texts = map[string][2]string{
	"app":          {"KZZI RGB 键盘", "KZZI RGB Keyboard"},
	"home":         {"设备", "Device"},
	"keys":         {"按键设置", "Keys"},
	"lighting":     {"灯光效果", "Lighting"},
	"custom":       {"自定义灯光", "Custom Lighting"},
	"realtime":     {"实时灯效", "Live Effects"},
	"music":        {"音乐律动", "Music"},
	"macros":       {"宏管理", "Macros"},
	"settings":     {"设置", "Settings"},
	"secDevice":    {"键盘", "Keyboard"},
	"secLight":     {"灯光", "Lights"},
	"secApp":       {"应用", "App"},
	"noDevice":     {"未检测到键盘", "No keyboard found"},
	"noDeviceHint": {"请用 USB 线或无线接收器连接 KZZI 键盘，连接后会自动识别。", "Connect a KZZI keyboard by cable or receiver; it is found as soon as it is plugged in."},
	"connected":    {"已连接", "Connected"},
	"disconnected": {"未连接", "Not connected"},
	"firmware":     {"固件版本", "Firmware"},
	"protocol":     {"协议", "Protocol"},
	"model":        {"型号", "Model"},
	"profiles":     {"配置方案", "Profiles"},
	"profileN":     {"配置 %d", "Profile %d"},
	"newProfile":   {"新建", "New"},
	"duplicate":    {"复制", "Duplicate"},
	"rename":       {"重命名", "Rename"},
	"delete":       {"删除", "Delete"},
	"import":       {"导入", "Import"},
	"export":       {"导出", "Export"},
	"use":          {"使用", "Use"},
	"inUse":        {"使用中", "In use"},
	"sync":         {"同步到键盘", "Write to keyboard"},
	"syncing":      {"正在同步数据…", "Writing to the keyboard…"},
	"synced":       {"已写入键盘", "Written to the keyboard"},
	"saved":        {"已保存", "Saved"},
	"restoreProf":  {"恢复默认", "Restore defaults"},
	"restoreAsk":   {"将此配置的按键、灯光和设置恢复为默认值？", "Restore this profile's keys, lights and settings to their defaults?"},
	"deleteAsk":    {"删除配置“%s”？", "Delete the profile “%s”?"},
	"cancel":       {"取消", "Cancel"},
	"ok":           {"确定", "OK"},
	"name":         {"名称", "Name"},
	"layer":        {"层", "Layer"},
	"clickKey":     {"点击键盘上的按键进行设置", "Click a key on the keyboard to set it"},
	"current":      {"当前功能", "Current function"},
	"default":      {"默认", "Default"},
	"transparent":  {"无（使用默认层）", "None (falls through)"},
	"keyFunc":      {"按键/组合键", "Key / combo"},
	"pressKey":     {"点击此处后按下按键或组合键", "Click here, then press a key or a combination"},
	"modifiers":    {"修饰键", "Modifiers"},
	"pickKey":      {"或从列表中选择按键", "Or pick a key"},
	"lightFn":      {"灯光功能", "Light functions"},
	"systemFn":     {"无线/系统", "Wireless & system"},
	"url":          {"网址", "URL"},
	"setURL":       {"设为打开网址", "Open this address"},
	"macroPlay":    {"播放方式", "Play"},
	"times":        {"次数", "Times"},
	"noMacros":     {"还没有宏，请先在“宏管理”中录制。", "No macros yet: record one in Macros first."},
	"assign":       {"设置", "Assign"},
	"disableKey":   {"禁用此键", "Disable this key"},
	"resetKey":     {"恢复默认", "Restore default"},
	"applyNow":     {"修改会立即写入键盘", "Changes are written to the keyboard at once"},
	"effect":       {"灯效", "Effect"},
	"brightness":   {"亮度", "Brightness"},
	"speed":        {"速度", "Speed"},
	"color":        {"颜色", "Colour"},
	"mix":          {"混色（彩虹）", "Rainbow"},
	"direction":    {"方向", "Direction"},
	"sleep":        {"休眠时间", "Sleep after"},
	"never":        {"不休眠", "Never"},
	"minutes":      {"%d 分钟", "%d min"},
	"editCustom":   {"编辑自定义灯光", "Edit custom colours"},
	"noSetting":    {"此灯效没有可调参数", "This effect has no settings"},
	"preview":      {"预览", "Preview"},
	"selectKeys":   {"点击或拖动选择按键", "Click or drag to choose keys"},
	"selected":     {"已选 %d 个键", "%d keys chosen"},
	"fill":         {"填充所选", "Fill chosen"},
	"clearSel":     {"取消选择", "Clear choice"},
	"allOff":       {"全部关闭", "All off"},
	"game":         {"游戏组 %d", "Game set %d"},
	"letters":      {"字母", "Letters"},
	"numbers":      {"数字", "Numbers"},
	"fkeys":        {"功能键", "F keys"},
	"arrows":       {"方向键", "Arrows"},
	"numpad":       {"小键盘", "Numpad"},
	"modKeys":      {"修饰键", "Modifiers"},
	"saveToKb":     {"保存到键盘", "Save to keyboard"},
	"customHint":   {"保存后键盘切换到“自定义模式”灯效，键盘离线也会保留。", "Saving switches the keyboard to its custom effect; it keeps it without the app."},
	"rtHint":       {"实时灯效由本程序实时驱动，关闭程序后停止。", "Live effects are drawn by this app and stop when it closes."},
	"start":        {"开始", "Start"},
	"stop":         {"停止", "Stop"},
	"running":      {"运行中", "Running"},
	"layers":       {"图层", "Layers"},
	"addLayer":     {"添加图层", "Add layer"},
	"keysAll":      {"全部按键", "All keys"},
	"useSelected":  {"使用所选按键", "Use chosen keys"},
	"mode":         {"模式", "Mode"},
	"gain":         {"增益", "Gain"},
	"spectrum":     {"频谱", "Spectrum"},
	"musicErr":     {"无法采集系统声音：%v", "Cannot listen to the system sound: %v"},
	"macroList":    {"宏列表", "Macros"},
	"events":       {"事件", "Events"},
	"record":       {"录制", "Record"},
	"stopRecord":   {"停止录制", "Stop"},
	"recordHere":   {"录制中：在此区域内按键或点击鼠标", "Recording: press keys or click inside this area"},
	"recordDelay":  {"记录实际延时", "Record real delays"},
	"fixedDelay":   {"固定延时", "Fixed delay"},
	"down":         {"按下", "Down"},
	"up":           {"松开", "Up"},
	"delay":        {"延时", "Delay"},
	"ms":           {"毫秒", "ms"},
	"insertKey":    {"插入按键", "Insert key"},
	"insertMouse":  {"插入鼠标", "Insert mouse"},
	"insertDelay":  {"插入延时", "Insert delay"},
	"emptyMacro":   {"选择或新建一个宏", "Choose or make a macro"},
	"macroName":    {"宏 %d", "Macro %d"},
	"lang":         {"语言", "Language"},
	"autostart":    {"开机自启动", "Open at login"},
	"toTray":       {"关闭窗口时最小化到托盘", "Keep running in the tray when closed"},
	"theme":        {"外观", "Appearance"},
	"themeSystem":  {"跟随系统", "System"},
	"themeDark":    {"深色", "Dark"},
	"themeLight":   {"浅色", "Light"},
	"kbSettings":   {"键盘设置", "Keyboard"},
	"debounce":     {"按键去抖", "Debounce"},
	"tap":          {"启用 Tap 层", "Enable the Tap layer"},
	"tapTime":      {"Tap 判定时间", "Tap time"},
	"maintenance":  {"维护", "Maintenance"},
	"checkUpdate":  {"检查更新", "Check for updates"},
	"checking":     {"正在检查…", "Checking…"},
	"fwLatest":     {"固件已是最新版本（%s）", "The firmware is up to date (%s)"},
	"fwNew":        {"有新固件 %s（当前 %s）", "Firmware %s is available (now %s)"},
	"fwNone":       {"官方没有提供此型号的固件更新", "No firmware update is published for this model"},
	"download":     {"下载并运行升级程序", "Download and run the updater"},
	"drvVersion":   {"官方驱动版本 %s", "Official driver version %s"},
	"factory":      {"恢复出厂设置", "Factory reset"},
	"touchpad":     {"打开触摸板网页", "Open the touchpad page"},
	"about":        {"关于", "About"},
	"aboutText":    {"使用 Go 与 MyGo 原生界面重写，支持 Windows、macOS 与 Linux。", "Rewritten in Go with MyGo's native UI, for Windows, macOS and Linux."},
	"show":         {"显示主窗口", "Show window"},
	"quit":         {"退出", "Quit"},
	"error":        {"出错：%v", "Error: %v"},
	"notSupported": {"此键盘不支持该功能", "This keyboard does not support this"},
	"knob":         {"旋钮", "Knob"},
	"layerTap":     {"Tap 层：短按时发送，长按为默认层功能。", "Tap layer: sent on a short press; a long press sends the default layer."},
	"legacy":       {"经典协议", "Classic"},
	"g5":           {"新版协议", "Current"},
	"wireless":     {"无线", "Wireless"},
	"wired":        {"有线", "Wired"},
	"keyName":      {"按键", "Key"},
	"function":     {"功能", "Function"},
	"customColors": {"按键颜色", "Key colours"},
	"playOnce":     {"播放", "Play"},
	"stopped":      {"已停止", "Stopped"},
	"musicOn":      {"开启音乐律动", "Music lights"},
	"autoGain":     {"自动计算增益", "Automatic gain"},
	"single":       {"单色", "Single colour"},
	"newEffect":    {"新实时灯效", "New live effect"},
	"effectName":   {"实时灯效 %d", "Live effect %d"},
	"choose":       {"选择", "Choose"},
	"noEffect":     {"还没有实时灯效，点击“新实时灯效”创建一个。", "No live effects yet: make one with New live effect."},
	"paint":        {"涂色", "Paint"},
	"deviceBusy":   {"设置出错，设备忙或有无线干扰，请稍后重试", "The keyboard did not answer; try again in a moment"},
}

// t gives the string of an ID in the app's language: its own strings first,
// then the original driver's tables. The views showing it are made anew as
// the language changes.
func (a *App) t(id string) string {
	lang := a.lang.Peek()
	if v, ok := texts[id]; ok {
		if lang == "en" {
			return v[1]
		}
		return v[0]
	}
	if s := a.tables(lang)[id]; s != "" {
		return s
	}
	return id
}

// pt is t without tracking the language, for handlers.
func (a *App) pt(id string) string {
	lang := a.lang.Peek()
	if v, ok := texts[id]; ok {
		if lang == "en" {
			return v[1]
		}
		return v[0]
	}
	if s := a.tables(lang)[id]; s != "" {
		return s
	}
	return id
}

func (a *App) tables(lang string) map[string]string {
	if a.strs == nil {
		a.strs = map[string]map[string]string{}
	}
	if m, ok := a.strs[lang]; ok {
		return m
	}
	m := kb.Strings(lang)
	a.strs[lang] = m
	return m
}
