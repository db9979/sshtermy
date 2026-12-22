package figure

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

func sheet(t *testing.T, out string, px float64, ms []*model) {
	const W, H = 236, 262
	n := 8
	im := image.NewRGBA(image.Rect(0, 0, W*n, H*((len(ms)+n-1)/n)))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{92, 116, 70, 255}), image.Point{}, draw.Src)
	for i, o := range ms {
		t0 := time.Now()
		p, fx, fy := o.render(view{yaw: 0.55, pitch: 0.30, px: px})
		_ = t0 //().Dx(), p.Bounds().Dy(), len(o.ps), time.Since(t0))
		x, y := i%n*W+W/2-int(fx), i/n*H+H-30-int(fy)
		draw.Draw(im, p.Bounds().Add(image.Pt(x, y)), p, image.Point{}, draw.Over)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
}

func TestSheet(t *testing.T) {
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		t.Skip()
	}
	var ids []string
	for id := range enemies {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if one := os.Getenv("ONLY"); one != "" {
		var ms []*model
		for _, id := range strings.Split(one, ",") {
			ms = append(ms, look(id)(Pose{}))
		}
		sheet(t, dir+"/nur.png", 118, ms)
		return
	}
	for k := 0; k < len(ids); k += 24 {
		var ms []*model
		for _, id := range ids[k:min(k+24, len(ids))] {
			ms = append(ms, look(id)(Pose{}))
		}
		t.Log(k/24, ids[k:min(k+24, len(ids))])
		sheet(t, fmt.Sprintf("%s/gegner%d.png", dir, k/24), 118, ms)
	}
	var hs []*model
	set := content.Get()
	i := 0
	for _, c := range set.Classes {
		l := content.Look{Race: set.Races[i%len(set.Races)].ID, Class: c.ID}
		i++
		for _, id := range c.Kit {
			if heroWeapon[id] != "" {
				l.Weapon = id
			}
			if id == "holzschild" || id == "fokuskristall" {
				l.Offhand = id
			}
		}
		hs = append(hs, human(heroBuild(l), Pose{}))
	}
	sheet(t, dir+"/helden.png", 130, hs)
}

func TestThings(t *testing.T) {
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		t.Skip()
	}
	var ms []*model
	for i, id := range Things() {
		t.Log(i, id)
		ms = append(ms, things[id](i))
	}
	sheet(t, dir+"/dinge.png", 135, ms)
}

// TestShow: ausgewählte Figuren groß, nur zum Ansehen.
func TestShow(t *testing.T) {
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		t.Skip()
	}
	const W, H, n = 440, 520, 5
	im := image.NewRGBA(image.Rect(0, 0, W*n, H*2))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{54, 52, 48, 255}), image.Point{}, draw.Src)
	ps := []Pic{
		Hero(content.Look{Race: "mensch", Class: "krieger", Weapon: "langschwert", Offhand: "holzschild", Head: "eisenhelm"}, 420, false, Pose{}),
		Hero(content.Look{Race: "elf", Class: "magier", Weapon: "kampfstab"}, 400, false, Pose{}),
		Hero(content.Look{Race: "zwerg", Class: "klingensturm", Weapon: "streitaxt", Offhand: "rundschild"}, 440, false, Pose{}),
	}
	for _, id := range []string{"werwolf", "waldtroll", "wolf", "skelett", "mumie", "lindwurm", "todesritter"} {
		px := map[string]float64{"waldtroll": 340, "wolf": 560, "lindwurm": 330, "werwolf": 350, "todesritter": 350}[id]
		if px == 0 {
			px = 410
		}
		p, _ := Enemy(id, px, false, Pose{})
		ps = append(ps, p)
	}
	for i, p := range ps {
		x, y := i%n*W+W/2-p.Img.Bounds().Dx()/2, i/n*H+H-40-int(p.Y)
		draw.Draw(im, p.Img.Bounds().Add(image.Pt(x, y)), p.Img, image.Point{}, draw.Over)
	}
	f, err := os.Create(dir + "/gross.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
}

