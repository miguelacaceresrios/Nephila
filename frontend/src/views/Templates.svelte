<script lang="ts">
  import { onMount } from "svelte";
  import { scale } from "svelte/transition";
  import { fetchTemplates, type Repo, type Template } from "../lib/api";

  let { missing, onMenu, onCreate }: { missing: Repo[]; onMenu: () => void; onCreate: (repo: Repo) => void } = $props();

  let tab = $state<"catalog" | "missing">("catalog");
  let lang = $state<"es" | "en">("es");
  let templates = $state<Template[]>([]);
  let selected = $state<string | null>(null);
  let error = $state("");

  const shown = $derived(templates.filter((t) => t.lang === lang));
  const current = $derived(shown.find((t) => t.name === selected) ?? null);

  onMount(async () => {
    try {
      templates = await fetchTemplates();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  });
</script>

<section in:scale={{ start: 0.92, duration: 220 }}>
  <header>
    <h1>Plantillas</h1>
    <nav>
      <button class:active={tab === "catalog"} onclick={() => (tab = "catalog")}>Catálogo</button>
      <button class:active={tab === "missing"} onclick={() => (tab = "missing")}>
        Sin README <span class="count">{missing.length}</span>
      </button>
    </nav>
    {#if tab === "catalog"}
      <div class="lang">
        <button class:active={lang === "es"} onclick={() => (lang = "es")}>ES</button>
        <button class:active={lang === "en"} onclick={() => (lang = "en")}>EN</button>
      </div>
    {/if}
  </header>

  <div class="body">
    {#if error}
      <p class="error">No pude leer las plantillas: {error}</p>
    {:else if tab === "catalog"}
      <div class="catalog">
        <div class="cards">
          {#each shown as t (`${t.own}/${t.name}`)}
            <button class="card" class:selected={t.name === selected} onclick={() => (selected = t.name)}>
              <strong>{t.title}</strong>
              <span>{t.description}</span>
            </button>
          {/each}
        </div>
        <div class="preview">
          {#if current}
            <h2>{current.title}</h2>
            <p class="sections">{(current.sections ?? []).join(", ")}</p>
            <pre>{current.body}</pre>
          {:else}
            <p class="hint">Elige una plantilla para ver su contenido.</p>
          {/if}
        </div>
      </div>
    {:else if missing.length === 0}
      <p class="hint">Todos los repos encontrados tienen README.</p>
    {:else}
      <ul class="missing">
        {#each missing as repo (repo.path)}
          <li>
            <div>
              <strong>{repo.name}</strong>
              <span>{repo.path}</span>
            </div>
            <button onclick={() => onCreate(repo)}>Crear README</button>
          </li>
        {/each}
      </ul>
    {/if}
  </div>

  <footer>
    <button class="big-button" onclick={onMenu}>Menú</button>
  </footer>
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 28px 48px 24px;
    gap: 20px;
  }

  header {
    display: flex;
    align-items: center;
    gap: 32px;
  }

  h1 {
    margin: 0;
    font-size: 34px;
    color: var(--warn);
  }

  /* Pestañas con subrayado, no pastillas. */
  nav,
  .lang {
    display: flex;
    gap: 4px;
  }

  nav button,
  .lang button {
    border: none;
    border-bottom: 3px solid transparent;
    background: none;
    padding: 6px 12px;
    font-size: 18px;
    font-weight: 700;
    color: var(--ink-soft);
  }

  nav button.active,
  .lang button.active {
    color: var(--ink);
    border-bottom-color: var(--accent);
  }

  .lang {
    margin-left: auto;
  }

  .count {
    color: var(--accent);
  }

  .body {
    flex: 1;
    min-height: 0;
  }

  .catalog {
    display: grid;
    grid-template-columns: minmax(260px, 1fr) 2fr;
    gap: 24px;
    height: 100%;
  }

  .cards {
    display: grid;
    align-content: start;
    gap: 12px;
    overflow: auto;
    padding: 6px;
  }

  .card {
    display: grid;
    gap: 4px;
    text-align: left;
    padding: 14px 16px;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: var(--tile);
    transition: border-color 0.15s, box-shadow 0.15s;
  }

  .card:hover,
  .card.selected {
    border-color: var(--accent);
    box-shadow: 0 0 0 4px var(--accent-glow);
  }

  .card strong {
    font-size: 19px;
  }

  .card span {
    color: var(--ink-soft);
    font-size: 14px;
  }

  .preview {
    overflow: auto;
    padding: 20px 24px;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: var(--tile);
    user-select: text;
  }

  .preview h2 {
    margin: 0 0 4px;
  }

  .sections {
    margin: 0 0 16px;
    color: var(--ink-soft);
  }

  pre {
    margin: 0;
    white-space: pre-wrap;
    font-family: ui-monospace, "Cascadia Code", Consolas, monospace;
    font-size: 13px;
    line-height: 1.5;
  }

  .hint,
  .error {
    color: var(--ink-soft);
    font-size: 18px;
  }

  .error {
    color: #a33a35;
  }

  .missing {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 10px;
    max-height: 100%;
    overflow: auto;
  }

  .missing li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 12px 16px;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: var(--tile);
  }

  .missing div {
    display: grid;
    min-width: 0;
  }

  .missing span {
    color: var(--ink-soft);
    font-size: 13px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    user-select: text;
  }

  .missing button {
    flex: none;
    padding: 8px 16px;
    border: 2px solid var(--tile-border);
    border-radius: 10px;
    background: #f4f5f7;
    font-weight: 700;
  }

  .missing button:hover {
    border-color: var(--accent);
  }

  footer {
    display: flex;
    justify-content: center;
  }
</style>
