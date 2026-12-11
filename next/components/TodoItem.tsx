import type { Todo } from "@/types/todo";

// props の型（Vue の defineProps に渡す型と同じ役割）
type Props = {
  todo: Todo;
  onToggle: (id: number, completed: boolean) => void;
  onDelete: (id: number) => void;
};

export const TodoItem = ({ todo, onToggle, onDelete }: Props) => {
  return (
    <li className="flex justify-between items-center p-4 bg-gray-800 border border-gray-700 rounded-xl shadow-sm hover:shadow-md transition">
      <div className="flex items-center">
        {/* チェックボックス */}
        <input
          type="checkbox"
          checked={todo.completed}
          onChange={() => onToggle(todo.id, !todo.completed)}
          className="w-5 h-5 mr-4 accent-green-600"
        />
        {/* TODOタイトル */}
        <span className="text-lg font-medium text-white">{todo.title}</span>
      </div>
      {/* 削除ボタン */}
      <button
        onClick={() => onDelete(todo.id)}
        className={`px-3 py-1 rounded-full text-sm font-semibold text-white`}
      >
        削除
      </button>
    </li>
  );
};