func TestBuildings(t *testing.T) {
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		t.Skip()
	}
	for i, k := range []string{"haus", "taverne", "schmiede", "laden", "tempel", "turm", "gildenhaus"} {
		p := Building(k, 5+i%3, 0, i != 0, i, 60)
		f, err := os.Create(fmt.Sprintf("%s/h_%d.png", dir, i))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, p.Img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

// TestGear: getragene Ausrüstung und besondere Stücke, nur zum Ansehen.
func TestGear(t *testing.T) {
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		t.Skip()
	}
	mk := func(race, class, weapon, off, head, body, hands, feet string, rar int, uniq ...string) *model {
		l := content.Look{Race: race, Class: class, Weapon: weapon, Offhand: off, Head: head, Body: body, Hands: hands, Feet: feet, Worn: true}
		for i := range l.Marks {
			l.Marks[i].Rar = rar
			if i < len(uniq) {
				l.Marks[i].Uniq = uniq[i]
			}
		}
		return human(heroBuild(l), Pose{})
	}
	sheet(t, dir+"/ausruestung.png", 140, []*model{
		mk("mensch", "krieger", "dolch", "", "", "", "", "", 0),
		mk("mensch", "krieger", "kurzschwert", "holzschild", "lederkappe", "gambeson", "lederhandschuhe", "lederstiefel", 0),
		mk("mensch", "krieger", "langschwert", "rundschild", "eisenhelm", "kettenhemd", "lederhandschuhe", "reisestiefel", 2),
		mk("mensch", "krieger", "langschwert", "turmschild", "visierhelm", "plattenruestung", "panzerhandschuhe", "eisenstiefel", 3),
		mk("mensch", "krieger", "zweihaender", "", "visierhelm", "schuppenpanzer", "panzerhandschuhe", "eisenstiefel", 4),
		mk("zwerg", "schurke", "saebel", "", "", "beschlagenes_leder", "", "lederstiefel", 1),
		mk("elf", "waldlaeufer", "langbogen", "", "", "lederruestung", "lederhandschuhe", "reisestiefel", 4),
		mk("elf", "magier", "runenstab", "", "", "magierrobe", "", "lederstiefel", 4),
		mk("elf", "magier", "kampfstab", "", "salzkrone", "magierrobe", "", "", 7, "erster_zweig", "", "", "aschemantel"),
		mk("mensch", "krieger", "langschwert", "turmschild", "stirnreif", "schuppenpanzer", "panzerhandschuhe", "reisestiefel", 7, "morgenrot", "spiegelwall", "salzkrone", "drachenherz", "koenigsfaust", "windlaeufer"),
		mk("orkblut", "berserker", "grossaxt", "", "", "", "", "", 7, "weltenspalter"),
		mk("mensch", "eidritter", "kriegshammer", "rundschild", "eisenhelm", "kettenhemd", "panzerhandschuhe", "eisenstiefel", 5, "salzbrecher", "ww_schild", "ww_helm", "ww_hemd"),
	})
}

// TestFinishes: jedes einzigartige Stück mit sichtbarem Platz hat sein
// eigenes Aussehen, und kein Name ist verschrieben.
func TestFinishes(t *testing.T) {
	known := map[string]bool{}
	for _, u := range content.Get().Items.Uniques {
		known[u.ID] = true
		if _, ok := uniqFinish[u.ID]; !ok {
			t.Errorf("%s hat kein eigenes Aussehen", u.ID)
		}
	}
	for id := range uniqFinish {
		if !known[id] {
			t.Errorf("%s gibt es nicht", id)
		}
	}
}

// itemIDs: alle Bilder aus bilder.json, zu denen es ein Modell geben muss.
func itemIDs() (ids []string) {
	for id := range content.Get().Sprites {
		switch pre, _, _ := strings.Cut(id, "/"); pre {
		case "i", "u", "m", "rw", "kd", "kf", "w":
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

func TestItems(t *testing.T) {
	for _, id := range itemIDs() {
		if o, _ := itemModel(id, content.Mark{}); o == nil || len(o.ps) == 0 {
			t.Errorf("%s: kein Modell", id)
		}
	}
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		return
	}
	ids := itemIDs()
	const n, W, H = 16, 120, 116
	im := image.NewRGBA(image.Rect(0, 0, n*W, (len(ids)+n-1)/n*H))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{44, 42, 50, 255}), image.Point{}, draw.Src)
	for i, id := range ids {
		p, ok := Item(id, content.Mark{}, W-14, H-14)
		if !ok {
			continue
		}
		b := p.Img.Bounds()
		draw.Draw(im, b.Add(image.Pt(i%n*W+(W-b.Dx())/2, i/n*H+(H-b.Dy())/2)), p.Img, image.Point{}, draw.Over)
	}
	f, err := os.Create(dir + "/sachen.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
}

// TestStances: Helden in der Haltung der großen Bilder, nur zum Ansehen.
func TestStances(t *testing.T) {
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		t.Skip()
	}
	im := image.NewRGBA(image.Rect(0, 0, 4*420, 2*560))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{58, 66, 80, 255}), image.Point{}, draw.Src)
	for i, l := range []content.Look{
		{Race: "elf", Class: "magier", Weapon: "runenstab"}, {Race: "mensch", Class: "krieger", Weapon: "langschwert", Offhand: "rundschild"},
		{Race: "zwerg", Class: "runenschmied", Weapon: "kriegshammer", Head: "eisenhelm"}, {Race: "elf", Class: "waldlaeufer", Weapon: "langbogen"},
		{Race: "mensch", Class: "eidritter", Weapon: "langschwert", Offhand: "turmschild"}, {Race: "orkblut", Class: "berserker", Weapon: "grossaxt"},
		{Race: "mensch", Class: "priester", Weapon: "kampfstab"}, {Race: "hoellenblut", Class: "paktierer"},
	} {
		p := HeroPortrait(l, 400, 540, false)
		b := p.Img.Bounds()
		draw.Draw(im, b.Add(image.Pt(i%4*420+(420-b.Dx())/2, i/4*560+550-b.Dy())), p.Img, image.Point{}, draw.Over)
	}
	f, err := os.Create(dir + "/haltung.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
}
