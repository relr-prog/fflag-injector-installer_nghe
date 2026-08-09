package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/sys/windows"
)

// ===== CUSTOM THEME =====
type customTheme struct{}

func (customTheme) Color(c fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch c {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 0x17, G: 0x07, B: 0x22, A: 0xff}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 0xE6, G: 0xB2, B: 0x37, A: 0xff}
	default:
		return theme.DarkTheme().Color(c, v)
	}
}

func (customTheme) Font(s fyne.TextStyle) fyne.Resource {
	return theme.DarkTheme().Font(s)
}

func (customTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DarkTheme().Icon(n)
}

func (customTheme) Size(s fyne.ThemeSizeName) float32 {
	return theme.DarkTheme().Size(s)
}

// ===== SINGLE-INSTANCE CHECK =====
func isAlreadyRunning() bool {
	name, _ := windows.UTF16PtrFromString("Global\\FFlagInjectorMutex")
	mutex, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		// ERROR_ALREADY_EXISTS = 183
		if err == windows.ERROR_ALREADY_EXISTS {
			return true
		}
		return false
	}
	// Simpan handle biar gak di-garbage-collect
	_ = mutex
	return false
}

// ===== GLOBAL STATE =====
var pingFixed = false
var statsFile = "fflag_stats.json"
var stats = struct {
	InjectCount  int `json:"injectCount"`
	PresetCount  int `json:"presetCount"`
	PingFixCount int `json:"pingFixCount"`
	RestoreCount int `json:"restoreCount"`
}{}

var robloxVersion string
var pingValue string
var sysInfo string

// ===== HELPER FUNCTIONS =====

func loadStats() {
	data, err := ioutil.ReadFile(statsFile)
	if err == nil {
		json.Unmarshal(data, &stats)
	}
}

func saveStats() {
	data, _ := json.MarshalIndent(stats, "", "  ")
	ioutil.WriteFile(statsFile, data, 0644)
}

func getCurrentJSON(entry *widget.Entry) map[string]interface{} {
	text := entry.Text
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var data map[string]interface{}
	err := json.Unmarshal([]byte(text), &data)
	if err != nil {
		return nil
	}
	return data
}

func setJSON(entry *widget.Entry, data map[string]interface{}) {
	pretty, _ := json.MarshalIndent(data, "", "  ")
	entry.SetText(string(pretty))
}

func hasKey(data map[string]interface{}, key string) bool {
	if data == nil {
		return false
	}
	_, ok := data[key]
	return ok
}

func appendOutput(entry *widget.Entry, msg string) {
	current := entry.Text
	entry.SetText(current + msg + "\n")
}

