<script lang="ts">
  import ActionGroup from './ActionGroup.svelte';
  import type { Round, Snapshot, Command } from './protocol';
  let {
    room,
    round,
    send,
    live,
  }: {
    room: Snapshot;
    round: Round;
    send: (k: Command, p: number) => void;
    live: boolean;
  } = $props();
  const q = $derived(round.Pending!);
  const local = $derived(room.Code === 'local');
</script>

<div class="stack panel" aria-live="polite">
  <h2>Zug zurücknehmen?</h2>
  <p>{room.Players[q.Player - 1]} möchte folgende Räder entfernen:</p>
  <ul>
    {#each round.Moves?.slice(q.Index) ?? [] as m}<li>
        {room.Players[m.Player - 1]} · Spalte {m.X + 1}, Reihe {m.Y + 1} von unten
      </li>{/each}
  </ul>
  {#if local || room.Me !== q.Player}
    <strong>{room.Players[2 - q.Player]}, stimmst du zu?</strong>
    <ActionGroup>
      {#snippet neutral()}
        <button disabled={!live} onclick={() => send('reject', 3 - q.Player)}>
          Ablehnen
        </button>
      {/snippet}
      {#snippet secondary()}
        <button class="black" disabled={!live} onclick={() => send('approve', 3 - q.Player)}>
          Zustimmen
        </button>
      {/snippet}
    </ActionGroup>
  {:else}<p>Warte auf die Entscheidung von {room.Players[2 - q.Player]}.</p>{/if}
  {#if local || room.Me === q.Player}<button
      disabled={!live}
      onclick={() => send('cancel', q.Player)}
    >
      Anfrage zurückziehen
    </button>{/if}
</div>

<style>
  .panel {
    background: var(--soft);
    gap: 10px;
    padding: 18px;
  }
  ul {
    margin: 0;
    padding-left: 18px;
    overflow-wrap: anywhere;
  }
</style>
