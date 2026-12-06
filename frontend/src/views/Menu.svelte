<script lang="ts">
  import { fly } from "svelte/transition";
  import type { Repo } from "../lib/api";
  import Tile from "../components/Tile.svelte";
  import Thumbnail from "../components/Thumbnail.svelte";
  import BottomBar from "../components/BottomBar.svelte";

  let {
    channels,
    onTemplates,
    onChannel,
  }: {
    channels: Repo[];
    onTemplates: () => void;
    onChannel: (repo: Repo) => void;
  } = $props();

  const PER_PAGE = 12; // 4 × 3

  // Los canales fijos van primero, como los de sistema.
  type Slot =
    | { kind: "templates" }
    | { kind: "blocks" }
    | { kind: "repo"; repo: Repo }
    | { kind: "empty" };

  const slots = $derived<Slot[]>([
    { kind: "templates" },
    { kind: "blocks" },
    ...channels.map((repo) => ({ kind: "repo" as const, repo })),
  ]);
  const pages = $derived(Math.max(1, Math.ceil(slots.length / PER_PAGE)));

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
              <div class="system templates">
                <span class="label">Plantillas</span>
              </div>
            </Tile>
          {:else if slot.kind === "blocks"}
            <Tile disabled title="Bloques (pronto)" onclick={() => {}}>
              <div class="system blocks">
                <span class="label">Bloques</span>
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

  <BottomBar />
</main>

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

  /* Canales fijos */
  .system {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: flex-end;
    padding: 10% 9%;
  }

  .templates {
    background:
      radial-gradient(circle at 85% 20%, rgba(255, 255, 255, 0.35) 0 18%, transparent 19%),
      linear-gradient(135deg, #e0b23a, var(--gold) 60%, #a87a10);
  }

  .blocks {
    background: linear-gradient(135deg, #8fd0ea, #3d9fc9);
  }

  .label {
    font-size: clamp(14px, 1.6vw, 24px);
    font-weight: 800;
    color: #fff;
    text-shadow: 0 1px 3px rgba(0, 0, 0, 0.25);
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
    background: var(--gold);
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
