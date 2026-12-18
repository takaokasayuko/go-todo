const API_BASE = "http://localhost:8080";

// 全テストが終わったあと、Playwright が1回だけ呼ぶ関数
export default async function globalTeardown() {
  const res = await fetch(`${API_BASE}/todos`);
  const todos: { id: number; title: string }[] = await res.json();

  // E2E テストで作ったものだけを消す（手で作った Todo は残す）
  const e2eTodos = todos.filter((t) => t.title.startsWith("E2E-"));
  for (const t of e2eTodos) {
    await fetch(`${API_BASE}/todos/${t.id}`, { method: "DELETE" });
  }
}
