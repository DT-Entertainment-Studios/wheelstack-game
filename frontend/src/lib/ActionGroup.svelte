<script lang="ts">
  import { tick, untrack, type Snippet } from 'svelte';

  interface Props {
    neutral?: Snippet;
    secondary?: Snippet;
    primary?: Snippet;
  }

  let { neutral, secondary, primary }: Props = $props();
  let group: HTMLDivElement;
  let row = $state(false);
  const priorities = ['neutral', 'secondary', 'primary'] as const;
  const actions = $derived({ neutral, secondary, primary });
  const slots = $derived(priorities.filter(key => actions[key]));

  // A dialog can request layout immediately after showModal(), before choosing initial focus.
  export async function measure() {
    const available = group.getBoundingClientRect().width;
    if (!available) return;
    const gap = parseFloat(getComputedStyle(group).columnGap);
    let required = gap * (group.childElementCount - 1);
    for (const item of group.children) required += item.getBoundingClientRect().width;
    const fits = required <= available;
    if (fits === row) return;

    const focused = document.activeElement;
    row = fits;
    if (focused instanceof HTMLElement && group.contains(focused)) {
      // Moving a keyed node may blur it. Respect any deliberate focus change.
      await tick();
      if (document.activeElement === document.body && focused.isConnected) {
        focused.focus({ preventScroll: true });
      }
    }
  }

  $effect(() => {
    // Reordering changes the group's height. Don't resize it during observer delivery.
    let frame: number;
    const observer = new ResizeObserver(() => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(measure);
    });
    observer.observe(group);
    for (let i = 0; i < slots.length; i++) observer.observe(group.children[i]);
    untrack(measure);
    return () => {
      observer.disconnect();
      cancelAnimationFrame(frame);
    };
  });
</script>

<div bind:this={group} class={['group', { row }]}>
  {#each row ? slots : [...slots].reverse() as key (key)}
    <div class="item">{@render actions[key]?.()}</div>
  {/each}
</div>

<style>
  div {
    display: flex;
    min-width: 0;
  }

  .group {
    flex-direction: column;
    align-items: flex-end;
    gap: 12px;
  }

  .row {
    flex-direction: row;
    justify-content: flex-end;
    align-items: center;
  }

  .item {
    flex: none;
    width: max-content;
    max-width: 100%;
    overflow-wrap: anywhere;
  }
</style>
