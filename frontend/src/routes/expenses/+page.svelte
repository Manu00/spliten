<script lang="ts">
  import { onMount } from "svelte";
  import { 
    getPeople, 
    getExpenses, 
    getCategories, 
    getGroups,
    addExpense, 
    editExpense, 
    deleteExpense 
  } from "$lib/api";
  import { formatCurrency, formatDate } from "$lib/utils";

  let people: any[] = [];
  let expenses: any[] = [];
  let categories: any[] = [];
  let groups: any[] = [];
  let loading = true;

  let description = "";
  let amount = "";
  let paidByID: number | null = null;
  let participantIDs: number[] = [];
  let selectedCategory: number | null = null;
  let selectedGroup: number | null = null;

  let editingId: number | null = null;
  let showDeleteConfirm: number | null = null;

  let filters = {
    group_id: null as number | null,
    category_id: null as number | null
  };

  $: filteredExpenses = expenses.filter(e => {
    if (filters.group_id && e.group_id !== filters.group_id) return false;
    if (filters.category_id && e.category_id !== filters.category_id) return false;
    return true;
  });

  async function refresh() {
    loading = true;
    try {
      const [peopleData, expensesData, categoriesData, groupsData] = await Promise.all([
        getPeople(),
        getExpenses(),
        getCategories(),
        getGroups()
      ]);
      people = peopleData;
      expenses = expensesData;
      categories = categoriesData;
      groups = groupsData;
    } catch (error) {
      console.error("Failed to load data:", error);
    }
    loading = false;
  }

  async function add() {
    if (!description || !amount || !paidByID || participantIDs.length === 0)
      return;
    const participants = participantIDs.map(id => ({ person_id: id, share_ratio: 100 }));
    if (editingId) {
      await editExpense(editingId, {
        description,
        amount_cents: parseInt(amount) * 100,
        paid_by_id: paidByID,
        participants,
        category_id: selectedCategory,
        group_id: selectedGroup
      });
    } else {
      await addExpense({
        description,
        amount_cents: parseInt(amount) * 100,
        paid_by_id: paidByID,
        participants,
        category_id: selectedCategory,
        group_id: selectedGroup
      });
    }
    description = "";
    amount = "";
    paidByID = null;
    participantIDs = [];
    editingId = null;
    await refresh();
  }

  function toggleParticipant(id: number) {
    participantIDs = participantIDs.includes(id)
      ? participantIDs.filter(p => p !== id)
      : [...participantIDs, id];
  }

  function startEdit(e: any) {
    editingId = e.id;
    description = e.description;
    amount = (e.amount_cents / 100).toString();
    paidByID = e.paid_by_id;
    selectedCategory = e.category_id;
    selectedGroup = e.group_id;
    participantIDs = e.participants.map((p: any) => p.id);
  }

  function cancelEdit() {
    editingId = null;
    description = "";
    amount = "";
    paidByID = null;
    participantIDs = [];
  }

  async function confirmDelete(id: number) {
    showDeleteConfirm = id;
  }

  async function handleDelete() {
    if (showDeleteConfirm) {
      await deleteExpense(showDeleteConfirm);
      showDeleteConfirm = null;
      await refresh();
    }
  }

  function cancelDelete() {
    showDeleteConfirm = null;
  }

  onMount(refresh);
</script>

<h2 class="text-2xl font-semibold mb-4">Expenses</h2>

