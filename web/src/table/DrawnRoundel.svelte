<!--
  A drawn marker token: an ink roundel with a coloured rim, a word on its top arc and one on its
  bottom arc, and the token's own sign in the middle (children). The first player token
  (FirstPlayerArt.svelte) and the active counter (ActiveCounterArt.svelte) draw their stand-ins
  with it. It fills its box.
-->
<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    label,
    top,
    bottom,
    rim,
    rimWidth,
    defs,
    children,
  }: {
    /** The token's accessible name. */
    label: string;
    /** The word on the top arc. */
    top: string;
    /** The word on the bottom arc. */
    bottom: string;
    /** The rim's paint: a colour, or a gradient of `defs`. */
    rim: string;
    /** The rim's width, in the roundel's 64 units. */
    rimWidth: number;
    /** More definitions the token's paints need, such as the rim's gradient. */
    defs?: Snippet;
    /** The sign in the middle, drawn over the roundel and under the words. */
    children: Snippet;
  } = $props();

  // Several drawn tokens can show at once (the table's and a ghost): each names its own paths.
  const uid = $props.id();
  const topPathId = `${uid}-top`;
  const bottomPathId = `${uid}-bot`;
</script>

<svg viewBox="0 0 64 64" role="img" aria-label={label}>
  <defs>
    <path id={topPathId} d="M12 32a20 20 0 0 1 40 0" />
    <path id={bottomPathId} d="M9.5 32a22.5 22.5 0 0 0 45 0" />
    {@render defs?.()}
  </defs>
  <circle cx="32" cy="32" r="30" fill="#0d111b" stroke={rim} stroke-width={rimWidth} />
  {@render children()}
  <text class="arc-text"
    ><textPath href="#{topPathId}" startOffset="50%" text-anchor="middle">{top}</textPath></text
  >
  <text class="arc-text"
    ><textPath href="#{bottomPathId}" startOffset="50%" text-anchor="middle">{bottom}</textPath
    ></text
  >
</svg>

<style>
  svg {
    width: 100%;
    height: 100%;
    display: block;
    pointer-events: none;
  }

  .arc-text {
    font-family: var(--font);
    font-stretch: 75%;
    font-weight: 800;
    font-size: 7.5px;
    letter-spacing: 1.4px;
    fill: var(--text);
  }
</style>
