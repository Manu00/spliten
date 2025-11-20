<script lang="ts">
  export let value: number;
  export let onInput: (newValue: number) => void;
  
  let displayValue = (value / 100).toFixed(2);
  
  function handleInput(e: Event) {
    const input = e.target as HTMLInputElement;
    const newValue = parseFloat(input.value);
    if (!isNaN(newValue)) {
      displayValue = newValue.toFixed(2);
      onInput(Math.round(newValue * 100));
    }
  }
</script>

<div class="relative">
  <span class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">$</span>
  <input
    type="number"
    step="0.01"
    value={displayValue}
    on:input={handleInput}
    class="input pl-7 w-full"
  />
</div>