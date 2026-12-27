<script lang="ts">
  import { onMount } from 'svelte';
  import { afterNavigate } from '$app/navigation';
  import '@material/web/button/filled-button.js';
  import Help from '@tabler/icons-svelte/icons/help';
  import Moon from '@tabler/icons-svelte/icons/moon';
  import Sun from '@tabler/icons-svelte/icons/sun';
  import X from '@tabler/icons-svelte/icons/x';
  import '../lib/tokens.css';
  import { initTheme, theme, toggleTheme } from '../lib/theme';
  import { connect, presence, available, error } from '../lib/client';
  import type { Presence } from '../lib/protocol';
  let { children } = $props();
  let rules: HTMLDialogElement;
  onMount(() => {
    initTheme();
    return connect<Presence>(
      '/presence',
      (v) => {
        presence.set(v);
        available.set(true);
      },
      () => available.set(false),
    ).close;
  });
  afterNavigate(() => error.set(''));
</script>

<header>
  <nav>
    <a class="brand row" href="/" aria-label="Wheelstack Startseite">
      <svg width="49" height="38" viewBox="0 0 52 38" aria-hidden="true">
        <g transform="translate(32 19) skewX(-11)" fill="currentColor">
          <circle r="18" /><circle
            r="11"
            fill="var(--md-sys-color-surface)"
          />{#each Array(5) as _, i}<path
              transform="rotate({i * 72})"
              d="M-2 0L-3 -12H3L2 0Z"
            />{/each}<circle r="5" /><circle
            r="2"
            fill="var(--md-sys-color-surface)"
          /><path d="M-30 -12H-17L-20 -7H-30ZM-31 -3H-21V2H-31ZM-27 6H-20L-18 11H-27Z" />
        </g>
      </svg>Wheelstack
    </a>
    <button class="plain row" onclick={() => rules.showModal()} aria-label="Spielregeln">
      <Help size={21} /><span>Spielregeln</span>
    </button>
    <button
      class="plain"
      aria-label={$theme === 'light' ? 'Dunkles Design' : 'Helles Design'}
      onclick={toggleTheme}
    >
      {#if $theme === 'light'}<Moon size={21} />{:else}<Sun size={21} />{/if}
    </button>
    <div class="user row">
      <i class={{ online: $available }}></i><strong>
        {$presence?.User || 'Verbinden …'}
      </strong>
    </div>
  </nav>
</header>
<main>
  {#if $error}<div role="alert" class="row">
      {$error}<button class="plain" aria-label="Schließen" onclick={() => error.set('')}>
        <X />
      </button>
    </div>{/if}
  {@render children()}
</main>
<dialog bind:this={rules}>
  <div class="row">
    <h2>Spielregeln</h2>
    <button class="plain" aria-label="Schließen" onclick={() => rules.close()}>
      <X />
    </button>
  </div>
  <p>
    Wählt abwechselnd eine der sieben Spalten. Das Rad fällt auf den tiefsten freien Platz.
    Wer beginnt, entscheidet das Los.
  </p>
  <h3>Vier in einer Reihe</h3>
  <p>
    Wer zuerst mindestens vier eigene Räder waagerecht, senkrecht oder diagonal verbindet,
    gewinnt. Ist das Regal vorher voll, endet die Runde unentschieden.
  </p>
  <h3>Volles Brett</h3>
  <p>
    Spielt alle 42 Räder. Jede durchgehende Reihe ab vier Rädern zählt einen Punkt, auch
    wenn sie länger ist. Kreuzungen zählen in beiden Richtungen. Mehr Punkte gewinnen.
  </p>
  <h3>Zug zurücknehmen</h3>
  <p>
    Mit Zustimmung der anderen Person kannst du deinen letzten Zug und den Gegenzug
    entfernen. Pro Zug ist eine Anfrage möglich, auch nach Rundenende, aber nicht nach
    Aufgabe.
  </p>
</dialog>

<style>
  :global(*) {
    box-sizing: border-box;
  }
  :global(body) {
    margin: 0;
    background: var(--md-sys-color-surface);
    color: var(--md-sys-color-on-surface);
    font: 14px/1.5 var(--cd-font-family);
    --line: var(--md-sys-color-outline-variant);
    --soft: var(--md-sys-color-surface-container-low);
    --muted: var(--md-sys-color-on-surface-variant);
    --radius: var(--md-sys-shape-corner-medium);
    --small: var(--md-sys-shape-corner-small);
    --ink: var(--md-sys-color-primary);
    --paper: var(--md-sys-color-surface);
    --md-ref-typeface-plain: var(--cd-font-family);
  }
  :global(h1, h2, h3, p) {
    margin: 0;
    overflow-wrap: anywhere;
  }
  :global(h1) {
    font-size: clamp(26px, 4vw, 36px);
    letter-spacing: -0.05em;
    line-height: 1.15;
  }
  :global(h2) {
    font-size: 21px;
    letter-spacing: -0.04em;
    line-height: 1.3;
  }
  :global(h3) {
    font-size: 16px;
  }
  :global(strong) {
    overflow-wrap: anywhere;
  }
  :global(p),
  :global(small) {
    color: var(--muted);
  }
  :global(.row) {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  :global(.wrap) {
    flex-wrap: wrap;
  }
  :global(.stack) {
    display: grid;
    gap: 16px;
    min-width: 0;
    align-content: start;
  }
  :global(.panel),
  dialog {
    padding: clamp(18px, 2.4vw, 30px);
    border: 1px solid var(--line);
    border-radius: var(--md-sys-shape-corner-large);
    background: var(--paper);
    color: inherit;
    box-shadow: 0 3px 8px color-mix(in srgb, var(--cd-ral9005) 4%, transparent);
  }
  :global(.grid) {
    display: grid;
    grid-template-columns: minmax(0, 1.34fr) minmax(0, 1fr);
    gap: 24px;
  }
  :global(button),
  :global(.btn),
  :global(input) {
    border: 1px solid var(--line);
    border-radius: var(--small);
    padding: 11px 16px;
    font: inherit;
    color: inherit;
    background: var(--paper);
    min-width: 0;
  }
  :global(button),
  :global(.btn) {
    font-weight: 700;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    text-decoration: none;
    transition:
      background 0.15s,
      box-shadow 0.15s;
  }
  :global(button:enabled:hover),
  :global(.btn:hover) {
    background: var(--soft);
    box-shadow: 0 0 0 1px var(--ink);
  }
  :global(button:disabled) {
    opacity: 0.5;
    cursor: default;
  }
  :global(.plain) {
    padding: 8px;
    border: 0;
    background: transparent;
  }
  :global(.black) {
    background: var(--ink);
    color: var(--md-sys-color-on-primary);
    border-color: var(--ink);
  }
  :global(.black:enabled:hover) {
    background: var(--ink);
    opacity: 0.85;
  }
  :global(md-filled-button) {
    --md-filled-button-container-color: var(--md-sys-color-tertiary);
    --md-filled-button-label-text-color: var(--md-sys-color-on-tertiary);
    --md-filled-button-container-shape: var(--small);
    --md-filled-button-container-height: 50px;
    --md-filled-button-label-text-size: 15px;
    --md-filled-button-label-text-weight: 700;
    --md-filled-button-hover-label-text-color: var(--md-sys-color-on-tertiary);
    --md-filled-button-focus-label-text-color: var(--md-sys-color-on-tertiary);
    --md-filled-button-pressed-label-text-color: var(--md-sys-color-on-tertiary);
    cursor: pointer;
  }
  :global(.tag) {
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-size: 12px;
    font-weight: bold;
    color: var(--muted);
  }
  header {
    border-bottom: 1px solid var(--line);
  }
  nav,
  main {
    width: min(1112px, 92%);
    margin: auto;
  }
  nav {
    display: flex;
    align-items: center;
    height: 76px;
    gap: 12px;
  }
  main {
    padding: 32px 0 48px;
  }
  .brand {
    margin-right: auto;
    text-transform: uppercase;
    font-size: 23px;
    letter-spacing: -1.3px;
    font-weight: 1000;
    font-style: italic;
    text-decoration: none;
    color: inherit;
    gap: 6px;
  }
  .user {
    border-left: 1px solid var(--line);
    padding-left: 22px;
    max-width: 28%;
  }
  .user strong {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  i {
    display: block;
    width: 9px;
    height: 9px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--muted);
  }
  i.online {
    background: var(--cd-success);
    box-shadow: 0 0 0 4px var(--cd-success-container);
  }
  dialog {
    width: min(92%, 520px);
  }
  dialog p {
    margin: 12px 0 20px;
  }
  dialog::backdrop {
    background: color-mix(in srgb, var(--cd-ral9005) 55%, transparent);
  }
  .plain:last-child {
    margin-left: auto;
  }
  [role='alert'] {
    position: sticky;
    top: 8px;
    z-index: 5;
    border-radius: var(--small);
    background: var(--md-sys-color-error-container);
    color: var(--md-sys-color-on-error-container);
    padding: 8px 14px;
    margin-bottom: 16px;
  }
  @media (max-width: 800px) {
    :global(.grid) {
      grid-template-columns: 1fr;
      gap: 18px;
    }
    nav {
      gap: 4px;
      height: 64px;
    }
    main {
      padding-top: 18px;
    }
    nav span {
      display: none;
    }
    .brand {
      font-size: 18px;
    }
    .brand svg {
      width: 37px;
    }
    .user {
      padding-left: 10px;
      font-size: 12px;
      gap: 6px;
    }
  }
  @media (max-width: 450px) {
    .brand {
      font-size: 16px;
      gap: 3px;
    }
    .user {
      max-width: 24%;
    }
    nav .plain {
      padding: 5px;
    }
  }
</style>
