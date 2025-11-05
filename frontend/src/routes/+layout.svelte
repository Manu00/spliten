<script lang="ts">
  import "../app.css";
</script>

<div class="min-h-screen bg-gray-50 text-gray-900">
  <nav class="bg-white shadow p-4 flex justify-between items-center">
    <h1 class="text-xl font-bold text-blue-600">Spilten</h1>
    <div class="space-x-4">
      <a href="/" class="hover:text-blue-600">Dashboard</a>
      <a href="/people" class="hover:text-blue-600">People</a>
      <a href="/expenses" class="hover:text-blue-600">Expenses</a>
    </div>
  </nav>
  <main class="max-w-3xl mx-auto p-6">
    <slot />
  </main>
</div>
