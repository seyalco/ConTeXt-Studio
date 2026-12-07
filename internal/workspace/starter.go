package workspace

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"
)

const (
	StarterAssetID   = "a1b2c3d4e5f60718293a4b5c6d7e8f90.png"
	StarterAssetName = "studio-architecture.png"
)

var (
	starterAssetOnce sync.Once
	starterAssetData []byte
)

// StarterAssetPNG returns a crisp, deterministically generated editorial diagram
// plate (PNG) seeded into new Studio projects so the author sees a real figure
// in both the writing desk and compiled PDFs out of the box.
func StarterAssetPNG() []byte {
	starterAssetOnce.Do(func() {
		const w, h = 720, 340
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		paper := color.RGBA{R: 244, G: 247, B: 251, A: 255}
		grid := color.RGBA{R: 219, G: 227, B: 238, A: 255}
		ink := color.RGBA{R: 28, G: 45, B: 70, A: 255}
		accent := color.RGBA{R: 48, G: 98, B: 168, A: 255}
		teal := color.RGBA{R: 35, G: 126, B: 146, A: 255}
		ochre := color.RGBA{R: 204, G: 136, B: 68, A: 255}
		cardBg := color.RGBA{R: 255, G: 255, B: 255, A: 255}

		fillRect := func(x0, y0, x1, y1 int, c color.RGBA) {
			for y := max(0, y0); y < min(h, y1); y++ {
				for x := max(0, x0); x < min(w, x1); x++ {
					img.SetRGBA(x, y, c)
				}
			}
		}
		strokeRect := func(x0, y0, x1, y1, t int, c color.RGBA) {
			fillRect(x0, y0, x1, y0+t, c)
			fillRect(x0, y1-t, x1, y1, c)
			fillRect(x0, y0, x0+t, y1, c)
			fillRect(x1-t, y0, x1, y1, c)
		}
		fillCircle := func(cx, cy, r float64, c color.RGBA) {
			for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
				for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
					if x < 0 || x >= w || y < 0 || y >= h {
						continue
					}
					dx, dy := float64(x)-cx, float64(y)-cy
					if math.Sqrt(dx*dx+dy*dy) <= r {
						img.SetRGBA(x, y, c)
					}
				}
			}
		}
		strokeCircle := func(cx, cy, r, thickness float64, c color.RGBA) {
			for y := int(cy - r - thickness - 1); y <= int(cy+r+thickness+1); y++ {
				for x := int(cx - r - thickness - 1); x <= int(cx+r+thickness+1); x++ {
					if x < 0 || x >= w || y < 0 || y >= h {
						continue
					}
					dx, dy := float64(x)-cx, float64(y)-cy
					d := math.Sqrt(dx*dx + dy*dy)
					if math.Abs(d-r) <= thickness/2 {
						img.SetRGBA(x, y, c)
					}
				}
			}
		}

		// Paper surface + subtle blueprint grid
		fillRect(0, 0, w, h, paper)
		for x := 24; x < w; x += 24 {
			fillRect(x, 0, x+1, h, grid)
		}
		for y := 24; y < h; y += 24 {
			fillRect(0, y, w, y+1, grid)
		}
		strokeRect(12, 12, w-12, h-12, 2, grid)

		// Three studio pipeline cards: Writing (Sections) -> Template (Setups) -> Outputs (PDF)
		cards := []struct {
			x0, x1 int
			bar    color.RGBA
		}{
			{44, 224, accent},
			{270, 450, teal},
			{496, 676, ochre},
		}
		for idx, card := range cards {
			fillRect(card.x0+4, 68, card.x1+4, 276, grid)
			fillRect(card.x0, 64, card.x1, 272, cardBg)
			strokeRect(card.x0, 64, card.x1, 272, 2, ink)
			fillRect(card.x0, 64, card.x1, 74, card.bar)

			// Mock typographic bars inside each card
			fillRect(card.x0+20, 96, card.x1-50, 108, ink)
			fillRect(card.x0+20, 120, card.x1-24, 126, grid)
			fillRect(card.x0+20, 134, card.x1-36, 140, grid)
			fillRect(card.x0+20, 148, card.x1-28, 154, grid)

			if idx == 0 {
				fillRect(card.x0+20, 174, card.x1-20, 222, paper)
				fillRect(card.x0+20, 174, card.x0+25, 222, accent)
				fillRect(card.x0+34, 188, card.x1-40, 194, ink)
				fillRect(card.x0+34, 202, card.x1-55, 208, grid)
			} else if idx == 1 {
				cx, cy := float64(card.x0+card.x1)/2, 212.0
				strokeCircle(cx, cy, 34, 2.2, teal)
				strokeCircle(cx, cy, 20, 1.8, accent)
				fillCircle(cx+22, cy-16, 7, ochre)
			} else {
				// Stylized typeset spread preview
				fillRect(card.x0+24, 172, card.x0+84, 248, paper)
				strokeRect(card.x0+24, 172, card.x0+84, 248, 2, ochre)
				fillRect(card.x0+96, 172, card.x1-24, 248, paper)
				strokeRect(card.x0+96, 172, card.x1-24, 248, 2, ink)
				fillCircle(float64(card.x1-46), 210, 14, ochre)
			}
		}

		// Connecting flow arrows between cards
		fillRect(224, 166, 270, 170, ink)
		fillCircle(247, 168, 5, accent)
		fillRect(450, 166, 496, 170, ink)
		fillCircle(473, 168, 5, teal)

		var buf bytes.Buffer
		_ = png.Encode(&buf, img)
		starterAssetData = buf.Bytes()
	})
	return append([]byte(nil), starterAssetData...)
}

