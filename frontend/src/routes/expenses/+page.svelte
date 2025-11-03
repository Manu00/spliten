<script lang="ts">
  import { onMount } from "svelte";
  import { getPeople, getExpenses, addExpense } from "$lib/api";

  let people: any[] = [];
  let expenses: any[] = [];

  let description = "";
  let amount = "";
  let paidByID: number | null = null;
  let participantIDs: number[] = [];

  async function refresh() {
    people = await getPeople();
    expenses = await getExpenses();
  }

  async function add() {
    if (!description || !amount || !paidByID || participantIDs.length === 0)
      return;
    await addExpense({
      description,
      amount_cents: parseInt(amount) * 100,
      paid_by_id: paidByID,
      participant_ids: participantIDs
    });
    description = "";
    amount = "";
    paidByID = null;
    participantIDs = [];
    await refresh();
  }

  function toggleParticipant(id: number) {
    participantIDs = participantIDs.includes(id)
      ? participantIDs.filter(p => p !== id)
      : [...participantIDs, id];
  }

  onMount(refresh);
</script>

<h2 class="text-2xl font-semibold mb-4">Expenses</h2>

<div class="bg-white p-4 rounded-xl shadow mb-6">
  <h3 class="font-semibold mb-2">Add Expense</h3>
  <div class="grid gap-2 mb-3">
    <input bind:value={description} placeholder="Description" class="border p-2 rounded" />
    <input bind:value={amount} placeholder="Amount (€)" type="number" class="border p-2 rounded" />
    <select bind:value={paidByID} class="border p-2 rounded">
      <option value="" disabled selected>Select payer</option>
      {#each people as p}
        <option value={p.id}>{p.name}</option>
      {/each}
    </select>
    <div>
      <p class="text-sm mb-1">Participants:</p>
      <div class="flex flex-wrap gap-2">
        {#each people as p}
          <button
            class={`px-2 py-1 border rounded ${
              participantIDs.includes(p.id)
                ? "bg-blue-600 text-white"
                : "bg-white"
            }`}
            on:click={() => toggleParticipant(p.id)}
          >
            {p.name}
          </button>
        {/each}
      </div>
    </div>
    <button
      on:click={add}
      class="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700"
    >
      Save
    </button>
  </div>
</div>

<h3 class="font-semibold mb-2">All Expenses</h3>
<div class="bg-white shadow rounded-xl divide-y">
  {#each expenses as e}
    <div class="p-3">
      <div class="font-medium">{e.description}</div>
      <div class="text-sm text-gray-500">
        {e.amount_cents / 100} € – paid by {e.paid_by.name}
      </div>
      <div class="text-xs text-gray-400">
        With: {e.participants.map(p => p.name).join(", ")}
      </div>
    </div>
  {/each}
</div>
