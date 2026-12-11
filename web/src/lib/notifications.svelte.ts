import type { NotificationData } from "$lib/api/types";
import type { ApiClient } from "$lib/api/client";
import { handleApiError } from "$lib";

let apiClient: ApiClient | null = null;

export function setNotificationApiClient(client: ApiClient) {
	apiClient = client;
}

function getClient(): ApiClient | null {
	return apiClient;
}

class NotificationStore {
	unreadCount = $state(0);
	recent = $state<NotificationData[]>([]);
	loaded = $state(false);

	async loadRecent() {
		const apiClient = getClient();
		if (!apiClient) {
			return;
		}

		const res = await apiClient.getNotifications({
			query: { perPage: "8" },
		});

		if (!res.success) {
			return handleApiError(res.error);
		}

		this.recent = res.data.items;
		this.unreadCount = res.data.unreadCount;
		this.loaded = true;
	}

	handleCreated(notification: NotificationData) {
		this.recent = [
			notification,
			...this.recent.filter((item) => item.id !== notification.id),
		].slice(0, 8);
		this.unreadCount += 1;
	}

	handleRead(notificationId: string, unreadCount: number, readAt?: string) {
		this.unreadCount = unreadCount;
		this.recent = this.recent.map((item) =>
			item.id === notificationId
				? {
						...item,
						read: true,
						readAt: readAt ?? item.readAt ?? new Date().toISOString(),
					}
				: item,
		);
	}

	handleAllRead() {
		this.unreadCount = 0;
		this.recent = this.recent.map((item) => ({
			...item,
			read: true,
			readAt: item.readAt ?? new Date().toISOString(),
		}));
	}

	async markRead(notificationId: string) {
		const apiClient = getClient();
		if (!apiClient) {
			return;
		}

		const res = await apiClient.markNotificationRead(notificationId);

		if (!res.success) {
			return handleApiError(res.error);
		}

		this.handleRead(notificationId, res.data.unreadCount);
	}

	async markAllRead() {
		const apiClient = getClient();
		if (!apiClient) {
			return;
		}

		const res = await apiClient.markAllNotificationsRead();

		if (!res.success) {
			return handleApiError(res.error);
		}

		this.handleAllRead();
	}
}

export const notifications = new NotificationStore();
