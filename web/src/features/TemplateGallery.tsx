import { defaultGeneralComponents } from "../generalComponents";
import { emptyDocument, type Book, type Template } from "../types";

export type StarterPresetID = "monograph" | "academic" | "bilingual";

const uid = () => crypto.randomUUID();

export function buildPresetTemplateAndBook(kind: StarterPresetID): {
  template: Template;
  book: Book;
  firstPageID: string;
} {
  const templateID = uid();
  const bookID = uid();
  const pageID = uid();

  if (kind === "academic") {
    const template: Template = {
      id: templateID,
      name: "Academic & Technical Report",
      workflow: ["languages", "layout", "fonts", "cover", "components", "formulas", "references"],
      languages: [{ id: "en", name: "English", code: "en", direction: "ltr", typography: "" }],
      outputs: [
        { id: "print", name: "Journal A4", paper_size: "A4", layout: "" },
        { id: "reading", name: "Compact A5", paper_size: "A5", layout: "" },
      ],
      setups: {
        layout: "\\setuplayout[topspace=20mm,backspace=22mm,width=middle,height=middle,header=8mm,footer=10mm]\n\\setupwhitespace[medium]\n\\setuppagenumbering[location={footer,middle}]\n",
        typography: "\\setupbodyfont[modern,10.5pt]\n\\definecolor[AcadAccent][h=1D4E89]\n\\definecolor[AcadBg][h=F3F6FA]\n\\setuphead[chapter][style=\\bfc,color=AcadAccent,number=yes]\n\\setuphead[section][style=\\bfa,color=AcadAccent,number=yes]\n\\setuphead[subsection][style=\\bf,number=yes]\n",
        components: "",
        cover: "",
        references: "",
      },
      general_components: defaultGeneralComponents(),
      components: [
        {
          id: "theorem",
          name: "Theorem / Note",
          kind: "text",
          source: "\\blank[medium]\\framed[width=\\textwidth,align=normal,frame=off,leftframe=on,rulethickness=2pt,framecolor=AcadAccent,background=color,backgroundcolor=AcadBg,offset=3mm]{#1}\\blank[medium]",
        },
        {
          id: "euler",
          name: "Euler identity",
          kind: "formula",
          source: "e^{i\\pi} + 1 = 0",
        },
      ],
      assets: [],
      author_defaults: { name: "", organization: "", email: "" },
      cover_defaults: {
        enabled: true,
        title: "Technical Report",
        subtitle: "Structured Methodology & Findings",
        author: "",
        date: "2026",
      },
    };
    const book: Book = {
      id: bookID,
      title: "Technical Report",
      template_id: templateID,
      entry_id: "en",
      output_id: "print",
      author: { name: "", organization: "", email: "" },
      entries: [
        {
          id: "en",
          name: "English",
          language_id: "en",
          cover: structuredClone(template.cover_defaults),
          sections: [
            {
              id: pageID,
              title: "Introduction & Scope",
              kind: "chapter",
              format: "structured",
              document: {
                type: "doc",
                content: [
                  {
                    type: "paragraph",
                    content: [{ type: "text", text: "State your research question, architectural context, and reproducible assumptions here." }],
                  },
                  {
                    type: "component_text",
                    attrs: { component_id: "theorem", label: "Theorem / Note" },
                    content: [{ type: "text", text: "Key invariant: content and mathematical semantics remain decoupled from page geometry." }],
                  },
                ],
              },
            },
          ],
        },
      ],
    };
    return { template, book, firstPageID: pageID };
  }

  if (kind === "bilingual") {
    const faPageID = uid();
    const template: Template = {
      id: templateID,
      name: "Bilingual EN + Persian RTL Studio",
      workflow: ["languages", "layout", "fonts", "cover", "components"],
      direction_setups: {
        ltr: "\\setupalign[l2r]\n",
        rtl: "\\setupdirections[bidi=global,method=one]\n\\setupalign[r2l]\n",
      },
      languages: [
        { id: "en", name: "English", code: "en", direction: "ltr", typography: "" },
        { id: "fa", name: "فارسی", code: "fa", direction: "rtl", typography: "% Upload & attach Vazirmatn in Template -> Fonts for full Persian shaping.\n" },
      ],
      outputs: [
        { id: "reading", name: "Reading copy (A5)", paper_size: "A5", layout: "" },
        { id: "print", name: "Print copy (A4)", paper_size: "A4", layout: "" },
      ],
      setups: {
        layout: "\\setuplayout[topspace=18mm,backspace=18mm,width=middle,height=middle]\n\\setupwhitespace[medium]\n",
        typography: "\\setupbodyfont[modern,11pt]\n\\definecolor[StudioAccent][h=274982]\n\\setuphead[chapter][style=\\bfc,color=StudioAccent,number=no]\n",
        components: "",
        cover: "",
        references: "",
      },
      general_components: defaultGeneralComponents(),
      components: [
        {
          id: "note",
          name: "Callout box",
          kind: "text",
          source: "\\blank[medium]\\framed[width=\\textwidth,align=normal,frame=on,framecolor=StudioAccent,offset=3mm]{#1}\\blank[medium]",
        },
      ],
      assets: [],
      author_defaults: { name: "", organization: "", email: "" },
      cover_defaults: {
        enabled: true,
        title: "Bilingual Edition",
        subtitle: "Independent English & Persian Manuscripts",
        author: "",
        date: "2026",
      },
    };
    const book: Book = {
      id: bookID,
      title: "Bilingual Studio Book",
      template_id: templateID,
      entry_id: "en",
      output_id: "reading",
      author: { name: "", organization: "", email: "" },
      entries: [
        {
          id: "en",
          name: "English",
          language_id: "en",
          cover: structuredClone(template.cover_defaults),
          sections: [
            {
              id: pageID,
              title: "Chapter One",
              kind: "chapter",
              format: "structured",
              document: {
                type: "doc",
                content: [
                  {
                    type: "paragraph",
                    content: [{ type: "text", text: "Switch between English and فارسی language tabs above to edit each language manuscript independently while sharing one template." }],
                  },
                ],
              },
            },
          ],
        },
        {
          id: "fa",
          name: "فارسی",
          language_id: "fa",
          cover: {
            enabled: true,
            title: "نسخهٔ دوزبانه استودیو",
            subtitle: "مدیریت مستقل متن فارسی و انگلیسی با یک قالب مشترک",
            author: "",
            date: "۱۴۰۵",
          },
          sections: [
            {
              id: faPageID,
              title: "فصل اول: آغاز نوشتن",
              kind: "chapter",
              format: "structured",
              document: {
                type: "doc",
                content: [
                  {
                    type: "paragraph",
                    content: [{ type: "text", text: "در بخش Template → Fonts می‌توانید فونت فارسی دلخواه (مانند وزیرمتن) را بارگذاری و متصل کنید تا خروجی PDF فارسی با حروف‌چینی دقیق تولید شود." }],
                  },
                ],
              },
            },
          ],
        },
      ],
    };
    return { template, book, firstPageID: pageID };
  }

  // Default: Literary / Minimal Monograph
  const template: Template = {
    id: templateID,
    name: "Literary Monograph",
    workflow: ["languages", "layout", "fonts", "cover", "components"],
    languages: [{ id: "en", name: "English", code: "en", direction: "ltr", typography: "" }],
    outputs: [
      { id: "reading", name: "Trade Paperback (A5)", paper_size: "A5", layout: "" },
      { id: "print", name: "Proof Sheet (A4)", paper_size: "A4", layout: "" },
    ],
    setups: {
      layout: "\\setuplayout[topspace=18mm,backspace=18mm,width=middle,height=middle,header=6mm,footer=10mm]\n\\setupindenting[yes,medium]\n\\setupwhitespace[none]\n\\setuppagenumbering[location={footer,middle}]\n",
      typography: "\\setupbodyfont[modern,11pt]\n\\setupinterlinespace[line=15pt]\n\\setuphead[chapter][style=\\bfc,number=no,before={\\blank[3*big]},after={\\blank[2*big]}]\n",
      components: "",
      cover: "",
      references: "",
    },
    general_components: defaultGeneralComponents(),
    components: [],
    assets: [],
    author_defaults: { name: "", organization: "", email: "" },
    cover_defaults: {
      enabled: true,
      title: "Untitled Monograph",
      subtitle: "A quiet literary layout",
      author: "",
      date: "2026",
    },
  };
  const book: Book = {
    id: bookID,
    title: "Untitled Monograph",
    template_id: templateID,
    entry_id: "en",
    output_id: "reading",
    author: { name: "", organization: "", email: "" },
    entries: [
      {
        id: "en",
        name: "English",
        language_id: "en",
        cover: structuredClone(template.cover_defaults),
        sections: [
          {
            id: pageID,
            title: "Chapter I",
            kind: "chapter",
            format: "structured",
            document: emptyDocument(),
          },
        ],
      },
    ],
  };
  return { template, book, firstPageID: pageID };
}

