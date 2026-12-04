package gui

import (
	_ "embed"
	"image/color"
	"math"
	"runtime"

	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/AllenDang/giu"
)

// Palette copied from the Equilotl GUI so the window reads the same.
var (
	ThemeBgDim         = color.RGBA{0x0a, 0x0a, 0x0a, 0xff}
	ThemeBg0           = color.RGBA{0x12, 0x12, 0x12, 0xff}
	ThemeBg1           = color.RGBA{0x0a, 0x0a, 0x0a, 0xff}
	ThemeBgCurrentWord = color.RGBA{0x17, 0x17, 0x17, 0xff}
	ThemeBg3           = color.RGBA{0x26, 0x26, 0x26, 0xff}
	ThemeBg5           = color.RGBA{0x40, 0x40, 0x40, 0xff}

	ThemeBgVisualYellow = color.RGBA{0x1b, 0x11, 0x08, 0xff}
	ThemeBgVisualGreen  = color.RGBA{0x08, 0x15, 0x0d, 0xff}
	ThemeBgVisualBlue   = color.RGBA{0x0e, 0x12, 0x21, 0xff}
	ThemeBgVisualRed    = color.RGBA{0x1c, 0x09, 0x0a, 0xff}

	ThemeFg0       = color.RGBA{0xe5, 0xe5, 0xe5, 0xff}
	ThemeFg1       = color.RGBA{0xff, 0xff, 0xff, 0xff}
	ThemeFg0Muted  = color.RGBA{0xe5, 0xe5, 0xe5, 0x55}
	ThemeFg0Muted2 = color.RGBA{0xe5, 0xe5, 0xe5, 0x20}
	ThemeGrey0     = color.RGBA{0x73, 0x73, 0x73, 0xff}
	ThemeGrey1     = color.RGBA{0xa1, 0xa1, 0xa1, 0xff}
	ThemeGrey2     = color.RGBA{0xd4, 0xd4, 0xd4, 0xff}

	ThemeAccentPurple = color.RGBA{0xff, 0xff, 0xff, 0xff}
	ThemeAccentRed    = color.RGBA{0xff, 0x65, 0x68, 0xff}
	ThemeAccentOrange = color.RGBA{0xff, 0xb9, 0x6d, 0xff}
	ThemeAccentYellow = color.RGBA{0xff, 0xf0, 0x85, 0xff}
	ThemeAccentGreen  = color.RGBA{0x7b, 0xf1, 0xa8, 0xff}
	ThemeAccentAqua   = color.RGBA{0x7b, 0xf1, 0xa8, 0xff}
	ThemeAccentBlue   = color.RGBA{0x90, 0xc5, 0xff, 0xff}

	ThemeModalDimBg = color.RGBA{0x00, 0x00, 0x00, 0xc0}
	ThemeSelection  = color.RGBA{0x21, 0x6b, 0xff, 0x4d}
)

//go:embed assets/fonts/Inter-Regular.ttf
var interRegularBytes []byte

//go:embed assets/fonts/Inter-SemiBold.ttf
var interSemiBoldBytes []byte

var (
	interRegular  *giu.FontInfo
	interSemiBold *giu.FontInfo
)

func snap(v float32) float32 { return float32(math.Round(float64(v))) }

func dim(v float32) float32 { return snap(v) }

func initFonts() {
	atlas := giu.Context.FontAtlas
	atlas.SetDefaultFontFromBytes(interRegularBytes)
	atlas.SetDefaultFontSize(20)
	interRegular = atlas.AddFontFromBytes("Inter-Regular", interRegularBytes)
	interSemiBold = atlas.AddFontFromBytes("Inter-SemiBold", interSemiBoldBytes)
}

type textFont struct {
	face *giu.FontInfo
	size float32
}

func (f textFont) style() *giu.StyleSetter {
	return giu.Style().SetFont(f.face).SetFontSize(dim(f.size))
}

func fontRegular(size float32) textFont  { return textFont{interRegular, size} }
func fontSemiBold(size float32) textFont { return textFont{interSemiBold, size} }

func blendColor(c, bg color.RGBA, t float32) color.RGBA {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	inv := 1 - t
	return color.RGBA{
		R: uint8(float32(c.R)*t + float32(bg.R)*inv),
		G: uint8(float32(c.G)*t + float32(bg.G)*inv),
		B: uint8(float32(c.B)*t + float32(bg.B)*inv),
		A: 0xff,
	}
}

