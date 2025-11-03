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

<main>
  <h1>People</h1>
  <input bind:value={name} placeholder="Add person" />
  <button on:click={addPerson}>Add</button>

  <ul>
    {#each people as p}
      <li>{p.name}</li>
    {/each}
  </ul>
</main>
