<script lang="ts">
  import { onMount } from "svelte";
  import { fetchChannels, saveRoots } from "../lib/api";
  import Panel from "./Panel.svelte";

  let { onClose, onChange }: { onClose: () => void; onChange: () => void } = $props();

  let roots = $state<string[]>([]);
  let folder = $state("");
  let error = $state("");

  const say = (e: unknown) => (error = e instanceof Error ? e.message : String(e));

  onMount(() => {
    fetchChannels().then((c) => (roots = c.roots), say);
  });

  async function apply(next: string[]) {
    try {
      await saveRoots(next);
      roots = next;
      error = "";
      onChange();
      return true;
    } catch (e) {
      say(e);
      return false;
    }
  }

  async function add(event: SubmitEvent) {
    event.preventDefault();
    // Windows copia las rutas entre comillas.
    const path = folder.trim().replace(/^"|"$/g, "");
    if (path && !roots.includes(path) && (await apply([...roots, path]))) folder = "";
  }
</script>

<Panel title="Carpetas" {onClose}>
  <p>Nephila busca tus repos dentro de estas carpetas.</p>
  <ul>
    {#each roots as root (root)}
      <li>
        <span>{root}</span>
        <!-- Sin ninguna carpeta la app vuelve al Escritorio: la última no se quita. -->
        <button disabled={roots.length === 1} aria-label="Quitar {root}" onclick={() => apply(roots.filter((r) => r !== root))}>
          Quitar
        </button>
      </li>
    {/each}
  </ul>
  <form onsubmit={add}>
    <label for="folder">Agregar una carpeta</label>
    <div>
      <input id="folder" bind:value={folder} placeholder="Pega la ruta completa" spellcheck="false" />
      <button disabled={!folder.trim()}>Agregar</button>
    </div>
  </form>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</Panel>

<style>
  p {
    margin: 0 0 12px;
  }

  ul {
    margin: 0 0 20px;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 8px 0;
    border-bottom: 2px solid #eceef0;
    font-weight: 700;
  }

  li span {
    overflow-wrap: anywhere;
  }

  label {
    display: block;
    margin-bottom: 6px;
    font-weight: 700;
  }

  form div {
    display: flex;
    gap: 10px;
  }

  input {
    flex: 1;
    min-width: 0;
    height: 44px;
    padding: 0 12px;
    border: 2px solid var(--tile-border);
    border-radius: 8px;
    color: var(--ink);
    font: inherit;
  }

  input:focus {
    border-color: var(--accent);
    outline: 3px solid var(--accent-glow);
  }

  button {
    height: 44px;
    padding: 0 16px;
    border: 2px solid var(--tile-border);
    border-radius: 8px;
    background: #fff;
    font-weight: 700;
  }

  button:hover:not(:disabled) {
    border-color: var(--accent);
  }

  button:disabled {
    opacity: 0.45;
  }

  .error {
    margin: 12px 0 0;
    color: #a33a35;
    font-weight: 600;
  }
</style>
