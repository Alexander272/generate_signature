package models

import (
	"strings"
)

type Theme struct {
	FontStack    string
	AccentColor  string // основной акцент (шапка, номера, лейблы)
	DividerColor string // вертикальная черта / разделители
	SurfaceBg    string // мягкий фон сетки/карточки
	CellBg       string // фон ячейки номера / кнопки
	BorderColor  string // внешняя рамка
	TextColor    string // основной текст
	MutedColor   string // вторичный текст
	LinkColor    string // ссылки
	SpacingPx    int    // базовый шаг (например 12 или 16)
}

func DefaultTheme() Theme {
	return Theme{
		FontStack:    `Arial,Helvetica,sans-serif`,
		AccentColor:  `#042e60`,
		DividerColor: `#2f5581`,
		SurfaceBg:    `#f2f6ff`,
		CellBg:       `#f8fafc`,
		BorderColor:  `#dce4f0`,
		TextColor:    `#222222`,
		MutedColor:   `#555555`,
		LinkColor:    `#111111`,
		SpacingPx:    12,
	}
}

func EffectiveTheme(th Theme) Theme {
	def := DefaultTheme()
	if strings.TrimSpace(th.FontStack) == "" {
		th.FontStack = def.FontStack
	}
	if strings.TrimSpace(th.AccentColor) == "" {
		th.AccentColor = def.AccentColor
	}
	if strings.TrimSpace(th.DividerColor) == "" {
		th.DividerColor = def.DividerColor
	}
	if strings.TrimSpace(th.SurfaceBg) == "" {
		th.SurfaceBg = def.SurfaceBg
	}
	if strings.TrimSpace(th.CellBg) == "" {
		th.CellBg = def.CellBg
	}
	if strings.TrimSpace(th.BorderColor) == "" {
		th.BorderColor = def.BorderColor
	}
	if strings.TrimSpace(th.TextColor) == "" {
		th.TextColor = def.TextColor
	}
	if strings.TrimSpace(th.MutedColor) == "" {
		th.MutedColor = def.MutedColor
	}
	if strings.TrimSpace(th.LinkColor) == "" {
		th.LinkColor = def.LinkColor
	}
	if th.SpacingPx <= 0 {
		th.SpacingPx = def.SpacingPx
	}
	return th
}

type BlockTheme struct {
	AccentColor  *string `json:"accentColor,omitempty"`
	DividerColor *string `json:"dividerColor,omitempty"`
	SurfaceBg    *string `json:"surfaceBg,omitempty"`
	CellBg       *string `json:"cellBg,omitempty"`
	BorderColor  *string `json:"borderColor,omitempty"`
	TextColor    *string `json:"textColor,omitempty"`
	MutedColor   *string `json:"mutedColor,omitempty"`
	LinkColor    *string `json:"linkColor,omitempty"`
	SpacingPx    *int    `json:"spacingPx,omitempty"`
}

func (o BlockTheme) ApplyTo(base Theme) Theme {
	out := base
	if o.AccentColor != nil && *o.AccentColor != "" {
		out.AccentColor = *o.AccentColor
	}
	if o.DividerColor != nil && *o.DividerColor != "" {
		out.DividerColor = *o.DividerColor
	}
	if o.SurfaceBg != nil && *o.SurfaceBg != "" {
		out.SurfaceBg = *o.SurfaceBg
	}
	if o.CellBg != nil && *o.CellBg != "" {
		out.CellBg = *o.CellBg
	}
	if o.BorderColor != nil && *o.BorderColor != "" {
		out.BorderColor = *o.BorderColor
	}
	if o.TextColor != nil && *o.TextColor != "" {
		out.TextColor = *o.TextColor
	}
	if o.MutedColor != nil && *o.MutedColor != "" {
		out.MutedColor = *o.MutedColor
	}
	if o.LinkColor != nil && *o.LinkColor != "" {
		out.LinkColor = *o.LinkColor
	}
	if o.SpacingPx != nil && *o.SpacingPx > 0 {
		out.SpacingPx = *o.SpacingPx
	}
	return out
}
