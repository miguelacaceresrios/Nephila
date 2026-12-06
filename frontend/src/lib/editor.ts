import { EditorView } from "@codemirror/view";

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
