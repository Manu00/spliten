export function formatCurrency(cents: number): string {
    const amount = Math.abs(cents) / 100;
    return new Intl.NumberFormat('de-DE', {
        style: 'currency',
        currency: 'EUR'
    }).format(amount);
}

export function formatDate(date: string): string {
    return new Date(date).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric'
    });
}

export function toLocalDate(date: Date): string {
    return date.toISOString().split('T')[0];
}