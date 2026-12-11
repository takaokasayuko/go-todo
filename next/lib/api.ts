import type { Todo, CreateTodoRequest, UpdateTodoRequest } from "@/types/todo";

const API_BASE = "http://localhost:8080";

// 一覧取得
export const getTodos = async (): Promise<Todo[]> => {
  const res = await fetch(`${API_BASE}/todos`);
  return res.json();
};

// 追加：本文は引数で受け取る（newTitle を直接参照しない）
export const createTodo = async (req: CreateTodoRequest): Promise<Todo> => {
  const res = await fetch(`${API_BASE}/todos`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  return res.json();
};

// 更新：送った項目だけが更新される（UpdateTodoRequest はどの項目も省略可能）
export const updateTodo = async (
  id: number,
  req: UpdateTodoRequest,
): Promise<Todo> => {
  const res = await fetch(`${API_BASE}/todos/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  return res.json();
};

// 削除：返す値がないので Promise<void>
export const deleteTodo = async (id: number): Promise<void> => {
  await fetch(`${API_BASE}/todos/${id}`, { method: "DELETE" });
};
