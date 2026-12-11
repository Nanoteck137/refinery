<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { goto } from "$app/navigation";
	import type { NotificationData } from "$lib/api/types";
	import { Bell, CheckCheck } from "@lucide/svelte";
	import { Badge, Button } from "$lib/components/ui";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import HeroIcon from "$lib/components/HeroIcon.svelte";
	import { notificationHref } from "$lib/notification-target";
	import { notifications as notificationStore } from "$lib/notifications.svelte";

	let { data } = $props();

	function formatTime(value: string) {
		return new Date(value).toLocaleString();
	}

	async function openNotification(notification: NotificationData) {
		if (!notification.read) {
			await notificationStore.markRead(notification.id);
		}

		const href = notificationHref(notification);

		if (href) {
			await goto(href);
			return;
		}

		await invalidateAll();
	}

	async function markAllRead() {
		await notificationStore.markAllRead();
		await invalidateAll();
	}
</script>

<div class="section-activity flex flex-col gap-4">
	<HeroCard class="section-activity">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<div class="flex items-center gap-4">
				<HeroIcon><Bell /></HeroIcon>
				<div class="flex min-w-0 flex-col">
					<h1 class="text-2xl font-bold">Notifications</h1>
					<p class="text-sm text-muted-foreground">
						{data.unreadCount} unread
					</p>
				</div>
			</div>

			{#if data.unreadCount > 0}
				<Button variant="outline" onclick={markAllRead}>
					<CheckCheck />
					Mark all read
				</Button>
			{/if}
		</div>

		<nav
			class="flex flex-wrap items-center gap-1 border-t border-border/40 pt-3"
			aria-label="Notification filters"
		>
			<Button
				size="sm"
				variant={data.unreadOnly ? "ghost" : "default"}
				href="/notifications"
			>
				All
			</Button>
			<Button
				size="sm"
				variant={data.unreadOnly ? "default" : "ghost"}
				href="/notifications?unread=true"
			>
				Unread
				{#if data.unreadCount > 0}
					<Badge variant="secondary">{data.unreadCount}</Badge>
				{/if}
			</Button>
		</nav>
	</HeroCard>

	{#if data.notifications.length === 0}
		<div
			class="flex flex-col items-center gap-3 rounded-lg border border-dashed p-8 text-center sm:p-12"
		>
			<Bell class="size-8 text-muted-foreground/50" />
			<h2 class="text-lg font-semibold">No notifications yet</h2>
			<p class="max-w-md text-sm text-muted-foreground">
				New seasons, released episodes and other events will appear here.
			</p>
		</div>
	{:else}
		<div class="flex flex-col divide-y rounded-lg border bg-card">
			{#each data.notifications as notification (notification.id)}
				<button
					type="button"
					class="flex items-start gap-3 p-4 text-left transition-colors hover:bg-accent/50"
					onclick={() => openNotification(notification)}
				>
					<span
						class={notification.read
							? "mt-1.5 size-2 shrink-0 rounded-full bg-muted-foreground/30"
							: "mt-1.5 size-2 shrink-0 rounded-full bg-primary"}
					></span>

					<span class="flex min-w-0 flex-1 flex-col gap-1">
						<span class="flex flex-wrap items-center gap-2">
							<span class="text-sm font-medium">{notification.title}</span>
							{#if !notification.read}
								<Badge variant="outline">Unread</Badge>
							{/if}
						</span>

						{#if notification.message}
							<span class="text-sm text-muted-foreground">
								{notification.message}
							</span>
						{/if}

						<time class="text-xs text-muted-foreground">
							{formatTime(notification.created)}
						</time>
					</span>
				</button>
			{/each}
		</div>

		{#if data.notificationPage && data.notificationPage.totalPages > 1}
			<div class="flex items-center justify-between gap-2">
				<Button
					variant="outline"
					size="sm"
					disabled={data.notificationPage.page <= 0}
					href={`/notifications?${new URLSearchParams({
						...(data.unreadOnly ? { unread: "true" } : {}),
						page: String(data.notificationPage.page - 1),
					}).toString()}`}
				>
					Previous
				</Button>
				<span class="text-xs text-muted-foreground">
					Page {data.notificationPage.page + 1} of
					{data.notificationPage.totalPages}
				</span>
				<Button
					variant="outline"
					size="sm"
					disabled={data.notificationPage.page + 1 >=
						data.notificationPage.totalPages}
					href={`/notifications?${new URLSearchParams({
						...(data.unreadOnly ? { unread: "true" } : {}),
						page: String(data.notificationPage.page + 1),
					}).toString()}`}
				>
					Next
				</Button>
			</div>
		{/if}
	{/if}
</div>
