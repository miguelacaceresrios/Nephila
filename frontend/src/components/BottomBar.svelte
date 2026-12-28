<script lang="ts">
  import { onMount } from "svelte";

  let { pending, onSettings, onBoard }: { pending: number; onSettings: () => void; onBoard: () => void } = $props();

  let now = $state(new Date());

  onMount(() => {
    const id = setInterval(() => (now = new Date()), 1000);
    return () => clearInterval(id);
  });

  const hh = $derived(String(now.getHours()).padStart(2, "0"));
  const mm = $derived(String(now.getMinutes()).padStart(2, "0"));
  const blink = $derived(now.getSeconds() % 2 === 0);
  const date = $derived(
    now.toLocaleDateString("es", { weekday: "short", day: "2-digit", month: "2-digit" }),
  );
</script>

<footer>
  <div class="clock" aria-label="{hh}:{mm}">
    {hh}<span class:off={!blink}>:</span>{mm}
  </div>

  <svg class="shape" viewBox="0 0 1000 160" preserveAspectRatio="none" aria-hidden="true">
    <path
      d="M0 22 C180 22 230 78 340 78 L660 78 C770 78 820 22 1000 22 L1000 160 L0 160 Z"
      fill="url(#bar)"
    />
    <path
      d="M0 22 C180 22 230 78 340 78 L660 78 C770 78 820 22 1000 22"
      fill="none"
      stroke="var(--accent)"
      stroke-width="3"
      vector-effect="non-scaling-stroke"
    />
    <defs>
      <linearGradient id="bar" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stop-color="var(--bar)" />
        <stop offset="1" stop-color="var(--bar-shade)" />
      </linearGradient>
    </defs>
  </svg>

  <button class="round left" title="Carpetas" aria-label="Carpetas" onclick={onSettings}>
    <svg viewBox="0 0 24 24"
      ><path
        fill="currentColor"
        d="M19.4 13a7.5 7.5 0 0 0 0-2l2.1-1.6-2-3.5-2.5 1a7.6 7.6 0 0 0-1.7-1L15 3.3h-4l-.4 2.6a7.6 7.6 0 0 0-1.7 1l-2.5-1-2 3.5L6.6 11a7.5 7.5 0 0 0 0 2l-2.2 1.6 2 3.5 2.5-1a7.6 7.6 0 0 0 1.7 1l.4 2.6h4l.4-2.6a7.6 7.6 0 0 0 1.7-1l2.5 1 2-3.5zM13 15.5a3.5 3.5 0 1 1 0-7 3.5 3.5 0 0 1 0 7z"
        transform="translate(-1 0)"
      /></svg
    >
  </button>

  <div class="date">{date}</div>

  <button
    class="round right"
    title="Pendientes"
    aria-label="Pendientes: {pending}"
    onclick={onBoard}
  >
    {#if pending > 0}
      <b>{pending}</b>
    {:else}
      <svg viewBox="0 0 24 24" aria-hidden="true"
        ><path fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" d="m5 12.5 4.5 4.5L19 7.5" /></svg
      >
    {/if}
  </button>
</footer>

<style>
  footer {
    position: relative;
    height: 190px;
    flex: none;
  }

  .shape {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    width: 100%;
    height: 160px;
  }

  .clock {
    position: absolute;
    top: 0;
    left: 50%;
    transform: translateX(-50%);
    font-size: 58px;
    font-weight: 800;
    letter-spacing: 6px;
    color: #a3a9b0;
    font-variant-numeric: tabular-nums;
  }

  .clock .off {
    opacity: 0.15;
  }

  .date {
    position: absolute;
    bottom: 34px;
    left: 50%;
    transform: translateX(-50%);
    font-size: 30px;
    font-weight: 700;
    color: #8b9198;
    text-transform: capitalize;
  }

  /* Botones circulares (círculo, no pastilla). */
  .round {
    position: absolute;
    bottom: 34px;
    width: 96px;
    height: 96px;
    border-radius: 50%;
    border: 4px solid #c9ced4;
    background: radial-gradient(circle at 50% 35%, #ffffff, #e6e9ec);
    color: #9aa1a8;
    box-shadow: 0 0 0 3px var(--accent-glow);
    display: grid;
    place-items: center;
    transition: border-color 0.15s, transform 0.15s;
  }

  .round:hover:not(:disabled) {
    border-color: var(--accent);
    transform: scale(1.05);
  }

  .round b {
    font-size: 38px;
    font-weight: 800;
    color: #14749b;
  }

  .round svg {
    width: 42px;
    height: 42px;
  }

  .left {
    left: 48px;
  }

  .right {
    right: 48px;
  }
</style>
