<script lang="ts">
	import {
		Activity,
		Database,
		Hammer,
		Home,
		ListChecks,
		LogOut,
		MonitorIcon,
		MoonIcon,
		MoreHorizontal,
		Server,
		Settings,
		SunIcon,
		User,
	} from "@lucide/svelte";
	import { goto, invalidate, invalidateAll } from "$app/navigation";
	import { page } from "$app/state";
	import { getApiAddress, setApiClient } from "$lib";
	import {
		Button,
		buttonVariants,
		DropdownMenu,
		Sheet,
	} from "$lib/components/ui";
	import {
		DATA_SCOPE_KEYS,
		DataChangedEvent,
		NotificationCreatedEvent,
		NotificationReadEvent,
		NotificationsReadAllEvent,
	} from "$lib/data-events";
	import NotificationBell from "$lib/components/NotificationBell.svelte";
	import {
		notifications,
		setNotificationApiClient,
	} from "$lib/notifications.svelte";
	import { connectServerSse } from "$lib/sse";
	import { resetMode, setMode } from "mode-watcher";
	import { onMount } from "svelte";
	import { toast } from "svelte-sonner";
	import { cn, isRoleAdmin } from "$lib/utils";

	let { children, data } = $props();

	const apiClient = setApiClient(
		getApiAddress(page.url),
		localStorage.getItem("token") ?? undefined,
	);
	setNotificationApiClient(apiClient);

	onMount(() => {
		if (!data.user) {
			return;
		}

		let eventSource: EventSource | null = null;
		let refreshTimer: ReturnType<typeof setTimeout> | null = null;
		let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
		let stopped = false;
		const pendingScopes = new Set<string>();

		const scheduleRefresh = (scope: string) => {
			pendingScopes.add(scope);

			if (refreshTimer) {
				clearTimeout(refreshTimer);
			}

			refreshTimer = setTimeout(() => {
				refreshTimer = null;

				const keys = new Set<string>();
				let hasUnknownScope = false;

				for (const pending of pendingScopes) {
					const key = DATA_SCOPE_KEYS[pending];

					if (key) {
						keys.add(key);
					} else {
						hasUnknownScope = true;
					}
				}

				pendingScopes.clear();

				if (hasUnknownScope) {
					invalidateAll();
					return;
				}

				for (const key of keys) {
					invalidate(key);
				}
			}, 300);
		};

		const scheduleReconnect = () => {
			if (stopped || reconnectTimer) {
				return;
			}

			reconnectTimer = setTimeout(() => {
				reconnectTimer = null;
				connect();
			}, 3000);
		};

		const connect = async () => {
			if (stopped) {
				return;
			}

			const source = await connectServerSse({
				connected: () => {
					notifications.loadRecent();
				},
				"data-changed": (value) => {
					const parsed = DataChangedEvent.safeParse(value);
					if (!parsed.success) {
						return;
					}

					scheduleRefresh(parsed.data.scope);
				},
				"notification-created": (value) => {
					const parsed = NotificationCreatedEvent.safeParse(value);
					if (!parsed.success) {
						return;
					}

					notifications.handleCreated({
						...parsed.data,
						read: false,
					});
					toast.info(parsed.data.title, {
						description: parsed.data.message,
					});
				},
				"notification-read": (value) => {
					const parsed = NotificationReadEvent.safeParse(value);
					if (!parsed.success) {
						return;
					}

					notifications.handleRead(
						parsed.data.id,
						parsed.data.unreadCount,
						parsed.data.readAt,
					);
				},
				"notifications-read-all": (value) => {
					const parsed = NotificationsReadAllEvent.safeParse(value);
					if (!parsed.success) {
						return;
					}

					notifications.handleAllRead();
				},
			});

			if (!source) {
				scheduleReconnect();
				return;
			}

			eventSource = source;

			source.addEventListener("error", () => {
				source.close();

				if (eventSource === source) {
					eventSource = null;
				}

				scheduleReconnect();
			});
		};

		connect();

		return () => {
			stopped = true;
			eventSource?.close();

			if (refreshTimer) {
				clearTimeout(refreshTimer);
			}

			if (reconnectTimer) {
				clearTimeout(reconnectTimer);
			}
		};
	});

	type NavigationItem = {
		label: string;
		href: string;
		icon: typeof Home;
		exact?: boolean;
		match?: string;
	};

	const primaryNavigation: NavigationItem[] = [
		{ label: "Home", href: "/", icon: Home, exact: true },
		{
			label: "Projects",
			href: "/projects",
			match: "/projects",
			icon: Hammer,
		},
		{
			label: "Builds",
			href: "/builds",
			match: "/builds",
			icon: Activity,
		},
	];

	const registriesNavigation: NavigationItem = {
		label: "Registries",
		href: "/server/registries",
		match: "/server/registries",
		icon: Database,
	};

	const navigation = $derived(
		isRoleAdmin(data.user?.role ?? "")
			? [...primaryNavigation, registriesNavigation]
			: primaryNavigation,
	);

	const secondaryNavigation: NavigationItem[] = [];

	function isActive(item: NavigationItem) {
		if (item.exact) {
			return page.url.pathname === item.href;
		}

		return page.url.pathname.startsWith(item.match ?? item.href);
	}

	const secondaryActive = $derived(
		secondaryNavigation.some((item) => isActive(item)),
	);

	let mobileMoreOpen = $state(false);

	function logout() {
		localStorage.removeItem("token");
		invalidateAll();
		goto("/login");
	}
