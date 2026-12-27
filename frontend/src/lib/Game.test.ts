import { it, expect } from 'vitest';
import { eligible } from './client';
import type { Round } from './protocol';
it('checks the latest move of each player even after a result', () => {
  const round: Round = {
    ID: 'r',
    Board: [],
    Turn: 2,
    Scores: [1, 0],
    Lines: [],
    Result: { Winner: 1, Resigned: false },
    Pending: null,
    Votes: [true, false],
    Moves: [
      { Player: 1, X: 0, Y: 0, Used: false },
      { Player: 2, X: 1, Y: 0, Used: false },
      { Player: 1, X: 2, Y: 0, Used: true },
    ],
  };
  expect(eligible(round, 1)).toBe(false);
  expect(eligible(round, 2)).toBe(true);
  expect(eligible({ ...round, Pending: { ID: 'q', Player: 1, Index: 2 } }, 2)).toBe(false);
  expect(eligible({ ...round, Result: { Winner: 2, Resigned: true } }, 2)).toBe(false);
});
