package layout_test

import (
	"reflect"
	"testing"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)

// The office theme's [room] is today's room: each of its values is the
// constant of the same name it was before the room held it (export_test.go), so
// a reader moved from the constant onto the room draws what it drew.
func TestTheOfficeRoomIsTodaysGeometry(t *testing.T) {
	pack, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	room := pack.Room()
	want := map[string]int{
		"WallBandToTopMargin":      layout.WallBandToTopMargin,
		"TrimH":                    layout.TrimH,
		"WallDepthPct":             layout.WallDepthPct,
		"WindowTop":                layout.WindowTop,
		"WindowW":                  layout.WindowW,
		"PostW":                    layout.PostW,
		"FirstWindowX":             layout.FirstWindowX,
		"WindowEdgeMargin":         layout.WindowEdgeMargin,
		"FrameW":                   layout.FrameW,
		"NeonPanelX":               layout.NeonPanelX,
		"NeonPanelY":               layout.NeonPanelY,
		"NeonPanelW":               layout.NeonPanelW,
		"NeonPanelH":               layout.NeonPanelH,
		"NeonPanelBorder":          layout.NeonPanelBorder,
		"ElevatorW":                layout.ElevatorW,
		"ElevatorH":                layout.ElevatorH,
		"DoorThresholdClearancePx": layout.DoorThresholdClearancePx,
		// the indicator spanned one terminal cell
		"FloorIndicatorRows":  layout.CellRows,
		"ClockW":              layout.ClockW,
		"ClockH":              layout.ClockH,
		"ClockY":              layout.ClockY,
		"NoticeBoardSill":     layout.NoticeBoardSill,
		"NoticeBoardGap":      layout.NoticeBoardGap,
		"DeskWalkYOff":        layout.DeskWalkYOff,
		"DeskWalkYOffBack":    layout.DeskWalkYOffBack,
		"WalkingYOff":         layout.WalkingYOff,
		"SeatRenderYOff":      layout.SeatRenderYOff,
		"SeatedZOff":          layout.SeatedZOff,
		"ScreenGlassColStart": layout.ScreenGlassColStart,
		"ScreenGlassColEnd":   layout.ScreenGlassColEnd,
		"CharacterSpriteW":    layout.CharacterSpriteW,
		"CharacterSpriteH":    layout.CharacterSpriteH,
		"DeskW":               layout.DeskW,
		// the spacings the layout once held as constants of its own
		"SeatNudgePx":         2,
		"ChairBackTopDY":      6,
		"MeetingChairTableDX": 9,
		"PodDecorBaseDY":      4,
	}
	v := reflect.ValueOf(*room)
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		w, ok := want[name]
		if !ok {
			t.Errorf("Room.%s is held to no constant", name)
			continue
		}
		delete(want, name)
		if got := int(v.Field(i).Int()); got != w {
			t.Errorf("Room.%s is %d, the constant %d", name, got, w)
		}
	}
	for name := range want {
		t.Errorf("Room has no %s", name)
	}
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"NeonPanelInnerW", room.NeonPanelInnerW(), layout.NeonPanelInnerW},
		{"NeonPanelInnerH", room.NeonPanelInnerH(), layout.NeonPanelInnerH},
		{"NeonDoorWallW", room.NeonDoorWallW(), layout.NeonDoorWallW},
		{"BadgeCells", room.BadgeCells(), layout.DeskW + 4},
	} {
		if c.got != c.want {
			t.Errorf("Room.%s() is %d, the constant %d", c.name, c.got, c.want)
		}
	}
}
