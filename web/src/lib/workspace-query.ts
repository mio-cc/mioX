/** Serialize a task-scoped workspace request without dropping the leading `?`. */
export function workspaceTaskQuery(taskId?: string | null, hasQuery = true): string {
  if (taskId === undefined || taskId === null || taskId === "") return "";
  return `${hasQuery ? "&" : "?"}task_id=${encodeURIComponent(taskId)}`;
}
