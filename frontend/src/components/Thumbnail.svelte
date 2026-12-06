<script lang="ts">
  import type { Repo } from "../lib/api";
  import { buildReadme, loadReadme } from "../lib/readme";

  // Miniatura del README: el mismo render que la pantalla de canal, a ancho
  // de página (PAGE px) y reducido a lo que mide el tile.
  let { repo }: { repo: Repo } = $props();

  const PAGE = 880;

  let frame: HTMLElement;
  let page: HTMLElement;
  let scale = $state(0.25);
  let ready = $state(false);

  $effect(() => {
    const ro = new ResizeObserver(([entry]) => (scale = entry.contentRect.width / PAGE));
    ro.observe(frame);
    return () => ro.disconnect();
  });

  $effect(() => {
    const current = repo; // al refrescar, la miniatura vieja queda hasta que llega la nueva
    loadReadme(current.path)
      .then((html) => {
        if (current !== repo) return;
        page.replaceChildren(buildReadme(html, current).fragment);
        ready = true;
      })
      .catch(() => {}); // sin README legible se queda el esqueleto
  });
</script>

<!-- inert: los enlaces de adentro no reciben foco ni clics; el tile es el botón. -->
<div class="frame" bind:this={frame} inert aria-hidden="true">
  {#if !ready}
    <div class="skeleton">
      <i style="width: 55%"></i><i></i><i style="width: 80%"></i><i style="width: 65%"></i>
    </div>
  {/if}
  <div
    class="page markdown-body"
    class:ready
    bind:this={page}
    style:width="{PAGE}px"
    style:transform="scale({scale})"
  ></div>
</div>

<style>
  .frame {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
  }

  .page {
    position: absolute;
    top: 0;
    left: 0;
    padding: 36px 44px;
    transform-origin: 0 0;
    background: #fff;
    opacity: 0;
    transition: opacity 0.25s;
  }

  .page.ready {
    opacity: 1;
  }

  .skeleton {
    display: grid;
    gap: 6px;
    padding: 9%;
  }

  .skeleton i {
    display: block;
    height: 6px;
    border-radius: 2px;
    background: #e5e8eb;
  }

  .skeleton i:first-child {
    height: 10px;
    background: #d3d8dd;
  }
</style>
