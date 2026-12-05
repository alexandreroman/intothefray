<!--
  The first player token's art: the theme's image, or a drawn stand-in
  without one (or when the image fails to load). It fills its box: the token
  on the table (MarkerToken.svelte), or a theme's preview in the options.
-->
<script lang="ts">
  import type { Theme } from '../lib/theme';
  import DrawnRoundel from './DrawnRoundel.svelte';
  import { firstPlayerUrl } from './theme';

  let {
    theme,
  }: {
    /** The theme to draw it in; the stored one by default (the options preview others). */
    theme?: Theme;
  } = $props();

  const url = $derived(firstPlayerUrl(theme));
  let broken = $state(false);
</script>

{#if url && !broken}
  <img src={url} alt="First player" draggable="false" onerror={() => (broken = true)} />
{:else}
  <!-- The drawn stand-in: an ink roundel with a spark rim and a four-pointed spark. -->
  <DrawnRoundel label="First player" top="FIRST" bottom="PLAYER" rim="#ffce3a" rimWidth={3}>
    <path d="M32 20.5l3.1 8.4 8.4 3.1-8.4 3.1-3.1 8.4-3.1-8.4-8.4-3.1 8.4-3.1z" fill="#ffce3a" />
  </DrawnRoundel>
{/if}

<style>
  img {
    width: 100%;
    height: 100%;
    display: block;
    object-fit: contain;
    pointer-events: none;
  }
</style>
