<script lang="ts">
  import { onMount } from "svelte";
  import { fade } from "svelte/transition";
  import { EditorView, basicSetup } from "codemirror";
  import { keymap } from "@codemirror/view";
  import { Prec } from "@codemirror/state";
  import { markdown } from "@codemirror/lang-markdown";
  import { languages } from "@codemirror/language-data";
  import { setDiagnostics } from "@codemirror/lint";
  import {
    ApiError,
    fetchReadmeSource,
    lintMarkdown,
    renderMarkdown,
    saveReadme,
    type Issue,
    type Repo,
  } from "../lib/api";
  import { applyFixes, goToLine, toDiagnostics } from "../lib/lint";
  import IssuePanel from "../components/IssuePanel.svelte";
  import { buildReadme, forgetReadme } from "../lib/readme";
  import { editorTheme, markdownHighlight } from "../lib/editor";
  import Toolbox from "../components/Toolbox.svelte";
  import DiffDialog from "../components/DiffDialog.svelte";

  let {
    repo,
    onBack,
    onSaved,
  }: {
    repo: Repo;
    onBack: () => void;
    onSaved: (path: string, saved: { modified: number; readme: string }) => void;
  } = $props();

  // Lo que hay en disco (según lo último que leímos o guardamos) y lo editado.
  let original = $state("");
  let text = $state("");
  let loadedModified = $state(0);
  const dirty = $derived(text !== original);

  let status = $state<"loading" | "ready" | "error">("loading");
  let error = $state("");
  let showDiff = $state(false);
  let saving = $state(false);
  let saveError = $state("");
  let confirmLeave = $state(false);

  // Resultado de la última revisión y el texto exacto sobre el que se hizo
  // (los arreglos solo valen para ese texto).
  let issues = $state<Issue[]>([]);
  let linted = "";

  // El panel de ayudas. Un repo sin README empieza por elegir plantilla.
  const isNew = $derived(!repo.readme);
  // svelte-ignore state_referenced_locally
  let tab = $state<"ideas" | "blocks" | "templates" | "banner">(repo.readme ? "ideas" : "templates");
  let showTools = $state(true);

  let editorHost: HTMLElement;
  let previewHost: HTMLElement;
  let previewScroll: HTMLElement;
  let view: EditorView | undefined;

  // El README cambió en disco por otro programa mientras lo editábamos.
  const changedOutside = $derived(
    status === "ready" && !saving && repo.modified !== undefined && repo.modified !== loadedModified,
  );

  async function load() {
    status = "loading";
    try {
      const src = await fetchReadmeSource(repo.path);
      original = text = src.markdown;
      loadedModified = src.modified;
      setDoc(src.markdown);
      showPreview(src.html);
      status = "ready";
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
      status = "error";
    }
  }

  function setDoc(doc: string) {
    if (!view) return;
    view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: doc } });
  }

  // Inserta un bloque en su propio párrafo: ni parte la línea del cursor ni
  // queda pegado a lo de antes o después.
  function insert(markdown: string, where: "cursor" | "top") {
    if (!view) return;
    const doc = view.state.doc;
    const line = doc.lineAt(where === "top" ? 0 : view.state.selection.main.head);
    const at = where === "top" ? 0 : line.text.trim() ? line.to : line.from;
    const previous = doc.sliceString(0, at);
    const next = doc.sliceString(at);
    const before = previous.trim() ? "\n".repeat(Math.max(0, 2 - /\n*$/.exec(previous)![0].length)) : "";
    const after = next.trim() ? "\n".repeat(Math.max(0, 2 - /^\n*/.exec(next)![0].length)) : next ? "" : "\n";
    const body = markdown.trim();
    view.dispatch({
      changes: { from: at, insert: before + body + after },
      selection: { anchor: at + before.length, head: at + before.length + body.length },
      scrollIntoView: true,
    });
    view.focus();
  }

  function replaceAll(markdown: string) {
    setDoc(markdown);
    view?.dispatch({ selection: { anchor: 0 }, scrollIntoView: true });
    view?.focus();
  }

  // ---- Vista previa en vivo ----

  function showPreview(html: string) {
    const top = previewScroll.scrollTop;
    previewHost.replaceChildren(buildReadme(html, repo).fragment);
    previewScroll.scrollTop = top;
  }

  let timer: ReturnType<typeof setTimeout> | undefined;
  let seq = 0;
  function schedulePreview() {
    clearTimeout(timer);
    timer = setTimeout(async () => {
      const mine = ++seq;
      const snapshot = text;
      try {
        const [html, found] = await Promise.all([renderMarkdown(snapshot), lintMarkdown(repo.path, snapshot)]);
        if (mine !== seq) return;
        showPreview(html);
        showIssues(snapshot, found);
      } catch {
        // si falla, se queda lo anterior; el siguiente cambio reintenta
      }
    }, 150);
  }

  // ---- Revisión ----

  function showIssues(snapshot: string, found: Issue[]) {
    if (!view || view.state.doc.toString() !== snapshot) return;
    linted = snapshot;
    issues = found;
    view.dispatch(setDiagnostics(view.state, toDiagnostics(view, snapshot, found)));
  }

  function fix(list: Issue[]) {
    if (view && !applyFixes(view, linted, list)) schedulePreview();
    view?.focus();
  }

  // El scroll del editor arrastra al de la vista previa, en proporción.
  function syncScroll() {
    if (!view) return;
    const s = view.scrollDOM;
    const max = s.scrollHeight - s.clientHeight;
    const ratio = max > 0 ? s.scrollTop / max : 0;
    previewScroll.scrollTop = ratio * (previewScroll.scrollHeight - previewScroll.clientHeight);
  }

  // ---- Guardar ----

  function openDiff() {
    if (!dirty || status !== "ready") return;
    saveError = "";
    showDiff = true;
  }

  async function confirmSave() {
    saving = true;
    saveError = "";
    try {
      const saved = await saveReadme(repo.path, text, loadedModified);
      original = text;
      loadedModified = saved.modified;
      forgetReadme(repo.path);
      onSaved(repo.path, saved);
      showDiff = false;
    } catch (e) {
      saveError =
        e instanceof ApiError && e.status === 409
          ? "El README cambió en disco desde que lo abriste. No se guardó nada: recárgalo para ver la versión nueva."
          : `No se pudo guardar: ${e instanceof Error ? e.message : String(e)}`;
    } finally {
      saving = false;
    }
  }

  function leave() {
    if (dirty) confirmLeave = true;
    else onBack();
  }

  onMount(() => {
    view = new EditorView({
      parent: editorHost,
      extensions: [
        Prec.high(keymap.of([{ key: "Mod-s", preventDefault: true, run: () => (openDiff(), true) }])),
        basicSetup,
        markdown({ codeLanguages: languages }),
        Prec.high(markdownHighlight),
        EditorView.lineWrapping,
        editorTheme,
        EditorView.updateListener.of((u) => {
          if (!u.docChanged) return;
          text = u.state.doc.toString();
          schedulePreview();
        }),
        EditorView.domEventHandlers({ scroll: () => syncScroll() }),
      ],
    });
    load().then(() => view?.focus());
    return () => {
      clearTimeout(timer);
      view?.destroy();
    };
  });

  // Los enlaces de la vista previa no navegan; los externos los abre main.go.
  function previewClick(e: MouseEvent) {
    const a = (e.target as Element).closest?.("a[href]");
    if (a && !/^https?:/i.test(a.getAttribute("href") ?? "")) e.preventDefault();
  }
