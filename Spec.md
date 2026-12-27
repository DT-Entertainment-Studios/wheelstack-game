# Wheelstack

Two players take turns dropping wheels into a workshop rack. They can share a computer or
play online. Both settings offer the same two modes, follow the same rules and use the same
server. This document describes the intended game, not a running implementation.

## Board and turns

Start with an empty rack **seven columns wide and six rows high**. Each player owns one
wheel design for the round. The server chooses the starter, then players alternate.

On a turn, choose a column. The wheel falls to its lowest empty cell. The server rejects
drops into out-of-range or full columns and drops made out of turn, before start, during
a pause or after the round ends. Rejection changes nothing, including whose turn it is.

After each legal drop, check horizontal, vertical and both diagonal directions. A line is
an uninterrupted sequence of wheels belonging to one player. Empty cells, opposing wheels
and board edges break a line. Lines never wrap around the rack.

### First four (default: „Vier in einer Reihe“)

The first player to make a line of at least four wins immediately. Highlight the full length
of every winning line made by the last drop. Check for a win even on drop 42. A full board
without a winning line is a draw.

### Full board („Volles Brett“)

Keep playing until all 42 cells are occupied. Show both scores from the initial 0:0, update
them after every drop and display the final totals with the result. The higher score wins.
Equal scores give a draw.

Count **one point per maximal line of four or more**. For each player and direction, start
counting only where the preceding cell in that direction is not that player's wheel.
Follow the line to its end and score it once if it qualifies. Count directions independently,
even when lines share a wheel. Scores describe the current board, not a running sum of
points awarded on past turns. Highlight each scoring line end to end, including extensions.
Keep both directions visible at crossings.

### Examples

Columns are numbered 1 to 7 from left to right. In each sequence A starts and B replies.

| Drops or position | Expected outcome |
| --- | --- |
| `2, 2, 2, 2, 2, 2` then A tries `2` again | Six wheels fill column 2 from the bottom. Reject the seventh. A still plays. |
| `1, 7, 2, 7, 3, 7, 4` | A wins in the default mode. In full-board mode the score is 1:0 and B plays next. |
| Continue that full-board game with `6, 5` | A's bottom line now spans columns 1 to 5. Highlight all five wheels. The score stays 1:0. |
| A horizontal four intersects a vertical four of the same player | The seven distinct wheels form two lines, worth two points in full-board mode. |
| Fill column 1 completely, then column 2, and so on through column 7 in full-board mode | The six rows alternate between solid A and solid B. Each row scores once. The result is a 3:3 draw. |

## Playing together

### On one computer

One player signs in and selects local play, chooses the mode and starts a private round
against a guest. The guest needs no account. Both seats use the same screen and controls.
Show the active player and wheel before each turn.

The server associates the game with the signed-in identity. Refreshing the page restores
the board, turn, scores and any pending prompt or result. No room code, join link or
invitation exposes this game to another account.

### Online rooms

An online room has exactly two seats for distinct signed-in users. The creator takes the
host seat, chooses the mode and starts the round only when both seats are occupied and
connected. Only the host can start it. The mode is fixed at start. There are no spectators
or matchmaking.

The server assigns a unique six-letter code among open rooms. A second player can enter
the code, open `/room/<code>` or accept an invitation. All three paths check identity and
seat availability on the server. A code or link does not bypass login. Two simultaneous
joins cannot claim the same seat. Reject a third user without revealing the board.

**Invitations.** A seated player can invite another signed-in user who is online on the
start page and free to join. The recipient sees the invitation in their inbox. Keep at most
one pending invitation per room and recipient. An invitation does not reserve a seat.

- Acceptance joins the recipient if the room still has a free seat. Declining removes the
  invitation. The sender can cancel it before acceptance.
- Joining by any route clears invitations that the joining user can no longer accept.
  Remove outstanding invitations for a room when it fills, starts or closes. Reject stale
  acceptances. Invitations have no expiry timer.
- A user can occupy only one room at a time. Explicitly leaving before start frees the
  seat. If the host leaves, the remaining player becomes host. Close an empty lobby.

**Example:** The host invites B twice and C once. B sees one invitation. C joins by link.
Both invitations disappear, and B cannot enter using the old invitation.

### Connection loss and resignation

Losing the play connection or closing the tab is not an explicit exit. Reserve the seat
for the same authenticated identity. Pause an active round indefinitely while either
player is disconnected. Show who is missing and offer a way back to the room on the
returning player's start page. A different identity cannot take the seat, even with the code.

The connected player can wait or resign. Resigning loses the round for the player who
resigns, even if the opponent is offline. There is no timeout, automatic win or automatic
draw. Resignation ends any pending takeback and cannot be undone.

On return, send the authoritative state to the player. Resume play only when both players
are connected and no consent decision is pending. Reconnecting to a finished round shows
the result, not a new game. A disconnect alone never changes a result or counts as a vote.

## Starts and replays

Choose the starter of a new game uniformly at random. Use Go's `crypto/rand` for **all**
random choices, including room codes and starter draws.

After a result, replay starts a fresh round with the same players and mode. Online, both
players must agree and be connected. One vote alone leaves the result visible. Locally,
one click starts the replay. Clear the board, scores, move history, result and votes for
the new round. The loser starts, including after resignation. After a draw, choose again
at random. To change mode, leave and set up a new game.