// Starter is copied into new projects; existing user documents are never replaced.
func Starter() Workspace {
	w := Default()
	b, t := &w.Books[0], &w.Templates[0]
	b.Title = "Welcome to ConTeXt Studio"
	t.Name = "Studio Editorial — Field Guide"
	b.Author = Author{
		Name:         "ConTeXt Studio",
		Organization: "Editorial Typography Press",
		Email:        "studio@example.org",
	}
	t.AuthorDefaults = b.Author
	defaultFields := map[string]string{
		"edition": "STUDIO SHOWCASE · EDITION 01",
		"series":  "ConTeXt Studio Publishing System",
	}
	b.Entries[0].Cover = Cover{
		Enabled:  true,
		Title:    "Ideas into Living Pages",
		Subtitle: "Structured writing, reusable components, and deterministic ConTeXt LMTX typesetting",
		Author:   "ConTeXt Studio",
		Date:     "2026 · A5 & A4 MULTI-PROFILE",
	}
	t.CoverDefaults = Cover{
		Enabled:  true,
		Title:    "Ideas into Living Pages",
		Subtitle: "Structured writing, reusable components, and deterministic ConTeXt LMTX typesetting",
		Author:   "ConTeXt Studio",
		Date:     "2026 · A5 & A4 MULTI-PROFILE",
		Fields:   defaultFields,
	}
	t.Workflow = append(DefaultWorkflow(), "formulas", "metapost", "references", "media")
	t.Folders = []AssetFolder{
		{ID: "figures", Name: "figures"},
	}
	t.AssetFolders = map[string]string{
		StarterAssetID: "figures",
	}
	t.Setups.Layout = `\setuplayout[topspace=16mm,backspace=16mm,width=middle,height=middle,header=7mm,footer=8mm]
\setupwhitespace[medium]
\setupindenting[no]
\setuppagenumbering[location={footer,right}]
\setupheadertexts[ConTeXt Studio][Editorial Field Guide]
\setupheader[style=\tfx,color=LabMuted]
\setupfooter[style=\tfx,color=LabMuted]
`
	t.Setups.Typography = `\setupbodyfont[modern,10pt]
\definecolor[LabInk][h=182B42]
\definecolor[LabAccent][h=2B5B9E]
\definecolor[LabTeal][h=237E92]
\definecolor[LabGold][h=C8843E]
\definecolor[LabMuted][h=5D6E82]
\definecolor[LabPaper][h=F2F5FA]
\definecolor[LabWarmPaper][h=FBF6EF]
\setupcolors[textcolor=LabInk]
\setuphead[chapter][style=\bfc,color=LabAccent,number=no,before={\blank[big]},after={\blank[medium]}]
\setuphead[section][style=\bfa,color=LabInk,number=no,before={\blank[medium]},after={\blank[small]}]
\setuphead[subsection][style=\bf,color=LabMuted,number=no]
\setupinteraction[state=start,color=LabAccent]
`
	t.Setups.Cover = `\unexpanded\def\LabCover#1#2#3#4#5{%
\startstandardmakeup
\noindent{\ss\bf\color[LabAccent]{\getvariable{labcover}{edition}}}\par
\blank[2*big]
{\definedfont[SerifBold at 30pt]\setupinterlinespace[line=36pt]\color[LabInk]{#1}\par}
\blank[medium]
{\tfa\color[LabMuted]{#2}\par}
\blank[2*big]
\startMPcode
numeric w, h; w := \the\textwidth; h := w * 0.46;
fill unitsquare xscaled w yscaled h withcolor (0.949, 0.961, 0.980);
draw unitsquare xscaled w yscaled h withpen pencircle scaled 0.8 withcolor (0.82, 0.86, 0.92);
for i=0 upto 8:
  draw (0, h*(0.10 + i*0.08)) .. (w*0.42, h*(0.88 - i*0.07)) .. (w, h*(0.16 + i*0.075))
    withpen pencircle scaled 1.3 withcolor (0.17, 0.36, 0.62);
endfor;
for j=1 upto 3:
  draw fullcircle scaled (h*(0.24*j)) shifted (w*0.74, h*0.52)
    withpen pencircle scaled 0.9 withcolor (0.14, 0.49, 0.57);
endfor;
fill fullcircle scaled (h*0.26) shifted (w*0.74, h*0.52) withcolor (0.78, 0.52, 0.24);
\stopMPcode
\blank[2*big]
{\ss\tfb\color[LabInk]{#3}\par}
\blank[small]
{\tfx\color[LabMuted]{\getvariable{labcover}{series} \quad\textbullet\quad #4}\par}
\vfill
{\ss\tfx\color[LabMuted]{WRITING DESK \quad/\quad TEMPLATE STUDIO \quad/\quad CONDITIONAL TAGS \quad/\quad LMTX ENGINE}\par}
\stopstandardmakeup}
`
	t.Components = []Component{
		{
			ID:     "idea",
			Name:   "Idea card",
			Kind:   "text",
			Source: `\blank[medium]\framed[width=\textwidth,align=normal,frame=off,leftframe=on,rulethickness=2.5pt,framecolor=LabAccent,background=color,backgroundcolor=LabPaper,offset=3.5mm]{\color[LabInk]{#1}}\blank[medium]`,
		},
		{
			ID:     "takeaway",
			Name:   "Key takeaway",
			Kind:   "text",
			Source: `\blank[medium]\framed[width=\textwidth,align=normal,frame=on,rulethickness=0.6pt,framecolor=LabGold,background=color,backgroundcolor=LabWarmPaper,offset=3.5mm]{{\ss\bf\color[LabGold]{STUDIO NOTE — }}\color[LabInk]{#1}}\blank[medium]`,
		},
		{
			ID:     "energy",
			Name:   "Energy equation",
			Kind:   "formula",
			Source: `E = m c^2 \qquad\text{and}\qquad \int_{\Omega} (\nabla \cdot \mathbf{F})\,\mathrm{d}V = \oint_{\partial\Omega} \mathbf{F}\cdot\mathrm{d}\mathbf{S}`,
		},
		{
			ID:     "golden",
			Name:   "Golden proportion",
			Kind:   "formula",
			Source: `\varphi = \frac{1 + \sqrt{5}}{2} \approx 1.618034 \qquad \left(\frac{a+b}{a} = \frac{a}{b} = \varphi\right)`,
		},
		{
			ID:   "orbits",
			Name: "Generative orbits",
			Kind: "metapost",
			Source: `numeric u; u := 1cm;
for i=0 upto 6:
  draw fullcircle xscaled (2.2u + i*0.38u) yscaled (1.05u + i*0.24u) rotated (i*11)
    withpen pencircle scaled 0.85 withcolor (0.17, 0.36, 0.62);
endfor;
fill fullcircle scaled 0.34u withcolor (0.78, 0.52, 0.24);`,
		},
		{
			ID:   "grid",
			Name: "Typographic canon",
			Kind: "metapost",
			Source: `numeric w, h; w := 9.6cm; h := 4.4cm;
fill unitsquare xscaled w yscaled h withcolor (0.95, 0.965, 0.985);
draw unitsquare xscaled w yscaled h withpen pencircle scaled 0.9 withcolor (0.15, 0.27, 0.44);
draw (w*0.5, 0) -- (w*0.5, h) withpen pencircle scaled 0.8 withcolor (0.55, 0.63, 0.73);
draw unitsquare xscaled (w*0.34) yscaled (h*0.68) shifted (w*0.09, h*0.18) withpen pencircle scaled 1.1 withcolor (0.17, 0.36, 0.62);
draw unitsquare xscaled (w*0.34) yscaled (h*0.68) shifted (w*0.57, h*0.18) withpen pencircle scaled 1.1 withcolor (0.17, 0.36, 0.62);
draw (0,0) -- (w*0.5, h) dashed evenly withcolor (0.78, 0.52, 0.24);
draw (w*0.5, h) -- (w, 0) dashed evenly withcolor (0.78, 0.52, 0.24);`,
		},
	}
	b.References = []Reference{
		{
			ID:     "ref-hagen",
			Title:  "ConTeXt LMTX & LuaMetaTeX Reference Manual",
			Author: "Hans Hagen (Pragma ADE)",
			Year:   "2026",
			URL:    "https://pragma-ade.com",
		},
		{
			ID:     "ref-bringhurst",
			Title:  "The Elements of Typographic Style",
			Author: "Robert Bringhurst",
			Year:   "2012",
			URL:    "",
		},
	}

	paragraph := func(nodes ...Node) Node {
		return Node{Type: "paragraph", Content: nodes}
	}
	txt := func(s string) Node { return Node{Type: "text", Text: s} }
	bold := func(s string) Node { return Node{Type: "text", Text: s, Marks: []Mark{{Type: "strong"}}} }
	italic := func(s string) Node { return Node{Type: "text", Text: s, Marks: []Mark{{Type: "em"}}} }
	cite := func(id string) Node { return Node{Type: "citation", Attrs: &Attributes{ReferenceID: id}} }
	component := func(id, label string) Node {
		return Node{Type: "component", Attrs: &Attributes{ComponentID: id, Label: label}}
	}
	card := func(id, label, text string) Node {
		return Node{Type: "component_text", Attrs: &Attributes{ComponentID: id, Label: label}, Content: []Node{txt(text)}}
	}

	b.Entries[0].Sections = []Section{
		{
			ID:     "body",
			Level:  1,
			Title:  "A studio for living books",
			Kind:   "chapter",
			Format: "structured",
			Document: &Node{Type: "doc", Content: []Node{
				paragraph(
					txt("Welcome to "),
					bold("ConTeXt Studio"),
					txt(" — a calm publishing workspace where structured writing meets deterministic book design. Rhythm, proportion, and reusable building blocks turn raw notes into a publication worth reading "),
					cite("ref-bringhurst"),
					txt("."),
				),
				card("idea", "Idea card", "Start right here: click inside any paragraph or this Idea card to edit the text. Your words stay clean and portable in section/en/, while every visual rule lives in Template."),
				paragraph(
					txt("Unlike rigid word processors or raw code trees, ConTeXt Studio mirrors a real component-local project on disk: "),
					italic("Sections"),
					txt(" hold ordered pages per language, "),
					italic("Setups"),
					txt(" hold design rules and conditional tag overrides, "),
					italic("Sources"),
					txt(" organize figures and fonts, and "),
					italic("Outputs"),
					txt(" retain every compiled PDF variant."),
				),
				{Type: "heading", Attrs: &Attributes{Level: 2}, Content: []Node{txt("Mathematics & reusable building blocks")}},
				paragraph(
					txt("Every button in the Custom toolbar above comes straight from the active template. Edit a formula or MetaPost component once in Template Studio and every occurrence across the book updates automatically "),
					cite("ref-hagen"),
					txt(":"),
				),
				component("energy", "Energy equation"),
				card("takeaway", "Key takeaway", "Try inserting an Idea card, Key takeaway, Golden proportion, or Generative orbits block anywhere on this page using the toolbar above."),
			}},
		},
		{
			ID:     "rhythm",
			Level:  2,
			Title:  "Page proportion & typographic canon",
			Kind:   "section",
			Format: "structured",
			Document: &Node{Type: "doc", Content: []Node{
				paragraph(
					txt("This page sits nested at the "),
					bold("Section"),
					txt(" level under Chapter 1. Use the Chapter -> Section selectors above the editor (or Customize levels) to organize deep multi-part books up to eight levels without coupling navigation depth to PDF heading styles."),
				),
				component("grid", "Typographic canon"),
				paragraph(
					txt("Proportional geometry keeps margins harmonious whether you compile an intimate "),
					bold("Reading copy (A5)"),
					txt(" or a wide "),
					bold("Print copy (A4)"),
					txt(":"),
				),
				component("golden", "Golden proportion"),
			}},
		},
		{
			ID:     "try-tags",
			Level:  1,
			Title:  "One manuscript, many editions",
			Kind:   "chapter",
			Format: "structured",
			Document: &Node{Type: "doc", Content: []Node{
				paragraph(
					txt("Figures, citations, and vector MetaPost graphics live side by side. The architectural plate below is an actual PNG resource stored in your project's "),
					bold("figures/"),
					txt(" asset folder:"),
				),
				{
					Type: "figure",
					Attrs: &Attributes{
						AssetID: StarterAssetID,
						Caption: "ConTeXt Studio architecture: Writing (Sections), Template (Setups), and Sandboxed Outputs.",
						Width:   90,
					},
				},
				paragraph(
					txt("And vector diagrams compiled directly by MetaPost stay razor-sharp at every zoom factor:"),
				),
				component("orbits", "Generative orbits"),
				card("idea", "Idea card", "Switch Compile tags in the left sidebar — try Theme -> Warm or Edition -> Annotated — then click Build PDF (or press Ctrl+Enter) to produce an independent edition from the exact same manuscript."),
				paragraph(
					txt("Ready to begin your own work? Click "),
					bold("+ New book"),
					txt(" in the sidebar to choose a clean starter, or open "),
					bold("Template"),
					txt(" to duplicate and customize this visual language. This Welcome showcase remains available anytime as a living reference."),
				),
			}},
		},
	}
	t.TagCategories = []TagCategory{
		{
			ID:   "theme",
			Name: "Theme",
			Tags: []Tag{
				{ID: "warm", Name: "Warm"},
				{ID: "slate", Name: "Editorial Slate"},
			},
		},
		{
			ID:   "edition",
			Name: "Edition",
			Tags: []Tag{
				{ID: "annotated", Name: "Annotated Draft"},
			},
		},
	}
	t.FileVariants = map[string][]FileVariant{
		"typography": {
			{
				ID:     "warm-type",
				Tags:   []string{"warm"},
				Source: t.Setups.Typography + "\\definecolor[LabAccent][h=A2522A]\n\\definecolor[LabPaper][h=FAF3EB]\n",
			},
			{
				ID:     "slate-type",
				Tags:   []string{"slate"},
				Source: t.Setups.Typography + "\\definecolor[LabAccent][h=1F3A52]\n\\definecolor[LabInk][h=101820]\n",
			},
		},
		"layout": {
			{
				ID:     "annotated-layout",
				Tags:   []string{"annotated"},
				Source: t.Setups.Layout + "\\setupheadertexts[ConTeXt Studio · ANNOTATED DRAFT][Confidential Review Copy]\n",
			},
		},
	}
	return w
}
