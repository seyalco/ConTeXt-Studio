// English is the first catalog. Keep interface direction separate from document direction.
// A translation can implement this same shape without changing the document schema.
export const en = {
  brand: "ConTeXt Studio",
  tagline: "A quieter place to make beautiful documents",
  save: "Save changes",
  saved: "All changes saved",
  unsaved: "Unsaved changes",
  saving: "Saving…",
  loading: "Loading…",
  build: "Build PDF ↗",
  building: "Building…",
  workspace: "YOUR WORKSPACE",
  writing: "Writing",
  templates: "Template",
  skills: "Skills",
  writingSubtitle: "Books & content",
  templatesSubtitle: "Design & setup",
  skillsSubtitle: "Instructions for AI",
  newBook: "+ New book",
  newSourceBook: "New source book",
  newTemplate: "+ New template",
  newSkill: "+ New skill",
  untitled: "Untitled",
  desk: "Writing desk",
  deskDescription: "Your books, their words, and the ideas behind them.",
  designDescription:
    "Shape the design once. Let your books focus on their words.",
  skillDescription: "Write reusable instructions for future AI workflows.",
  write: "Write",
  editSource: "Edit source",
  generated: "Generated ConTeXt",
  paragraph: "Paragraph",
  chapter: "Chapter",
  section: "Section",
  bold: "Bold",
  italic: "Italic",
  quote: "Quote",
  undo: "Undo",
  redo: "Redo",
};
export type Messages = { [K in keyof typeof en]: string };
export const messages: Messages = en;
export const interfaceDirection: "ltr" | "rtl" = "ltr";
