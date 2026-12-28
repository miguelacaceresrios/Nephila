<script lang="ts">
  import { fly } from "svelte/transition";
  import type { Repo } from "../lib/api";
  import Tile from "../components/Tile.svelte";
  import Thumbnail from "../components/Thumbnail.svelte";
  import BottomBar from "../components/BottomBar.svelte";
  import Panel from "../components/Panel.svelte";
  import Settings from "../components/Settings.svelte";

  let {
    channels,
    missing,
    onTemplates,
    onChannel,
    onRoots,
  }: {
    channels: Repo[];
    missing: number; // repos sin README
    onTemplates: () => void;
    onChannel: (repo: Repo) => void;
    onRoots: () => void; // cambiaron las carpetas
  } = $props();

  const PER_PAGE = 12; // 4 × 3

  // El canal fijo va primero, como los de sistema.
  type Slot =
    | { kind: "templates" }
    | { kind: "repo"; repo: Repo }
    | { kind: "empty" };

  const slots = $derived<Slot[]>([
    { kind: "templates" },
    ...channels.map((repo) => ({ kind: "repo" as const, repo })),
  ]);
  const pages = $derived(Math.max(1, Math.ceil(slots.length / PER_PAGE)));

  // Los que tienen problemas, del peor al menos grave.
  const WEIGHT = { error: 0, warning: 1, info: 2 };
  const pending = $derived(
    channels
      .filter((r) => r.issues > 0)
      .sort((a, b) => WEIGHT[a.worst ?? "info"] - WEIGHT[b.worst ?? "info"] || b.issues - a.issues),
  );
  let panel = $state<"" | "settings" | "board">("");
  const close = () => (panel = "");

  let page = $state(0);
  let dir = $state(1);

  const visible = $derived.by(() => {
    const out = slots.slice(page * PER_PAGE, (page + 1) * PER_PAGE);
    while (out.length < PER_PAGE) out.push({ kind: "empty" });
    return out;
  });

  function go(delta: number) {
    const next = page + delta;
    if (next < 0 || next >= pages) return;
    dir = delta;
    page = next;
  }
</script>

<svelte:window
  onkeydown={(e) => {
    if (panel) return;
    if (e.key === "ArrowRight") go(1);
    if (e.key === "ArrowLeft") go(-1);
  }}
/>

