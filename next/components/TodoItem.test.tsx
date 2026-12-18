import { describe, expect, test, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { TodoItem } from "./TodoItem";

describe("TodoItem", () => {
  const todo = { id: 1, title: "牛乳", completed: false };

  test("タイトルが表示される", () => {
    render(<TodoItem todo={todo} onToggle={vi.fn()} onDelete={vi.fn()} />);

    expect(screen.getByText("牛乳")).toBeInTheDocument(); // jest-dom の判定
  });

  test("completed が true ならチェックが付いている", () => {
    render(
      <TodoItem
        todo={{ ...todo, completed: true }}
        onToggle={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    expect(screen.getByRole("checkbox")).toBeChecked();
  });

  test("completed が false ならチェックが付いていない", () => {
    render(<TodoItem todo={todo} onToggle={vi.fn()} onDelete={vi.fn()} />);

    expect(screen.getByRole("checkbox")).not.toBeChecked(); // not で「〜でない」
  });

  test("チェックボックスをクリックすると onToggle(id, 反転した値) が呼ばれる", async () => {
    const user = userEvent.setup(); // ユーザー操作を再現する準備
    const onToggle = vi.fn(); // 中身空の記録
    render(<TodoItem todo={todo} onToggle={onToggle} onDelete={vi.fn()} />); // props として TodoItem に渡す

    await user.click(screen.getByRole("checkbox"));
    // チェックボックス vi.fn()が「(1, true) で呼ばれた」と記録する

    expect(onToggle).toHaveBeenCalledWith(1, true);
    // 何回呼ばれたか＋false → true に反転
  });

  test("削除ボタンをクリックすると onDelete(id) が呼ばれる", async () => {
    // onDelete(1) が呼ばれるか
    const user = userEvent.setup();
    const onDelete = vi.fn();
    render(<TodoItem todo={todo} onToggle={vi.fn()} onDelete={onDelete} />);

    await user.click(screen.getByRole("button", { name: "削除" })); // 削除ボタン

    expect(onDelete).toHaveBeenCalledWith(1);
  });
});
