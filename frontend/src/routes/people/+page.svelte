<script lang="ts">
  import { onMount } from "svelte";
  import { getPeople, addPerson } from "$lib/api";

  let people: any[] = [];
  let name = "";

  async function refresh() {
    people = await getPeople();
  }

  async function add() {
    if (!name) return;
    await addPerson(name);
    name = "";
    await refresh();
  }

  onMount(refresh);
</script>

<h2 class="text-2xl font-semibold mb-4">People</h2>

<div class="flex gap-2 mb-4">
  <input
    bind:value={name}
    placeholder="Name"
    class="border p-2 rounded w-full"
  />
  <button
    on:click={add}
    class="bg-blue-600 text-white px-4 rounded hover:bg-blue-700"
  >
    Add
  </button>
</div>

<div class="bg-white shadow rounded-xl divide-y">
  {#each people as p}
    <div class="p-3">{p.name}</div>
  {/each}
</div>
