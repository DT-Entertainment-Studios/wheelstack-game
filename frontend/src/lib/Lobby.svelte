<script lang="ts">
  import { goto } from '$app/navigation';
  import Desktop from '@tabler/icons-svelte/icons/device-desktop';
  import World from '@tabler/icons-svelte/icons/world';
  import Mail from '@tabler/icons-svelte/icons/mail';
  import Door from '@tabler/icons-svelte/icons/door-enter';
  import Arrow from '@tabler/icons-svelte/icons/arrow-right';
  import Play from '@tabler/icons-svelte/icons/player-play';
  import Users from '@tabler/icons-svelte/icons/users';
  import Link from '@tabler/icons-svelte/icons/link';
  import Wheel from './Wheel.svelte';
  import ActionGroup from './ActionGroup.svelte';
  import { action, available, busy, error, modes, normalize, presence } from './client';
  import type { Action, Mode, Snapshot } from './protocol';
  let { room, live = true }: { room?: Snapshot; live?: boolean } = $props();
  let online = $state(false),
    mode = $state<Mode>('four'),
    code = $state(''),
    copied = $state(false);
  const current = $derived(room?.Mode ?? mode);
  const free = $derived($presence?.Free.filter((u) => u !== $presence.User) ?? []);
  async function enter(kind: Action, data: Record<string, string>) {
    if (kind === 'join' && !/^[A-Z]{6}$/.test(data.Code)) {
      error.set('Bitte einen Raumcode aus sechs Buchstaben eingeben.');
      return;
    }
    const target = await action(kind, data);
    if (target) await goto('/room/' + target);
  }
  async function copy() {
    try {
      await navigator.clipboard.writeText(location.href);
      copied = true;
    } catch {
      error.set('Kopiere den Link aus der Adresszeile.');
    }
  }
</script>

