<script lang="ts">
  import { onMount } from "svelte";
  import { fetchChannels, fetchStamps, type Repo } from "./lib/api";
  import { forgetReadme } from "./lib/readme";
  import Menu from "./views/Menu.svelte";
  import Templates from "./views/Templates.svelte";
  import Channel from "./views/Channel.svelte";
  import Editor from "./views/Editor.svelte";

  // El canal se guarda por ruta: así, si su README cambia, la pantalla usa
  // siempre la versión actual del repo.
  type View =
    | { kind: "menu" }
    | { kind: "templates" }
    | { kind: "channel"; path: string }
    | { kind: "editor"; path: string };

  let view = $state<View>({ kind: "menu" });
  let repos = $state<Repo[]>([]);
  let error = $state("");

  const withReadme = $derived(repos.filter((r) => r.readme));
  const withoutReadme = $derived(repos.filter((r) => !r.readme));

  const channel = $derived.by(() => {
    const v = view;
    return v.kind === "channel" || v.kind === "editor" ? repos.find((r) => r.path === v.path) : undefined;
  });

  // Si el repo del canal abierto desaparece (carpeta movida o borrada), al menú.
  $effect(() => {
    if ((view.kind === "channel" || view.kind === "editor") && !channel) view = { kind: "menu" };
  });

  // ---- Actualización automática ----
  // Cada 3 s se revisan los README de los repos conocidos (barato: no recorre
  // carpetas). Al volver a la ventana se escanea todo, para ver repos nuevos.
  // Un README cambiado se olvida del caché y su miniatura se vuelve a dibujar.

  const same = (a: Repo, b: Repo) => a.readme === b.readme && a.modified === b.modified;

  // merge conserva el mismo objeto para los repos que no cambiaron, así sus
  // miniaturas no se vuelven a dibujar.
  function merge(next: Repo[], full: boolean) {
    const old = new Map(repos.map((r) => [r.path, r]));
    const fresh = new Map(next.map((r) => [r.path, r]));
    let changed = false;
    for (const n of next) {
      const o = old.get(n.path);
      if (o && !same(o, n)) forgetReadme(n.path);
      if (!o || !same(o, n)) changed = true;
    }
    if (full) {
      if (!changed && next.length === repos.length) return;
      repos = next.map((n) => {
        const o = old.get(n.path);
        return o && same(o, n) ? o : n;
      });
    } else if (changed) {
      repos = repos.map((r) => {
        const n = fresh.get(r.path);
        return n && !same(r, n) ? n : r;
      });
    }
  }

  let busy = false;
  async function update(full: boolean) {
    if (busy) return;
    busy = true;
    try {
      if (full) merge((await fetchChannels()).repos, true);
      else merge(await fetchStamps(), false);
      error = "";
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  onMount(() => {
    update(true).then(() => {
      // Solo en desarrollo: ?editar=<ruta del repo> abre el editor directo
      // (sirve para capturas y pruebas sin clics).
      const path = import.meta.env.DEV && new URLSearchParams(location.search).get("editar");
      if (path) view = { kind: "editor", path };
    });
    const id = setInterval(() => {
      if (document.visibilityState === "visible") update(false);
    }, 3000);
    const onFocus = () => update(true);
    window.addEventListener("focus", onFocus);
    return () => {
      clearInterval(id);
      window.removeEventListener("focus", onFocus);
    };
  });

  const toMenu = () => (view = { kind: "menu" });

  // Después de guardar, el repo queda con la fecha nueva: así la revisión
  // automática no lo toma como un cambio hecho por otro programa.
  function saved(path: string, modified: number) {
    repos = repos.map((r) => (r.path === path ? { ...r, modified } : r));
  }
</script>

{#if error}
  <div class="error">No pude leer los repos: {error}</div>
{/if}

{#if view.kind === "menu"}
  <Menu
    channels={withReadme}
    onTemplates={() => (view = { kind: "templates" })}
    onChannel={(repo) => (view = { kind: "channel", path: repo.path })}
  />
{:else if view.kind === "templates"}
  <Templates missing={withoutReadme} onMenu={toMenu} />
{:else if view.kind === "channel" && channel}
  <Channel
    repo={channel}
    onMenu={toMenu}
    onEdit={() => (view = { kind: "editor", path: channel.path })}
  />
{:else if view.kind === "editor" && channel}
  <Editor
    repo={channel}
    onBack={() => (view = { kind: "channel", path: channel.path })}
    onSaved={saved}
  />
{/if}

<style>
  .error {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 10;
    padding: 10px 20px;
    background: #fbe3e1;
    border-bottom: 2px solid #d9534f;
    color: #8a2a26;
    font-weight: 600;
  }
</style>
