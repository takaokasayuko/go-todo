import { afterEach, describe, expect, test, vi } from "vitest";
import { createTodo, deleteTodo, getTodos, updateTodo } from "./api";

afterEach(() => vi.unstubAllGlobals()); // 差し替えた fetch を元に戻す

describe("createTodo", () => {
  test("POST /todos に JSON を送り、返ってきた Todo を返す", async () => {
    const todo = { id: 1, title: "牛乳", completed: false };
    const fetchMock = vi.fn().mockResolvedValue(Response.json(todo));
    vi.stubGlobal("fetch", fetchMock); // グローバルの fetch をモックに置き換える

    const result = await createTodo({ title: "牛乳" });

    expect(result).toEqual(todo);
    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:8080/todos",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ title: "牛乳" }),
      }),
    );
  });
});

describe("getTodos", () => {
  test("GET /todos を呼び、Todo の配列を返す", async () => {
    const todos = [
      { id: 1, title: "牛乳", completed: false },
      { id: 2, title: "卵", completed: true },
    ];
    const fetchMock = vi.fn().mockResolvedValue(Response.json(todos));
    vi.stubGlobal("fetch", fetchMock);

    const result = await getTodos();

    expect(result).toEqual(todos);
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:8080/todos");
  });
});

describe("updateTodo", () => {
  test("PUT /todos/:id に JSON を送り、更新後の Todo を返す", async () => {
    const todo = { id: 1, title: "牛乳", completed: true }; // 更新後の状態
    const fetchMock = vi.fn().mockResolvedValue(Response.json(todo));
    vi.stubGlobal("fetch", fetchMock);

    const result = await updateTodo(1, { completed: true });

    expect(result).toEqual(todo);
    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:8080/todos/1",
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify({ completed: true }),
      }),
    );
  });
});

describe("deleteTodo", () => {
  test("DELETE /todos/:id を呼ぶ", async () => {
    // 実際の API と同じく、204 No Content（本文なし）を返す
    const fetchMock = vi
      .fn()
      .mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal("fetch", fetchMock);

    // 戻り値がundefined
    await expect(deleteTodo(1)).resolves.toBeUndefined();

    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:8080/todos/1",
      expect.objectContaining({
        method: "DELETE",
      }),
    );
  });
});