</script>

<svelte:window
  onbeforeunload={(e) => {
    if (dirty) e.preventDefault();
  }}
/>

<section in:fade={{ duration: 180 }}>
  <header>
    <h1>{repo.name}</h1>
    <span class="state" class:dirty>{dirty ? "Cambios sin guardar" : isNew ? "Sin README todavía" : "Guardado"}</span>
    <button class="tools" aria-expanded={showTools} onclick={() => (showTools = !showTools)}>
      {showTools ? "Ocultar ayudas" : "Mostrar ayudas"}
    </button>
  </header>

  {#if changedOutside}
    <div class="banner">
      <span>
        El README cambió fuera de Nephila.
        {#if dirty}Si lo recargas, pierdes tus cambios.{/if}
      </span>
      <button onclick={load}>Recargar</button>
    </div>
  {/if}

  {#if status === "error"}
    <p class="error">No pude abrir el README: {error}</p>
  {/if}

  <div class="panes" class:hidden={status === "error"} class:wide={!showTools}>
    {#if showTools}
      <Toolbox {repo} {text} bind:tab onInsert={insert} onReplace={replaceAll} />
    {/if}
    <div class="pane left">
      <div class="editor" bind:this={editorHost}></div>
      <IssuePanel
        {issues}
        onGo={(line) => view && goToLine(view, line)}
        onFix={(issue) => fix([issue])}
        onFixAll={() => fix(issues)}
      />
    </div>
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <div class="pane preview" bind:this={previewScroll} onclick={previewClick}>
      <article class="markdown-body" bind:this={previewHost}></article>
    </div>
  </div>

  <footer>
    <button class="big-button" onclick={leave}>Menú</button>
    <button class="big-button" onclick={openDiff} disabled={!dirty || status !== "ready"} title="Ctrl+S">
      Guardar
    </button>
  </footer>
</section>

{#if showDiff}
  <DiffDialog
    {original}
    edited={text}
    {saving}
    error={saveError}
    onConfirm={confirmSave}
    onCancel={() => {
      showDiff = false;
      view?.focus();
    }}
  />
{/if}

{#if confirmLeave}
  <div class="backdrop">
    <div class="confirm" role="alertdialog" aria-modal="true" aria-labelledby="leave-title">
      <h2 id="leave-title">Tienes cambios sin guardar</h2>
      <p>Si sales ahora, se pierden. El README en disco no cambia.</p>
      <div class="actions">
        <button class="big-button" onclick={() => (confirmLeave = false)}>Seguir editando</button>
        <button class="big-button" onclick={onBack}>Descartar</button>
      </div>
    </div>
  </div>
{/if}

<style>
  section {
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 20px 32px 24px;
    gap: 14px;
  }

  header {
    display: flex;
    align-items: baseline;
    gap: 16px;
  }

  h1 {
    margin: 0;
    font-size: 26px;
    font-weight: 800;
  }

  .state {
    color: var(--ink-soft);
    font-weight: 700;
  }

  .state.dirty {
    color: var(--gold);
  }

  .banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 10px 16px;
    border-left: 4px solid var(--gold);
    background: #fff8e6;
    font-weight: 600;
  }

  .banner button {
    padding: 6px 16px;
    border: 2px solid var(--tile-border);
    border-radius: 8px;
    background: #fff;
    font-weight: 700;
  }

  .panes {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: 320px minmax(0, 1fr) minmax(0, 1fr);
    gap: 16px;
  }

  .panes.wide {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }

  .tools {
    margin-left: auto;
    padding: 6px 14px;
    border: 2px solid var(--tile-border);
    border-radius: 8px;
    background: #fff;
    font-weight: 700;
  }

  @media (max-width: 1080px) {
    .panes {
      grid-template-columns: 290px minmax(0, 1fr);
    }

    .panes:not(.wide) .preview {
      display: none;
    }
  }

  .hidden {
    display: none;
  }

  .pane {
    min-height: 0;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: #fff;
    overflow: hidden;
  }

  .left {
    display: grid;
    grid-template-rows: minmax(0, 1fr) auto;
  }

  .left :global(.panel) {
    max-height: 34vh;
  }

  .editor {
    min-height: 0;
  }

  .editor :global(.cm-editor) {
    height: 100%;
  }

  .preview {
    overflow: auto;
    padding: 8px 28px 32px;
  }

  .preview .markdown-body {
    font-family: -apple-system, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif;
    user-select: text;
  }

  .error {
    color: #a33a35;
    font-weight: 600;
  }

  footer {
    display: flex;
    justify-content: center;
    gap: 48px;
  }

  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 20;
    display: grid;
    place-items: center;
    background: rgba(60, 66, 74, 0.35);
  }

  .confirm {
    display: grid;
    gap: 8px;
    padding: 28px 32px;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: #fff;
    text-align: center;
  }

  .confirm h2 {
    margin: 0;
  }

  .confirm p {
    margin: 0 0 12px;
    color: var(--ink-soft);
  }

  .actions {
    display: flex;
    gap: 24px;
  }
</style>
