<script lang="ts">
  import { onMount } from "svelte";
  import {
    getCategories,
    addCategory
  } from "$lib/api";
  
  let loading = true;
  let categories: any[] = [];
  let showCreateModal = false;

  // Form data
  let formData = {
    name: "",
    description: ""
  };

  async function loadData() {
    loading = true;
    try {
      categories = await getCategories();
    } catch (error) {
      console.error("Failed to load categories:", error);
    }
    loading = false;
  }

  async function handleSubmit() {
    try {
      await addCategory(formData.name, formData.description);
      showCreateModal = false;
      formData = { name: "", description: "" };
      await loadData();
    } catch (error) {
      console.error("Failed to create category:", error);
    }
  }

  onMount(loadData);
</script>

<div class="space-y-6">
  <div class="flex justify-between items-center">
    <h1 class="text-2xl font-bold text-gray-900">Categories</h1>
    <button class="btn btn-primary" on:click={() => showCreateModal = true}>
      Add Category
    </button>
  </div>

  {#if loading}
    <div class="text-center py-10">Loading...</div>
  {:else if categories.length === 0}
    <div class="text-center py-10 text-gray-500">
      No categories yet. Add your first one!
    </div>
  {:else}
    <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
      {#each categories as category}
        <div class="card">
          <div class="card-body">
            <h3 class="font-medium">{category.name}</h3>
            {#if category.description}
              <p class="text-sm text-gray-500 mt-1">
                {category.description}
              </p>
            {/if}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showCreateModal}
  <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center">
    <div class="bg-white rounded-lg max-w-md w-full p-6">
      <h2 class="text-xl font-bold mb-4">Add Category</h2>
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
            rows="3"
            class="input w-full"
          ></textarea>
        </div>

        <div class="flex justify-end gap-3">
          <button
            type="button"
            class="btn btn-secondary"
            on:click={() => showCreateModal = false}
          >
            Cancel
          </button>
          <button type="submit" class="btn btn-primary">
            Add Category
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}