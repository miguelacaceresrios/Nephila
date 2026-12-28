<script lang="ts">
  import {
    fetchAssist,
    fetchTemplates,
    renderBanner,
    saveBanner,
    saveTemplate,
    type Assist,
    type Banner,
    type Repo,
    type Template,
  } from "../lib/api";

  // El panel para escribir: ideas, bloques, plantillas y banner.
  let {
    repo,
    text,
    tab = $bindable(),
    onInsert,
    onReplace,
  }: {
    repo: Repo;
    text: string;
    tab: Tab;
    onInsert: (markdown: string, where: "cursor" | "top") => void;
    onReplace: (markdown: string) => void;
  } = $props();

  type Tab = "ideas" | "blocks" | "templates" | "banner";
  const TABS: [Tab, string][] = [
    ["ideas", "Ideas"],
    ["blocks", "Bloques"],
    ["templates", "Plantillas"],
    ["banner", "Banner"],
  ];

  let lang = $state<"es" | "en">("es");
  let assist = $state<Assist | null>(null);
  let templates = $state<Template[]>([]);
  let error = $state("");
  let search = $state("");

  const say = (e: unknown) => (error = e instanceof Error ? e.message : String(e));

  // Las ideas dependen de lo que se va escribiendo: se piden al dejar de teclear.
  $effect(() => {
    const body = { repo: repo.path, markdown: text, lang };
    const id = setTimeout(() => fetchAssist(body).then((a) => (assist = a), say), assist ? 500 : 0);
    return () => clearTimeout(id);
  });

  const loadTemplates = () => fetchTemplates(repo.path).then((t) => (templates = t), say);
  $effect(() => {
    void loadTemplates();
  });

  const groups = $derived.by(() => {
    const term = search.trim().toLowerCase();
    const out = new Map<string, Assist["blocks"]>();
    for (const b of assist?.blocks ?? []) {
      if (term && !b.title.toLowerCase().includes(term)) continue;
      out.set(b.group, [...(out.get(b.group) ?? []), b]);
    }
    return [...out];
  });

  // La sugerida va primero; las del usuario, después; el resto en su orden.
  const shown = $derived(
    templates
      .filter((t) => t.lang === lang)
      .sort((a, b) => rank(a) - rank(b)),
  );
  const rank = (t: Template) => (t.own ? 1 : t.name === assist?.suggested ? 0 : 2);

  const blockBody = (id: string) => assist?.blocks.find((b) => b.id === id)?.body;

  // ---- Guardar como plantilla ----

  let templateName = $state("");
  let savedName = $state("");
  async function keepTemplate(e: SubmitEvent) {
    e.preventDefault();
    error = "";
    try {
      const t = await saveTemplate({ repo: repo.path, title: templateName, lang, markdown: text });
      savedName = t.title;
      templateName = "";
      await loadTemplates();
    } catch (e) {
      say(e);
    }
  }

  // ---- Banner ----

  const COLORS = ["#1f93c4", "#1b1f24", "#1e3f20", "#5b2a4e", "#8a3324", "#e9ebee"];
  const STYLES: [Banner["style"], string][] = [
    ["ondas", "Ondas"],
    ["bloques", "Cubos"],
    ["terminal", "Terminal"],
  ];
  let banner = $state<Banner>({ title: "", subtitle: "", style: "ondas", color: COLORS[0]! });
  let touched = false;
  let bannerURL = $state("");
  let bannerSaved = $state(false);

  $effect(() => {
    if (!assist || touched) return;
    touched = true;
    banner.title = assist.name;
    banner.subtitle = assist.description;
  });

  $effect(() => {
    const b = { ...banner };
    bannerSaved = false;
    if (tab !== "banner" || !b.title.trim()) return;
    const id = setTimeout(async () => {
      try {
        // Como imagen, un SVG no puede ejecutar nada.
        bannerURL = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(await renderBanner(b))}`;
        error = "";
      } catch (e) {
        say(e);
      }
    }, 150);
    return () => clearTimeout(id);
  });

  async function useBanner() {
    error = "";
    try {
      const path = await saveBanner(repo.path, { ...banner });
      if (!text.includes(path)) onInsert(`![${banner.title.trim().replace(/[[\]]/g, "")}](${path})\n\n`, "top");
      bannerSaved = true;
    } catch (e) {
      say(e);
    }
  }
</script>

<aside aria-label="Ayudas para escribir">
  <nav>
    {#each TABS as [id, label] (id)}
      <button class:active={tab === id} aria-pressed={tab === id} onclick={() => (tab = id)}>
        {label}{#if id === "ideas" && assist?.ideas.length}&nbsp;<span class="count">{assist.ideas.length}</span>{/if}
      </button>
    {/each}
  </nav>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <div class="body">
    {#if tab !== "banner" && tab !== "ideas"}
      <div class="row">
        {#if tab === "blocks"}
          <input type="search" placeholder="Buscar un bloque" aria-label="Buscar un bloque" bind:value={search} />
        {/if}
        <select aria-label="Idioma" bind:value={lang}>
          <option value="es">Español</option>
          <option value="en">English</option>
        </select>
      </div>
    {/if}

    {#if tab === "ideas"}
      {#if assist && assist.ideas.length === 0}
        <p class="hint">No le veo nada pendiente a este README.</p>
      {/if}
      {#each assist?.ideas ?? [] as idea (idea.id)}
        <div class="idea">
          <p>{idea.text}</p>
          {#if idea.block && blockBody(idea.block)}
            <button class="action" onclick={() => onInsert(blockBody(idea.block!)!, "cursor")}>Insertar donde está el cursor</button>
          {/if}
        </div>
      {/each}
    {:else if tab === "blocks"}
      {#each groups as [group, blocks] (group)}
        <h2>{group}</h2>
        <div class="blocks">
          {#each blocks as b (b.id)}
            <button title={b.body} onclick={() => onInsert(b.body, "cursor")}>{b.title}</button>
          {/each}
        </div>
      {:else}
        <p class="hint">Ningún bloque se llama así.</p>
      {/each}
    {:else if tab === "templates"}
      <p class="hint">
        {text.trim() ? "Reemplaza el texto del editor. Ctrl+Z lo devuelve, y el archivo no cambia hasta que guardes." : "Elige una para empezar. Viene con los datos de este repo."}
      </p>
      {#each shown as t (`${t.own}/${t.name}`)}
        <button class="card" onclick={() => onReplace(t.body)}>
          <strong>{t.title}</strong>
          {#if t.own}<em>Tuya</em>{:else if t.name === assist?.suggested}<em>Sugerida para este repo</em>{/if}
          <span>{t.description}</span>
        </button>
      {/each}
      {#if text.trim()}
        <form onsubmit={keepTemplate}>
          <label for="tpl">Guardar este README como plantilla</label>
          <div class="row">
            <input id="tpl" placeholder="Nombre" maxlength="60" bind:value={templateName} />
            <button class="action" disabled={!templateName.trim()}>Guardar</button>
          </div>
          {#if savedName}<p class="hint" role="status">«{savedName}» ya está en tu catálogo.</p>{/if}
        </form>
      {/if}
    {:else}
      {#if bannerURL}<img class="banner" src={bannerURL} alt="Vista previa del banner" />{/if}
      <label>Título <input maxlength="60" bind:value={banner.title} /></label>
      <label>Subtítulo <input maxlength="120" bind:value={banner.subtitle} /></label>
      <fieldset>
        <legend>Dibujo</legend>
        <div class="row">
          {#each STYLES as [id, label] (id)}
            <button class="choice" class:active={banner.style === id} aria-pressed={banner.style === id} onclick={() => (banner.style = id)}>{label}</button>
          {/each}
        </div>
      </fieldset>
      <fieldset>
        <legend>Color</legend>
        <div class="row">
          {#each COLORS as c (c)}
            <button class="swatch" class:active={banner.color === c} aria-pressed={banner.color === c} aria-label="Color {c}" style:background={c} onclick={() => (banner.color = c)}></button>
          {/each}
          <input type="color" aria-label="Otro color" bind:value={banner.color} />
        </div>
      </fieldset>
      <button class="action" disabled={!banner.title.trim()} onclick={useBanner}>Guardar en assets/ y ponerlo arriba</button>
      <p class="hint" role="status">
        {bannerSaved ? "Listo: assets/readme-banner.svg." : "Crea assets/readme-banner.svg dentro del repo."}
      </p>
    {/if}
  </div>
</aside>

<style>
  aside {
    display: grid;
    grid-template-rows: auto auto minmax(0, 1fr);
    min-height: 0;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: #fff;
    overflow: hidden;
  }

  nav {
    display: flex;
    border-bottom: 2px solid #eceef0;
    background: linear-gradient(#fafbfc, #f1f3f5);
  }

  nav button {
    flex: 1;
    padding: 11px 2px 8px;
    border: none;
    border-bottom: 3px solid transparent;
    background: none;
    font-size: 14px;
    font-weight: 700;
    color: #6b727a;
  }

  nav button.active {
    color: var(--ink);
    border-bottom-color: var(--accent);
  }

  .count {
    color: #14749b;
  }

  .body {
    grid-row: 3;
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 14px;
    overflow: auto;
  }

  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  h2 {
    margin: 8px 0 0;
    font-size: 14px;
    color: #14749b;
  }

  .blocks {
    display: grid;
    gap: 6px;
  }

  .blocks button,
  .card,
  .choice {
    border: 2px solid var(--tile-border);
    border-radius: 8px;
    background: #fff;
    text-align: left;
    padding: 8px 12px;
    font-weight: 700;
    color: var(--ink);
  }

  .blocks button:hover,
  .card:hover,
  .choice:hover,
  .choice.active {
    border-color: var(--accent);
    background: #f1fafd;
  }

  .card {
    display: grid;
    gap: 2px;
  }

  .card em {
    font-size: 12px;
    font-style: normal;
    color: #14749b;
  }

  .card span {
    font-size: 13px;
    font-weight: 500;
    color: #6b727a;
  }

  .idea {
    padding-bottom: 12px;
    border-bottom: 2px solid #eceef0;
  }

  .idea p {
    margin: 0 0 8px;
    font-weight: 600;
  }

  .action {
    padding: 8px 14px;
    border: none;
    border-radius: 8px;
    background: #14799c;
    color: #fff;
    font-weight: 700;
  }

  .action:disabled {
    background: #c4cad0;
  }

  .hint {
    margin: 0;
    font-size: 13px;
    color: #6b727a;
  }

  .error {
    margin: 0;
    padding: 8px 14px;
    background: #fbe3e1;
    color: #8a2a26;
    font-size: 13px;
    font-weight: 600;
  }

  form {
    display: grid;
    gap: 6px;
    margin-top: 6px;
    padding-top: 12px;
    border-top: 2px solid #eceef0;
  }

  label,
  legend {
    display: grid;
    gap: 4px;
    font-size: 13px;
    font-weight: 700;
  }

  fieldset {
    margin: 0;
    padding: 0;
    border: none;
  }

  legend {
    padding: 0 0 4px;
  }

  input:not([type="color"]),
  select {
    flex: 1;
    min-width: 0;
    padding: 7px 10px;
    border: 2px solid var(--tile-border);
    border-radius: 8px;
    background: #fff;
    font: inherit;
    font-weight: 500;
    color: var(--ink);
  }

  .banner {
    width: 100%;
    border-radius: 6px;
  }

  .swatch,
  input[type="color"] {
    width: 34px;
    height: 34px;
    padding: 0;
    border: 2px solid var(--tile-border);
    border-radius: 8px;
  }

  .swatch.active {
    outline: 3px solid var(--accent);
    outline-offset: 1px;
  }
</style>
