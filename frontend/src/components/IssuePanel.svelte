<script lang="ts">
  import type { Issue } from "../lib/api";

  // Panel de revisión bajo el editor: un problema por fila, con "Ir" y el
  // arreglo automático si la regla lo tiene.
  let {
    issues,
    onGo,
    onFix,
    onFixAll,
  }: {
    issues: Issue[];
    onGo: (line: number) => void;
    onFix: (issue: Issue) => void;
    onFixAll: () => void;
  } = $props();

  let open = $state(true);
  const fixable = $derived(issues.filter((i) => i.fix).length);
  const counts = $derived({
    error: issues.filter((i) => i.severity === "error").length,
    warning: issues.filter((i) => i.severity === "warning").length,
    info: issues.filter((i) => i.severity === "info").length,
  });
</script>

<div class="panel">
  <header>
    <button class="toggle" onclick={() => (open = !open)} aria-expanded={open}>
      <span class="caret" class:open></span>
      Revisión
    </button>
    {#if issues.length === 0}
      <span class="ok">Sin problemas</span>
    {:else}
      <span class="summary">
        {#if counts.error}<span class="error">{counts.error} {counts.error === 1 ? "error" : "errores"}</span>{/if}
        {#if counts.warning}<span class="warning">{counts.warning} {counts.warning === 1 ? "aviso" : "avisos"}</span>{/if}
        {#if counts.info}<span class="info">{counts.info} {counts.info === 1 ? "sugerencia" : "sugerencias"}</span>{/if}
      </span>
      {#if fixable > 0}
        <button class="small" onclick={onFixAll}>Arreglar todo ({fixable})</button>
      {/if}
    {/if}
  </header>

  {#if open && issues.length > 0}
    <ul>
      {#each issues as issue, i (i)}
        <li>
          <span class="sev {issue.severity}" title={issue.severity}></span>
          <button class="line" onclick={() => onGo(issue.line)} title="Ir a la línea">L{issue.line}</button>
          <span class="msg">{issue.message}</span>
          {#if issue.fix}
            <button class="small" onclick={() => onFix(issue)}>{issue.fix.label}</button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    min-height: 0;
    max-height: 100%;
    border-top: 3px solid #eceef0;
    background: #fafbfc;
  }

  header {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 6px 12px;
    font-size: 14px;
  }

  .toggle {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 2px 0;
    border: none;
    background: none;
    font-weight: 800;
  }

  .caret {
    width: 0;
    height: 0;
    border-left: 5px solid transparent;
    border-right: 5px solid transparent;
    border-top: 6px solid var(--ink-soft);
    transform: rotate(-90deg);
    transition: transform 0.15s;
  }

  .caret.open {
    transform: none;
  }

  .summary {
    display: flex;
    gap: 10px;
    font-weight: 700;
  }

  .ok {
    color: #3c8d5a;
    font-weight: 700;
  }

  .error {
    color: #c0392b;
  }

  .warning {
    color: #14749b;
  }

  .info {
    color: #5b7a93;
  }

  .small {
    margin-left: auto;
    padding: 3px 10px;
    border: 2px solid var(--tile-border);
    border-radius: 6px;
    background: #fff;
    font-size: 13px;
    font-weight: 700;
    white-space: nowrap;
  }

  .small:hover {
    border-color: var(--accent);
  }

  ul {
    list-style: none;
    margin: 0;
    padding: 0 0 6px;
    overflow: auto;
    user-select: text;
  }

  li {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 12px;
    font-size: 13px;
  }

  li:hover {
    background: #f0f3f5;
  }

  /* Cuadrado de severidad (no pastilla). */
  .sev {
    flex: none;
    width: 9px;
    height: 9px;
    border-radius: 2px;
  }

  .sev.error {
    background: #d9534f;
  }

  .sev.warning {
    background: var(--warn);
  }

  .sev.info {
    background: #8fb0c9;
  }

  .line {
    flex: none;
    min-width: 42px;
    padding: 0;
    border: none;
    background: none;
    color: var(--accent);
    font-family: ui-monospace, "Cascadia Code", Consolas, monospace;
    font-weight: 700;
    text-align: left;
  }

  .msg {
    flex: 1;
    min-width: 0;
  }

  li .small {
    margin-left: 0;
  }
</style>
