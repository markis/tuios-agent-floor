# Layout files, stage 4A: what a lifted floor can't yet say

> **Task 2's snapshot.** This note measures `Lift` as Task 2 left it, before Task 3 closed every gap below. Task 3 added `Placed.SortSouth` (gap 1), `Finish.Sorted` and `Finish.Lead` (gap 2) and `Placed.OnBand` (gap 3), and changed `Differences` (same.go) to compare the fixtures as a set matched by entry and art box, field by field only where the painter reads the field (`layout.PainterReads`, in same.go; it was `paintReads` in lift_test.go), and the paint order of the pairs it could draw over one another (gaps 4 and 5). `liftIsComplete` is then true: all 6190 floors build back with nothing recorded. Since the final review, paint order is judged by `layout.PaintBox` (the art box, grown by a desk's lamp, papers and cup steam and by a counter's steam), and the full sweep also covers panes to 400x300, inset panes and desk caps: 12290 floors. Numbers and file references below are Task 2's.

This is Task 3's list of requirements. `layout.Lift(s)` (internal/scene/layout/lift.go) turns one of `Compute`'s scenes into the plain `Floor` that `Build` takes, as far as today's `Floor` allows. `TestALiftedFloorBuildsBackIntoTodaysOffice` (lift_test.go) lifts and builds every floor it sweeps and measures every way the built office differs from today's. All numbers below come from that test on branch `layout-files-4`, run as

    go test -count=1 -v -run TestALiftedFloorBuildsBackIntoTodaysOffice ./internal/scene/layout/

which sweeps floors 0 to 9 on the nine golden panes and all 610 sweep panes: 6190 floors, all of which lay out. It takes 22 s. Under `-short` (and the race detector) it sweeps the golden panes and every fifth sweep pane, 1310 floors, in 5 s. While `liftIsComplete` is false it prints its table through `t.Log` and skips.

## The result in one paragraph

No lifted floor is refused: `Check` and `Build` take all 6190. Nothing differs outside the fixtures on any floor: the desks, each desk's approach, the waypoints (order, position, facing, piece, group, seat foot, stand and approach from three desks), the wander zones, the lamps, the wall pieces, the lane, the mask, the reach set and the routing graph are all equal. Every floor differs in its fixtures (`Differences` reports `fixture #` on all 6190, because the list's order shifts at the door). Field by field, the fixture differences come from five causes. Two of them can be seen on screen: the notice boards hang lower (3165 floors), and on 162 Dense floors a meeting rug that today paints over a sofa's bottom row is drawn under it. The other three are invisible to the painter: the lounge couch's sort row and tie, the order of the fixture list, and fields paint never reads for those fixtures.

## How `Lift` says today's office

- **Desks:** `s.HomeDesks` in order, after the north-desk demotion. `MaxDesks` is nil.
- **Pieces:** one `Placed` for each piece today's roster draws, except the desks, their cabinets and chairs (Build makes them from the desks) and the exit sign (Build hangs its own). Bodies are placed once: the lounge couch facing North, each meeting sofa facing its table (South above it, North below it), the kitchen island facing South. Stops with no body stand as themselves, facing as their waypoints do (the snack shelf West, the meeting chairs East and West). Decor faces South. The counter and the coat rack are pinned by their entries' top-left corners: their art lands in today's box. The bookshelf, meeting screen and notice boards are `OnWall`. The whiteboard stands in the aisle, as today.
- **Order:** the pieces follow today's roster order. The stops are the exception: they take the stops' places in that order, sorted by today's waypoint order, so the waypoint indexes match. That is why no waypoint differs, and part of why the fixture order does (gap 4).
- **Optional ranks:** aisle plants 1, wall decor that stands on the floor 2, the other plants 3, as `Compute`'s ladder drops them.
- **Regions:** each wander zone as a region with its weight, in zone order, named for its box: `window`, `pantry`, `lane`, `desks`, `meeting-0`. Each meeting room is a `meeting-N` region that gathers. Where the strip under the windows stands in for a missing pantry or meeting room, the stand-in is a second region over the same box, named `window-2`. Wander zones are equal on every floor.
- **Walls:** each room's edges in the order `deriveRoomWalls` (walls.go:293) asks for them: each meeting room's east wall with its door at 50, its south wall where a room lies below it, its north wall (solid) where a meeting room lies above it, then the pantry's north wall with its door at 60. Lift restates that policy rather than sharing it, since sharing would edit `Compute`; the wall-piece comparison guards it.
- **Finishes:** the runner over the corridor, each doormat, the pantry's entry mat, the island's bar mat, each meeting rug, then the lounge rug. In Task 2 all of them lay flat (gap 2); since Task 3 the meeting rugs and the lounge rug sort among the pieces (`Finish.Sorted`, the lounge rug with a `Lead`), and the runner and the mats still lie flat.
- **Blocked:** the ground today's mask blocks under each lounge couch seat (see "Said with today's Floor").

