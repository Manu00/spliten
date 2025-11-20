<script>
  import { onMount } from "svelte";

  let people = [];
  let name = "";

  async function loadPeople() {
    const res = await fetch("http://localhost:8080/api/people");
    people = await res.json();
  }

  async function addPerson() {
    if (!name.trim()) return;
    await fetch("http://localhost:8080/api/people", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name })
    });
    name = "";
    await loadPeople();
  }

  onMount(loadPeople);
</script>

<main class="max-w-md mx-auto mt-10 p-6 site-card shadow-lg rounded-xl">
  <h1 class="text-2xl font-bold mb-6 text-center">People</h1>
  <form class="flex flex-col sm:flex-row gap-3 mb-6" on:submit|preventDefault={addPerson}>
    <input
      bind:value={name}
      placeholder="Add person"
      class="flex-1 px-4 py-2 rounded-md border border-gray-200 focus:outline-none focus:ring-2 focus:ring-sky-400 bg-gray-50 text-gray-900"
      autocomplete="off"
    />
    <button
      type="submit"
      class="btn-primary font-semibold shadow-sm hover:bg-sky-600 transition-colors"
    >
      Add
    </button>
  </form>

  <ul class="divide-y divide-gray-100 bg-white rounded-md shadow-sm">
    {#each people as p}
      <li class="py-3 px-2 text-gray-800 flex items-center">
        <span class="font-medium">{p.name}</span>
      </li>
    {/each}
    {#if people.length === 0}
      <li class="py-3 px-2 text-center muted">No people yet.</li>
    {/if}
  </ul>
</main>
