<script lang="ts">
  let { player, showcase = false }: { player: number; showcase?: boolean } = $props();
  const id = $props.id();
  const paint = (name: string) => `url(#${id}-${name})`;
  const rim = $derived(player === 1 ? 'var(--cd-ral2004)' : 'var(--cd-ral5005)');
  const highlight = $derived(player === 1 ? 'var(--cd-orange-400)' : 'var(--cd-blue-400)');
  const shadow = $derived(player === 1 ? 'var(--cd-orange-700)' : 'var(--cd-blue-900)');
</script>

<svg
  viewBox={showcase ? '-154 -106 264 212' : '-102 -102 204 204'}
  aria-hidden="true"
  focusable="false"
>
  <defs>
    <linearGradient id="{id}-metal" x2=".36" y2="1">
      {#each [highlight, rim, shadow, rim, highlight, rim, shadow, rim] as shade, i}
        <stop offset={i / 7} stop-color={shade} />
      {/each}
    </linearGradient>
    <linearGradient id="{id}-rubber" x2=".38" y2="1">
      {#each [600, 850, 950, 900, 950, 950, 900] as shade, i}<stop
          offset={i / 6}
          stop-color="var(--cd-gray-{shade})"
        />{/each}
    </linearGradient>
    <radialGradient id="{id}-depth">
      <stop offset=".35" stop-color="var(--cd-gray-700)" /><stop
        offset="1"
        stop-color="var(--cd-ral9005)"
      />
    </radialGradient>
    <linearGradient id="{id}-alloy" x2="1" y2=".24">
      <stop offset=".18" stop-color={highlight} />
      <stop offset=".52" stop-color={rim} />
      <stop offset=".72" stop-color={rim} />
      <stop offset="1" stop-color={shadow} />
    </linearGradient>
    <path id="{id}-arc" d="M-78 0A78 78 0 0 1 78 0" />
  </defs>
  {#if showcase}
    <g fill={paint('rubber')}>
      <circle cx="-46" r="100" /><path d="M-46 -100H0V100H-46Z" />
      {#each Array.from({ length: 32 }, (_, i) => ((i + 0.5) * Math.PI) / 32) as a}
        <g
          transform="translate({-100 * Math.sin(a)} {-100 * Math.cos(a)}) scale(1 {Math.sin(
            a,
          )})"
        >
          <path
            d="M-46 -4l11 3 2 -3h15l3 4 14 -4v8l-14 3 -5 -4h-12l-3 3 -11 -3Z"
            fill="var(--cd-ral9005)"
          />
          <path
            d="M-46 -4l11 3 2 -3h15l3 4 14 -4"
            stroke="var(--cd-gray-600)"
            stroke-width="1.3"
            fill="none"
          />
        </g>
      {/each}
      {#each [13, 31] as x}<path
          d="M{-x} -100a100 100 0 0 0 0 200"
          fill="none"
          stroke="var(--cd-ral9005)"
          stroke-width="3"
        />{/each}
    </g>
  {/if}
  <circle r="99" fill={paint('rubber')} stroke="var(--cd-ral9005)" stroke-width="2" />
  <circle
    r="96"
    fill="none"
    stroke="var(--cd-ral9005)"
    stroke-dasharray="3 4"
    stroke-width="5"
  />
  <circle r="92" fill="none" stroke="var(--cd-gray-700)" />
  {#if showcase}
    {#each [0, 180] as a}<text
        transform="rotate({a})"
        fill="var(--cd-gray-500)"
        font-weight="bold"
        font-size="10"
        letter-spacing="2"
      >
        <textPath href="#{id}-arc" startOffset="50%" text-anchor="middle">
          {a ? '225 / 45 R 18' : 'WHEELSTACK'}
        </textPath>
      </text>{/each}
    {#each [-1, 1] as side}{#each Array(10) as _, i}<path
          transform="scale({side} 1) rotate({i * 4 - 18})"
          d="M75 1L88 -2"
          stroke-width="2"
          stroke="var(--cd-gray-700)"
        />{/each}{/each}
  {/if}
  <circle r="71" fill={paint('metal')} stroke={shadow} stroke-width="4" />
  <circle r="64" fill={paint('depth')} stroke={highlight} stroke-width="2" />
  <circle r="60" fill="none" stroke={rim} stroke-width="6" />
  <g fill={paint('alloy')}>
    {#if player === 1}
      {#each Array(5) as _, i}
        <g transform="rotate({72 * i})">
          <path d="M-16 -17L-12 -48L-20 -59Q0 -65 20 -59L12 -48L16 -17Z" />
          <path d="M-16 -17L-12 -48L-20 -59L-7 -50L-10 -22Z" fill={paint('metal')} />
          <path d="M16 -17L12 -48L20 -59L8 -50L10 -22Z" fill={shadow} />
        </g>
      {/each}
    {:else}
      {#each Array(10) as _, i}
        <g transform="rotate({36 * i + 18})">
          <path d="M-7 -21L-4 -52L-7 -62L10 -61L6 -21Z" />
          <path d="M-7 -21L-4 -52L-7 -62L0 -53L-3 -21Z" fill={highlight} />
        </g>
      {/each}
    {/if}
  </g>
  <circle r="23" fill={paint('metal')} stroke={rim} stroke-width="4" />
  {#each Array(5) as _, i}<g transform="rotate({72 * i + 36})">
      <circle cy="-17" r="4.7" fill="var(--cd-ral9005)" /><circle
        cy="-16"
        r="2.8"
        fill={paint('metal')}
      />
    </g>{/each}
  <circle r="10.5" fill={shadow} /><circle r="8" fill={rim} />
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    height: auto;
    overflow: visible;
  }
</style>
