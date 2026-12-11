import { useEffect, useState } from "react";
import type { Todo } from "@/types/todo";
import { createTodo, getTodos, updateTodo, deleteTodo } from "@/lib/api";

// この hook を使えるのはクライアントコンポーネントだけ
// ※ブラウザで動くコンポーネント use clientが付いたもの

export const useTodos = () => {
  const [todos, setTodos] = useState<Todo[]>([]);

  // 一覧を取り直す（各操作のあとで共通して使う）
  // const refresh = async () => {
  //   setTodos(await getTodos());
  // };
  // 2回API通信が気にならないのであれば、各set 関数の代わりに
  // await refresh(); を差し替えることも可能

  // TODO(roadmap 6): api.ts で res.ok を確認するまで、エラー時に不正な値が state に入る

  // 初回表示のときに1回だけ取得する（第2引数の [] は「最初だけ実行」の意味）
  useEffect(() => {
    getTodos().then(setTodos);
  }, []);

  const addTodo = async (title: string) => {
    const created = await createTodo({ title });
    setTodos((prev) => [...prev, created]); // 末尾に追加
  };

  const toggleTodo = async (id: number, completed: boolean) => {
    const updated = await updateTodo(id, { completed });
    // 同じ id のものだけ差し替える
    setTodos((prev) => prev.map((t) => (t.id === id ? updated : t)));
  };

  const removeTodo = async (id: number) => {
    await deleteTodo(id);
    setTodos((prev) => prev.filter((t) => t.id !== id));
  };

  return { todos, addTodo, toggleTodo, removeTodo };
};