## The table

    6190 floors measured (floors 0-9 on 619 panes, those that lay out), 0 build back with nothing recorded; took 22s

    ## Check and Build errors: 0 kinds

    ## Differences, by Part: 1 kinds
    - fixture # | floors 6190 | first 100x80 floor 0
        want fixture 2: Kind=25 At={0 72} Visual={0 72 100 8} SortRow=0 Backdrop=true Piece=0 HasPiece=false Furniture=runner
        got  Kind=24 At={79 6} Visual={79 6 16 14} SortRow=20 Backdrop=false Piece=26 HasPiece=true Furniture=

    ## Fixtures, field by field (matched by entry and art box), with the entries each shows on: 11 kinds
    - Facing (paint does not read it here) | floors 6190 | first 100x80 floor 0
        plant_flower | floors 6175 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        plant_succulent | floors 6169 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        floor_lamp | floors 5874 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        side_table | floors 5874 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        bookshelf | floors 5089 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        plant | floors 4961 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        fish_tank | floors 4804 | first 100x80 floor 2 | want Facing=0 | got Facing=1
        trash_bin | floors 4727 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        water_cooler | floors 4369 | first 100x80 floor 1 | want Facing=0 | got Facing=1
        whiteboard_wall | floors 4118 | first 168x116 floor 0 | want Facing=0 | got Facing=1
        snack_shelf | floors 4064 | first 100x80 floor 2 | want Facing=0 | got Facing=3
        phone_booth | floors 3733 | first 168x116 floor 0 | want Facing=0 | got Facing=1
        pantry_counter | floors 3606 | first 168x116 floor 0 | want Facing=0 | got Facing=1
        tv_stand | floors 3528 | first 168x116 floor 0 | want Facing=0 | got Facing=1
        coat_rack | floors 3514 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        meeting_screen | floors 3420 | first 100x80 floor 0 | want Facing=0 | got Facing=1
        plant_tall | floors 3293 | first 168x116 floor 0 | want Facing=0 | got Facing=1
        standing_desk | floors 3196 | first 168x116 floor 0 | want Facing=0 | got Facing=1
        notice_board | floors 3165 | first 100x80 floor 1 | want Facing=0 | got Facing=1
        printer | floors 3034 | first 226x150 floor 0 | want Facing=0 | got Facing=1
        meeting_sofa | floors 2998 | first 100x80 floor 1 | want Facing=0 | got Facing=1
        meeting_table | floors 2998 | first 100x80 floor 1 | want Facing=0 | got Facing=1
        vending_machine | floors 2710 | first 226x150 floor 0 | want Facing=0 | got Facing=1
        whiteboard | floors 2423 | first 168x116 floor 4 | want Facing=0 | got Facing=1
        kitchen_island | floors 2305 | first 168x116 floor 0 | want Facing=0 | got Facing=1
        pantry_counter_small | floors 1267 | first 100x80 floor 0 | want Facing=0 | got Facing=1
    - order | floors 6190 | first 100x80 floor 0
        door | floors 6190 | first 100x80 floor 0 | want 21 of 27 | got 2 of 27
        area_rug | floors 5874 | first 100x80 floor 0 | want 12 of 27 | got 7 of 27
        desk_chair | floors 4962 | first 100x80 floor 0 | want 25 of 27 | got 14 of 27
        exit_sign | floors 4640 | first 100x80 floor 0 | want 23 of 27 | got 3 of 27
        snack_shelf | floors 3337 | first 168x116 floor 0 | want 40 of 69 | got 62 of 69
        lounge_couch | floors 3138 | first 100x80 floor 1 | want 18 of 33 | got 17 of 33
        meeting_sofa | floors 2998 | first 100x80 floor 1 | want 12 of 33 | got 22 of 33
        phone_booth | floors 2747 | first 168x116 floor 0 | want 42 of 69 | got 44 of 69
        standing_desk | floors 2600 | first 168x116 floor 0 | want 43 of 69 | got 47 of 69
        meeting_chair | floors 2543 | first 168x116 floor 0 | want 51 of 69 | got 52 of 69
        kitchen_island | floors 2305 | first 168x116 floor 0 | want 33 of 69 | got 61 of 69
        pantry_counter | floors 2298 | first 168x116 floor 0 | want 39 of 69 | got 42 of 69
        side_table | floors 1493 | first 226x150 floor 3 | want 54 of 90 | got 68 of 90
        printer | floors 1044 | first 226x150 floor 2 | want 63 of 98 | got 87 of 98
        tv_stand | floors 787 | first 226x150 floor 3 | want 60 of 90 | got 74 of 90
        plant_tall | floors 755 | first 226x150 floor 3 | want 61 of 90 | got 75 of 90
        vending_machine | floors 744 | first 226x150 floor 2 | want 62 of 98 | got 82 of 98
        trash_bin | floors 650 | first 300x200 floor 0 | want 84 of 144 | got 111 of 144
        water_cooler | floors 635 | first 300x200 floor 0 | want 83 of 144 | got 110 of 144
        meeting_table | floors 599 | first 226x150 floor 6 | want 56 of 104 | got 71 of 104
        plant_flower | floors 448 | first 300x200 floor 0 | want 103 of 144 | got 129 of 144
        plant_succulent | floors 444 | first 300x200 floor 0 | want 104 of 144 | got 130 of 144
        bookshelf | floors 436 | first 300x200 floor 0 | want 115 of 144 | got 140 of 144
        fish_tank | floors 436 | first 300x200 floor 0 | want 112 of 144 | got 138 of 144
        floor_lamp | floors 436 | first 300x200 floor 0 | want 109 of 144 | got 135 of 144
        plant | floors 436 | first 300x200 floor 0 | want 107 of 144 | got 133 of 144
        whiteboard_wall | floors 436 | first 300x200 floor 0 | want 117 of 144 | got 141 of 144
        whiteboard | floors 376 | first 300x200 floor 0 | want 99 of 144 | got 125 of 144
        pantry_counter_small | floors 232 | first 100x80 floor 1 | want 20 of 33 | got 18 of 33
        notice_board | floors 112 | first 300x200 floor 0 | want 119 of 144 | got 143 of 144
        coat_rack | floors 104 | first 300x200 floor 0 | want 113 of 144 | got 139 of 144
        meeting_screen | floors 104 | first 300x200 floor 0 | want 118 of 144 | got 142 of 144
    - HasPiece (paint does not read it here) | floors 6172 | first 100x80 floor 0
        side_table | floors 5874 | first 100x80 floor 0 | want HasPiece=true | got HasPiece=false
        fish_tank | floors 4804 | first 100x80 floor 2 | want HasPiece=true | got HasPiece=false
        trash_bin | floors 4727 | first 100x80 floor 0 | want HasPiece=true | got HasPiece=false
        water_cooler | floors 4369 | first 100x80 floor 1 | want HasPiece=true | got HasPiece=false
        coat_rack | floors 3514 | first 100x80 floor 0 | want HasPiece=true | got HasPiece=false
        notice_board | floors 3165 | first 100x80 floor 1 | want HasPiece=true | got HasPiece=false
        meeting_chair | floors 2998 | first 100x80 floor 1 | want HasPiece=true | got HasPiece=false
        kitchen_island | floors 2305 | first 168x116 floor 0 | want HasPiece=true | got HasPiece=false
    - Piece (paint does not read it here) | floors 6172 | first 100x80 floor 0
        side_table | floors 5874 | first 100x80 floor 0 | want Piece=48 | got Piece=0
        fish_tank | floors 4804 | first 100x80 floor 2 | want Piece=51 | got Piece=0
        trash_bin | floors 4727 | first 100x80 floor 0 | want Piece=50 | got Piece=0
        water_cooler | floors 4369 | first 100x80 floor 1 | want Piece=49 | got Piece=0
        coat_rack | floors 3514 | first 100x80 floor 0 | want Piece=52 | got Piece=0
        notice_board | floors 3165 | first 100x80 floor 1 | want Piece=53 | got Piece=0
        meeting_chair | floors 2998 | first 100x80 floor 1 | want Piece=55 | got Piece=0
        meeting_sofa | floors 2998 | first 100x80 floor 1 | want Piece=28 | got Piece=27
        kitchen_island | floors 2305 | first 168x116 floor 0 | want Piece=47 | got Piece=0
    - SortRow | floors 5994 | first 100x80 floor 0
        area_rug | floors 5874 | first 100x80 floor 0 | want SortRow=25 | got SortRow=0
        lounge_couch | floors 5874 | first 100x80 floor 0 | want SortRow=30 | got SortRow=29
        notice_board | floors 3165 | first 100x80 floor 1 | want SortRow=17 | got SortRow=23
    - Backdrop | floors 5874 | first 100x80 floor 0
        area_rug | floors 5874 | first 100x80 floor 0 | want Backdrop=false | got Backdrop=true
    - Tie | floors 5874 | first 100x80 floor 0
        lounge_couch | floors 5874 | first 100x80 floor 0 | want Tie=0 | got Tie=1
    - At (paint does not read it here) | floors 5492 | first 100x80 floor 0
        pantry_counter | floors 3606 | first 168x116 floor 0 | want At={23 101} | got At={7 96}
        coat_rack | floors 3514 | first 100x80 floor 0 | want At={23 30} | got At={21 30}
        notice_board | floors 3165 | first 100x80 floor 1 | want At={26 13} | got At={26 19}
        pantry_counter_small | floors 1267 | first 100x80 floor 0 | want At={16 68} | got At={6 64}
    - Visual | floors 3165 | first 100x80 floor 1
        notice_board | floors 3165 | first 100x80 floor 1 | want Visual={26 13 8 5} | got Visual={26 19 8 5}
    - paint order: a fixture and a figure | floors 3165 | first 100x80 floor 1
        notice_board | floors 3165 | first 100x80 floor 1 | want at {26 13 8 5} (row 17, backdrop false, tie 0): a figure on rows 17-22 is drawn over it from row 17 | got row 23, backdrop false, tie 0: from row 23
    - paint order: overlapping fixtures | floors 162 | first 192x158 floor 4
        area_rug over meeting_sofa | floors 162 | first 192x158 floor 4 | want area_rug (44, row 116) over meeting_sofa (47, row 115) | got meeting_sofa (82, row 115) over area_rug (8, row 0)

