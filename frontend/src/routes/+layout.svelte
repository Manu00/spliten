<script lang="ts">
  import "../app.css";
  import { page } from '$app/stores';

  let mobileOpen = false;

  function toggleMobile() {
    mobileOpen = !mobileOpen;
  }

  // Close mobile menu when route changes
  $: if ($page.route) {
    mobileOpen = false;
  }
</script>

<div class="min-h-screen">
  <header class="bg-transparent">
    <div class="max-w-4xl mx-auto px-4 py-4 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <a href="/" class="inline-flex items-center gap-3">
          <div class="w-9 h-9 rounded-lg flex items-center justify-center" style="background:linear-gradient(135deg,var(--primary),var(--primary-600));">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
              <path d="M5 12h14M12 5v14" stroke="white" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
          </div>
          <span class="text-lg font-semibold" style="color:var(--text)">Spliten</span>
        </a>
      </div>

      <nav class="hidden md:block bg-white shadow">
        <div class="max-w-7xl mx-auto px-4">
          <div class="flex justify-between h-16">
            <div class="flex space-x-8">
              <a href="/" class="flex items-center px-3 text-gray-900 font-medium">
                Dashboard
              </a>
              <a href="/expenses" class="flex items-center px-3 text-gray-900 font-medium">
                Expenses
              </a>
              <a href="/groups" class="flex items-center px-3 text-gray-900 font-medium">
                Groups
              </a>
              <a href="/categories" class="flex items-center px-3 text-gray-900 font-medium">
                Categories
              </a>
              <a href="/people" class="flex items-center px-3 text-gray-900 font-medium">
                People
              </a>
            </div>
          </div>
        </div>
      </nav>

      <!-- Mobile toggle -->
      <div class="md:hidden">
        <button aria-label="Toggle menu" on:click={toggleMobile} class="p-2 rounded-md" aria-expanded={mobileOpen}>
          {#if !mobileOpen}
            <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" />
            </svg>
          {:else}
            <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          {/if}
        </button>
      </div>
    </div>

    <!-- Mobile menu -->
    {#if mobileOpen}
      <div class="md:hidden border-t" style="border-color:rgba(100,116,139,0.08)">
        <div class="max-w-4xl mx-auto px-4 py-3 flex flex-col gap-2">
          <a href="/" class="py-2">Dashboard</a>
          <a href="/people" class="py-2">People</a>
          <a href="/expenses" class="py-2">Expenses</a>
        </div>
      </div>
    {/if}
  </header>

  <main class="max-w-4xl mx-auto px-4 py-6">
    <div class="site-card site-container">
      <slot />
    </div>
  </main>
</div>
