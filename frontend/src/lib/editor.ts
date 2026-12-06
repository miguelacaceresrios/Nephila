import { EditorView } from "@codemirror/view";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { tags } from "@lezer/highlight";

// Resaltado de Markdown: títulos en negrita y sin subrayado, para que el
// único subrayado del editor sea el de los problemas de la revisión.
export const markdownHighlight = syntaxHighlighting(
  HighlightStyle.define([
    { tag: tags.heading1, fontWeight: "800", color: "#1f2328", fontSize: "1.15em" },
    { tag: tags.heading2, fontWeight: "800", color: "#1f2328", fontSize: "1.08em" },
    { tag: [tags.heading3, tags.heading4, tags.heading5, tags.heading6], fontWeight: "800", color: "#1f2328" },
    { tag: tags.strong, fontWeight: "700" },
    { tag: tags.emphasis, fontStyle: "italic" },
    { tag: tags.strikethrough, textDecoration: "line-through" },
    { tag: tags.link, color: "#0969da" },
    { tag: tags.url, color: "#57606a" },
    { tag: tags.monospace, color: "#953800" },
    { tag: tags.quote, color: "#57606a" },
    { tag: [tags.processingInstruction, tags.contentSeparator], color: "#a87a10" },
    { tag: tags.comment, color: "#8b949e", fontStyle: "italic" },
  ]),
);

// Tema del editor: claro, con los bordes y el celeste de la interfaz.
export const editorTheme = EditorView.theme({
  "&": {
    height: "100%",
    fontSize: "14px",
    backgroundColor: "#fff",
  },
  ".cm-scroller": {
    fontFamily: 'ui-monospace, "Cascadia Code", Consolas, monospace',
    lineHeight: "1.6",
  },
  ".cm-content": { padding: "12px 0" },
  ".cm-gutters": {
    backgroundColor: "#f6f7f8",
    color: "#a3a9b0",
    borderRight: "2px solid #eceef0",
  },
  ".cm-activeLine": { backgroundColor: "rgba(52, 182, 228, 0.06)" },
  ".cm-activeLineGutter": { backgroundColor: "rgba(52, 182, 228, 0.12)", color: "#4d545c" },
  "&.cm-focused": { outline: "none" },
  "&.cm-focused .cm-cursor": { borderLeftColor: "#34b6e4", borderLeftWidth: "2px" },
  "&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection": {
    backgroundColor: "rgba(52, 182, 228, 0.22)",
  },
});