How to read it. A kind and an entry count once per floor. Fixtures are matched across the two offices by entry and art box (then by overlapping box, then by the same columns, then by box alone). "(paint does not read it here)" marks a field paint ignores for that fixture. The rule was `paintReads` in lift_test.go; since Task 3 it is `layout.PainterReads` in same.go, taken from internal/scene/paint/fixtures.go and piece.go and held to the painter by internal/scene/paint/reads_test.go. Paint reads `Facing` only for a desk and the meeting chair's painter, and `Piece` only for the door, a steaming entry and an entry with neither sprite nor painter. It never reads `HasPiece`. It reads `At` only for a centered or flipped sprite and for the side table's, island's and fish tank's painters. The three "paint order" kinds are the visible ones: two overlapping fixtures painted in the other order, a fixture painted on the other side of a wall band it overlaps (none on any floor), and a figure standing where it would overlap a fixture painted on the other side of it. Facing values: 0 North, 1 South, 3 West.

## The gaps

### 1. The lounge couch sorts at its art's south row, under figures at a tie

- **Compute:** `roster` (fixtures.go:390-394) builds the couch with `centredRow`. It sorts at its art's south row (center + 3), `Tie` is zero (figures over it at a tie) and it is flipped.
- **Build:** `Placed.fixture` (build_fixtures.go:122-127) sorts any piece agents sit on at its sitters' row (`SeatedSortRow`, center + 2). It gives a flipped one `FixtureOver`.
- **Numbers:** `SortRow` and `Tie` on `lounge_couch`, 5874 floors: every floor with a lounge. First 100x80 floor 0: want `SortRow=30 Tie=0`, got `29 1`.
- **Visible:** no. A figure is drawn over it from row center + 3 either way. No overlapping fixture or wall band paints on the other side of it on any floor.
- **Smallest fixed addition:** a `Placed` flag, say `SortSouth bool`, whose zero value keeps today's built rule. Set, it means "sorts at its art's south row, under figures at a tie, though agents sit on it". Legend word, say `sort-south`. `Check` should refuse it on a piece nobody sits on (`sitsOn` false), where it would mean nothing. A catalog key on `lounge_couch` would also close it, but it would change `open-floor`, which places a `lounge_couch`, so it is ruled out.

