export function parseNotificationData(data: string): unknown {
	try {
		return JSON.parse(data);
	} catch {
		return null;
	}
}

export function notificationHref(notification: {
	type: string;
	data: string;
}): string | null {
	switch (notification.type) {
		case "admin.job_failed":
			return "/server/jobs";

		default:
			return null;
	}
}
