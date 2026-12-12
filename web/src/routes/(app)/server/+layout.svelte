<script lang="ts">
	import { page } from "$app/state";
	import {
		Database,
		LayoutDashboard,
		ListChecks,
		Server,
		Webhook,
	} from "@lucide/svelte";
	import { Button } from "$lib/components/ui";
	import HeroIcon from "$lib/components/HeroIcon.svelte";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import { cn } from "$lib/utils";

	let { children } = $props();

	const tabs = [
		{
			label: "Main",
			href: "/server",
			icon: LayoutDashboard,
			match: "/server",
			exact: true,
		},
		{
			label: "Jobs",
			href: "/server/jobs",
			icon: ListChecks,
			match: "/server/jobs",
		},
		{
			label: "Registries",
			href: "/server/registries",
			icon: Database,
			match: "/server/registries",
		},
		{
			label: "Webhooks",
			href: "/server/webhook-targets",
			icon: Webhook,
			match: "/server/webhook-targets",
		},
	];

	let pathname = $derived(page.url.pathname);

	function isActive(tab: (typeof tabs)[number]) {
		if (tab.exact) {
			return pathname === tab.match;
		}

		return pathname.startsWith(tab.match);
	}
</script>

<div class="section-server flex flex-col gap-4">
	<HeroCard class="section-server">
		<div class="flex items-center gap-4">
			<HeroIcon><Server /></HeroIcon>
			<div class="flex min-w-0 flex-col">
				<h1 class="text-2xl font-bold">Server</h1>
				<p class="text-sm text-muted-foreground">
					Monitor and maintain your refinery server
				</p>
			</div>
		</div>

		<nav
			class="flex flex-wrap items-center gap-1 border-t border-border/40 pt-3"
			aria-label="Server sections"
		>
			{#each tabs as tab (tab.href)}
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
			{/each}
		</nav>
	</HeroCard>

	{@render children()}
</div>