func getRobloxFolder() string {
	local := os.Getenv("LOCALAPPDATA")
	if local != "" {
		path := filepath.Join(local, "Roblox")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func detectRobloxVersion() string {
	base := getRobloxFolder()
	if base == "" {
		return "Roblox not found"
	}
	versionsPath := filepath.Join(base, "Versions")
	files, err := ioutil.ReadDir(versionsPath)
	if err != nil {
		return "Error reading versions"
	}
	var latest string
	var latestTime time.Time
	for _, f := range files {
		if f.IsDir() {
			info, _ := os.Stat(filepath.Join(versionsPath, f.Name()))
			if info.ModTime().After(latestTime) {
				latestTime = info.ModTime()
				latest = f.Name()
			}
		}
	}
	if latest == "" {
		return "No version found"
	}
	return latest
}

func getSystemInfo() string {
	var info strings.Builder
	info.WriteString(fmt.Sprintf("OS: %s\n", runtime.GOOS))
	info.WriteString(fmt.Sprintf("Arch: %s\n", runtime.GOARCH))
	info.WriteString(fmt.Sprintf("CPU: %d cores\n", runtime.NumCPU()))
	return info.String()
}

func getRecommendedFFlags(info string) string {
	var rec strings.Builder
	if runtime.NumCPU() <= 4 {
		rec.WriteString("- Low Texture (save GPU)\n")
		rec.WriteString("- Disable PostFx\n")
		rec.WriteString("- FPS 60-75\n")
	} else {
		rec.WriteString("- FPS 75+\n")
		rec.WriteString("- Unlock FPS\n")
		rec.WriteString("- Low Texture optional\n")
	}
	return rec.String()
}

func pingMonitor(output *widget.Entry, status *widget.Label) {
	go func() {
		for {
			cmd := exec.Command("ping", "-n", "1", "google.com")
			out, err := cmd.CombinedOutput()
			if err == nil {
				parts := strings.Split(string(out), "\n")
				for _, line := range parts {
					if strings.Contains(line, "time=") {
						pingValue = line
						status.SetText("Ping: " + pingValue)
						break
					}
				}
			}
			time.Sleep(3 * time.Second)
		}
	}()
}

// ===== PRESETS =====

func presetFPS75(entry *widget.Entry, output *widget.Entry) {
	data := getCurrentJSON(entry)
	if data != nil && hasKey(data, "DFIntTaskSchedulerTargetFps") {
		if val, ok := data["DFIntTaskSchedulerTargetFps"]; ok && val == float64(75) {
			appendOutput(output, "[CHECK] FPS 75 already exists, skip!")
			return
		}
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	data["DFIntTaskSchedulerTargetFps"] = 75
	setJSON(entry, data)
	stats.PresetCount++
	saveStats()
	appendOutput(output, "[INFO] FPS 75 added")
}

func presetUnlockFPS(entry *widget.Entry, output *widget.Entry) {
	data := getCurrentJSON(entry)
	if data != nil && hasKey(data, "DFIntTaskSchedulerTargetFps") {
		if val, ok := data["DFIntTaskSchedulerTargetFps"]; ok && val == float64(999) {
			appendOutput(output, "[CHECK] Unlock FPS already exists, skip!")
			return
		}
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	data["DFIntTaskSchedulerTargetFps"] = 999
	setJSON(entry, data)
	stats.PresetCount++
	saveStats()
	appendOutput(output, "[INFO] Unlock FPS added")
}

func presetLowTexture(entry *widget.Entry, output *widget.Entry) {
	data := getCurrentJSON(entry)
	if data != nil {
		allExist := true
		keys := []string{"DFIntTaskSchedulerTargetFps", "FFlagDisablePostFx", "FIntRenderShadowIntensity", "FFlagDebugSkyGray", "FIntDebugTextureManagerSkipMips"}
		for _, k := range keys {
			if !hasKey(data, k) {
				allExist = false
				break
			}
		}
		if allExist {
			appendOutput(output, "[CHECK] Low Texture already exists, skip!")
			return
		}
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	data["DFIntTaskSchedulerTargetFps"] = 75
	data["FFlagDisablePostFx"] = true
	data["FIntRenderShadowIntensity"] = 0
	data["FFlagDebugSkyGray"] = true
	data["FIntDebugTextureManagerSkipMips"] = 8
	setJSON(entry, data)
	stats.PresetCount++
	saveStats()
	appendOutput(output, "[INFO] Low Texture added")
}

func clearEditor(entry *widget.Entry, output *widget.Entry) {
	if strings.TrimSpace(entry.Text) == "" {
		appendOutput(output, "[CHECK] Editor already empty, skip!")
		return
	}
	entry.SetText("")
	appendOutput(output, "[INFO] Editor cleared")
}

func fixPing(output *widget.Entry) {
	if pingFixed {
		appendOutput(output, "[CHECK] Ping already optimized, skip!")
		return
	}
	appendOutput(output, "[INFO] Running Fix Ping...")
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("python", "injector.py", "--pingfix")
	} else {
		cmd = exec.Command("python3", "injector.py", "--pingfix")
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		appendOutput(output, "[ERROR] Ping fix failed: "+err.Error())
		appendOutput(output, string(out))
	} else {
		pingFixed = true
		stats.PingFixCount++
		saveStats()
		appendOutput(output, "[SUCCESS] Ping fix applied!")
		appendOutput(output, string(out))
	}
}

func restoreDefault(output *widget.Entry) {
	robloxPath := getRobloxFolder()
	if robloxPath == "" {
		appendOutput(output, "[ERROR] Roblox folder not found")
		return
	}
	version := detectRobloxVersion()
	if version == "Roblox not found" || version == "Error reading versions" || version == "No version found" {
		appendOutput(output, "[ERROR] Roblox version not found")
		return
	}
	clientSettings := filepath.Join(robloxPath, "Versions", version, "ClientSettings")
	fflagFile := filepath.Join(clientSettings, "ClientAppSettings.json")
	if _, err := os.Stat(fflagFile); os.IsNotExist(err) {
		appendOutput(output, "[CHECK] No FFlag file to restore")
		return
	}
	err := os.Remove(fflagFile)
	if err != nil {
		appendOutput(output, "[ERROR] Failed to delete: "+err.Error())
	} else {
		stats.RestoreCount++
		saveStats()
		appendOutput(output, "[SUCCESS] Default restored (file deleted)")
	}
}

func savePreset(entry *widget.Entry, output *widget.Entry) {
	content := entry.Text
	if strings.TrimSpace(content) == "" {
		appendOutput(output, "[ERROR] Nothing to save")
		return
	}
	desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	filename := filepath.Join(desktop, "fflag_preset_"+time.Now().Format("20060102_150405")+".json")
	err := ioutil.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		appendOutput(output, "[ERROR] Save failed: "+err.Error())
	} else {
		appendOutput(output, "[SUCCESS] Saved to "+filename)
	}
}

func loadPreset(entry *widget.Entry, output *widget.Entry) {
	desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	files, _ := filepath.Glob(filepath.Join(desktop, "fflag_preset_*.json"))
	if len(files) == 0 {
		appendOutput(output, "[ERROR] No preset found on Desktop")
		return
	}
	latest := files[len(files)-1]
	data, err := ioutil.ReadFile(latest)
	if err != nil {
		appendOutput(output, "[ERROR] Load failed: "+err.Error())
		return
	}
	entry.SetText(string(data))
	appendOutput(output, "[SUCCESS] Loaded from "+latest)
}

func exportLog(output *widget.Entry) {
	content := output.Text
	if strings.TrimSpace(content) == "" {
		appendOutput(output, "[ERROR] No log to export")
		return
	}
	desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	filename := filepath.Join(desktop, "fflag_log_"+time.Now().Format("20060102_150405")+".txt")
	err := ioutil.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		appendOutput(output, "[ERROR] Export failed: "+err.Error())
	} else {
		appendOutput(output, "[SUCCESS] Log exported to "+filename)
	}
}

// ===== MAIN =====

func main() {
	// ===== SINGLE-INSTANCE: KALO UDAH JALAN, MATI =====
	if isAlreadyRunning() {
		return
	}

	loadStats()

	a := app.New()
	a.Settings().SetTheme(customTheme{})
	w := a.NewWindow("FFlag Injector")
	w.Resize(fyne.NewSize(1100, 700))
	w.CenterOnScreen()

	if iconRes, err := fyne.LoadResourceFromPath("fflag-logo.ico"); err == nil {
		w.SetIcon(iconRes)
	}

	// ===== WIDGETS =====
	jsonEntry := widget.NewMultiLineEntry()
	jsonEntry.SetText(`{
	"DFIntTaskSchedulerTargetFps": 75
}`)
	jsonEntry.Wrapping = fyne.TextWrapBreak

	outputEntry := widget.NewMultiLineEntry()
	outputEntry.SetText("[INFO] FFlag Injector ready\n")
	outputEntry.Wrapping = fyne.TextWrapBreak
	outputEntry.Disable()

	statusLabel := widget.NewLabel("Ready")
	versionLabel := widget.NewLabel("Roblox: " + detectRobloxVersion())
	statsLabel := widget.NewLabel(fmt.Sprintf("Inject: %d | Preset: %d | PingFix: %d | Restore: %d",
		stats.InjectCount, stats.PresetCount, stats.PingFixCount, stats.RestoreCount))

	// ===== SIDEBAR =====
	sidebarTitle := widget.NewLabelWithStyle("📁 FILES", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	presetFPS := widget.NewButton("🎯 FPS 75", func() {
		presetFPS75(jsonEntry, outputEntry)
		statsLabel.SetText(fmt.Sprintf("Inject: %d | Preset: %d | PingFix: %d | Restore: %d",
			stats.InjectCount, stats.PresetCount, stats.PingFixCount, stats.RestoreCount))
	})
	presetUnlock := widget.NewButton("🚀 Unlock FPS", func() {
		presetUnlockFPS(jsonEntry, outputEntry)
		statsLabel.SetText(fmt.Sprintf("Inject: %d | Preset: %d | PingFix: %d | Restore: %d",
			stats.InjectCount, stats.PresetCount, stats.PingFixCount, stats.RestoreCount))
	})
	presetLow := widget.NewButton("🥔 Low Texture", func() {
		presetLowTexture(jsonEntry, outputEntry)
		statsLabel.SetText(fmt.Sprintf("Inject: %d | Preset: %d | PingFix: %d | Restore: %d",
			stats.InjectCount, stats.PresetCount, stats.PingFixCount, stats.RestoreCount))
	})
	pingFixBtn := widget.NewButtonWithIcon("🔧 Fix Ping", theme.UploadIcon(), func() {
		fixPing(outputEntry)
		statsLabel.SetText(fmt.Sprintf("Inject: %d | Preset: %d | PingFix: %d | Restore: %d",
			stats.InjectCount, stats.PresetCount, stats.PingFixCount, stats.RestoreCount))
	})
	restoreBtn := widget.NewButtonWithIcon("🔄 Restore Default", theme.DeleteIcon(), func() {
		restoreDefault(outputEntry)
		statsLabel.SetText(fmt.Sprintf("Inject: %d | Preset: %d | PingFix: %d | Restore: %d",
			stats.InjectCount, stats.PresetCount, stats.PingFixCount, stats.RestoreCount))
	})
	savePresetBtn := widget.NewButtonWithIcon("💾 Save Preset", theme.DownloadIcon(), func() {
		savePreset(jsonEntry, outputEntry)
	})
	loadPresetBtn := widget.NewButtonWithIcon("📂 Load Preset", theme.UploadIcon(), func() {
		loadPreset(jsonEntry, outputEntry)
	})
	exportLogBtn := widget.NewButtonWithIcon("📤 Export Log", theme.DocumentIcon(), func() {
		exportLog(outputEntry)
	})

	sysInfoText := widget.NewMultiLineEntry()
	sysInfoText.SetText(getSystemInfo() + "\nRecommended FFlags:\n" + getRecommendedFFlags(""))
	sysInfoText.Wrapping = fyne.TextWrapBreak
	sysInfoText.Disable()
	sysInfoText.SetMinRowsVisible(6)

	sidebarContent := container.NewVBox(
		sidebarTitle,
		widget.NewSeparator(),
		presetFPS,
		presetUnlock,
		presetLow,
		widget.NewSeparator(),
		pingFixBtn,
		restoreBtn,
		savePresetBtn,
		loadPresetBtn,
		exportLogBtn,
		widget.NewSeparator(),
		widget.NewLabel("📊 SYSTEM INFO"),
		sysInfoText,
	)
	sidebarContainer := container.NewPadded(sidebarContent)

	// ===== TOOLBAR =====
	toolbar := container.NewHBox(
		widget.NewButton("▶ Execute", func() {}),
		widget.NewButton("🗑 Clear", func() {
			clearEditor(jsonEntry, outputEntry)
		}),
		widget.NewButton("📂 Open", func() {}),
		widget.NewButton("💾 Save", func() {}),
		layout.NewSpacer(),
		widget.NewButtonWithIcon("Inject", theme.UploadIcon(), func() {}),
	)

	// ===== LAYOUT =====
	editorArea := container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Editor", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			jsonEntry,
			toolbar,
		),
		container.NewVBox(
			widget.NewSeparator(),
			widget.NewLabelWithStyle("Output", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			outputEntry,
			versionLabel,
			statsLabel,
			statusLabel,
		),
		nil,
		nil,
	)

	split := container.NewHSplit(sidebarContainer, editorArea)
	split.SetOffset(0.25)

	w.SetContent(split)
	w.ShowAndRun()
}
