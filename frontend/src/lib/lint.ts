import type { ChangeSpec } from "@codemirror/state";
import type { EditorView } from "@codemirror/view";
import type { Diagnostic } from "@codemirror/lint";
import type { Edit, Issue } from "./api";

// Go cuenta en bytes UTF-8; CodeMirror, en unidades UTF-16 de JavaScript.
export function byteToIndex(text: string, byte: number): number {
  let b = 0;
  for (let i = 0; i < text.length; i++) {
    if (b >= byte) return i;
    const c = text.codePointAt(i)!;
    b += c < 0x80 ? 1 : c < 0x800 ? 2 : c < 0x10000 ? 3 : 4;
    if (c >= 0x10000) i++; // par sustituto: dos unidades, un carácter
  }
  return text.length;
}

function toChanges(text: string, edits: Edit[]): { from: number; to: number; insert: string }[] {
  return edits.map((e) => ({ from: byteToIndex(text, e.from), to: byteToIndex(text, e.to), insert: e.insert }));
}

// applyFixes aplica arreglos calculados sobre `linted`. Si el texto del
// editor ya no es ese (el usuario siguió escribiendo), no hace nada: los
// offsets no servirían. Las ediciones que se pisan con otra se saltan; la
// siguiente revisión las vuelve a ofrecer.
export function applyFixes(view: EditorView, linted: string, issues: Issue[]): boolean {
  if (view.state.doc.toString() !== linted) return false;
  const all = issues.flatMap((is) => (is.fix ? toChanges(linted, is.fix.edits) : []));
  all.sort((a, b) => a.from - b.from || a.to - b.to);
  const changes: ChangeSpec[] = [];
  let end = -1;
  for (const c of all) {
    if (c.from < end) continue;
    changes.push(c);
    end = c.to;
  }
  if (changes.length === 0) return false;
  view.dispatch({ changes, userEvent: "input.fix" });
  return true;
}

// toDiagnostics convierte los problemas en subrayados del editor (línea entera).
export function toDiagnostics(view: EditorView, linted: string, issues: Issue[]): Diagnostic[] {
  const doc = view.state.doc;
  return issues.map((is) => {
    const line = doc.line(Math.min(Math.max(is.line, 1), doc.lines));
    return {
      from: line.from,
      to: line.to,
      severity: is.severity,
      message: is.message,
      source: is.rule,
      actions: is.fix
        ? [{ name: is.fix.label, apply: (v: EditorView) => void applyFixes(v, linted, [is]) }]
        : [],
    };
  });
}

export function goToLine(view: EditorView, n: number) {
  const doc = view.state.doc;
  const line = doc.line(Math.min(Math.max(n, 1), doc.lines));
  view.dispatch({ selection: { anchor: line.from }, scrollIntoView: true });
  view.focus();
}
