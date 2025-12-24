package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	dialog_default "github.com/sqweek/dialog"
)

type ExcelApp struct {
	app    fyne.App
	window fyne.Window

	textOutput   *widget.Label // 使用 Label 显示大文本
	selectedFile string
}

func NewExcelApp(a fyne.App) *ExcelApp {
	return &ExcelApp{
		app: a,
	}
}

/* ---------------- 文件 & JSON ---------------- */

func (app *ExcelApp) OpenFile() {
	exeDir, err := filepath.Abs(".")
	if err != nil {
		exeDir = "."
	}
	excelDir := filepath.Join(exeDir, "excel")

	filePath, err := dialog_default.File().
		Title("选择 Excel 文件").
		Filter("Excel 文件", "xlsx", "xls").
		SetStartDir(excelDir).
		Load()

	if err != nil {
		if err.Error() != "Cancelled" {
			dialog.ShowError(err, app.window)
		}
		return
	}

	app.selectedFile = filePath
	app.UpdateOutputText("已选中文件: " + app.selectedFile)
}

func (e *ExcelApp) GenerateJSON() {
	if e.selectedFile == "" {
		dialog.ShowInformation("提示", "请先选择 Excel 文件", e.window)
		return
	}

	jsonStr, err := ProcessExcelToJSON(e.selectedFile, "./json")
	if err != nil {
		dialog.ShowError(err, e.window)
		return
	}

	e.UpdateOutputText(jsonStr)
}

func (e *ExcelApp) DecodeJSON() {
	txt := e.GetOutputText()
	if txt == "" {
		dialog.ShowInformation("提示", "文本内容为空", e.window)
		return
	}

	var v interface{}
	if err := json.Unmarshal([]byte(txt), &v); err != nil {
		dialog.ShowError(fmt.Errorf("JSON 格式错误: %v", err), e.window)
		return
	}

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(v); err != nil {
		dialog.ShowError(fmt.Errorf("JSON 编码失败: %v", err), e.window)
		return
	}

	e.UpdateOutputText(strings.TrimSpace(buf.String()))
}

func (e *ExcelApp) CopyOutput() {
	txt := e.GetOutputText()
	if txt == "" {
		return
	}
	e.app.Clipboard().SetContent(txt)
}

/* ---------------- 文本显示 ---------------- */

func (e *ExcelApp) UpdateOutputText(txt string) {
	e.textOutput.SetText(txt)
}

func (e *ExcelApp) GetOutputText() string {
	return e.textOutput.Text
}

/* ---------------- UI ---------------- */

func (e *ExcelApp) SetupUI() {
	e.window = e.app.NewWindow("Excel 转 JSON 工具")
	e.window.Resize(fyne.NewSize(900, 600))

	// 顶部操作按钮
	btnOpen := widget.NewButton("选择文件", e.OpenFile)
	btnGen := widget.NewButton("生成 JSON", e.GenerateJSON)
	// btnFmt := widget.NewButton("解码 JSON", e.DecodeJSON)
	top := container.NewHBox(
		layout.NewSpacer(),
		btnOpen,
		btnGen,
		// btnFmt,
		layout.NewSpacer(),
	)

	// 文本显示区
	e.textOutput = widget.NewLabel("")
	e.textOutput.Wrapping = fyne.TextWrapBreak // 自动换行
	scroll := container.NewScroll(e.textOutput)

	// 底部复制按钮
	btnCopy := widget.NewButton("复制", e.CopyOutput)

	// 使用 VBox + layout.NewSpacer() 让文本区域占满中间空间
	content := container.NewBorder(
		top,     // 上方
		btnCopy, // 下方
		nil,     // 左侧
		nil,     // 右侧
		scroll,  // 中间占满
	)

	e.window.SetContent(content)
}

func main() {
	a := app.New()
	excelApp := NewExcelApp(a)
	excelApp.SetupUI()
	excelApp.window.ShowAndRun()
}
