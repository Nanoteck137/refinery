<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import { Bell, CheckCheck } from "@lucide/svelte";
	import { Button, Popover } from "$lib/components/ui";
	import { notificationHref } from "$lib/notification-target";
	import { notifications } from "$lib/notifications.svelte";
	import type { NotificationData } from "$lib/api/types";

	let open = $state(false);

	onMount(() => {
		notifications.loadRecent();
	});

	async function openNotification(notification: NotificationData) {
		if (!notification.read) {
			await notifications.markRead(notification.id);
		}

		const href = notificationHref(notification);

		open = false;

		if (href) {
			await goto(href);
		}
	}

	function formatTime(value: string) {
		return new Date(value).toLocaleString();
	}
</script>

<Popover.Root bind:open>
	<Popover.Trigger
		class="relative flex size-9 items-center justify-center rounded-md text-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		title="Notifications"
		aria-label="Notifications"
	>
		<Bell class="size-5" />
		{#if notifications.unreadCount > 0}
			<span
				class="absolute top-0.5 right-0.5 flex min-w-4 items-center justify-center rounded-full bg-primary px-1 text-[10px] leading-4 font-semibold text-primary-foreground"
			>
				{notifications.unreadCount > 99 ? "99+" : notifications.unreadCount}
			</span>
		{/if}
	</Popover.Trigger>

	<Popover.Content align="end" class="w-80 p-0">
		<div class="flex items-center justify-between gap-2 border-b p-3">
			<span class="text-sm font-semibold">Notifications</span>
			{#if notifications.unreadCount > 0}
				<Button
					variant="ghost"
					size="sm"
					onclick={() => notifications.markAllRead()}
				>
					<CheckCheck />
					Mark all read
				</Button>
			{/if}
		</div>

		{#if notifications.recent.length === 0}
			<div class="p-6 text-center text-sm text-muted-foreground">
				No notifications yet.
			</div>
		{:else}
			<div class="max-h-96 divide-y overflow-y-auto">
				{#each notifications.recent as notification (notification.id)}
					<button
						type="button"
						class="flex w-full items-start gap-3 p-3 text-left transition-colors hover:bg-accent/50"
						onclick={() => openNotification(notification)}
					>
						<span
							class={notification.read
								? "mt-1.5 size-2 shrink-0 rounded-full bg-muted-foreground/30"
								: "mt-1.5 size-2 shrink-0 rounded-full bg-primary"}
						></span>

						<span class="flex min-w-0 flex-col gap-0.5">
							<span class="text-sm font-medium">
								{notification.title}
							</span>
							{#if notification.message}
								<span class="line-clamp-2 text-xs text-muted-foreground">
									{notification.message}
								</span>
							{/if}
							<time class="text-[11px] text-muted-foreground">
								{formatTime(notification.created)}
							</time>
						</span>
					</button>
				{/each}
			</div>
		{/if}

		<div class="border-t p-2">
			<Button
				variant="ghost"
				size="sm"
				class="w-full justify-center"
				href="/notifications"
				onclick={() => (open = false)}
			>
				View all notifications
			</Button>
		</div>
	</Popover.Content>
</Popover.Root>