<main>
  <div class="stage">
    {#if page > 0}
      <button class="arrow prev" aria-label="Página anterior" onclick={() => go(-1)}></button>
    {/if}

    {#key page}
      <div class="grid" in:fly={{ x: 120 * dir, duration: 260 }}>
        {#each visible as slot, i (i)}
          {#if slot.kind === "templates"}
            <Tile onclick={onTemplates} title="Plantillas">
              <div class="templates">
                <svg viewBox="0 0 160 90" aria-hidden="true">
                  {#each [108, 94, 80] as x, i (x)}
                    <g transform="translate({x} {12 + i * 6}) scale(0.9)">
                      <rect width="46" height="58" rx="4" />
                      <path class="title" d="M8 12h18" />
                      <path d="M8 24h30M8 33h30M8 42h20" />
                    </g>
                  {/each}
                </svg>
                <span class="name">Plantillas</span>
              </div>
            </Tile>
          {:else if slot.kind === "repo"}
            <Tile onclick={() => onChannel(slot.repo)} title={slot.repo.path}>
              <div class="repo">
                <Thumbnail repo={slot.repo} />
                <span class="name">{slot.repo.name}</span>
                {#if slot.repo.issues > 0}
                  <span
                    class="fold {slot.repo.worst}"
                    title="{slot.repo.issues} {slot.repo.issues === 1 ? 'problema' : 'problemas'}"
                    ><b>{slot.repo.issues}</b></span
                  >
                {/if}
              </div>
            </Tile>
          {:else}
            <Tile />
          {/if}
        {/each}
      </div>
    {/key}

    {#if page < pages - 1}
      <button class="arrow next" aria-label="Página siguiente" onclick={() => go(1)}></button>
    {/if}
  </div>

  <BottomBar
    pending={pending.length}
    onSettings={() => (panel = "settings")}
    onBoard={() => (panel = "board")}
  />
</main>

{#if panel === "settings"}
  <Settings onClose={close} onChange={onRoots} />
{:else if panel === "board"}
  <Panel title="Pendientes" onClose={close}>
    {#if pending.length === 0}
      <p>Ningún README tiene problemas.</p>
    {:else}
      <ul class="board">
        {#each pending as repo (repo.path)}
          <li>
            <button onclick={() => onChannel(repo)}>
              <b class={repo.worst}>{repo.issues}</b>
              {repo.name}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
    {#if missing > 0}
      <button class="missing" onclick={onTemplates}>
        {missing === 1 ? "Hay 1 repo" : `Hay ${missing} repos`} sin README. Crearlo desde una plantilla
      </button>
    {/if}
  </Panel>
{/if}

<style>
  main {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .stage {
    position: relative;
    flex: 1;
    display: grid;
    place-items: center;
    padding: 32px 72px 0;
    min-height: 0;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 18px 16px;
    width: min(100%, calc((100vh - 260px) * 16 / 9 * 4 / 3));
  }

  /* Canal fijo: las hojas de las plantillas, en los colores de la app */
  .templates {
    position: absolute;
    inset: 0;
    text-align: left;
    background: linear-gradient(#ffffff, #e2f3fb);
  }

  .templates svg {
    width: 100%;
    height: 100%;
  }

  .templates rect {
    fill: #fff;
    stroke: var(--accent);
    stroke-width: 1.6;
  }

  .templates path {
    fill: none;
    stroke: var(--tile-border);
    stroke-width: 3;
    stroke-linecap: round;
  }

  .templates .title {
    stroke: var(--accent);
    stroke-width: 5;
  }

  .templates .name {
    padding-top: 0;
    background: none;
  }

  .board {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .board button {
    display: flex;
    align-items: center;
    gap: 14px;
    width: 100%;
    padding: 10px 4px;
    border: none;
    border-bottom: 2px solid #eceef0;
    background: none;
    font-size: 18px;
    font-weight: 700;
    text-align: left;
  }

  .board button:hover {
    background: #eef8fc;
  }

  .board b {
    min-width: 28px;
    color: #4f7f9f;
    text-align: right;
  }

  .board b.warning {
    color: #b0561d;
  }

  .board b.error {
    color: #c23b36;
  }

  .missing {
    margin-top: 16px;
    padding: 0;
    border: none;
    background: none;
    color: #14749b;
    font-weight: 700;
    text-align: left;
    text-decoration: underline;
  }

  /* Canal de un repo: miniatura del README con el nombre encima, abajo. */
  .repo {
    position: absolute;
    inset: 0;
    text-align: left;
  }

  .name {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    padding: 18% 8% 6%;
    background: linear-gradient(rgba(255, 255, 255, 0), rgba(255, 255, 255, 0.96) 45%, #fff);
    font-size: clamp(12px, 1.25vw, 19px);
    font-weight: 800;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* Esquina doblada con el número de problemas (regla 5: nada de badges). */
  .fold {
    position: absolute;
    top: 0;
    right: 0;
    width: 22%;
    aspect-ratio: 1;
    clip-path: polygon(0 0, 100% 0, 100% 100%);
    background: #8fb0c9;
  }

  .fold.warning {
    background: var(--warn);
  }

  .fold.error {
    background: #d9534f;
  }

  .fold b {
    position: absolute;
    top: 9%;
    right: 9%;
    color: #fff;
    font-size: clamp(10px, 0.95vw, 15px);
    font-weight: 800;
  }

    /* Flechas laterales */
  .arrow {
    position: absolute;
    top: 50%;
    width: 44px;
    height: 64px;
    margin-top: -32px;
    border: none;
    background: none;
    transition: transform 0.15s;
  }

  .arrow::before {
    content: "";
    position: absolute;
    inset: 12px;
    background: var(--accent);
    filter: drop-shadow(0 0 4px var(--accent-glow));
  }

  .arrow:hover {
    transform: scale(1.15);
  }

  .next {
    right: 14px;
  }

  .next::before {
    clip-path: polygon(15% 0, 100% 50%, 15% 100%);
  }

  .prev {
    left: 14px;
  }

  .prev::before {
    clip-path: polygon(85% 0, 0 50%, 85% 100%);
  }
</style>
