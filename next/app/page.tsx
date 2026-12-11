"use client";

import { TodoForm } from "@/components/TodoForm";
import { TodoList } from "@/components/TodoList";
import { useTodos } from "@/hooks/useTodos";

export default function TodoPage() {
  const { todos, addTodo, toggleTodo, removeTodo } = useTodos();

  return (
    <div className="p-6 max-w-2xl mx-auto">
      <h1 className="text-2xl font-semibold text-center text-black mb-6">
        📋 Todo List
      </h1>
      {/* 入力フォーム */}
      <TodoForm onAdd={addTodo} />

      {/* Todo一覧 */}
      <TodoList todos={todos} onToggle={toggleTodo} onDelete={removeTodo} />
    </div>
  );
}
