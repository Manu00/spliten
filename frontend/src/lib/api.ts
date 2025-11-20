// Get summary for a specific group cycle
export async function getGroupCycleSummary(groupId: number, cycleId: number): Promise<CycleSummary> {
  const res = await fetch(`${API_BASE}/groups/${groupId}/cycles/${cycleId}/summary`);
  return res.json();
}
// Types for API responses
export interface Person {
  id: number;
  name: string;
}

export interface Category {
  id: number;
  name: string;
  description?: string;
}

export interface ExpenseGroup {
  id: number;
  name: string;
  description?: string;
  cycle_type?: string;
  start_date?: string;
  members?: Person[];
}

export interface ParticipantDetail {
  person: Person;
  share_ratio: number;
}

export interface Expense {
  id: number;
  description: string;
  amount_cents: number;
  date: string;
  paid_by: Person;
  category?: Category | null;
  group?: ExpenseGroup | null;
  participants: Person[];
  participant_details?: ParticipantDetail[];
}

// For new API: participant shares
export interface ParticipantShareInput {
  person_id: number;
  share_ratio: number;
}

export interface ExpenseInput {
  description: string;
  amount_cents: number;
  paid_by_id: number;
  participants?: ParticipantShareInput[];
  category_id?: number;
  group_id?: number;
  date?: string;
}

// Group creation payload matches backend GroupReq
export interface GroupInput {
  name: string;
  description?: string;
  cycle_type: "weekly" | "biweekly" | "monthly";
  start_date: string; // YYYY-MM-DD
  member_ids: number[];
  auto_settle?: boolean;
}

export interface GroupCycle {
  id: number;
  group_id: number;
  start_date: string;
  end_date: string;
  is_settled: boolean;
  settled_at?: string | null;
}

export interface Balance {
  id: number;
  name: string;
  net_cents: number;
}

export interface Summary {
  balances: Balance[];
}

export interface CycleInfo {
  id: number;
  start_date: string;
  end_date: string;
  is_settled: boolean;
  settled_at?: string | null;
  is_overdue?: boolean;
}

export interface CycleExpense {
  id: number;
  description: string;
  amount_cents: number;
  paid_by_id: number;
  paid_by_name?: string;
  date: string;
  category_id?: number | null;
  group_id?: number | null;
}

export interface CycleSummary {
  cycle: CycleInfo;
  total_spent: number;
  fair_share: number;
  balances: Balance[];
  expenses: CycleExpense[];
}

const API_BASE = "http://localhost:8080/api";

export async function getPeople(): Promise<Person[]> {
  const res = await fetch(`${API_BASE}/people`);
  return res.json();
}

export async function addPerson(name: string): Promise<Person> {
  const res = await fetch(`${API_BASE}/people`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  });
  return res.json();
}

export async function getExpenses(): Promise<Expense[]> {
  const res = await fetch(`${API_BASE}/expenses`);
  return res.json();
}

export async function addExpense(expense: ExpenseInput): Promise<Expense> {
  const res = await fetch(`${API_BASE}/expenses`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(expense),
  });
  return res.json();
}

export async function getCategories(): Promise<Category[]> {
  const res = await fetch(`${API_BASE}/categories`);
  return res.json();
}

export async function addCategory(name: string, description?: string): Promise<Category> {
  const res = await fetch(`${API_BASE}/categories`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, description }),
  });
  return res.json();
}

export async function getGroups(): Promise<ExpenseGroup[]> {
  const res = await fetch(`${API_BASE}/groups`);
  return res.json();
}

export async function addGroup(group: GroupInput): Promise<ExpenseGroup> {
  const res = await fetch(`${API_BASE}/groups`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(group),
  });
  return res.json();
}

export async function getGroup(id: number): Promise<ExpenseGroup> {
  const res = await fetch(`${API_BASE}/groups/${id}`);
  return res.json();
}

export async function getGroupCycles(id: number): Promise<GroupCycle[]> {
  const res = await fetch(`${API_BASE}/groups/${id}/cycles`);
  return res.json();
}

export async function settleGroupCycle(groupId: number, cycleId: number): Promise<void> {
  const res = await fetch(`${API_BASE}/groups/${groupId}/cycles/settle`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ cycle_id: cycleId }),
  });
  return res.json();
}

export async function getSummary(cycle = "monthly"): Promise<any> {
  const res = await fetch(`${API_BASE}/summary?cycle=${cycle}`);
  return res.json();
}

export async function editExpense(id: number, expense: ExpenseInput): Promise<Expense> {
  const res = await fetch(`${API_BASE}/expenses/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(expense),
  });
  return res.json();
}

export async function deleteExpense(id: number): Promise<void> {
  const res = await fetch(`${API_BASE}/expenses/${id}`, {
    method: "DELETE",
  });
  return res.json();
}
