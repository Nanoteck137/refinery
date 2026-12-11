import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, url }) => {
	const data = await parent();
	const page = Math.max(0, Number(url.searchParams.get("page") ?? "0") || 0);
	const unreadOnly = url.searchParams.get("unread") === "true";

	const notifications = await data.apiClient.getNotifications({
		query: {
			page: String(page),
			perPage: "30",
			...(unreadOnly ? { unread: "true" } : {}),
		},
	});

	if (!notifications.success) {
		throw error(notifications.error.code, {
			message: notifications.error.message,
			type: notifications.error.type,
		});
	}

	return {
		...data,
		notifications: notifications.data.items,
		notificationPage: notifications.data.page,
		unreadCount: notifications.data.unreadCount,
		unreadOnly,
	};
};