### 2. Rugs sort among the pieces

- **Compute:** `roster` sorts each meeting rug at its top row (fixtures.go:338-342). It sorts the lounge rug at the couch's center row less `loungeRugZLead` (fixtures.go:384-388). That is two rows north of the rug's top row, or fewer where the first desk row clamps the rug north (`Lounge.Rug`, scene.go:90). Neither rug is a backdrop.
- **Build:** every finish is a backdrop, painted under everything in finish order (`builtFixtures`, build_fixtures.go:64-66).
- **Numbers:** `Backdrop` and `SortRow` on `area_rug`, 5874 floors. Meeting rugs are on 2998 of them and the lounge rug on all 5874.
- **Visible:** on 162 floors (`paint order: overlapping fixtures`, area_rug over meeting_sofa, first 192x158 floor 4). The cause is `MeetingTrio.Rug` (rooms.go:31), which clamps a rug's height by the corridor's row. On a Dense floor the second room runs past the corridor's row. There its rug is clamped short and its top row moves south onto the north sofa's bottom art row, south of the sofa's sort row. All 162 floors are this case: Dense, room 1, the rug clamped. At 192x158 floor 4, room 1's north sofa has art rows 110-116 and sorts at 115, and its rug is `{12 116 18 26}`. Today the rug paints over the sofa's bottom row; built, the sofa paints over the rug. The lounge rug shows nothing on any floor. Its top row is never north of its sort row, so no figure stands on it on the wrong side, and no overlapping fixture flips.
- **Smallest fixed addition:** `Finish.Sorted bool` (zero: a backdrop, as before), meaning "sorts among the pieces at its top row, under figures at a tie". That closes the meeting rugs exactly. The lounge rug also needs where it sorts relative to its top row: `Finish.Lead int`, the rows north of its top row it sorts at, 0 by default and meaningful only with `Sorted`. The sweep needs 2, or 1 or 0 where the desks clamp the rug; never more, since its top row is never north of its sort row. Legend: `sorted` and `sorted 2`. `Check`: `Lead` without `Sorted`, or a negative `Lead`, is refused.
- **Shared cause:** a sorted finish ties with pieces at its row, so it needs a place in the draw order (gap 4).

