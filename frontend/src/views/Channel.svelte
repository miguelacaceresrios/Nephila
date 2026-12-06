<script lang="ts">
  import { scale } from "svelte/transition";
  import type { Repo } from "../lib/api";
  import ReadmePreview from "../components/ReadmePreview.svelte";

  // Pantalla de canal: el README completo antes de entrar a editar.
  let { repo, onMenu, onEdit }: { repo: Repo; onMenu: () => void; onEdit: () => void } = $props();
</script>

<svelte:window onkeydown={(e) => e.key === "Escape" && onMenu()} />

<section in:scale={{ start: 0.6, duration: 260 }}>
  <div class="screen">
    <header>
      <h1>{repo.name}</h1>
      <span title={repo.readme}>{repo.path}</span>
      {#if repo.issues > 0}
        <span class="issues {repo.worst}">
          {repo.issues} {repo.issues === 1 ? "problema" : "problemas"} · se ven al editar
        </span>
      {/if}
    </header>
    <div class="scroll">
      <ReadmePreview {repo} />
    </div>
  </div>
  <footer>
    <button class="big-button" onclick={onMenu}>Menú</button>
    <button class="big-button" onclick={onEdit}>Editar</button>
  </footer>
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 28px 48px 28px;
    gap: 24px;
  }

  .screen {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: var(--tile);
    overflow: hidden;
  }

  header {
    display: flex;
    align-items: baseline;
    gap: 16px;
    padding: 14px 28px;
    border-bottom: 3px solid #eceef0;
    background: linear-gradient(#fafbfc, #f1f3f5);
  }

  h1 {
    margin: 0;
    font-size: 26px;
    font-weight: 800;
  }

  header span {
    color: var(--ink-soft);
    font-size: 13px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  header .issues {
    margin-left: auto;
    flex: none;
    font-weight: 700;
    color: #5b7a93;
  }

  header .issues.warning {
    color: #a87a10;
  }

  header .issues.error {
    color: #c0392b;
  }

  .scroll {
    flex: 1;
    overflow: auto;
    padding: 8px 40px;
  }

  footer {
    display: flex;
    justify-content: center;
    gap: 48px;
  }
</style>
