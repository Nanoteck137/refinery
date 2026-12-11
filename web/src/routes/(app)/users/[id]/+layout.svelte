<script lang="ts">
	import { page } from "$app/state";
	import { Calendar, LayoutDashboard, Settings } from "@lucide/svelte";
	import { Breadcrumb, Button } from "$lib/components/ui";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import { cn } from "$lib/utils";

	const { data, children } = $props();

	let createdString = $derived(
		new Date(data.userData.created).toLocaleDateString(undefined, {
			year: "numeric",
			month: "long",
			day: "numeric",
		}),
	);

	let roleLabel = $derived(
		(
			{
				super_user: "Super User",
				admin: "Admin",
				user: "User",
			} as Record<string, string>
		)[data.userData.role] ?? data.userData.role,
	);

	const tabs = $derived([
		{
			label: "Overview",
			href: `/users/${data.userData.id}`,
			icon: LayoutDashboard,
			match: `/users/${data.userData.id}`,
			exact: true,
		},
		{
			label: "Settings",
			href: `/users/${data.userData.id}/settings`,
			icon: Settings,
			match: `/users/${data.userData.id}/settings`,
			private: true,
		},
	]);

	let pathname = $derived(page.url.pathname);

	function isActive(tab: (typeof tabs)[number]) {
		if (tab.exact) {
			return pathname === tab.match;
		}

		return pathname.startsWith(tab.match);
	}
</script>

<div class="section-users flex flex-col gap-6">
	<div class="py-2">
		<Breadcrumb.Root>
			<Breadcrumb.List>
				<Breadcrumb.Item>
					<Breadcrumb.Page>Profile</Breadcrumb.Page>
				</Breadcrumb.Item>
				<Breadcrumb.Separator />
				<Breadcrumb.Item>
					<Breadcrumb.Page>{data.userData.displayName}</Breadcrumb.Page>
				</Breadcrumb.Item>
			</Breadcrumb.List>
		</Breadcrumb.Root>
	</div>

	<HeroCard class="section-users">
		<div class="flex min-w-0 flex-col gap-4 md:flex-row md:items-end md:gap-8">
			{#if data.userData.picture}
				<img
					class="h-20 min-h-20 w-20 min-w-20 shrink-0 rounded-full object-cover shadow-2xl ring-1 ring-black/15 md:h-40 md:min-h-40 md:w-40 md:min-w-40 dark:ring-white/10"
					src={data.userData.picture}
					alt={data.userData.displayName}
				/>
			{:else}
				<div
					class="flex h-20 min-h-20 w-20 min-w-20 shrink-0 items-center justify-center rounded-full bg-accent text-2xl font-semibold shadow-2xl ring-1 ring-black/15 md:h-40 md:min-h-40 md:w-40 md:min-w-40 md:text-4xl dark:ring-white/10"
				>
					{data.userData.displayName.slice(0, 1).toUpperCase()}
				</div>
			{/if}

			<div class="flex min-w-0 flex-col gap-2">
				<p
					class="text-xs font-semibold tracking-wider text-muted-foreground uppercase"
				>
					Profile
				</p>

				<h1 class="line-clamp-2 text-2xl font-bold md:text-4xl">
					{data.userData.displayName}
				</h1>

				<p class="font-medium text-foreground">{roleLabel}</p>

				<p class="flex items-center gap-1.5 text-sm text-muted-foreground">
					<Calendar size={14} />
					<span>Member since {createdString}</span>
				</p>
			</div>
		</div>

		<nav
			class="flex flex-wrap items-center gap-1 border-t border-border/40 pt-3"
			aria-label="Profile sections"
		>
			{#each tabs as tab (tab.href)}
				{#if !tab.private || data.userData.id === data.user?.id}
					<Button
						variant="ghost"
						size="sm"
						href={tab.href}
						class={cn(
							"text-foreground hover:bg-accent hover:text-accent-foreground",
							isActive(tab)
								? "bg-accent text-accent-foreground"
								: "text-muted-foreground",
						)}
					>
						<tab.icon />
						{tab.label}
					</Button>
				{/if}
			{/each}
		</nav>
	</HeroCard>

	<div class="min-w-0 flex-1">
		{@render children()}
	</div>
</div>
