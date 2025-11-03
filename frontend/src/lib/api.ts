export const API_BASE = "http://localhost:8080/api";

export async function getPeople() {
  const res = await fetch(`${API_BASE}/people`);
  return res.json();
}

export async function addPerson(name: string) {
  const res = await fetch(`${API_BASE}/people`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  });
  return res.json();
}

export async function getExpenses() {
  const res = await fetch(`${API_BASE}/expenses`);
  return res.json();
}

export async function addExpense(expense: any) {
  const res = await fetch(`${API_BASE}/expenses`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(expense),
  });
  return res.json();
}

export async function getSummary(cycle = "monthly") {
  const res = await fetch(`${API_BASE}/summary?cycle=${cycle}`);
  return res.json();
}
