<script lang="ts">
  import type { Snippet } from "svelte";

  // Un tile de la cuadrícula. Sin onclick es un tile vacío.
  let {
    onclick,
    disabled = false,
    title = "",
    children,
  }: {
    onclick?: () => void;
    disabled?: boolean;
    title?: string;
    children?: Snippet;
  } = $props();
</script>

{#if children}
  <button class="tile" {onclick} {disabled} {title}>
    {@render children()}
  </button>
{:else}
  <div class="tile empty" aria-hidden="true">
    <svg viewBox="0 0 40 40" class="mark">
      <!-- marca de agua propia: una telaraña simple -->
      <g fill="none" stroke="currentColor" stroke-width="1.6">
        <path d="M20 4v32M4 20h32M8.7 8.7l22.6 22.6M31.3 8.7 8.7 31.3" />
        <circle cx="20" cy="20" r="5" />
        <circle cx="20" cy="20" r="10" />
        <circle cx="20" cy="20" r="15" />
      </g>
    </svg>
  </div>
{/if}

<style>
  .tile {
    position: relative;
    width: 100%;
    aspect-ratio: 16 / 9;
    padding: 0;
    overflow: hidden;
    border: 3px solid var(--tile-border);
    border-radius: var(--radius);
    background: var(--tile);
    transition:
      transform 0.16s ease-out,
      border-color 0.16s,
      box-shadow 0.16s;
  }

  button.tile:hover:not(:disabled),
  button.tile:focus-visible {
    outline: none;
    z-index: 1;
    transform: scale(1.05);
    border-color: var(--accent);
    box-shadow:
      0 0 0 4px var(--accent-glow),
      0 8px 20px rgba(0, 0, 0, 0.12);
  }

  button.tile:active:not(:disabled) {
    transform: scale(1.02);
  }

  button.tile:disabled {
    opacity: 0.6;
  }

  .empty {
    display: grid;
    place-items: center;
    background: linear-gradient(var(--tile-empty), #d6dade);
    border-color: #cfd4d9;
    color: #c9ced3;
  }

  .mark {
    width: 26%;
  }
</style>
