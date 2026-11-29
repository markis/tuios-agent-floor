// Package theme is a color palette: one variant of a theme, its type, and
// Parse, which reads a variant file. world.Load parses a theme's variants from
// its variants/ directory.
package theme

import "tuios-agent-floor/internal/scene/pix"

// Kind classifies a theme as light or dark.
type Kind uint8

const (
	Light Kind = iota
	Dark
)

// Theme is one color palette: a light or dark look for the office.
type Theme struct {
	Name        string
	DisplayName string
	Kind        Kind
	Surface     SurfaceColors
	Office      OfficeColors
	Lighting    LightingColors
	Furniture   FurnitureColors
	Effects     EffectColors
	UI          UIColors
	ToolGlow    ToolGlowColors
	Appliance   ApplianceColors
	Source      SourceColors
}

// SurfaceColors is one group of a theme's colors.
type SurfaceColors struct {
	Wall        pix.RGB
	WallTrim    pix.RGB
	CarpetBase  pix.RGB
	CarpetLight pix.RGB
	CarpetDark  pix.RGB
	WindowFrame pix.RGB
	BgFallback  pix.RGB
}

// OfficeColors is one group of a theme's colors.
type OfficeColors struct {
	RoomWallTrimLight pix.RGB
	RoomWallTrimDark  pix.RGB
	RunnerBase        pix.RGB
	RunnerStripe      pix.RGB
	RunnerEdge        pix.RGB
	NeonPanelBg       pix.RGB
	BuildingDark      pix.RGB
	BuildingLight     pix.RGB
	CityLitWindows    [3]pix.RGB
	CityDarkWindow    pix.RGB
	ClockRim          pix.RGB
	ClockFace         pix.RGB
	ClockHand         pix.RGB
	Shadow            pix.RGB
}

// LightingColors is one group of a theme's colors.
type LightingColors struct {
	DaySkyA       pix.RGB
	DaySkyB       pix.RGB
	NightSkyA     pix.RGB
	NightSkyB     pix.RGB
	TwilightA     pix.RGB
	TwilightB     pix.RGB
	SunSpill      pix.RGB
	FloorLampHalo pix.RGB
	DeskLamp      pix.RGB
	NightTint     pix.RGB
	SunCore       pix.RGB
	MoonCore      pix.RGB
}

// FurnitureColors is one group of a theme's colors.
type FurnitureColors struct {
	WoodTop         pix.RGB
	WoodTrim        pix.RGB
	RugField        pix.RGB
	RugTrim         pix.RGB
	RugAccent       pix.RGB
	Magazine        pix.RGB
	MagazineTrim    pix.RGB
	ChairTrim       pix.RGB
	CoffeeCup       pix.RGB
	CoffeeCupShadow pix.RGB
	TankWater       pix.RGB
	TankWaterLine   pix.RGB
	TankFish        pix.RGB
	TankFishAlt     pix.RGB
	TankPlant       pix.RGB
	Paper           pix.RGB
	PaperShade      pix.RGB
}

// EffectColors is one group of a theme's colors.
type EffectColors struct {
	MonitorFrameLit      pix.RGB
	MonitorIdle          pix.RGB
	SleepZ               pix.RGB
	CoffeeSteam          pix.RGB
	WalkingDust          pix.RGB
	RequiresActionBubble pix.RGB
}

// UIColors is one group of a theme's colors.
type UIColors struct {
	LabelRunning        pix.RGB
	LabelOk             pix.RGB
	LabelRequiresAction pix.RGB
	LabelWarn           pix.RGB
	LabelIdle           pix.RGB
	LabelExiting        pix.RGB
	TooltipBg           pix.RGB
	TooltipTitle        pix.RGB
	TooltipText         pix.RGB
	TooltipDim          pix.RGB
	NeonBrand           pix.RGB
	NeonStar            pix.RGB
	NeonAlert           pix.RGB
}

// ToolGlowColors is one group of a theme's colors.
type ToolGlowColors struct {
	Edit    pix.RGB
	Read    pix.RGB
	Bash    pix.RGB
	Agent   pix.RGB
	Grep    pix.RGB
	Default pix.RGB
}

// ApplianceColors is one group of a theme's colors.
type ApplianceColors struct {
	VendingBody   pix.RGB
	VendingPanel  pix.RGB
	VendingDrinks [4]pix.RGB
	VendingTrim   pix.RGB
	VendingDark   pix.RGB
	PrinterBody   pix.RGB
	PrinterTop    pix.RGB
	PrinterGlass  pix.RGB
	PrinterPaper  pix.RGB
	PrinterTray   pix.RGB
	Coats         [3]pix.RGB
}

// SourceColors is one group of a theme's colors.
type SourceColors struct {
	ClaudeCode  pix.RGB
	Codex       pix.RGB
	Reasonix    pix.RGB
	Antigravity pix.RGB
	Codewhale   pix.RGB
	Opencode    pix.RGB
	Copilot     pix.RGB
	Cursor      pix.RGB
	Openclaw    pix.RGB
	Hermes      pix.RGB
	Omp         pix.RGB
	Grok        pix.RGB
	Kimi        pix.RGB
	Dsh         pix.RGB
	Jcode       pix.RGB
}