func withAlpha(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

func accentHover(c color.RGBA) color.RGBA  { return blendColor(c, ThemeBg1, 0.82) }
func accentActive(c color.RGBA) color.RGBA { return blendColor(c, ThemeBg0, 0.70) }

func applyTheme(w *giu.MasterWindow) {
	if runtime.GOOS != "windows" {
		style := imgui.NewStyle()
		imgui.CurrentContext().SetStyle(*style)
		style.Destroy()
	}
	w.SetBgColor(ThemeBg1)

	style := giu.Style()
	set := style.SetColor

	set(giu.StyleColorText, ThemeFg0)
	set(giu.StyleColorTextDisabled, ThemeGrey0)
	set(giu.StyleColorTextSelectedBg, ThemeSelection)
	set(giu.StyleColorWindowBg, ThemeBg1)
	set(giu.StyleColorChildBg, ThemeBgCurrentWord)
	set(giu.StyleColorPopupBg, ThemeBg0)
	set(giu.StyleColorMenuBarBg, ThemeBg0)
	set(giu.StyleColorBorder, ThemeFg0Muted2)
	set(giu.StyleColorBorderShadow, color.RGBA{0, 0, 0, 0})
	set(giu.StyleColorSeparator, ThemeFg0Muted2)
	set(giu.StyleColorSeparatorHovered, ThemeAccentPurple)
	set(giu.StyleColorSeparatorActive, ThemeAccentPurple)
	set(giu.StyleColorFrameBg, ThemeBg3)
	set(giu.StyleColorFrameBgHovered, ThemeBg5)
	set(giu.StyleColorFrameBgActive, ThemeBgCurrentWord)
	set(giu.StyleColorTitleBg, ThemeBg0)
	set(giu.StyleColorTitleBgActive, ThemeBg0)
	set(giu.StyleColorTitleBgCollapsed, ThemeBgDim)
	set(giu.StyleColorScrollbarBg, withAlpha(ThemeBg0, 0x80))
	set(giu.StyleColorScrollbarGrab, ThemeBg3)
	set(giu.StyleColorScrollbarGrabHovered, ThemeBg5)
	set(giu.StyleColorScrollbarGrabActive, ThemeGrey0)
	set(giu.StyleColorCheckMark, ThemeFg1)
	set(giu.StyleColorSliderGrab, ThemeAccentPurple)
	set(giu.StyleColorSliderGrabActive, ThemeFg1)
	set(giu.StyleColorButton, ThemeBg3)
	set(giu.StyleColorButtonHovered, ThemeBg5)
	set(giu.StyleColorButtonActive, ThemeBgCurrentWord)
	set(giu.StyleColorHeader, ThemeBg3)
	set(giu.StyleColorHeaderHovered, ThemeBg5)
	set(giu.StyleColorHeaderActive, withAlpha(ThemeAccentPurple, 0x45))
	set(giu.StyleColorResizeGrip, withAlpha(ThemeAccentPurple, 0x40))
	set(giu.StyleColorResizeGripHovered, withAlpha(ThemeAccentPurple, 0x99))
	set(giu.StyleColorResizeGripActive, ThemeAccentPurple)
	set(giu.StyleColorTab, ThemeBg0)
	set(giu.StyleColorTabHovered, ThemeBg5)
	set(giu.StyleColorTabActive, ThemeBg3)
	set(giu.StyleColorTabUnfocused, ThemeBg0)
	set(giu.StyleColorTabUnfocusedActive, ThemeBgCurrentWord)
	set(giu.StyleColorPlotLines, ThemeAccentBlue)
	set(giu.StyleColorPlotLinesHovered, ThemeAccentPurple)
	set(giu.StyleColorPlotHistogram, ThemeAccentYellow)
	set(giu.StyleColorPlotHistogramHovered, ThemeAccentOrange)
	set(giu.StyleColorTableHeaderBg, ThemeBg0)
	set(giu.StyleColorTableBorderStrong, ThemeFg0Muted)
	set(giu.StyleColorTableBorderLight, ThemeFg0Muted2)
	set(giu.StyleColorDragDropTarget, ThemeAccentYellow)
	set(giu.StyleColorID(imgui.ColNavCursor), ThemeAccentPurple)
	set(giu.StyleColorNavWindowingHighlight, ThemeFg1)
	set(giu.StyleColorNavWindowingDimBg, ThemeModalDimBg)
	set(giu.StyleColorModalWindowDimBg, ThemeModalDimBg)
	w.SetStyle(style)
}

func pushGlobalStyleVars() int {
	imgui.PushStyleVarFloat(imgui.StyleVarWindowRounding, 0)
	imgui.PushStyleVarFloat(imgui.StyleVarChildRounding, dim(14))
	imgui.PushStyleVarFloat(imgui.StyleVarPopupRounding, dim(12))
	imgui.PushStyleVarFloat(imgui.StyleVarFrameRounding, dim(6))
	imgui.PushStyleVarFloat(imgui.StyleVarGrabRounding, dim(8))
	imgui.PushStyleVarFloat(imgui.StyleVarScrollbarRounding, dim(8))
	imgui.PushStyleVarFloat(imgui.StyleVarScrollbarSize, dim(10))
	imgui.PushStyleVarFloat(imgui.StyleVarFrameBorderSize, 0)
	imgui.PushStyleVarVec2(imgui.StyleVarItemSpacing, imgui.Vec2{X: dim(10), Y: dim(6)})
	imgui.PushStyleVarVec2(imgui.StyleVarWindowPadding, imgui.Vec2{X: dim(34), Y: dim(16)})
	return 10
}

// accentButton is Equilotl's filled primary button.
func accentButton(label string, accent color.RGBA, width, height float32, disabled bool, onClick func()) giu.Widget {
	lum := 0.2126*float32(accent.R) + 0.7152*float32(accent.G) + 0.0722*float32(accent.B)
	textCol := ThemeFg1
	if lum >= 140 {
		textCol = ThemeBg0
	}
	return giu.Style().
		SetColor(giu.StyleColorButton, accent).
		SetColor(giu.StyleColorButtonHovered, accentHover(accent)).
		SetColor(giu.StyleColorButtonActive, accentActive(accent)).
		SetColor(giu.StyleColorText, textCol).
		SetStyleFloat(giu.StyleVarFrameRounding, dim(10)).
		SetStyleFloat(giu.StyleVarFrameBorderSize, 0).
		SetDisabled(disabled).
		To(giu.Button(label).OnClick(onClick).Size(width, height))
}

// secondaryButton is Equilotl's outlined dark button.
func secondaryButton(label string, width, height float32, disabled bool, onClick func()) giu.Widget {
	return giu.Style().
		SetColor(giu.StyleColorButton, ThemeBgCurrentWord).
		SetColor(giu.StyleColorButtonHovered, ThemeBg3).
		SetColor(giu.StyleColorButtonActive, ThemeBg5).
		SetColor(giu.StyleColorBorder, ThemeFg0Muted2).
		SetColor(giu.StyleColorText, ThemeGrey2).
		SetStyleFloat(giu.StyleVarFrameRounding, dim(10)).
		SetStyleFloat(giu.StyleVarFrameBorderSize, 1).
		SetDisabled(disabled).
		To(giu.Button(label).OnClick(onClick).Size(width, height))
}

// linkButton is an inline transparent accent link.
func linkButton(label, url string) giu.Widget {
	return giu.Style().
		SetColor(giu.StyleColorButton, color.RGBA{0, 0, 0, 0}).
		SetColor(giu.StyleColorButtonHovered, withAlpha(ThemeFg1, 0x28)).
		SetColor(giu.StyleColorButtonActive, withAlpha(ThemeFg1, 0x40)).
		SetColor(giu.StyleColorText, ThemeAccentBlue).
		SetStyleFloat(giu.StyleVarFrameRounding, dim(6)).
		SetStyleFloat(giu.StyleVarFrameBorderSize, 0).
		SetStyle(giu.StyleVarFramePadding, dim(3), dim(2)).
		To(giu.Button(label).OnClick(func() { giu.OpenURL(url) }))
}

// calloutCard renders a bordered, tinted notice like Equilotl's "Official
// Download Notice".
func calloutCard(title, body string, borderColor, bgColor color.RGBA, height float32, extra ...giu.Widget) giu.Widget {
	content := []giu.Widget{
		fontSemiBold(18).style().SetColor(giu.StyleColorText, borderColor).To(giu.Label(title).Wrapped(true)),
		fontRegular(17).style().SetColor(giu.StyleColorText, ThemeGrey2).To(giu.Label(body).Wrapped(true)),
	}
	content = append(content, extra...)
	return giu.Style().
		SetColor(giu.StyleColorChildBg, bgColor).
		SetColor(giu.StyleColorBorder, ThemeBg3).
		SetStyle(giu.StyleVarWindowPadding, dim(16), dim(12)).
		SetStyleFloat(giu.StyleVarChildRounding, dim(12)).
		SetStyleFloat(giu.StyleVarChildBorderSize, 1).
		To(giu.Child().Size(giu.Auto, height).Border(true).Layout(content...))
}

func vectorText(s string, f textFont, c color.RGBA) giu.Widget {
	return f.style().SetColor(giu.StyleColorText, c).To(giu.Label(s))
}
