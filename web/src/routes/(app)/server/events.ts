import { z } from "zod";

export { connectServerSse } from "$lib/sse";

export const TaskSyncStateEventTask = z.object({
	name: z.string(),
	displayName: z.string(),
	schedule: z.string(),
	isRunning: z.boolean(),
});
export type TaskSyncStateEventTaskTy = z.infer<typeof TaskSyncStateEventTask>;

export const TaskSyncStateEvent = z.object({
	tasks: z.array(TaskSyncStateEventTask),
});
export type TaskSyncStateEventTy = z.infer<typeof TaskSyncStateEvent>;

export const Job = z.object({
	id: z.string(),
	name: z.string(),
	displayName: z.string(),
	status: z.string(),
	error: z.string(),
	attempts: z.number(),
	maxAttempts: z.number(),
	created: z.number(),
	updated: z.number(),
});
export type JobTy = z.infer<typeof Job>;

export const JobSyncStateEvent = z.object({
	jobs: z.array(Job),
});
export type JobSyncStateEventTy = z.infer<typeof JobSyncStateEvent>;

export function jobStatusVariant(status: string) {
	switch (status) {
		case "completed":
			return "default";
		case "running":
			return "secondary";
		case "failed":
			return "destructive";
		case "pending":
			return "outline";
		default:
			return "outline";
	}
}

export function formatJobDate(ms: number) {
	return new Date(ms).toLocaleString();
}
