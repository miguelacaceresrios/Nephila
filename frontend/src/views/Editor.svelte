<script lang="ts">
  import { onMount } from "svelte";
  import { fade } from "svelte/transition";
  import { EditorView, basicSetup } from "codemirror";
  import { keymap } from "@codemirror/view";
  import { Prec } from "@codemirror/state";
  import { markdown } from "@codemirror/lang-markdown";
  import { languages } from "@codemirror/language-data";
  import { ApiError, fetchReadmeSource, renderMarkdown, saveReadme, type Repo } from "../lib/api";
  import { buildReadme, forgetReadme } from "../lib/readme";
  import { editorTheme } from "../lib/editor";
  import DiffDialog from "../components/DiffDialog.svelte";

  let {
    repo,
    onBack,
    onSaved,
  }: {
    repo: Repo;
    onBack: () => void;
    onSaved: (path: string, modified: number) => void;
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
      try {
        const html = await renderMarkdown(text);
        if (mine === seq) showPreview(html);
      } catch {
        // si falla un render se queda el anterior; el siguiente cambio reintenta
      }
    }, 150);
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
      const modified = await saveReadme(repo.path, text, loadedModified);
      original = text;
      loadedModified = modified;
      forgetReadme(repo.path);
      onSaved(repo.path, modified);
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
    <span class="state" class:dirty>{dirty ? "Cambios sin guardar" : "Guardado"}</span>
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

  <div class="panes" class:hidden={status === "error"}>
    <div class="pane editor" bind:this={editorHost}></div>
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <div class="pane preview" bind:this={previewScroll} onclick={previewClick}>
      <article class="markdown-body" bind:this={previewHost}></article>
    </div>
  </div>

  <footer>
    <button class="big-button" onclick={leave}>Canal</button>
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
    grid-template-columns: 1fr 1fr;
    gap: 16px;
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
