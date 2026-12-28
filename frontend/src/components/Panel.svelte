<script lang="ts">
  import type { Snippet } from "svelte";

  let { title, onClose, children }: { title: string; onClose: () => void; children: Snippet } = $props();

  let dialog: HTMLDialogElement;
  // showModal encierra el foco y cierra con Escape sin código propio.
  $effect(() => dialog.showModal());
</script>

<dialog bind:this={dialog} aria-label={title} onclose={onClose}>
  <h2>{title}</h2>
  <div class="content">{@render children()}</div>
  <button class="big-button" onclick={() => dialog.close()}>Volver</button>
</dialog>

<style>
  dialog {
    width: min(640px, calc(100vw - 48px));
    max-height: calc(100vh - 64px);
    padding: 24px 28px;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    color: var(--ink);
    box-shadow: 0 16px 40px rgba(0, 0, 0, 0.2);
  }

  dialog[open] {
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  dialog::backdrop {
    background: rgba(60, 66, 74, 0.35);
  }

  h2 {
    margin: 0;
    font-size: 26px;
  }

  .content {
    min-height: 0;
    overflow: auto;
  }

  .big-button {
    flex: none;
    align-self: center;
  }
</style>