{#snippet options()}
  <div class="stack modes" role="group" aria-label="Spielmodus">
    {#each ['four', 'full'] as const as key}
      <button
        class={{ chosen: current === key }}
        disabled={!!room && (!live || room.Me !== 1)}
        aria-pressed={current === key}
        onclick={() =>
          room ? action('mode', { Code: room.Code, Mode: key }) : (mode = key)}
      >
        <svg width="44" height="34" viewBox="0 0 44 34" aria-hidden="true">
          {#each Array(12) as _, i}<circle
              cx={5 + 11 * (i % 4)}
              cy={6 + 11 * Math.floor(i / 4)}
              r="4.2"
              fill="currentColor"
              opacity={key === 'full' || i >= 8 ? 1 : 0.18}
            />{/each}
        </svg>
        <span>
          {modes[key]}<small>
            {key === 'four'
              ? 'Wer zuerst vier Räder verbindet, gewinnt.'
              : 'Alle 42 Plätze füllen und Reihen zählen.'}
          </small>
        </span><i></i>
      </button>
    {/each}
  </div>
{/snippet}
{#if room}
  <section class="grid">
    <div class="panel stack">
      <div class="tag">Online · Raumcode</div>
      <div class="row wrap">
        <h1>{room.Code}</h1>
        <button onclick={copy}>
          <Link size={19} />{copied ? 'Link kopiert' : 'Link kopieren'}
        </button>
      </div>
      {#each room.Players as name, i}<div class="row">
          <div class="rim"><Wheel player={i + 1} /></div>
          <div>
            <strong>{name || 'Freier Platz'}{room.Me === i + 1 ? ' (Du)' : ''}</strong>
            {#if name}
              <p>{i === 0 ? 'Gastgeber · ' : ''}{room.Connected[i] ? 'Verbunden' : 'Offline'}</p>
            {/if}
          </div>
        </div>{/each}
      <span class="tag">Spielmodus</span>{@render options()}
      {#if room.Me === 1}<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions (Material delegates to a native button) --><md-filled-button
          disabled={!live || !room.Connected.every(Boolean) || $busy}
          onclick={() => action('start', { Code: room.Code })}
        >
          Spiel starten
        </md-filled-button>{:else}<p>
          Warte, bis {room.Players[0]} das Spiel startet.
        </p>{/if}
      <button
        onclick={async () => {
          if ((await action('leave', { Code: room.Code })) === '') goto('/');
        }}
      >
        Raum verlassen
      </button>
    </div>
    <div class="panel stack">
      <h2 class="row"><Users />Spieler einladen</h2>
      {#if room.Players[1]}<p>Beide Plätze sind belegt.</p>{:else}
        {#each $presence?.Sent ?? [] as inv}<div class="row wrap">
            <strong>{inv.To}</strong><button
              onclick={() => action('cancel', { Invite: inv.ID })}
            >
              Zurückziehen
            </button>
          </div>{/each}
        {#each free.filter((u) => !$presence.Sent.some((i) => i.To === u)) as u}<div
            class="row wrap"
          >
            <strong>{u}</strong><button
              disabled={!$available}
              onclick={() => action('invite', { Code: room.Code, User: u })}
            >
              Einladen
            </button>
          </div>{/each}
        {#if !$available}<p>Verbindung wird hergestellt …</p>{:else if !free.length}<p>
            Niemand verfügbar. Teile den Raumcode oder Link.
          </p>{/if}{/if}
    </div>
  </section>
{:else}
  <section class="hero">
    <div class="copy">
      <h1>Felge an Felge</h1>
      <p>Lasst die Räder ins Regal fallen und bildet Reihen.</p>
    </div>
    <div class="scene" aria-hidden="true">
      <div class="rear"><Wheel player={1} showcase /></div>
      <div class="front"><Wheel player={2} showcase /></div>
    </div>
  </section>
  {#if $presence?.Code}
    <div class="panel stack">
      <h2>Dein Spiel wartet</h2>
      <p>{$presence.Code === 'local' ? 'Lokales Spiel' : 'Raum ' + $presence.Code}</p>
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions (Material delegates to a native button) --><md-filled-button
        onclick={() => goto('/room/' + $presence.Code)}
      >
        Zurück zum Spiel
      </md-filled-button>
    </div>
  {:else}
    <div class="grid">
      <section class="panel stack setup">
        <h2 class="row"><Play />Neues Spiel</h2>
        <div class="switch">
          <button
            class={{ black: !online }}
            aria-pressed={!online}
            onclick={() => (online = false)}
          >
            <Desktop size={21} />Lokal
          </button><button
            class={{ black: online }}
            aria-pressed={online}
            onclick={() => (online = true)}
          >
            <World size={21} />Online
          </button>
        </div>
        <div class="stack modes">
          <span class="tag">Spielmodus</span>{@render options()}
        </div>
        <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions (Material delegates to a native button) --><md-filled-button
          disabled={$busy}
          onclick={() => enter(online ? 'create' : 'local', { Mode: mode })}
        >
          <span class="row">
            {online ? 'Raum erstellen' : 'Spiel starten'}<Arrow size={21} />
          </span>
        </md-filled-button>
      </section>
      <div class="stack side">
        <section class="panel stack">
          <h2 class="row"><Door />Raum beitreten</h2>
          <p>Gib den sechsstelligen Raumcode ein.</p>
          <form
            class="row"
            onsubmit={(e) => {
              e.preventDefault();
              enter('join', { Code: normalize(code) });
            }}
          >
            <input
              aria-label="Raumcode"
              placeholder="ABCDEF"
              bind:value={code}
              maxlength="6"
              autocomplete="off"
              spellcheck="false"
            /><button class="black" disabled={$busy}>Beitreten</button>
          </form>
        </section>
        <section class="panel stack">
          <h2 class="row"><Mail />Einladungen</h2>
          {#each $presence?.Inbox ?? [] as inv}<div class="stack">
              <strong>{inv.From} lädt dich in Raum {inv.Code} ein.</strong>
              <ActionGroup>
                {#snippet neutral()}
                  <button onclick={() => action('decline', { Invite: inv.ID })}>
                    Ablehnen
                  </button>
                {/snippet}
                {#snippet secondary()}
                  <button class="black" onclick={() => enter('accept', { Invite: inv.ID })}>
                    Annehmen
                  </button>
                {/snippet}
              </ActionGroup>
            </div>
          {:else}<div class="empty">
              <Mail size={38} stroke={1.4} />
              <p>
                {$available ? 'Keine offenen Einladungen' : 'Verbindung wird hergestellt …'}
              </p>
            </div>{/each}
        </section>
      </div>
    </div>
  {/if}
{/if}

<style>
  .hero {
    display: grid;
    grid-template-columns: 52% 1fr;
    column-gap: 2%;
    align-items: center;
    isolation: isolate;
    position: relative;
    overflow: hidden;
    border-radius: var(--md-sys-shape-corner-large);
    background: linear-gradient(
      112deg,
      var(--cd-gray-950),
      var(--cd-gray-900) 51%,
      var(--cd-gray-700)
    );
    color: var(--cd-ral9016);
    padding: 0 1% 0 max(16px, 4%);
    margin-bottom: 26px;
  }
  .hero:before,
  .hero:after {
    content: '';
    position: absolute;
    inset: 0;
    z-index: -1;
  }
  .hero:before {
    background: repeating-linear-gradient(
      117deg,
      transparent 0 25px,
      var(--cd-gray-300) 26px 56px,
      transparent 57px 66px
    );
    mask-image: linear-gradient(90deg, transparent 40%, var(--cd-ral9005));
    opacity: 0.13;
  }
  .hero:after {
    background: radial-gradient(ellipse at 79% 100%, var(--cd-gray-500), transparent 40%);
    opacity: 0.5;
  }
  .copy {
    padding-block: 20px;
  }
  .hero h1 {
    font-size: clamp(35px, 5vw, 62px);
    text-transform: uppercase;
    letter-spacing: -0.065em;
    font-weight: 1000;
    font-style: italic;
    line-height: 1.04;
    margin-bottom: 14px;
  }
  .hero p {
    color: var(--cd-gray-200);
    font-size: 15px;
    line-height: 1.65;
  }
  .scene {
    position: relative;
    width: 100%;
    aspect-ratio: 1.9;
  }
  .scene:before {
    content: '';
    position: absolute;
    inset: 80% 6% 1% 3%;
    background: radial-gradient(closest-side, var(--cd-ral9005), transparent);
  }
  .rear,
  .front {
    position: absolute;
    filter: drop-shadow(
      -6px 6px 5px color-mix(in srgb, var(--cd-ral9005) 65%, transparent)
    );
    transform-origin: bottom center;
  }
  .rear {
    width: 48%;
    bottom: 13%;
    right: 6%;
    transform: scaleX(-0.89) rotate(-5deg);
  }
  .front {
    width: 56%;
    bottom: 7%;
    left: 3%;
    transform: scaleX(0.9) rotate(-6deg);
  }
  .setup {
    gap: 22px;
  }
  .side {
    gap: 22px;
    grid-template-rows: auto 1fr;
    align-content: stretch;
  }
  .side > section {
    grid-template-columns: minmax(0, 1fr);
  }
  .side section:last-child {
    grid-template-rows: auto 1fr;
  }
  .switch {
    display: grid;
    grid-template-columns: 1fr 1fr;
    border: 1px solid var(--line);
    border-radius: var(--small);
    padding: 4px;
    background: var(--soft);
  }
  .switch button {
    border: 0;
    padding: 10px;
  }
  .switch button:not(.black) {
    background: transparent;
    color: var(--muted);
  }
  .modes {
    gap: 11px;
  }
  .modes button {
    text-align: left;
    justify-content: start;
    gap: 16px;
    padding: 14px 17px;
    font-size: 15px;
  }
  .modes button svg {
    flex-shrink: 0;
  }
  .modes button.chosen {
    border-color: var(--ink);
    box-shadow: inset 0 0 0 1px var(--ink);
    background: var(--soft);
  }
  small {
    display: block;
    font-weight: 400;
    font-size: 13px;
    margin-top: 3px;
  }
  .modes i {
    margin-left: auto;
    width: 18px;
    height: 18px;
    flex-shrink: 0;
    border: 1.5px solid var(--md-sys-color-outline);
    border-radius: 50%;
  }
  .chosen i {
    border: 5px solid var(--ink);
  }
  input {
    flex: 1;
    font: 700 18px var(--cd-font-family-mono);
    letter-spacing: 0.18em;
    text-transform: uppercase;
    border-color: var(--md-sys-color-outline);
  }
  input::placeholder {
    color: var(--md-sys-color-on-surface-variant);
    opacity: 1;
  }
  .empty {
    display: grid;
    place-items: center;
    align-content: center;
    gap: 12px;
    color: var(--md-sys-color-outline);
    border-top: 1px solid var(--line);
    padding-top: 16px;
  }
  .rim {
    width: 54px;
    flex-shrink: 0;
  }
  @media (max-width: 900px) {
    .hero p {
      font-size: 13px;
    }
    .modes button {
      gap: 10px;
      padding: 12px;
    }
  }
  @media (max-width: 700px) {
    .hero {
      grid-template-columns: 1fr 1fr;
      margin-bottom: 18px;
    }
    .hero p {
      line-height: 1.4;
    }
    .hero h1 {
      font-size: clamp(24px, 6.7vw, 34px);
      margin-bottom: 10px;
    }
    .setup {
      gap: 16px;
    }
    .modes button {
      font-size: 14px;
    }
    .modes small {
      font-size: 12px;
    }
    .modes button svg {
      width: 34px;
    }
  }
  @media (max-width: 460px) {
    .hero p {
      font-size: 12px;
    }
  }
</style>
