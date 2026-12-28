<script lang="ts">
  import { EditorState } from "@codemirror/state";
  import { EditorView, lineNumbers } from "@codemirror/view";
  import { MergeView } from "@codemirror/merge";
  import { markdown } from "@codemirror/lang-markdown";
  import { editorTheme } from "../lib/editor";

  // El diff que el usuario aprueba antes de escribir al disco (regla 3).
  let {
    original,
    edited,
    saving,
    error,
    onConfirm,
    onCancel,
  }: {
    original: string;
    edited: string;
    saving: boolean;
    error: string;
    onConfirm: () => void;
    onCancel: () => void;
  } = $props();

  let host: HTMLElement;

  $effect(() => {
    const readOnly = [
      lineNumbers(),
      markdown(),
      EditorView.lineWrapping,
      EditorView.editable.of(false),
      EditorState.readOnly.of(true),
      editorTheme,
    ];
    const view = new MergeView({
      a: { doc: original, extensions: readOnly },
      b: { doc: edited, extensions: readOnly },
      parent: host,
      collapseUnchanged: { margin: 3, minSize: 6 },
      gutter: true,
    });
    return () => view.destroy();
  });
</script>

<svelte:window onkeydown={(e) => e.key === "Escape" && !saving && onCancel()} />

<div class="backdrop">
  <div class="dialog" role="dialog" aria-modal="true" aria-labelledby="diff-title">
    <header>
      <h2 id="diff-title">Revisa los cambios</h2>
      <div class="legend"><span>En disco</span><span>Con tus cambios</span></div>
    </header>
    <div class="merge" bind:this={host}></div>
    {#if error}
      <p class="error">{error}</p>
    {/if}
    <footer>
      <button class="big-button" onclick={onCancel} disabled={saving}>Seguir editando</button>
      <button class="big-button primary" onclick={onConfirm} disabled={saving}>
        {saving ? "Guardando…" : "Guardar en disco"}
      </button>
    </footer>
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 20;
    display: grid;
    grid-template-rows: minmax(0, 1fr); /* sin esto, un README largo empuja los botones fuera */
    place-items: center;
    padding: 32px;
    background: rgba(60, 66, 74, 0.35);
  }

  .dialog {
    display: flex;
    flex-direction: column;
    gap: 16px;
    width: min(1200px, 100%);
    height: 100%;
    padding: 20px 24px;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: #fff;
    box-shadow: 0 16px 40px rgba(0, 0, 0, 0.2);
  }

  header {
    display: grid;
    gap: 8px;
  }

  h2 {
    margin: 0;
    font-size: 24px;
  }

  .legend {
    display: grid;
    grid-template-columns: 1fr 1fr;
    color: var(--ink-soft);
    font-weight: 700;
  }

  .merge {
    flex: 1;
    min-height: 0;
    overflow: auto;
    border: 2px solid #eceef0;
    border-radius: 8px;
  }

  .error {
    margin: 0;
    color: #a33a35;
    font-weight: 600;
  }

  footer {
    display: flex;
    justify-content: center;
    gap: 32px;
  }

  .primary:not(:disabled) {
    border-color: var(--accent);
  }
</style>