</script>

<svelte:head>
	<title>Refinery</title>
</svelte:head>

{#if data.user}
	<header
		class="sticky top-0 z-50 w-full border-b border-border/40 bg-background/95 backdrop-blur supports-backdrop-filter:bg-background/60"
	>
		<div
			class="old-container flex h-14 max-w-screen-2xl items-center gap-4 px-4 sm:px-8"
		>
			<a
				class="bg-linear-to-tr from-logo-1 via-logo-2 to-logo-3 bg-clip-text text-2xl font-medium tracking-tight text-transparent"
				href="/"
			>
				Refinery
			</a>

			<nav class="hidden items-center gap-1 md:flex" aria-label="Main">
				{#each navigation as item (item.href)}
					<Button
						href={item.href}
						class={cn(
							"text-foreground hover:bg-accent hover:text-accent-foreground dark:hover:bg-accent",
							isActive(item)
								? "bg-accent text-accent-foreground"
								: "text-muted-foreground",
						)}
						variant="ghost"
						title={item.label}
					>
						<item.icon />
						{item.label}
					</Button>
				{/each}

				{#if secondaryNavigation.length > 0}
					<DropdownMenu.Root>
						<DropdownMenu.Trigger
							class={cn(
								buttonVariants({ variant: "ghost" }),
								"text-muted-foreground hover:bg-accent hover:text-accent-foreground dark:hover:bg-accent",
								secondaryActive && "bg-accent text-accent-foreground",
							)}
						>
							<MoreHorizontal />
							More
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="start" class="w-48">
							{#each secondaryNavigation as item (item.href)}
								<DropdownMenu.Item onSelect={() => goto(item.href)}>
									<item.icon />
									{item.label}
								</DropdownMenu.Item>
							{/each}
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				{/if}
			</nav>

			<div class="grow"></div>

			<div class="flex items-center gap-2">
				<NotificationBell />

				<DropdownMenu.Root>
					<DropdownMenu.Trigger
						class={buttonVariants({ variant: "ghost", size: "icon" })}
					>
						<SunIcon
							class="scale-100 rotate-0 transition-all! dark:scale-0 dark:-rotate-90"
						/>
						<MoonIcon
							class="absolute scale-0 rotate-90 transition-all! dark:scale-100 dark:rotate-0"
						/>
					</DropdownMenu.Trigger>
					<DropdownMenu.Content class="w-56" align="end">
						<DropdownMenu.Item onclick={() => setMode("light")}>
							<SunIcon />
							Light
						</DropdownMenu.Item>
						<DropdownMenu.Item onclick={() => setMode("dark")}>
							<MoonIcon />
							Dark
						</DropdownMenu.Item>
						<DropdownMenu.Item onclick={() => resetMode()}>
							<MonitorIcon />
							System
						</DropdownMenu.Item>
					</DropdownMenu.Content>
				</DropdownMenu.Root>

				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#if data.user.picture}
							<img
								class="w-8 min-w-8 rounded-full object-cover"
								src={data.user.picture}
								alt={data.user.displayName}
							/>
						{:else}
							<div
								class="flex size-8 min-w-8 items-center justify-center rounded-full bg-accent text-sm font-medium"
							>
								{data.user.displayName.slice(0, 1).toUpperCase()}
							</div>
						{/if}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content class="w-56" align="end">
						<DropdownMenu.Group>
							<DropdownMenu.GroupHeading>
								{data.user.displayName}
							</DropdownMenu.GroupHeading>
							<DropdownMenu.Separator />
							<DropdownMenu.Item
								onSelect={() => goto(`/users/${data.user?.id}`)}
							>
								<User />
								Account
							</DropdownMenu.Item>
							<DropdownMenu.Item
								onSelect={() => goto(`/users/${data.user?.id}/settings`)}
							>
								<Settings />
								Settings
							</DropdownMenu.Item>
							{#if isRoleAdmin(data.user.role)}
								<DropdownMenu.Separator />
								<DropdownMenu.Item onSelect={() => goto("/server")}>
									<Server />
									Server
								</DropdownMenu.Item>
							{/if}
						</DropdownMenu.Group>
						<DropdownMenu.Separator />
						<DropdownMenu.Item onSelect={logout}>
							<LogOut />
							Log out
						</DropdownMenu.Item>
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			</div>
		</div>
	</header>

	<main class="old-container max-w-screen-2xl px-4 pt-6 pb-24 sm:px-8 md:pb-6">
		{@render children()}
	</main>

	<nav
		class="fixed inset-x-0 bottom-0 z-50 border-t bg-background/95 backdrop-blur md:hidden"
		aria-label="Main"
	>
		<div class="flex items-center justify-around px-2 py-2">
			{#each navigation as item (item.href)}
				<a
					href={item.href}
					class={cn(
						"flex min-w-0 flex-1 flex-col items-center gap-1 rounded-md px-1 py-1 text-xs",
						isActive(item) ? "text-primary" : "text-muted-foreground",
					)}
				>
					<item.icon class="size-5" />
					<span class="truncate">{item.label}</span>
				</a>
			{/each}
		</div>
	</nav>

	<Sheet.Root bind:open={mobileMoreOpen}>
		<Sheet.Content side="bottom" class="max-h-[80vh] p-0">
			<Sheet.Header class="border-b p-4 pr-12">
				<Sheet.Title>More</Sheet.Title>
				<Sheet.Description class="sr-only">
					Additional Refinery sections
				</Sheet.Description>
			</Sheet.Header>

			<nav class="grid grid-cols-2 gap-2 p-4" aria-label="More sections">
				{#each secondaryNavigation as item (item.href)}
					<a
						href={item.href}
						class={cn(
							"flex items-center gap-3 rounded-lg border bg-card px-3 py-3 text-sm font-medium transition-colors",
							isActive(item)
								? "bg-accent text-accent-foreground"
								: "hover:bg-accent/50",
						)}
						onclick={() => (mobileMoreOpen = false)}
					>
						<item.icon class="size-5 text-primary" />
						{item.label}
					</a>
				{/each}
			</nav>
		</Sheet.Content>
	</Sheet.Root>
{:else}
	{@render children()}
{/if}