<div class="bg-white p-4 rounded-xl shadow mb-6">
  <h3 class="font-semibold mb-2">{editingId ? 'Edit Expense' : 'Add Expense'}</h3>
  <div class="grid gap-2 mb-3">
    <input 
      id="description"
      bind:value={description} 
      placeholder="Description" 
      class="border p-2 rounded" 
    />
    <input 
      id="amount"
      bind:value={amount} 
      placeholder="Amount (€)" 
      type="number" 
      class="border p-2 rounded" 
    />
    <select 
      id="payer"
      bind:value={paidByID} 
      class="border p-2 rounded"
    >
      <option value="" disabled selected>Select payer</option>
      {#each people as p}
        <option value={p.id}>{p.name}</option>
      {/each}
    </select>
    <select 
      id="category"
      bind:value={selectedCategory} 
      class="border p-2 rounded"
    >
      <option value={null}>Select category (optional)</option>
      {#each categories as c}
        <option value={c.id}>{c.name}</option>
      {/each}
    </select>
    <select 
      id="group"
      bind:value={selectedGroup} 
      class="border p-2 rounded"
    >
      <option value={null}>Select group (optional)</option>
      {#each groups as g}
        <option value={g.id}>{g.name}</option>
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
    <div class="flex gap-2">
      <button
        on:click={add}
        class="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700"
      >
        {editingId ? 'Update' : 'Save'}
      </button>
      {#if editingId}
        <button
          on:click={cancelEdit}
          class="bg-gray-400 text-white px-4 py-2 rounded hover:bg-gray-500"
        >
          Cancel
        </button>
      {/if}
    </div>
  </div>
</div>

<!-- Filters -->
<div class="mb-4 flex gap-4">
  <div class="flex-1">
    <label for="group-filter" class="block text-sm font-medium text-gray-700 mb-1">
      Filter by Group
    </label>
    <select
      id="group-filter"
      bind:value={filters.group_id}
      class="w-full rounded-lg border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
    >
      <option value={null}>All Groups</option>
      {#each groups as group}
        <option value={group.id}>{group.name}</option>
      {/each}
    </select>
  </div>

  <div class="flex-1">
    <label for="category-filter" class="block text-sm font-medium text-gray-700 mb-1">
      Filter by Category
    </label>
    <select
      id="category-filter"
      bind:value={filters.category_id}
      class="w-full rounded-lg border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
    >
      <option value={null}>All Categories</option>
      {#each categories as category}
        <option value={category.id}>{category.name}</option>
      {/each}
    </select>
  </div>
</div>

<h3 class="font-semibold mb-2">All Expenses</h3>
{#if loading}
  <div class="text-center py-10 text-gray-500">Loading...</div>
{:else if filteredExpenses.length === 0}
  <div class="text-center py-10 text-gray-500">
    {#if expenses.length === 0}
      No expenses yet. Create your first one!
    {:else}
      No expenses match the selected filters.
    {/if}
  </div>
{:else}
  <div class="bg-white shadow rounded-xl divide-y">
    {#each filteredExpenses as e}
      <div class="p-4">
        <div class="flex justify-between items-start mb-2">
          <div>
            <h3 class="font-medium">{e.description}</h3>
            <p class="text-sm text-gray-500">
              {formatDate(e.date)}
              {#if e.category}
                · <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800">
                    {e.category.name}
                  </span>
              {/if}
              {#if e.group}
                · <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800">
                    {e.group.name}
                  </span>
              {/if}
            </p>
          </div>
          <div class="text-right">
            <div class="font-medium">
              {formatCurrency(e.amount_cents)}
            </div>
            <p class="text-sm text-gray-500">
              Paid by {e.paid_by.name}
            </p>
          </div>
        </div>
        <div class="flex flex-wrap gap-2 mb-3">
          {#each e.participants as p}
            <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-800">
              {p.name}
            </span>
          {/each}
        </div>
        <div class="flex gap-2 justify-end">
          <button
            class="px-3 py-1 bg-blue-500 text-white rounded hover:bg-blue-600"
            on:click={() => startEdit(e)}
          >
            Edit
          </button>
          <button
            class="px-3 py-1 bg-red-500 text-white rounded hover:bg-red-600"
            on:click={() => confirmDelete(e.id)}
          >
            Delete
          </button>
        </div>
      </div>
    {/each}
  </div>
{/if}

{#if showDeleteConfirm}
  <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center">
    <div class="bg-white p-6 rounded-lg shadow-lg max-w-sm w-full mx-4">
      <h3 class="text-lg font-semibold mb-4">Confirm Delete</h3>
      <p class="mb-6">Are you sure you want to delete this expense? This action cannot be undone.</p>
      <div class="flex justify-end gap-3">
        <button
          class="px-4 py-2 bg-gray-200 rounded hover:bg-gray-300"
          on:click={cancelDelete}
        >
          Cancel
        </button>
        <button
          class="px-4 py-2 bg-red-500 text-white rounded hover:bg-red-600"
          on:click={handleDelete}
        >
          Delete
        </button>
      </div>
    </div>
  </div>
{/if}
