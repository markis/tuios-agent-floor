# Today's office and the office files, side by side

Each picture is `snap` at one pane size with six sample agents (`--agents 6`), the default instant and theme. `<floor>-<cols>x<rows>-today.png` is today's office (`layout.Compute`); `-files.png` is the same with `--layout office`. Regenerate a pair with `go run ./cmd/snap --cols C --rows R --agents 6 [--layout office] out.png`.

`snap` has no way to choose a floor and always draws floor 0, so these are floor 0 only, drawn as the standard variant. Floors 1 to 4 are not pictured; their differences are counted in `docs/office-files-differences.md`. Floors 0 at the six panes below were looked at by eye (the 280x90 pair in two halves, downscaled).

The pictures show single panes. How often what they show happens is counted in `docs/office-files-differences.md`: on floor 0, over the sweep's 619 panes, the agents' desks are all today's, in today's order, on 184 (30%), and the stops agents walk to are today's on 290 (47%); the missing printer at 200x66 is one of those stop differences. The repeated fish tanks and floor lamps below are furniture, not stops: agents do not walk to them.

## The three reference panes: 100x40, 168x59, 226x75 cells

Each pair is byte for byte the same file (checked with `cmp` on the two PNGs; all three report no difference). Nothing differs.

## 132x48

The desks, the couch, the glass meeting room, the window band and the door are the same, and the six agents sit at the same desks. The furniture differs. Today has a screen and a tall bookshelf in the top-left corner, two plants near the couch and desks, a floor lamp beside the couch, a rug below the glass room, two whiteboards, and a pantry of a fridge and two counters at the bottom left. The files' version has no screen or bookshelf at the top left, a plant stands under the fish tank where the lamp would be (and the tank is a few columns further west), there is one whiteboard, no rug, and the pantry is a small table with a bin beside it. The two small plants on the bottom edge are gone.

## 200x66

The desk grid has the same rows and columns and the glass room, couch rug and window band are the same. The agents do not sit at the same desks: today's agents 3 and 4 sit at the far right of the top row, the files' sit at the left end of the row below. The furniture differs: the files' picture has two fish tanks and two floor lamps along the top where today has one of each, two more whiteboards (three where today has one), and no small monitor stand or drinks cooler among the desks. At the top left today has a pinboard, a plant and a bookshelf; the files have a bookshelf in another spot and no pinboard or plant. At the bottom the fridge and counters sit a little further left in the files, and today's printer at the bottom right corner is missing there.

## 280x90

The glass room, the couch and the desk grid (five desk columns and three double rows) are the same. Agents 3 and 4 again sit in other desks: today at the top row's right, the files' on the second row beside the whiteboard. The fish tank, floor lamp and whiteboards repeat with the desk columns in the files' picture: three fish tanks and three lamps along the top and several whiteboards, where today has one tank, one lamp and one whiteboard. The files' picture has no tall coolers or small monitor stands among the desks, which today has at several points, and it shows a printer at two places on the bottom edge where today shows one.
