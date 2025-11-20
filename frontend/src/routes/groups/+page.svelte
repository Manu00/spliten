<script lang="ts">
  import { onMount } from "svelte";
  import {
    getPeople,
    getGroups,
    addGroup
  } from "$lib/api";
  import GroupCard from "$lib/components/GroupCard.svelte";
  import { toLocalDate } from "$lib/utils";
  
  let loading = true;
  let groups: any[] = [];
  let people: any[] = [];
  let showCreateModal = false;
  
  // Form data
  type GroupForm = {
    name: string;
    description: string;
    cycle_type: "weekly" | "biweekly" | "monthly";
    start_date: string;
    member_ids: number[];
    auto_settle: boolean;
  };

  let formData: GroupForm = {
    name: "",
    description: "",
    cycle_type: "monthly",
    start_date: toLocalDate(new Date()),
    member_ids: [],
    auto_settle: false
  };
  // include auto_settle flag
  formData = { ...formData, auto_settle: false };
  
  async function loadData() {
    loading = true;
    try {
      const [groupsData, peopleData] = await Promise.all([
        getGroups(),
        getPeople()
      ]);
      groups = groupsData;
      people = peopleData;
    } catch (error) {
      console.error("Failed to load data:", error);
    }
    loading = false;
  }
  
  async function handleSubmit() {
    try {
      await addGroup(formData);
      showCreateModal = false;
      formData = {
        name: "",
        description: "",
        cycle_type: "monthly",
        start_date: toLocalDate(new Date()),
        member_ids: [],
        auto_settle: false
      };
      await loadData();
    } catch (error) {
      console.error("Failed to create group:", error);
    }
  }
  
  onMount(loadData);
</script>

<div class="space-y-6">
  <div class="flex justify-between items-center">
    <h1 class="text-2xl font-bold text-gray-900">Groups</h1>
    <button class="btn btn-primary" on:click={() => showCreateModal = true}>
      Create Group
    </button>
  </div>

  {#if loading}
    <div class="text-center py-10">Loading...</div>
  {:else if groups.length === 0}
    <div class="text-center py-10 text-gray-500">
      No groups yet. Create your first one!
    </div>
  {:else}
    <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
      {#each groups as group}
        <GroupCard {group} showAdd={true}>
          <a slot="footer" href={`/groups/${group.id}`} class="btn btn-primary w-full">View Details</a>
        </GroupCard>
      {/each}
    </div>
  {/if}
</div>

{#if showCreateModal}
  <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center">
    <div class="bg-white rounded-lg max-w-md w-full p-6">
      <h2 class="text-xl font-bold mb-4">Create New Group</h2>
      <form on:submit|preventDefault={handleSubmit} class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700">Name</label>
          <input
            type="text"
            bind:value={formData.name}
            required
            class="input w-full"
          />
        </div>
        
        <div>
          <label class="block text-sm font-medium text-gray-700">Description</label>
          <textarea
            bind:value={formData.description}
            rows="2"
            class="input w-full"
          ></textarea>
        </div>
        
        <div>
          <label class="block text-sm font-medium text-gray-700">Cycle Type</label>
          <select bind:value={formData.cycle_type} class="input w-full">
            <option value="weekly">Weekly</option>
            <option value="biweekly">Bi-weekly</option>
            <option value="monthly">Monthly</option>
          </select>
        </div>
        
        <div>
          <label class="block text-sm font-medium text-gray-700">Start Date</label>
          <input
            type="date"
            bind:value={formData.start_date}
            required
            class="input w-full"
          />
        </div>
        
        <div>
          <label class="flex items-center gap-2">
            <input type="checkbox" bind:checked={formData.auto_settle} class="form-checkbox h-4 w-4 text-sky-500" />
            <span class="text-sm">Auto-close cycles when they end</span>
          </label>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700">Members</label>
          <div class="mt-2 space-y-2">
            {#each people as person}
              <label class="flex items-center">
                <input
                  type="checkbox"
                  value={person.id}
                  checked={formData.member_ids.includes(person.id)}
                  on:change={(e) => {
                    if (e.currentTarget.checked) {
                      formData.member_ids = [...formData.member_ids, person.id];
                    } else {
                      formData.member_ids = formData.member_ids.filter(id => id !== person.id);
                    }
                  }}
                  class="form-checkbox h-4 w-4 text-sky-500"
                />
                <span class="ml-2">{person.name}</span>
              </label>
            {/each}
          </div>
        </div>
        
        <div class="flex justify-end gap-3 mt-6">
          <button
            type="button"
            class="btn btn-secondary"
            on:click={() => showCreateModal = false}
          >
            Cancel
          </button>
          <button type="submit" class="btn btn-primary">
            Create Group
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}