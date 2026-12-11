import { z } from "zod";

export const DataChangedEvent = z.object({
	scope: z.string(),
	id: z.string().optional(),
	reason: z.string().optional(),
});

export type DataChangedEventTy = z.infer<typeof DataChangedEvent>;

export const NotificationCreatedEvent = z.object({
	id: z.string(),
	type: z.string(),
	title: z.string(),
	message: z.string(),
	data: z.string(),
	readAt: z.string().nullable(),
	created: z.string(),
});

export type NotificationCreatedEventTy = z.infer<
	typeof NotificationCreatedEvent
>;

export const NotificationReadEvent = z.object({
	id: z.string(),
	readAt: z.string(),
	unreadCount: z.number(),
});

export type NotificationReadEventTy = z.infer<typeof NotificationReadEvent>;

export const NotificationsReadAllEvent = z.object({
	unreadCount: z.number(),
});

export type NotificationsReadAllEventTy = z.infer<
	typeof NotificationsReadAllEvent
>;

export const DATA_SCOPE_KEYS: Record<string, string> = {
	projects: "data:projects",
	builds: "data:builds",
	registries: "data:registries",
};
