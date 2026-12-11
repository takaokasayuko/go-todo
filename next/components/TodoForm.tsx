"use client";
// useState使うので"use client"明示

import { useState, type SubmitEvent } from "react";

type Props = {
  onAdd: (title: string) => Promise<void>;
};

export const TodoForm = ({ onAdd }: Props) => {
  const [title, setTitle] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false); //送信フラグ

  const handleSubmit = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault();

    if (isSubmitting || !title.trim()) return;
    setIsSubmitting(true);

    try {
      await onAdd(title.trim());
      setTitle("");
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="flex items-center gap-2 mb-6">
      <input
        type="text"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        placeholder="新しいTodoを入力..."
        aria-label="新しいTodo"
        className="flex-1 p-2 rounded bg-gray-700 text-white placeholder-gray-400"
      />
      <button
        type="submit"
        disabled={isSubmitting}
        className="bg-blue-500 text-white px-4 py-2 rounded hover:bg-blue-600 transition disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-blue-500"
      >
        追加
      </button>
    </form>
  );
};
