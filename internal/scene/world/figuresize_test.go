package world

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/assets"
)

// themesFS is a copy of the embedded themes in dirs.
func themesFS(t *testing.T, dirs ...string) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	for _, dir := range dirs {
		err := fs.WalkDir(assets.FS, dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := fs.ReadFile(assets.FS, p)
			fsys[p] = &fstest.MapFile{Data: b}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return fsys
}

// studyRoomSprite is the study room and the office it builds on, with the
// study room's sprite file edited by edit.
func studyRoomSprite(t *testing.T, file string, edit func(lines []string) []string) fstest.MapFS {
	t.Helper()
	fsys := themesFS(t, "themes/office", "themes/study-room")
	name := "themes/study-room/sprites/" + file
	f, ok := fsys[name]
	if !ok {
		t.Fatalf("no %s", name)
	}
	f.Data = []byte(strings.Join(edit(strings.Split(strings.TrimRight(string(f.Data), "\n"), "\n")), "\n") + "\n")
	return fsys
}

// pixelRows is lines with each pixel row replaced by each of it.
func pixelRows(lines []string, each func(row string) string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l
		if l != "" && l[0] != '#' && l[0] != '@' {
			out[i] = each(l)
		}
	}
	return out
}

// A figure frame wider than the room's character_sprite_w is refused, and
// the error names the character, the pose and the size.
func TestAFigureFrameWiderThanTheRoomIsRefused(t *testing.T) {
	fsys := studyRoomSprite(t, "wren_walking.sprite", func(lines []string) []string {
		return pixelRows(lines, func(row string) string { return row + " ." })
	})
	_, err := testLoader(fsys).load("study-room")
	if err == nil || !strings.Contains(err.Error(), `"wren" draws walking 9x12, past the room's 8x12`) {
		t.Fatalf("error %v, want wren walking 9x12 past 8x12", err)
	}
}

// A figure frame taller than the room's character_sprite_h is refused. The
// seated frame is 10 rows, so it gains three.
func TestAFigureFrameTallerThanTheRoomIsRefused(t *testing.T) {
	fsys := studyRoomSprite(t, "wren_seated.sprite", func(lines []string) []string {
		row := strings.Repeat(". ", 7) + "."
		return append(lines, row, row, row)
	})
	_, err := testLoader(fsys).load("study-room")
	if err == nil || !strings.Contains(err.Error(), `"wren" draws seated 8x13, past the room's 8x12`) {
		t.Fatalf("error %v, want wren seated 8x13 past 8x12", err)
	}
}

// The office's figures (its typing 8 by 11, its back on the couch 8 by 9) and
// the study room's fit their rooms.
func TestTheOfficeAndStudyRoomFiguresFitTheirRoom(t *testing.T) {
	l := testLoader(themesFS(t, "themes/office", "themes/study-room"))
	for _, name := range []string{"office", "study-room"} {
		if _, err := l.load(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
