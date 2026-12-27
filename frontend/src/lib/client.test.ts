import { afterEach, expect, it, vi } from 'vitest';
import { action, connect, error, normalize } from './client';
import { get } from 'svelte/store';
import type { Presence } from './protocol';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});
it('normalizes codes without turning the private route into an online room', () => {
  expect(normalize(' abcdEf ')).toBe('ABCDEF');
  expect(normalize('local')).toBe('local');
});
it('does not navigate on rejected joins', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => Response.json({ Error: 'Raum belegt' }, { status: 409 })),
  );
  expect(await action('join', { Code: 'ABCDEF' })).toBeUndefined();
  expect(get(error)).toBe('Raum belegt');
});
function mockSockets(failAfter?: number) {
  vi.useFakeTimers();
  const sockets: Socket[] = [];
  class Socket {
    onclose!: (ev: { code: number }) => void;
    onmessage!: (ev: { data: string }) => void;
    close = vi.fn();
    constructor(public url: string) {
      sockets.push(this);
      if (failAfter !== undefined) setTimeout(() => this.onclose({ code: 1006 }), failAfter);
    }
  }
  vi.stubGlobal('location', { protocol: 'https:', host: 'test' });
  vi.stubGlobal('WebSocket', Socket);
  return sockets;
}
function delayedMissingGame() {
  vi.stubGlobal('fetch', () => new Promise<Response>((resolve) => {
    setTimeout(() => resolve(new Response(null, { status: 404 })), 5100);
  }));
  const missing = vi.fn();
  const receive = vi.fn();
  const play = connect('/play?code=ABCDEF', receive, vi.fn(), { code: 'ABCDEF', missing });
  return { play, receive, missing };
}
it('honors a 5100 ms membership check across repeated 50 ms socket failures', async () => {
  const sockets = mockSockets(50);
  const { missing } = delayedMissingGame();
  await vi.advanceTimersByTimeAsync(5149);
  expect(sockets).toHaveLength(4);
  expect(missing).not.toHaveBeenCalled();
  await vi.advanceTimersByTimeAsync(1);
  expect(missing).toHaveBeenCalledOnce();
  await vi.advanceTimersByTimeAsync(59600);
  expect(missing).toHaveBeenCalledOnce();
  expect(sockets).toHaveLength(4);
});
it.each(['snapshot', 'unmount'] as const)('ignores a delayed 404 after %s', async (event) => {
  const sockets = mockSockets();
  const { play, receive, missing } = delayedMissingGame();
  sockets[0].onclose({ code: 1006 });
  await vi.advanceTimersByTimeAsync(600);
  if (event === 'snapshot') {
    sockets[1].onmessage({ data: JSON.stringify({ Code: 'ABCDEF' }) });
    expect(receive).toHaveBeenCalledOnce();
  } else {
    play.close();
  }
  await vi.advanceTimersByTimeAsync(5100);
  expect(missing).not.toHaveBeenCalled();
  expect(sockets[1].close).toHaveBeenCalledTimes(event === 'snapshot' ? 0 : 1);
  if (event === 'snapshot') play.close();
});
it('reports a lost game even before receiving the first play snapshot', async () => {
  const sockets = mockSockets();
  const missing = vi.fn();
  const fetch = vi.fn().mockResolvedValue(new Response(null, { status: 404 }));
  vi.stubGlobal('fetch', fetch);
  connect('/play?code=ABCDEF', vi.fn(), vi.fn(), { code: 'ABCDEF', missing });
  sockets[0].onclose({ code: 1006 });
  await vi.runAllTimersAsync();
  expect(fetch).toHaveBeenCalledWith('/api/membership?code=ABCDEF');
  expect(missing).toHaveBeenCalledOnce();
  expect(get(error)).toBe('Dieses Spiel ist nicht mehr verfügbar.');
  expect(sockets).toHaveLength(1);
});
it('keeps retrying when membership is confirmed or unavailable', async () => {
  const sockets = mockSockets();
  const missing = vi.fn();
  vi.stubGlobal('fetch', vi.fn()
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce(new Response(null, { status: 204 })));
  const play = connect('/play?code=ABCDEF', vi.fn(), vi.fn(), { code: 'ABCDEF', missing });
  sockets[0].onclose({ code: 1006 });
  await vi.advanceTimersByTimeAsync(600);
  sockets[1].onclose({ code: 1006 });
  await vi.advanceTimersByTimeAsync(1200);
  expect(sockets).toHaveLength(3);
  expect(missing).not.toHaveBeenCalled();
  play.close();
});
it('reconnects only the failed channel and stops on unmount', () => {
  const sockets = mockSockets();
  const a = connect<Presence>('/presence', vi.fn(), vi.fn());
  const b = connect('/play?code=ABCDEF', vi.fn(), vi.fn());
  sockets[0].onclose({ code: 1013 });
  sockets[1].onclose({ code: 4001 });
  vi.advanceTimersByTime(600);
  expect(sockets.map((s) => s.url)).toEqual([
    'wss://test/presence',
    'wss://test/play?code=ABCDEF',
    'wss://test/presence',
  ]);
  sockets[2].onclose({ code: 1006 });
  a.close();
  b.close();
  vi.runAllTimers();
  expect(sockets).toHaveLength(3);
});
