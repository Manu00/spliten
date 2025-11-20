<script lang="ts">
  export let group: any;
  export let showAdd: boolean = false;
</script>

<div class="card block relative">
  <div class="card-header">
    <h3 class="text-lg font-medium">{group.name}</h3>
    {#if group.description}
      <p class="text-sm text-gray-500">{group.description}</p>
    {/if}
  </div>
  <div class="card-body">
    <div class="text-sm text-gray-500">Members</div>
    <div class="flex flex-wrap gap-2 mt-1">
      {#each group.members as member}
        <span class="badge badge-blue">{member.name}</span>
      {/each}
    </div>

    <slot name="footer" />
  </div>

  {#if showAdd}
    <a
      href={`/expenses/new?group=${group.id}`}
      aria-label="Add expense to group"
      class="absolute top-3 right-3 bg-white p-1 rounded-full text-sky-600 shadow-sm hover:bg-gray-50"
    >
      <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
      </svg>
    </a>
  {/if}
</div>
