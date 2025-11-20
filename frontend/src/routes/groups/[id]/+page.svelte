<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/stores";
  import {
    type ExpenseGroup,
    type GroupCycle,
    type CycleSummary,
    getGroup,
    getGroupCycles,
    settleGroupCycle,
    getGroupCycleSummary,
    deleteExpense
  } from "$lib/api";
  import { formatCurrency, formatDate } from "$lib/utils";
  
  const groupId = parseInt($page.params.id);
  let loading = true;
  let group: ExpenseGroup | null = null;
  let cycles: GroupCycle[] = [];
  let summary: CycleSummary | null = null;
  let selectedCycleId: number | null = null;
  
  async function loadData() {
    loading = true;
    try {
      const [groupData, cyclesData] = await Promise.all([
        getGroup(groupId),
        getGroupCycles(groupId)
      ]);
      group = groupData;
      cycles = cyclesData;
      
      // Select the most recent active cycle by default
      const activeCycle = cycles.find(c => !c.is_settled);
      if (activeCycle) {
        selectedCycleId = activeCycle.id;
        await loadCycleData(activeCycle.id);
      }
    } catch (error) {
      console.error("Failed to load data:", error);
    }
    loading = false;
  }
  
  async function loadCycleData(cycleId: number) {
    try {
      const summaryData = await getGroupCycleSummary(groupId, cycleId);
      summary = summaryData;
    } catch (error) {
      console.error("Failed to load cycle data:", error);
    }
  }

  async function handleDeleteExpense(expenseId: number) {
    if (!confirm('Delete this expense?')) return;
    try {
      await deleteExpense(expenseId);
      if (selectedCycleId) await loadCycleData(selectedCycleId);
    } catch (err) {
      console.error('Failed to delete expense', err);
    }
  }
  
  async function handleSettleCycle(cycleId: number) {
    if (!confirm("Are you sure you want to settle this cycle?")) return;
    try {
      await settleGroupCycle(groupId, cycleId);
      await loadData();
    } catch (error) {
      console.error("Failed to settle cycle:", error);
    }
  }
  
  onMount(loadData);
  
  // currentCycle is no longer used directly; summary contains cycle info
  $: positiveBalances = summary?.balances.filter(b => b.net_cents > 0) ?? [];
  $: negativeBalances = summary?.balances.filter(b => b.net_cents < 0) ?? [];
  $: expenses = summary?.expenses ?? [];
</script>

<div class="space-y-6">
  {#if loading}
    <div class="text-center py-10">Loading...</div>
  {:else if !group}
    <div class="text-center py-10 text-red-500">Group not found</div>
  {:else}
    <div class="flex justify-between items-start">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{group.name}</h1>
        {#if group.description}

    {#if group}
      <a
        href="/expenses/new?group={group.id}"
        aria-label="Add expense"
        class="fixed bottom-6 right-6 bg-sky-500 hover:bg-sky-600 text-white w-14 h-14 rounded-full flex items-center justify-center shadow-lg z-50"
      >
        <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
      </a>
    {/if}
          <p class="text-gray-500 mt-1">{group.description}</p>
        {/if}
      </div>
      <a href="/expenses/new?group={group.id}" class="btn btn-primary">
        Add Expense
      </a>
    </div>

    <!-- Members -->
    <div class="card">
      <div class="card-header">
        <h2 class="text-lg font-medium">Members</h2>
      </div>
      <div class="card-body">
        <div class="flex flex-wrap gap-2">
          {#each group.members as member}
            <span class="badge badge-blue">{member.name}</span>
          {/each}
        </div>
      </div>
    </div>

    <!-- Cycles -->
    <div class="card">
      <div class="card-header">
        <h2 class="text-lg font-medium">Cycles</h2>
      </div>
      <div class="card-body">
        <div class="flex flex-col gap-4">
          {#each cycles as cycle}
            <div
              role="button"
              tabindex="0"
              class="p-4 rounded-lg cursor-pointer w-full text-left"
              class:border-sky-500={cycle.id === selectedCycleId}
              class:bg-sky-50={cycle.id === selectedCycleId}
              class:border-gray-200={cycle.id !== selectedCycleId}
              on:click={() => {
                selectedCycleId = cycle.id;
                loadCycleData(cycle.id);
              }}
              on:keydown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  selectedCycleId = cycle.id;
                  loadCycleData(cycle.id);
                }
              }}
            >
              <div class="flex justify-between items-start">
                <div>
                  <div class="font-medium">
                    {formatDate(cycle.start_date)} to {formatDate(cycle.end_date)}
                  </div>
                  {#if cycle.is_settled}
                    <span class="badge badge-green">Settled</span>
                  {:else}
                    <span class="badge badge-orange">Active</span>
                  {/if}
                </div>
                {#if !cycle.is_settled}
                  <button
                    class="btn btn-secondary"
                    on:click|stopPropagation={() => handleSettleCycle(cycle.id)}
                  >
                    Settle
                  </button>
                {/if}
              </div>
            </div>
          {/each}
        </div>
      </div>
    </div>

    <!-- Current Cycle Summary -->
    {#if summary}
      <div class="card">
        <div class="card-header">
          <h2 class="text-lg font-medium">Cycle Summary</h2>
          <p class="text-sm text-gray-500">
            {formatDate(summary.cycle.start_date)} to {formatDate(summary.cycle.end_date)}
          </p>
          {#if summary.cycle.is_overdue}
            <div class="mt-2 text-sm text-yellow-700">This cycle has ended but is not settled yet.</div>
          {/if}
        </div>
        <div class="card-body divide-y divide-gray-100">
          <div class="pb-4">
            <div class="flex justify-between items-center">
              <div class="text-sm text-gray-500">Total Spent</div>
              <div class="font-medium">{formatCurrency(summary.total_spent)}</div>
            </div>
          </div>

          {#if positiveBalances.length > 0}
            <div class="space-y-3 pb-4">
              <h3 class="font-medium text-green-600">To Receive</h3>
              {#each positiveBalances as balance}
                <div class="flex justify-between items-center">
                  <span>{balance.name}</span>
                  <span class="text-green-600 font-medium">
                    {formatCurrency(balance.net_cents)}
                  </span>
                </div>
              {/each}
            </div>
          {/if}
          
          {#if negativeBalances.length > 0}
            <div class="space-y-3 pt-4">
              <h3 class="font-medium text-red-600">To Pay</h3>
              {#each negativeBalances as balance}
                <div class="flex justify-between items-center">
                  <span>{balance.name}</span>
                  <span class="text-red-600 font-medium">
                    {formatCurrency(balance.net_cents)}
                  </span>
                </div>
              {/each}
            </div>
          {/if}

          <!-- Expenses list -->
          <div class="pt-4">
            <h3 class="font-medium">Expenses</h3>
            {#if expenses.length === 0}
              <div class="text-sm text-gray-500 mt-2">No expenses in this cycle.</div>
            {:else}
              <div class="divide-y mt-2">
                {#each expenses as ex}
                  <div class="p-3 flex justify-between items-center">
                    <div>
                      <div class="font-medium">{ex.description}</div>
                      <div class="text-sm text-gray-500">{ex.paid_by_name} • {formatDate(ex.date)}</div>
                    </div>
                    <div class="flex items-center gap-3">
                      <div class="font-medium">{formatCurrency(ex.amount_cents)}</div>
                      <button class="btn btn-secondary" on:click={() => handleDeleteExpense(ex.id)}>Delete</button>
                    </div>
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        </div>
      </div>
    {/if}
  {/if}
</div>