<script lang="ts">
  import { page } from '$app/state';
  import { action, connect, normalize } from '../../../lib/client';
  import type { Command, Snapshot } from '../../../lib/protocol';
  import Lobby from '../../../lib/Lobby.svelte';
  import Game from '../../../lib/Game.svelte';
  let room = $state<Snapshot>(),
    live = $state(false),
    failed = $state(false);
  let socket: ReturnType<typeof connect<Snapshot>> | undefined;
  const code = $derived(normalize(page.params.code ?? ''));
  $effect(() => {
    const Code = code;
    let stopped = false;
    room = undefined;
    live = false;
    failed = false;
    action('join', { Code }).then((target) => {
      if (stopped) return;
      if (!target) {
        failed = true;
        return;
      }
      socket = connect<Snapshot>(
        '/play?code=' + encodeURIComponent(target),
        (v) => {
          room = v;
          live = true;
        },
        () => (live = false),
        { code: target, missing: () => (failed = true) },
      );
    });
    return () => {
      stopped = true;
      socket?.close();
      socket = undefined;
    };
  });
  function send(kind: Command, p: number, col?: number) {
    if (live && room?.Game) socket?.send(room.Game, kind, p, col);
  }
</script>

{#if failed}<a class="btn" href="/">Zur Startseite</a>
{:else if room}
  {#if !live}<p role="status">Verbindung zum Spiel unterbrochen. Neuer Versuch …</p>{/if}
  {#if room.Game}<Game {room} round={room.Game} {live} {send} />{:else}<Lobby
      {room}
      {live}
    />{/if}
{:else}<p>Spiel wird geladen …</p>{/if}
