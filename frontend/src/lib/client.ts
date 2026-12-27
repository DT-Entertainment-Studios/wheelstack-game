import { writable } from 'svelte/store';
import type { Action, Command, Presence, Snapshot, Failure, Round } from './protocol';
export const presence = writable<Presence>();
export const available = writable(false);
export const error = writable('');
export const busy = writable(false);
export const modes = { four: 'Vier in einer Reihe', full: 'Volles Brett' } as const;
export function normalize(code: string) {
  return code === 'local' ? code : code.trim().toUpperCase();
}
export function eligible(round: Round, p: number) {
  return (
    !round.Pending &&
    !round.Result?.Resigned &&
    round.Moves?.findLast((m) => m.Player === p)?.Used === false
  );
}
function post(kind: Action, options: RequestInit) {
  switch (kind) {
    case 'local': return fetch('/api/local', options);
    case 'create': return fetch('/api/create', options);
    case 'join': return fetch('/api/join', options);
    case 'start': return fetch('/api/start', options);
    case 'mode': return fetch('/api/mode', options);
    case 'leave': return fetch('/api/leave', options);
    case 'invite': return fetch('/api/invite', options);
    case 'cancel': return fetch('/api/cancel', options);
    case 'decline': return fetch('/api/decline', options);
    case 'accept': return fetch('/api/accept', options);
  }
}

export async function action(kind: Action, data: Record<string, string> = {}) {
  error.set('');
  busy.set(true);
  try {
    const res = await post(kind, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    if (res.status === 401) {
      error.set('Bitte erneut anmelden.');
      return;
    }
    const body = await res.json();
    if (!res.ok) {
      error.set(body.Error);
      return;
    }
    return body.Code as string;
  } catch {
    error.set('Keine Verbindung zum Server. Bitte erneut versuchen.');
  } finally {
    busy.set(false);
  }
}
export function connect<T extends Presence | Snapshot>(
  path: string,
  receive: (v: T) => void,
  offline: () => void,
  membership?: { code: string; missing: () => void },
) {
  let ws: WebSocket,
    timer: ReturnType<typeof setTimeout>,
    stopped = false,
    snapshotVersion = 0,
    delay = 600;
  function open() {
    ws = new WebSocket(
      (location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + path,
    );
    ws.onmessage = (e) => {
      if (stopped) return;
      delay = 600;
      const v: T | Failure = JSON.parse(e.data);
      if ('Error' in v) error.set(v.Error);
      else {
        snapshotVersion++;
        receive(v);
      }
    };
    ws.onclose = (e) => {
      if (stopped) return;
      offline();
      if (e.code === 4001) {
        stopped = true;
        error.set(
          'Sitzung beendet oder in einem anderen Tab geöffnet. Bitte Seite neu laden.',
        );
        return;
      }
      if (membership) {
        // Opening another socket is not recovery. Only a snapshot supersedes this check.
        const version = snapshotVersion;
        fetch('/api/membership?code=' + encodeURIComponent(membership.code))
          .then((res) => {
            if (stopped || snapshotVersion !== version || res.status !== 404) return;
            stopped = true;
            clearTimeout(timer);
            ws.close();
            error.set('Dieses Spiel ist nicht mehr verfügbar.');
            membership.missing();
          })
          .catch(() => {
            // A network failure is not evidence that the game is gone.
          });
      }
      timer = setTimeout(open, delay);
      delay = Math.min(delay * 2, 5000);
    };
  }
  open();
  return {
    close() {
      stopped = true;
      clearTimeout(timer);
      ws.close();
    },
    send(round: Round, Kind: Command, Player: number, Column?: number) {
      if (ws.readyState !== WebSocket.OPEN) return;
      error.set('');
      ws.send(
        JSON.stringify({
          Kind,
          Round: round.ID,
          Request: round.Pending?.ID,
          Player,
          Column,
        }),
      );
    },
  };
}
