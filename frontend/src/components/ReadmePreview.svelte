<script lang="ts">
  import type { Repo } from "../lib/api";
  import { buildReadme, loadReadme } from "../lib/readme";

  let { repo }: { repo: Repo } = $props();

  let host: HTMLElement;
  let status = $state<"loading" | "ready" | "error">("loading");
  let error = $state("");
  let blocked = $state(0);

  $effect(() => {
    const current = repo;
    // Si ya hay algo en pantalla (refresco por un cambio), se deja hasta que
    // llegue lo nuevo: sin parpadeo y sin perder el scroll.
    if (status !== "ready") status = "loading";
    loadReadme(current.path)
      .then((html) => {
        if (current !== repo) return;
        const built = buildReadme(html, current);
        host.replaceChildren(built.fragment);
        blocked = built.blocked;
        status = "ready";
      })
      .catch((e) => {
        error = e instanceof Error ? e.message : String(e);
        status = "error";
      });
  });

  // Los enlaces #ancla se mueven dentro de la vista previa; los relativos a
  // archivos del repo todavía no hacen nada. Los externos los abre el
  // navegador (lo resuelve el script que inyecta main.go).
  function onclick(e: MouseEvent) {
    const a = (e.target as Element).closest?.("a[href]");
    if (!a) return;
    const href = a.getAttribute("href") ?? "";
    if (href.startsWith("#")) {
      e.preventDefault();
      const id = decodeURIComponent(href.slice(1));
      host.querySelector(`[id="${CSS.escape(id)}"]`)?.scrollIntoView({ behavior: "smooth" });
    } else if (!/^https?:/i.test(href)) {
      e.preventDefault();
    }
  }
</script>

<div class="wrap">
  {#if status === "loading"}
    <p class="status">Cargando…</p>
  {:else if status === "error"}
    <p class="status error">No pude abrir el README: {error}</p>
  {/if}
  {#if blocked > 0 && status === "ready"}
    <p class="note">
      {blocked}
      {blocked === 1 ? "imagen externa no se cargó" : "imágenes externas no se cargaron"}
      (Nephila no usa la red).
    </p>
  {/if}
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
  <article class="markdown-body" class:hidden={status !== "ready"} bind:this={host} {onclick}></article>
</div>

<style>
  .wrap {
    max-width: 980px;
    margin: 0 auto;
  }

  .markdown-body {
    padding: 8px 0 32px;
    background: transparent;
    font-family: -apple-system, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif;
    user-select: text;
  }

  .hidden {
    display: none;
  }

  .status,
  .note {
    color: var(--ink-soft);
  }

  .note {
    margin: 0 0 12px;
    padding: 8px 12px;
    border-left: 4px solid var(--tile-border);
    background: #f4f5f7;
    font-size: 14px;
  }

  .error {
    color: #a33a35;
  }

  /* Alertas sin ícono: el sanitizador no deja pasar SVG. */
  .markdown-body :global(.markdown-alert-title) {
    font-weight: 600;
  }
</style>