### 3. Notice boards hang on the window band

- **Compute:** `noticeBoardRect` (fixtures.go:538-585) hangs each board on the band with its foot `noticeBoardSill` (2) rows above the band's last row: `y = WallBandH - (noticeBoardSill + 5)`, so its art's last row is `TopMargin - 7`.
- **Build:** `OnWall` stands a piece's art's last row on the wall's last row, `TopMargin - 1` (`Placed.standsAt`, floor.go:532). Lift places the board `OnWall` at today's column, so it lands six rows lower, on the apron.
- **Numbers:** `Visual`, `SortRow` and `At` of `notice_board`, 3165 floors, first 100x80 floor 1: `Visual={26 13 8 5}` becomes `{26 19 8 5}`. The figure row flip on the same 3165 floors follows from the move.
- **Visible:** yes.
- **Smallest fixed addition:** `Placed.OnBand bool` (zero: as before). It hangs the piece on the window band with its foot `noticeBoardSill` rows above the band's last row: at row `WallBandH(topMargin) - noticeBoardSill - h`, its `At.Y` ignored as `OnWall` ignores it. Legend word `band`. `Check`: not with `OnWall`; no stop or body; the art inside the inner area's columns; the band tall enough for the art (today places no board where that row would be above 0). `Build`'s `clearOfTheSign` should drop an `OnBand` piece over the neon panel, door or exit sign, as it drops an `OnWall` one. Today's free-spot search keeps the boards clear of those, so a lifted board never drops.

