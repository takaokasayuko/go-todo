import type { components } from "./openapi";

// 生成済みの types/openapi.d.ts から型を取り出して、別名を付けるだけ

export type Todo = components["schemas"]["Todo"];
export type CreateTodoRequest = components["schemas"]["CreateTodoRequest"];
export type UpdateTodoRequest = components["schemas"]["UpdateTodoRequest"];
