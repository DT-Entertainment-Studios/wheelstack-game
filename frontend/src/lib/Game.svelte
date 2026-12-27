<script lang="ts">
  import { goto } from '$app/navigation';
  import Undo from '@tabler/icons-svelte/icons/arrow-back-up';
  import Flag from '@tabler/icons-svelte/icons/flag';
  import Wheel from './Wheel.svelte';
  import Rack from './Rack.svelte';
  import Consent from './Consent.svelte';
  import { action, eligible, modes } from './client';
  import type { Command, Snapshot, Round } from './protocol';
  let {
    room,
    round,
    live,
    send,
  }: {
    room: Snapshot;
    round: Round;
    live: boolean;
    send: (kind: Command, p: number, col?: number) => void;
  } = $props();
  const local = $derived(room.Code === 'local'),
    connected = $derived(live && room.Connected.every(Boolean));
  const result = $derived(round.Result),
    turn = $derived(round.Turn),
    pending = $derived(round.Pending);
  const enabled = $derived(connected && !result && !pending && (local || room.Me === turn));
  const status = $derived(
    result
      ? result.Winner
        ? room.Players[result.Winner - 1] +
          ' gewinnt' +
          (result.Resigned ? ' durch Aufgabe' : '')
        : 'Unentschieden'
      : !connected
        ? 'Spiel pausiert'
        : pending
          ? 'Entscheidung offen'
          : room.Players[turn - 1] + ' ist am Zug',
  );
  function resign(player: number) {
    if (confirm(`${room.Players[player - 1]}, möchtest du wirklich aufgeben?`))
      send('resign', player);
  }
</script>

<section class="grid">
  <div class="board">
    <Rack
      {round}
      players={room.Players}
      {enabled}
      drop={(col) => send('drop', turn, col)}
    />
  </div>
  <div class="stack">
    <div class="tag">
      {local ? 'Lokal' : 'Raum ' + room.Code} &nbsp; / &nbsp; {modes[room.Mode]}
    </div>
    <h1 aria-live="polite">{status}</h1>
    {#if room.Closed}<p>Die andere Person hat das Spiel verlassen.</p>
    {:else if !local && !room.Connected[2 - room.Me]}<p>
        {room.Players[2 - room.Me]} ist offline. Der Platz bleibt reserviert.
      </p>{/if}
    <div class="players">
      {#each room.Players as name, i}
        <div class="player row">
          <div class="wheel"><Wheel player={i + 1} /></div>
          <div>
            <strong>{name}{!local && room.Me === i + 1 ? ' (Du)' : ''}</strong>
            {#if !result && turn === i + 1}<p>Am Zug</p>{/if}
          </div>
          {#if room.Mode === 'full'}<b>{round.Scores[i]}</b>{/if}
        </div>
      {/each}
    </div>
    {#if room.Mode === 'full'}<strong>
        Spielstand: {round.Scores.join(':')} · {round.Moves?.length ?? 0} / 42 Räder
      </strong>{/if}
    {#if pending}<Consent {room} {round} {live} {send} />
    {:else if result && !room.Closed}
      {#if round.Votes.some(Boolean)}<p>
          {room.Players[round.Votes.indexOf(true)]} möchte eine Revanche.
        </p>{/if}
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions (Material delegates to a native button) -->
      <md-filled-button
        disabled={!connected || round.Votes[room.Me - 1]}
        onclick={() => send('replay', room.Me)}
      >
        Revanche
      </md-filled-button>
    {:else if enabled}<p>Wähle eine Spalte für dein Rad.</p>{/if}
    {#if !room.Closed}
      {#each local ? [1, 2] : [room.Me] as p}
        {#if eligible(round, p)}<button disabled={!live} onclick={() => send('ask', p)}>
            <Undo size={19} />{local ? room.Players[p - 1] + ': ' : ''}Zug zurücknehmen
          </button>{/if}
      {/each}
      {#if !result}<div class="row wrap">
          {#each local ? [1, 2] : [room.Me] as p}<button
              class="plain"
              disabled={!live}
              onclick={() => resign(p)}
            >
              <Flag size={17} />{local ? room.Players[p - 1] + ': ' : ''}Aufgeben
            </button>{/each}
        </div>{/if}
    {/if}
    {#if result}<button
        onclick={async () => {
          if ((await action('leave', { Code: room.Code })) === '') goto('/');
        }}
      >
        Spiel verlassen
      </button>{/if}
  </div>
</section>

<style>
  .grid {
    align-items: start;
    gap: clamp(24px, 4vw, 56px);
  }
  .board {
    min-width: 0;
    width: 100%;
    max-width: 640px;
    margin: auto;
  }
  .players {
    border: 1px solid var(--line);
    border-radius: var(--radius);
  }
  .player {
    padding: 14px;
    gap: 14px;
  }
  .player + .player {
    border-top: 1px solid var(--line);
  }
  .wheel {
    width: 56px;
    flex-shrink: 0;
  }
  .player strong {
    font-size: 17px;
  }
  b {
    margin-left: auto;
    font-size: 26px;
  }
  .plain {
    font-size: 13px;
    color: var(--muted);
    overflow-wrap: anywhere;
  }
  @media (max-width: 800px) {
    .stack {
      display: contents;
    }
    .grid {
      gap: 12px;
    }
    .board {
      order: 1;
      max-width: 440px;
    }
    .grid > div.stack > :global(*) {
      order: 2;
    }
    .grid > div.stack > h1,
    .grid > div.stack > .tag,
    .grid > div.stack > .players {
      order: 0;
    }
    .players {
      display: grid;
      grid-template-columns: 1fr 1fr;
    }
    .player {
      padding: 8px;
      gap: 6px;
      min-width: 0;
    }
    .player + .player {
      border-top: none;
      border-left: 1px solid var(--line);
    }
    .player strong {
      font-size: 13px;
    }
    .player p {
      font-size: 11px;
    }
    .wheel {
      width: 32px;
    }
    b {
      font-size: 17px;
    }
  }
</style>
