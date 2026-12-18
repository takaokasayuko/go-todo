import { describe, expect, test, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { TodoList } from "./TodoList";

describe("TodoList", () => {
  const todos = [
    { id: 1, title: "牛乳", completed: false },
    { id: 2, title: "卵", completed: true },
  ];

  test("渡した todo の数だけ表示される", () => {
    // todos を渡して描画する
    render(<TodoList todos={todos} onToggle={vi.fn()} onDelete={vi.fn()} />);

    // listitem をまとめて取得し、件数が 2 か確認する
    expect(screen.getAllByRole("listitem")).toHaveLength(2);
  });

  test("各 todo のタイトルが表示される", () => {
    render(<TodoList todos={todos} onToggle={vi.fn()} onDelete={vi.fn()} />);

    // 「牛乳」と「卵」がそれぞれ画面に出ているか確認する
    expect(screen.getByText("牛乳")).toBeInTheDocument();
    expect(screen.getByText("卵")).toBeInTheDocument();
  });

  test("todo が0件のときは何も表示されない", () => {
    render(<TodoList todos={[]} onToggle={vi.fn()} onDelete={vi.fn()} />);

    expect(screen.queryAllByRole("listitem")).toHaveLength(0);
  });
});