## Taking back a turn

These rules apply in both modes, online and locally. A player may request removal of
**their most recent drop** whether or not the opponent has already replied. Each drop can
be requested only once. A player with no wheel on the board cannot request a takeback.
An earlier drop does not become eligible again if its request was already used.

Allow requests during play and after a win or full board until a replay starts or either
player explicitly exits the finished game. A single replay vote does not close this window.
Never allow a takeback after resignation.

1. Identify the requesting player's latest drop and show exactly which wheels would be
   removed. Mark that drop's request as used. Allow only one pending request. Block new
   drops, other requests and replay actions until it is resolved.
2. Ask the opponent for consent. On one computer, immediately address the question to
   the opponent by name. Require an explicit decision.
3. Apply exactly one of these outcomes:

   | Decision | Effect |
   | --- | --- |
   | Opponent approves | Remove the requested drop and the opponent's subsequent reply, if any. Return the turn to the requester. Recompute scores and highlights from the remaining board. Clear any result and all replay votes. |
   | Opponent rejects | Keep the board, turn, scores, highlights, result and votes unchanged. |
   | Requester cancels | Same as rejection. Neither outcome allows a second request for that drop. |

A disconnect does not resolve a request. Retain the request and its used status across
refresh and reconnect. Show any still-pending decision on return. Resolving a request
never lifts a separate disconnect pause, even if approval reopens a finished round.
In an unfinished round the connected player can still resign. Explicit exit from a
finished game closes any pending request and preserves the result. Ignore late responses
to closed requests.

### Consent examples

- **No reply:** A drops in column 3 and asks before B moves. B approves. Only that wheel
  comes out, and A plays again. A new drop in column 3 has its own request allowance.
- **Reply and win:** In the default sequence `1, 7, 2, 7, 3, 7, 4`, A wins and votes for
  replay. B requests the sixth drop back. A approves. Remove A's winning wheel in column 4
  and B's top wheel in column 7. Five wheels remain. Clear the win, highlight and vote.
  B plays next.
- **Full board:** In the 3:3 example, B requests drop 42 back. Approval removes the top
  wheel of column 7. The top row still scores once for its six wheels. The score remains
  3:3, but the draw is gone and B has a turn.
- **Disconnect:** During play A requests a takeback and B disconnects. A cannot move.
  If B returns and rejects, play continues from the unchanged position. If A cancels
  while B is away, play still waits for B. In either case A cannot ask again for that drop.

## Interface

All player-facing text is German, including invitations, validation errors, pauses, consent
prompts and results. Carry the workshop theme from the start page and room through play
and the result screen. Use a tire rack for the board and show the player's wheel beside
their name, turn indicator and score.

Illustrate both game pieces with alloy rims. Give player 1 five broad spokes painted
Pure Orange (RAL 2004) and player 2 ten narrow spokes painted Signal Blue (RAL 5005).
Use outlines or connecting marks for scoring and winning lines without hiding the wheel
designs. Pair visual states with text, for example „Gast ist am Zug“, „Zug zurücknehmen?“
and „Unentschieden“. A player must be able to identify ownership, the turn and highlighted
lines in grayscale.

Use Material Web components, Tabler icons and corporate design tokens for color, typography
and shape. Use a white page surface in light mode. Rim paint is part of the game artwork,
not an interface accent. In the interface, reserve orange for at most one call to action
per view, active navigation and chart highlights. Use black text on orange.

## Technical requirements

- **Identity:** Serve the application only through a trusted OAuth2 proxy. The proxy must
  strip client-supplied identity headers and set `X-Forwarded-User` to the stable user ID.
  Reject protected HTTP requests and WebSocket handshakes with HTTP 401 if the ID is
  missing or blank. Never authorize a seat by display name. The local guest acts through
  the signed-in session, not a second login.
- **Authority and lifetime:** One Go server owns users, presence, invitations, rooms and
  game state in memory. Use the same rule engine for local and online play. Validate and
  apply actions in order per game. Never accept a client-supplied board, score or result.
  No external database or durable match storage is used. A server restart loses all games
  and invitations. Inform returning users when their game no longer exists.
- **Transport:** Use REST for room actions and separate reconnecting Gorilla WebSocket
  connections for play and presence. Send turns, decisions and resulting game state over
  the play connection. Use presence for availability and inbox updates. Losing presence
  alone is not a play disconnect. Resynchronize each connection from server state on return.
- **Client:** Build a static single-page application with Svelte 5, SvelteKit 3, TypeScript
  and Vite. Go serves the built files and supports direct navigation to room links. Use
  Vitest for frontend tests.

### Integration checks

1. Refresh a local game with a pending takeback. The same account immediately sees the
   same consent question, not a new game. A different account cannot retrieve it.
2. Join online by code, disconnect on your turn and return with the same ID. The board
   and turn must match. Repeat with the other player resigning while you are away. On
   return you see a win by resignation, with no takeback available.
3. Finish a round, agree to replay and verify the same mode and an empty rack. Verify
   the loser starts after a decisive result and a fresh draw occurs after a tie.
4. Send a blank identity header to the server for a room action and a play handshake.
   Both must fail with 401. Restart the server and verify that an old room link cannot
   restore its former game.
