<script lang="ts">
  import Wheel from './Wheel.svelte';
  import type { Round } from './protocol';
  let {
    round,
    players,
    enabled,
    drop,
  }: {
    round: Round;
    players: string[];
    enabled: boolean;
    drop: (col: number) => void;
  } = $props();
  const removal = $derived(round.Pending ? round.Moves?.slice(round.Pending.Index) : []);
  const rows = [5, 4, 3, 2, 1, 0];
  function describe(x: number) {
    return rows
      .map((y) => {
        const seat = round.Board[y][x];
        return seat ? `Spieler ${seat} (${players[seat - 1]})` : 'leer';
      })
      .join(', ');
  }
</script>

<div class="rack">
  <div class="frame">
    {#each Array(7) as _, x}
      <button
        disabled={!enabled || !!round.Board[5][x]}
        aria-label="Spalte {x + 1}{round.Board[5][x] ? ', voll' : ''}: {describe(x)}"
        onclick={() => drop(x + 1)}
      >
        {#each rows as y}
          <span class="cell">
            {#if round.Board[y][x]}
              <span
                class={{
                  wheel: true,
                  remove: removal?.some((m) => m.X === x && m.Y === y),
                }}
              >
                <Wheel player={round.Board[y][x]} />
              </span>
            {/if}
          </span>
        {/each}
      </button>
    {/each}
    <svg class="lines" viewBox="0 0 700 600" aria-hidden="true">
      {#each round.Lines ?? [] as { Start, End }}
        <g
          transform="translate({50 + Start.X * 100} {550 -
            Start.Y * 100}) rotate({(Math.atan2(Start.Y - End.Y, End.X - Start.X) * 180) /
            Math.PI})"
        >
          <rect
            x="-45"
            y="-45"
            width={90 + 100 * Math.hypot(Start.X - End.X, Start.Y - End.Y)}
            height="90"
            rx="45"
          />
        </g>
      {/each}
    </svg>
  </div>
</div>

<style>
  .rack {
    --steel: linear-gradient(
      to bottom,
      var(--cd-gray-300),
      var(--cd-gray-500) 20%,
      var(--cd-gray-700) 75%,
      var(--cd-gray-950) 80%
    );
    --rail: linear-gradient(
      to right,
      var(--cd-gray-300),
      var(--cd-gray-500) 15%,
      var(--cd-gray-700) 73%,
      var(--cd-gray-950) 85%
    );
    container-type: inline-size;
    margin: 0 auto 16px;
    width: 100%;
    position: relative;
    background: var(--md-sys-color-surface-bright);
    border-radius: var(--small);
    padding: 0 3%;
    box-shadow: 0 12px 18px color-mix(in srgb, var(--cd-ral9005) 18%, transparent);
  }
  :global(html[data-theme="light"]) .rack {
    --slot-fill: var(--md-sys-color-surface-container-high);
    --slot-rim: var(--md-sys-color-outline);
    --seam-start: var(--md-sys-color-outline-variant);
    --seam-end: var(--md-sys-color-outline);
    --rack-marker: var(--md-sys-color-on-surface);
    --rack-halo: var(--md-sys-color-surface);
  }
  .rack:before,
  .rack:after {
    content: '';
    position: absolute;
    top: -1%;
    bottom: -2%;
    width: 3.3%;
    border-radius: 3px;
    background:
      radial-gradient(
          ellipse 20% 12% at 45% 50%,
          var(--cd-ral9005) 70%,
          var(--cd-gray-400) 85%,
          transparent 100%
        )
        0 0/100% 5.555%,
      var(--rail);
  }
  .rack:before {
    left: 0;
  }
  .rack:after {
    right: 0;
  }
  .frame {
    position: relative;
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    background:
      repeating-linear-gradient(
        45deg,
        transparent 0 5px,
        var(--md-sys-color-surface-container-high) 5px 6px
      ),
      linear-gradient(var(--md-sys-color-surface), var(--md-sys-color-surface-bright));
    border-top: 4px solid var(--cd-gray-600);
  }
  .frame:after {
    content: '';
    position: absolute;
    inset: auto -4% -1.6% -4%;
    height: 2%;
    background: var(--steel);
    border-radius: 2px;
  }
  .frame button {
    display: block;
    position: relative;
    border: none;
    padding: 0;
    min-width: 0;
    background: transparent;
    opacity: 1;
    border-radius: 0;
    color: var(--ink);
  }
  .frame button:enabled:hover,
  .frame button:focus-visible {
    background: color-mix(in srgb, var(--rack-marker, var(--cd-gray-200)) 14%, transparent);
    box-shadow: none;
  }
  .frame button:enabled:is(:hover, :focus-visible)::after {
    content: '';
    position: absolute;
    inset: 0;
    z-index: 3;
    pointer-events: none;
    border: 2px solid var(--md-sys-color-secondary);
  }
  .frame button:enabled:focus-visible::after {
    border: 3px solid var(--rack-marker, var(--cd-gray-50));
    box-shadow: inset 0 0 0 1px var(--rack-halo, var(--cd-ral9005));
  }
  .cell {
    display: grid;
    place-items: center;
    aspect-ratio: 1;
    position: relative;
    background:
      linear-gradient(
        to right,
        var(--seam-start, var(--cd-gray-700)),
        transparent 4%,
        transparent 96%,
        var(--seam-end, var(--md-sys-color-surface))
      ),
      radial-gradient(
        circle,
        var(--slot-fill, var(--md-sys-color-surface)) 53%,
        var(--slot-rim, var(--md-sys-color-surface-container-high)) 56%,
        transparent 58%
      );
  }
  .cell:after {
    content: '';
    position: absolute;
    inset: auto 0 -4%;
    height: 10%;
    background: var(--steel);
    z-index: 1;
  }
  .wheel {
    width: 85%;
    display: block;
    filter: drop-shadow(0 2px 2px var(--cd-ral9005));
  }
  .remove:after {
    content: '×';
    position: absolute;
    right: -6%;
    top: -4%;
    background: var(--md-sys-color-error-container);
    color: var(--md-sys-color-on-error-container);
    font-size: 4cqw;
    border: 2px solid currentColor;
    line-height: 1;
    width: 1em;
    border-radius: 50%;
    z-index: 4;
  }
  .lines {
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 2;
    fill: none;
    stroke: var(--rack-marker, var(--cd-gray-50));
    stroke-width: 5;
    filter: drop-shadow(0 1px 2px var(--rack-halo, var(--cd-ral9005)));
  }
  @media (prefers-reduced-motion: no-preference) {
    .wheel {
      animation: land 0.24s ease-out;
    }
    @keyframes land {
      from {
        transform: translateY(-42%);
        opacity: 0.2;
      }
      80% {
        transform: translateY(3%);
      }
    }
  }
</style>