### 4. The fixture list's order

- **Compute:** `roster` (fixtures.go:313-495) lists the backdrops, the desks and their cabinets, the meeting rugs, sofas and tables, the pantry's pieces, the lounge rug, couch and side table, the stations in waypoint order, the pod decor, the plants, the floor lamp, the meeting chairs, the fish tank, the coat racks, then the door (fixtures.go:462), the wall decor with the exit sign (:463), the notice boards, and the desk chairs last (:478).
- **Build:** `builtFixtures` (build_fixtures.go:58-80) lists the neon sign, the clock, the door, the exit sign, every finish, the desks with their cabinets, then each desk's chair, then the pieces in `Floor.Pieces` order. That order is also the waypoint order, which today's office does not share with its fixtures.
- **Numbers:** `order`, 6190 floors. These are the fixtures off the longest run the two lists share in one order: the door (6190), the rugs (5874), the desk chairs (4962), the exit sign (4640), and every kind of stop, which Lift puts in waypoint order (snack shelf 3337, lounge couch 3138, meeting sofa 2998 and so on). The full list is in the table. It is also why `Differences` reports `fixture #` on every floor: it compares fixtures index by index.
- **Visible:** no. Paint draws the backdrops in list order and the rest by sort row, then tie, then list order. On no floor are two overlapping fixtures tied on row and layer in both offices and painted in the other order. The backdrops keep their relative order (runner, doormats, pantry mat, island mat). The one paint-order flip measured is gap 2's, which comes from the rug becoming a backdrop, not from the order.
- **Smallest fixed addition:** `Placed.Draw int` and `Finish.Draw int` (zero: today's built order). Each is the fixture's rank in the painter's list; fixtures with a rank sort by it, stably. The engine's door and exit sign and the desks' chairs need ranks too, so they can come where today's roster puts them: three `Floor` fields such as `DoorDraw`, `ExitSignDraw` and `ChairsDraw`, zero as before. A desk's cabinet and desk keep their pair. Legend word `draw N` for a piece or finish, and a directive for the engine's three. `Check`: no negative rank, and no two fixtures with one rank.
- **For the owner:** this is the most machinery for a difference nobody can see. If the comparison held fixtures as a set matched by entry and box, plus the paint order of the pairs that overlap (what lift_test.go's "paint order" kinds measure), gap 4 would need no addition at all. That is a change to Task 1's `Differences` (same.go): the plan's "What 'the same office' means here" says "the fixtures, in order".

### 5. Fields paint does not read: no fixed addition, for the owner

- **Facing:** `Placed.fixture` (build_fixtures.go:120) gives every built piece's fixture its facing. Today's roster leaves `Facing` zero (North) on everything but the meeting chairs (fixtures.go:449) and the desks and desk chairs. 6190 floors, 26 entries. Every decor piece must face South to pass `Check`, so its fixture says South.
- **Piece and HasPiece:** today's roster gives every painter piece an art piece through `.drawing(...)`: side table, island, cooler, bin, chair, fish tank, coat rack and notice board (fixtures.go:370-377, 395, 449, 453, 457, 473). It gives the south meeting sofa `art.MeetingSofaNorth` (fixtures.go:356-358). `Build` takes `Piece` from the entry's sprite: none for a painter, `art.MeetingSofa` for the sofa, drawn flipped as today. 6172 floors, 9 entries.
- **At:** today's counter is pinned by its middle (fixtures.go:416: `uprightFixture` with the waypoint, `Pivot` top-left) and the coat rack by its pole top (fixtures.go:457). `Build` pins both by their entries' top-left. Their `Visual` boxes are equal. Paint draws a top-left sprite at its box's corner, and the coat rack's painter and the steam spout read the box. 5492 floors: `pantry_counter` 3606, `pantry_counter_small` 1267, `coat_rack` 3514. The notice board's `At` is gap 3.
- **Why no fixed addition:** `Build` could only say today's values with fields that say nothing about the office, such as "leave this fixture's Facing zero" or "this painter piece's art is 48". Changing `Build`'s defaults instead would change `open-floor`'s pinned digest, whose pieces face South and include a side table.
- **For the owner:** the one change that closes these is to the comparison. It could compare `Facing`, `Piece`, `HasPiece` and `At` only where paint reads them, by the rule `paintReads` then stated, for the four fields alone. Task 3 did this: `Differences` compares every fixture field by `layout.PainterReads` (same.go). Until that or another ruling, Task 3 cannot flip `liftIsComplete`.

## Said with today's Floor, so no gap

- **The lounge couch's ground.** `Compute`'s mask stamps each waypoint's piece (mask.go:106), including each couch seat's own ground (`couch_seat`, 8x7, pad 1): 22x9 in all. `Build` stamps the body (`lounge_couch`, 16x3, pad 2: 20x7) and leaves the seats, which have no art, unstamped. Lift adds each seat's padded ground as a `Blocked` box (`seatGrounds`). Without them, under `-short`, 1233 of 1310 floors differ in the mask, the routing graph and the waypoints' approaches: every floor with a lounge (checked by building once without them). Task 4's file must write these three boxes per lounge, or a fixed addition could say "a body blocks its seats' ground" in one word.
- **The stand-in wander zone.** It becomes a second region over the strip's box, named `window-2`, with the stand-in's weight. `Floor.Regions` allows two regions over one box. Task 4 writes them on separate layers.
- **The pantry counter's pivot** (from the reviews). Its art box and its waypoint land where today's do; no waypoint differs. Only `At` differs (gap 5).
- **Desks or cabinets past the floor's edge** (from the reviews). None on any of the 6190 floors: `Check` refuses no desk. Cabinets are derived identically.
- **A piece `Check` refuses that `Compute` places** (from the reviews). None.
- **The lounge dropped as a unit** (from the reviews). `Compute` decides it before anything is lifted; no lounge piece is optional. `Build` drops nothing on any floor: the masks are equal and no fixture is missing.
- **The optional ranks** are set as the ladder drops them but never exercised. `Compute`'s ladder has already run when Lift reads the scene, so every lifted floor is connected with all its pieces kept.
- **Waypoint order against fixture order** (from the reviews). The waypoints are equal on every floor; the fixture order is gap 4.
- **The door's and the chairs' place in the fixture order** (from the reviews). Gap 4: door 6190 floors, desk chairs 4962, exit sign 4640.

## In the order I'd close them

1. **Gap 5 and gap 4's comparison question go to the owner first.** Gap 5 has no fixed addition, and with no ruling `liftIsComplete` can never be flipped. If the owner narrows the comparison to what paint reads and draws, gap 5 closes and gap 4 shrinks to nothing.
2. **Gap 1, the lounge couch's sort:** one bool, one `Check` row, 5874 floors.
3. **Gap 3, notice boards on the band:** one bool, a few `Check` rows, 3165 floors, visible.
4. **Gap 2, sorted rugs:** `Sorted` and `Lead`, 5874 floors, visible on 162. If gap 4 stays, it needs gap 4's ranks for finishes.
5. **Gap 4, the draw order:** ranks on pieces and finishes and for the door, exit sign and chairs. 6190 floors, invisible. Only if the owner keeps the comparison as it is.
