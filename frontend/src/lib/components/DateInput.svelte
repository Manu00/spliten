<script lang="ts">
  export let value: string;
  export let onChange: (newValue: string) => void;
  
  const today = new Date().toISOString().split('T')[0];
</script>

<input
  type="date"
  max={today}
  value={value}
  on:change={(e) => onChange(e.currentTarget.value)}
  class="input"
/>