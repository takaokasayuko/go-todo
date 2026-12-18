import { describe, expect, test, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { TodoForm } from "./TodoForm";

describe("TodoForm", () => {
  test("入力して追加ボタンを押すと onAdd が入力値で呼ばれる", async () => {
    const user = userEvent.setup();
    const onAdd = vi.fn().mockResolvedValue(undefined); // すぐに成功する Promise を返す
    render(<TodoForm onAdd={onAdd} />);

    const input = screen.getByLabelText("新しいTodo"); // 入力欄
    await user.type(input, "牛乳");

    await user.click(screen.getByRole("button", { name: "追加" })); // 追加ボタンをクリック

    // onAdd が "牛乳" で呼ばれたか確認する
    expect(onAdd).toHaveBeenCalledWith("牛乳");
  });

  test("前後の空白は取り除いて onAdd に渡す", async () => {
    const user = userEvent.setup();
    const onAdd = vi.fn().mockResolvedValue(undefined); // すぐに成功する Promise を返す
    render(<TodoForm onAdd={onAdd} />);
    const input = screen.getByLabelText("新しいTodo"); // 入力欄
    await user.type(input, "  牛乳  ");

    await user.click(screen.getByRole("button", { name: "追加" }));

    expect(onAdd).toHaveBeenCalledWith("牛乳");
  });

  test("送信後は入力欄が空になる", async () => {
    const user = userEvent.setup();
    const onAdd = vi.fn().mockResolvedValue(undefined);
    render(<TodoForm onAdd={onAdd} />);
    const input = screen.getByLabelText("新しいTodo");
    await user.type(input, "牛乳");

    await user.click(screen.getByRole("button", { name: "追加" }));

    expect(input).toHaveValue(""); // 入力欄空
  });

  test("空白だけのときは onAdd を呼ばない", async () => {
    const user = userEvent.setup();
    const onAdd = vi.fn().mockResolvedValue(undefined);
    render(<TodoForm onAdd={onAdd} />);
    const input = screen.getByLabelText("新しいTodo");
    await user.type(input, "  "); // 空白だけ入力

    await user.click(screen.getByRole("button", { name: "追加" }));

    expect(onAdd).not.toHaveBeenCalled(); // 呼ばれていない
  });
});
