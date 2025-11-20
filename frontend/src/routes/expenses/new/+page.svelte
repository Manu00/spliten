<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/stores";
  import { goto } from "$app/navigation";
  import CurrencyInput from "$lib/components/CurrencyInput.svelte";
  import DateInput from "$lib/components/DateInput.svelte";
  import {
    type Person,
    type Category,
    type ExpenseGroup,
    addExpense,
    getCategories,
    getExpenses,
    getGroups,
    getPeople
  } from "$lib/api"
  import { toLocalDate } from "$lib/utils";
  
  let loading = true;
  let groups: ExpenseGroup[] = [];
  let categories: Category[] = [];
  let people: Person[] = [];
  
  let formData = {
    description: "",
    amount_cents: 0,
    paid_by_id: 0,
    group_id: null as number | null,
    category_id: null as number | null,
    date: toLocalDate(new Date()),
    participants: [] as Array<{ person_id: number; share_ratio: number }>
  };
  
  // URL parameter handling moved to loadData function to avoid reactive issues
  
  function getAvailablePeople(groupId: number | null): Person[] {
    if (!groupId) return people;
    const group = groups.find(g => g.id === groupId);
    return group?.members ?? [];
  }

  $: availablePeople = getAvailablePeople(formData.group_id);
  
  async function loadData() {
    loading = true;
    try {
      const [groupsData, categoriesData, peopleData] = await Promise.all([
        getGroups(),
        getCategories(),
        getPeople()
      ]);
      groups = groupsData;
      categories = categoriesData;
      people = peopleData;
      
      // Handle URL group parameter after data is loaded
      const groupParam = $page.url.searchParams.get('group');
      if (groupParam) {
        const groupId = parseInt(groupParam);
        if (groupId && groups.some(g => g.id === groupId)) {
          formData.group_id = groupId;
          const group = groups.find(g => g.id === groupId);
          if (group) {
            formData.participants = group.members.map(m => ({
              person_id: m.id,
              share_ratio: 100
            }));
          }
        }
      }
    } catch (error) {
      console.error("Failed to load data:", error);
    }
    loading = false;
  }
  
  function updateParticipant(personId: number, checked: boolean) {
    if (checked) {
      formData.participants = [
        ...formData.participants,
        { person_id: personId, share_ratio: 100 }
      ];
    } else {
      formData.participants = formData.participants.filter(
        p => p.person_id !== personId
      );
    }
  }
  
  function updateShareRatio(personId: number, ratio: number) {
    formData.participants = formData.participants.map(p =>
      p.person_id === personId ? { ...p, share_ratio: ratio } : p
    );
  }
  
  async function handleSubmit() {
    try {
      // Ensure date is RFC3339 (ISO string)
      const payload = {
        ...formData,
        date: new Date(formData.date).toISOString(),
        participants: formData.participants
      };
      await addExpense(payload);
      // If this was created for a group, go back to that group
      if (formData.group_id) {
        goto(`/groups/${formData.group_id}`);
      } else {
        goto('/expenses');
      }
    } catch (error) {
      console.error("Failed to create expense:", error);
    }
  }
  
  onMount(loadData);
</script>

<div class="space-y-6">
  <div class="flex justify-between items-center">
    <h1 class="text-2xl font-bold text-gray-900">New Expense</h1>
  </div>

  {#if loading}
    <div class="text-center py-10">Loading...</div>
  {:else}
    <form on:submit|preventDefault={handleSubmit} class="space-y-6">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Description
          </label>
          <input
            type="text"
            bind:value={formData.description}
            required
            class="input w-full"
            placeholder="What was this expense for?"
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Amount
          </label>
          <CurrencyInput
            value={formData.amount_cents}
            onInput={(value) => formData.amount_cents = value}
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Date
          </label>
          <DateInput
            value={formData.date}
            onChange={(value) => formData.date = value}
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Paid By
          </label>
          <select
            bind:value={formData.paid_by_id}
            required
            class="input w-full"
          >
            <option value={0} disabled>Select person</option>
            {#each availablePeople as person}
              <option value={person.id}>{person.name}</option>
            {/each}
          </select>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Group (Optional)
          </label>
          <select
            bind:value={formData.group_id}
            class="input w-full"
          >
            <option value={null}>No group</option>
            {#each groups as group}
              <option value={group.id}>{group.name}</option>
            {/each}
          </select>
          {#if formData.group_id}
            <p class="mt-1 text-sm text-gray-500">
              This expense will be part of the current cycle
            </p>
          {/if}
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Category (Optional)
          </label>
          <select
            bind:value={formData.category_id}
            class="input w-full"
          >
            <option value={null}>No category</option>
            {#each categories as category}
              <option value={category.id}>{category.name}</option>
            {/each}
          </select>
        </div>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          Participants & Shares
        </label>
        <div class="card">
          <div class="divide-y divide-gray-100">
            {#each availablePeople as person}
              <div class="p-3 flex items-center gap-4">
                <label class="flex items-center flex-1">
                  <input
                    type="checkbox"
                    checked={formData.participants.some(p => p.person_id === person.id)}
                    on:change={(e) => updateParticipant(person.id, e.currentTarget.checked)}
                    class="form-checkbox h-4 w-4 text-sky-500"
                  />
                  <span class="ml-2">{person.name}</span>
                </label>
                {#if formData.participants.some(p => p.person_id === person.id)}
                  <div class="flex items-center gap-2">
                    <input
                      type="number"
                      min="1"
                      max="100"
                      value={formData.participants.find(p => p.person_id === person.id)?.share_ratio ?? 100}
                      on:input={(e) => updateShareRatio(person.id, parseInt(e.currentTarget.value))}
                      class="input w-20"
                    />
                    <span class="text-gray-500">%</span>
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        </div>
      </div>

      <div class="flex justify-end gap-3">
        <a href="/expenses" class="btn btn-secondary">
          Cancel
        </a>
        <button
          type="submit"
          class="btn btn-primary"
          disabled={formData.participants.length === 0}
        >
          Create Expense
        </button>
      </div>
    </form>
  {/if}
</div>