export function TemplateGallery({
  onSelectPreset,
  onBlank,
  onClose,
}: {
  onSelectPreset: (kind: StarterPresetID) => void;
  onBlank: () => void;
  onClose: () => void;
}) {
  return (
    <div className="studio-modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="gallery-heading">
      <div className="panel stage-form studio-modal wide">
        <div className="modal-head">
          <div>
            <span className="eyebrow">STUDIO STARTER GALLERY</span>
            <h2 id="gallery-heading">Start a new book &amp; template</h2>
          </div>
          <button type="button" className="button secondary" onClick={onClose}>
            Close
          </button>
        </div>
        <p className="helper">
          Choose a curated ConTeXt Studio layout preset or start from an empty
          design. Your existing books and templates remain untouched in this
          project.
        </p>
        <div className="preset-grid">
          <article className="preset-card">
            <span className="studio-pill subtle">LITERARY</span>
            <h3>Literary Monograph</h3>
            <p>
              Classic indented prose, generous margins, quiet chapter openings,
              and A5/A4 book profiles.
            </p>
            <button
              type="button"
              className="button primary"
              onClick={() => onSelectPreset("monograph")}
            >
              Use Literary Monograph
            </button>
          </article>
          <article className="preset-card">
            <span className="studio-pill subtle">TECHNICAL</span>
            <h3>Academic &amp; Technical Report</h3>
            <p>
              Numbered chapters and sections, A4 journal proportions, Theorem /
              Note callout block, and math formulas.
            </p>
            <button
              type="button"
              className="button primary"
              onClick={() => onSelectPreset("academic")}
            >
              Use Technical Report
            </button>
          </article>
          <article className="preset-card">
            <span className="studio-pill subtle">MULTILINGUAL · RTL/LTR</span>
            <h3>Bilingual EN + Persian RTL</h3>
            <p>
              Pre-bound LTR and RTL direction setups with independent English
              and فارسی writing entries sharing one design.
            </p>
            <button
              type="button"
              className="button primary"
              onClick={() => onSelectPreset("bilingual")}
            >
              Use Bilingual Studio
            </button>
          </article>
          <article className="preset-card">
            <span className="studio-pill subtle">FROM SCRATCH</span>
            <h3>Blank Minimal Template</h3>
            <p>
              Clean slate with standard text controls and zero custom blocks so
              you can craft every rule yourself.
            </p>
            <button
              type="button"
              className="button secondary"
              onClick={onBlank}
            >
              Start Blank Template
            </button>
          </article>
        </div>
      </div>
    </div>
  );
}
