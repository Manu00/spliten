<script lang="ts">
  import { onMount } from "svelte";
  import { getSummary } from "$lib/api";

  let summary: any = null;

  onMount(async () => {
    summary = await getSummary("monthly");
  });
</script>

<h2 class="text-2xl font-semibold mb-4">Current Balances</h2>

{#if summary}
  <p class="text-gray-500 mb-4">
    Period: {summary.from} – {summary.to}
  </p>
  <div class="bg-white shadow rounded-xl divide-y">
    {#each summary.balances as b}
      <div class="flex justify-between p-3">
        <span>{b.name}</span>
        <span class={b.net_cents >= 0 ? "text-green-600" : "text-red-600"}>
          {b.net_cents / 100} €
        </span>
      </div>
    {/each}
  </div>
{:else}
  <p>Loading summary...</p>
{/if}
