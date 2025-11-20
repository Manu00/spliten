<script lang="ts">
  import { onMount } from "svelte";
  import { getSummary, getGroups } from "$lib/api";
  import GroupCard from "$lib/components/GroupCard.svelte";

  let summary: any = null;
  let groups: any[] = [];
  let loadingGroups = true;

  onMount(async () => {
    const [s, g] = await Promise.all([getSummary("monthly"), getGroups()]);
    summary = s;
    groups = g;
    loadingGroups = false;
  });
</script>

<h2 class="text-2xl font-semibold mb-4">Current Balances</h2>

{#if summary}
  <p class="text-gray-500 mb-4">
    Period: {summary.from} - {summary.to}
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


<h2 class="text-2xl font-semibold mt-8 mb-4">Groups</h2>

{#if loadingGroups}
  <p>Loading groups...</p>
{:else if groups.length === 0}
  <p class="text-gray-500">No groups yet. Create one on the Groups page.</p>
{:else}
  <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
    {#each groups as group}
      <GroupCard {group} showAdd={true}>
        <a slot="footer" href={`/groups/${group.id}`} class="btn btn-primary w-full">View Details</a>
      </GroupCard>
    {/each}
  </div>
{/if}
